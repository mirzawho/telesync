package gotdclient_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/gotd/td/tgtest"
	"github.com/mirza/telesync/internal/appconfig"
	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/tgapi"
	"github.com/mirza/telesync/internal/worker"
)

func TestWorkerGotdFinalExplicitRejectionKeepsClassification(t *testing.T) {
	var publish atomic.Int64
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			return server.SendResult(req, &tg.BoolTrue{})
		})
		d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			publish.Add(1)
			return server.SendErr(req, tgerr.New(400, "MEDIA_INVALID"))
		})
	}
	listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
	manager := managerFor(t, listener, key)
	waitForState(t, manager, tgapi.StateReady)
	svc := worker.NewService(appconfig.Client{Key: "dest", Type: appconfig.Custom}, manager, worker.Options{})
	server := httptest.NewServer(rpc.NewHandler(svc))
	t.Cleanup(server.Close)
	client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}, 3*time.Second)
	t.Cleanup(client.Close)
	_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 500,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
	})
	if !errors.Is(err, rpc.ErrSendUnsupported) || publish.Load() != 1 {
		t.Fatalf("error=%v send calls=%d; want explicit unsupported rejection", err, publish.Load())
	}
}

type deadlineSource struct {
	data []byte
	name string
	mime string
}

type lockedLogs struct {
	mu sync.Mutex
	bytes.Buffer
}

func (l *lockedLogs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Buffer.Write(p)
}

func (l *lockedLogs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Buffer.String()
}

func TestWorkerGotdUploadRejectionNeverInvokesPublication(t *testing.T) {
	var parts, publishCalls atomic.Int64
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			parts.Add(1)
			return server.SendErr(req, tgerr.New(400, "FILE_PART_INVALID"))
		})
		d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			publishCalls.Add(1)
			return server.SendResult(req, &tg.UpdateShortSentMessage{ID: 4321})
		})
	}
	listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
	manager := managerFor(t, listener, key)
	waitForState(t, manager, tgapi.StateReady)
	service := worker.NewService(appconfig.Client{Key: "dest", Type: appconfig.Custom}, manager, worker.Options{})
	server := httptest.NewServer(rpc.NewHandler(service))
	t.Cleanup(server.Close)
	addr := server.Listener.Addr().String()
	client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	}, 3*time.Second)
	t.Cleanup(client.Close)
	_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 500,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture.bin", MimeType: "application/octet-stream", Data: []byte("fixture")},
	})
	if err == nil || parts.Load() == 0 || publishCalls.Load() != 0 {
		t.Fatalf("err=%v parts=%d publish=%d; want upload rejection before publication", err, parts.Load(), publishCalls.Load())
	}
}

func TestFailedUploadDiagnosticsDoNotClaimSubmittedBytesWereUploaded(t *testing.T) {
	var logs lockedLogs
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(previous)
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			return server.SendErr(req, tgerr.New(400, "FILE_PART_INVALID"))
		})
	}
	listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
	manager := managerFor(t, listener, key)
	waitForState(t, manager, tgapi.StateReady)
	ctx, cancel := context.WithTimeout(rpc.WithPublishingTraceID(context.Background(), "0123456789abcdef"), 3*time.Second)
	defer cancel()
	_, err := manager.SendMessage(ctx, tgapi.ChannelRef{ID: 500}, tgapi.SendRequest{
		Media: &tgapi.SendMedia{Kind: "document", Name: "fixture.bin", MimeType: "application/octet-stream", Data: []byte("fixture")},
	})
	if err == nil {
		t.Fatal("expected upload rejection")
	}
	for _, line := range strings.Split(logs.String(), "\n") {
		if strings.Contains(line, "publishing.telegram.media_upload.completed") {
			if strings.Contains(line, "uploaded_bytes=7") {
				t.Fatalf("failed upload incorrectly reports submitted bytes as uploaded: %s", line)
			}
			return
		}
	}
	t.Fatal("missing failed upload completion event")
}

func (s deadlineSource) Message(context.Context, int64, int) (rpc.MessagePage, error) {
	return rpc.MessagePage{Messages: []rpc.Message{{ID: 9, Media: &rpc.Media{
		Type: "document", Filename: s.name, MimeType: s.mime, Size: int64(len(s.data)),
	}}}}, nil
}
func (s deadlineSource) Media(context.Context, int64, int, int, rpc.MediaSlice) (rpc.MediaStream, error) {
	return rpc.MediaStream{Body: io.NopCloser(bytes.NewReader(s.data)), Size: int64(len(s.data))}, nil
}
func (deadlineSource) Channel(context.Context, rpc.ChannelRef) (rpc.ChannelResult, error) {
	panic("source channel lookup is not expected")
}
func (deadlineSource) SendMessage(context.Context, rpc.SendRequest) (rpc.SendResult, error) {
	panic("source must never send")
}

// Only destination capability lookup is substituted; send uses the embedded
// production RPC client, production worker and real gotd manager.
type deadlineDestination struct{ *rpc.Client }

func (deadlineDestination) Channel(context.Context, rpc.ChannelRef) (rpc.ChannelResult, error) {
	return rpc.ChannelResult{Channel: rpc.ChannelInfo{ID: "500", Permissions: rpc.Permissions{New: true}}}, nil
}

func TestPublishingMultipartWorkerGotdProgressDeadline(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
		lost    bool
		size    int
		file    string
		mime    string
		slow    bool
	}{
		{"control", time.Second, false, 3 << 20, "fixture.apk", "application/octet-stream", true},
		{"ordinary_budget", 100 * time.Millisecond, false, 3 << 20, "fixture.apk", "application/octet-stream", true},
		{"lost_publication_response", 100 * time.Millisecond, true, 3 << 20, "fixture.apk", "application/octet-stream", false},
		{"small", 15 * time.Second, false, 1024, "fixture.bin", "application/octet-stream", false},
		{"threshold", 15 * time.Second, false, 10 << 20, "fixture.bin", "application/octet-stream", false},
		{"above_threshold", 15 * time.Second, false, (10 << 20) + 1, "fixture.bin", "application/octet-stream", false},
		{"incident_size_apk", 15 * time.Second, false, 28023134, "fixture.apk", "application/octet-stream", false},
		{"incident_size_bin", 15 * time.Second, false, 28023134, "fixture.bin", "application/octet-stream", false},
		{"incident_size_apk_mime", 15 * time.Second, false, 28023134, "fixture.apk", "application/vnd.android.package-archive", false},
		{"incident_size_bin_mime", 15 * time.Second, false, 28023134, "fixture.bin", "application/vnd.android.package-archive", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var parts, bigParts, publishCalls, received atomic.Int64
			var wrongBytes, wrongMetadata atomic.Bool
			ack := func(server *tgtest.Server, req *tgtest.Request, data []byte) error {
				if tc.slow {
					time.Sleep(10 * time.Millisecond)
				}
				if !bytes.Equal(data, bytes.Repeat([]byte{0x5a}, len(data))) {
					wrongBytes.Store(true)
				}
				received.Add(int64(len(data)))
				err := server.SendResult(req, &tg.BoolTrue{})
				if err == nil {
					parts.Add(1)
				}
				return err
			}
			extra := func(d *tgtest.Dispatcher) {
				d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
					var part tg.UploadSaveFilePartRequest
					if err := part.Decode(req.Buf); err != nil {
						return err
					}
					return ack(server, req, part.Bytes)
				})
				d.HandleFunc(tg.UploadSaveBigFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
					var part tg.UploadSaveBigFilePartRequest
					if err := part.Decode(req.Buf); err != nil {
						return err
					}
					err := ack(server, req, part.Bytes)
					if err == nil {
						bigParts.Add(1)
					}
					return err
				})
				d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
					var send tg.MessagesSendMediaRequest
					if err := send.Decode(req.Buf); err != nil {
						return err
					}
					doc, ok := send.Media.(*tg.InputMediaUploadedDocument)
					if !ok || doc.MimeType != tc.mime {
						wrongMetadata.Store(true)
					} else {
						found := false
						for _, attr := range doc.Attributes {
							if file, ok := attr.(*tg.DocumentAttributeFilename); ok && file.FileName == tc.file {
								found = true
							}
						}
						if !found {
							wrongMetadata.Store(true)
						}
					}
					publishCalls.Add(1)
					if tc.lost {
						time.Sleep(300 * time.Millisecond)
					}
					return server.SendResult(req, &tg.UpdateShortSentMessage{ID: 4321, Date: 1700000000})
				})
			}
			listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
			manager := managerFor(t, listener, key)
			waitForState(t, manager, tgapi.StateReady)
			if _, err := manager.Dialogs(context.Background()); err != nil {
				t.Fatal(err)
			}
			service := worker.NewService(appconfig.Client{Key: "dest", Type: appconfig.Custom}, manager, worker.Options{})
			server := httptest.NewServer(rpc.NewHandler(service))
			t.Cleanup(server.Close)
			addr := server.Listener.Addr().String()
			client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
			}, tc.timeout)
			t.Cleanup(client.Close)

			store, err := channelstore.Open(filepath.Join(t.TempDir(), "state.db"), channelstore.Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			user, err := store.CreateUser(context.Background(), "Publisher", "publisher", "test-hash", true)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.ReplacePermissions(context.Background(), user.ID, channelstore.PermissionSet{
				Global: []channelstore.GlobalPermission{channelstore.PermissionContentPublish, channelstore.PermissionChannelsView},
			}); err != nil {
				t.Fatal(err)
			}
			source, err := store.Upsert(context.Background(), channelstore.Channel{
				ClientKey: "source", ChannelID: 555, PeerType: channelstore.PeerChannel,
				Title: "Source", MembershipStatus: channelstore.StatusMember,
			})
			if err != nil {
				t.Fatal(err)
			}
			auth, err := store.AuthorizerFor(context.Background(), user.ID)
			if err != nil {
				t.Fatal(err)
			}
			src := deadlineSource{data: bytes.Repeat([]byte{0x5a}, tc.size), name: tc.file, mime: tc.mime}
			publisher := publishing.Service{
				Channels: store, Publishes: store,
				Workers: publishing.RegistryFunc(func(key string) (publishing.Worker, bool) {
					switch key {
					case source.AccountID:
						return src, true
					case "dest":
						return deadlineDestination{client}, true
					default:
						return nil, false
					}
				}),
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			actor := publishing.Actor{UserID: user.ID, Auth: auth}
			request := publishing.Request{
				Source:         publishing.RequestSource{LocalChannelID: source.ID, MessageID: 9},
				Destination:    publishing.RequestDestination{ChannelID: "500"},
				Media:          publishing.RequestMedia{Mode: publishing.MediaPreserveSource},
				IdempotencyKey: "deadline-integration",
			}
			result, err := publisher.PublishTelegram(ctx, actor, "dest", request)
			if tc.lost {
				if err == nil || publishing.CodeOf(err) != publishing.CodePublishUnknown || publishCalls.Load() != 1 || parts.Load() != 24 {
					t.Fatalf("first err=%v code=%s parts=%d publish=%d", err, publishing.CodeOf(err), parts.Load(), publishCalls.Load())
				}
				_, again := publisher.PublishTelegram(ctx, actor, "dest", request)
				if again == nil || publishing.CodeOf(again) != publishing.CodePublishUnknown || publishCalls.Load() != 1 {
					t.Fatalf("replay err=%v code=%s publish=%d", again, publishing.CodeOf(again), publishCalls.Load())
				}
				return
			}
			wantParts := int64((tc.size + (128 << 10) - 1) / (128 << 10))
			wantBig := tc.size > 10<<20
			if err != nil || result.Message == nil || result.Message.ID != 4321 || parts.Load() != wantParts || (bigParts.Load() > 0) != wantBig || publishCalls.Load() != 1 || received.Load() != int64(tc.size) || wrongBytes.Load() || wrongMetadata.Load() {
				t.Fatalf("result=%+v err=%v parts=%d/%d big=%d bytes=%d/%d badBytes=%t badMetadata=%t publish=%d", result, err, parts.Load(), wantParts, bigParts.Load(), received.Load(), tc.size, wrongBytes.Load(), wrongMetadata.Load(), publishCalls.Load())
			}
			record, found, err := store.GetPublishOperation(ctx, user.ID, request.IdempotencyKey)
			if err != nil || !found || record.Status != channelstore.PublishSucceeded || !strings.Contains(record.Result, "4321") {
				t.Fatalf("persisted result=%+v found=%t err=%v", record, found, err)
			}
		})
	}
}
