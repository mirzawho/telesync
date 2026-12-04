package gateway_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
)

func TestAccountManualCopyUnknownReplayDoesNotReadMediaOrSendAgain(t *testing.T) {
	env := newAccountsEnv(t)
	w := env.b.worker
	w.message = rpc.MessagePage{Messages: []rpc.Message{{ID: 2934, Media: &rpc.Media{
		ID: "1734187361:2934", Type: "document",
	}}}}
	w.mediaBytes = []byte("fixture")
	w.channel = rpc.ChannelResult{Channel: rpc.ChannelInfo{ID: "135", Permissions: rpc.Permissions{New: true}}}
	w.sendE = rpc.ErrTimeout
	body := fmt.Sprintf(`{
  "source": {"local_channel_id": %d, "message_id": 2934},
  "destination": {"channel_id": "135"},
  "content": {
    "text": "💥آپدیت نرم افزار ویندوز نسخه 2.4 (1404/12/07)\n\nتغییرات گسترده در نحوه ذخیره پخش آنلاین\nرفع مشکل لگ داشتن تصاویر در برخی ویندوزها\nبهینه سازی کلی نرم افزار و افزایش سرعت\nرفع چند باگ گزارش شده.\n\nچنانچه بعد از نصب موقع اجرای نرم افزار خطای عدم وجود فایل های زیر را دریافت کردید\n\nMSVCP140.dll\n\nvcruntime140.dll\n\nکافیست Microsoft Visual C++ Redistributable را دانلود و بر روی ویندوز نصب نمایید از این بخش میتوانید این برنامه را دانلود نمایید\n\n✅ چنانچه برای آپدیت خودکار دچار مشکل شدید، کافیست برنامه را حذف و نسبت به دانلود و نسبت دستی اقدام نمایید.",
    "entities": [
      {"type":"text_url","offset":355,"length":6,"url":"https://soft98.ir/software/programming/3134-visual-c-2.html"},
      {"type":"text_url","offset":423,"length":6,"url":"https://soft98.ir/software/programming/3134-visual-c-2.html"},
      {"type":"bold","offset":423,"length":6}
    ]
  },
  "media":{"mode":"preserve_source","attachment_id":"1734187361:2934"},
  "options":{"silent":false,"disable_web_page_preview":false}
}`, env.channel.ID)
	path := "/api/v1/telegram/accounts/" + env.b.account.ID + "/messages/copy"
	headers := map[string]string{"Idempotency-Key": "pub-acc_yyg8sbsnaebfyqkrd1rnsd1z00-1-2934-135-ib50bo"}
	first := env.sendWith(t, env.b.token, http.MethodPost, path, headers, body)
	if first.Header.Get("Idempotent-Outcome") != "" {
		t.Fatal("fresh unknown must not claim replay")
	}
	if first.StatusCode != http.StatusConflict || errorCode(t, first) != "publish_outcome_unknown" {
		t.Fatal("lost destination result must be unknown")
	}
	if w.sendCalls != 1 || w.mediaCalls != 1 {
		t.Fatalf("first media/send calls = %d/%d", w.mediaCalls, w.sendCalls)
	}
	replay := env.sendWith(t, env.b.token, http.MethodPost, path, headers, body)
	if replay.Header.Get("Idempotent-Outcome") != "unknown" {
		t.Fatal("stored unknown replay must identify itself")
	}
	answer := readAll(t, replay)
	if replay.StatusCode != http.StatusConflict || !strings.Contains(answer, "The earlier attempt with this key has no confirmed outcome and is not retried.") {
		t.Fatalf("replay status=%d body=%s", replay.StatusCode, answer)
	}
	changed := strings.Replace(body, "نسخه 2.4", "نسخه 2.5", 1)
	conflict := env.sendWith(t, env.b.token, http.MethodPost, path, headers, changed)
	if conflict.StatusCode != http.StatusConflict || errorCode(t, conflict) != "publish_idempotency_conflict" {
		t.Fatal("changed payload must conflict")
	}
	if w.sendCalls != 1 || w.mediaCalls != 1 {
		t.Fatalf("replay/conflict media/send calls = %d/%d", w.mediaCalls, w.sendCalls)
	}
	oldID := w.sentReq.RandomID
	w.sendE = nil
	w.send = rpc.SendResult{Message: &rpc.Message{ID: 4567}, ChannelID: "135"}
	freshHeaders := map[string]string{"Idempotency-Key": "pub-new-v1-fixture-operation"}
	fresh := env.sendWith(t, env.b.token, http.MethodPost, path, freshHeaders, body)
	if fresh.StatusCode != http.StatusOK || !strings.Contains(readAll(t, fresh), `"id":4567`) {
		t.Fatal("confirmed separate copy must return the confirmed destination")
	}
	if w.sendCalls != 2 || w.sentReq.RandomID == oldID {
		t.Fatal("separate copy must use a distinct Telegram send identity")
	}
	old, found, err := env.store.GetPublishOperationForAccount(context.Background(), env.b.user.ID, env.b.account.ID, headers["Idempotency-Key"])
	if err != nil || !found || old.Status != channelstore.PublishUnknown {
		t.Fatalf("old reservation changed: found=%v status=%v err=%v", found, old.Status, err)
	}
	again := env.sendWith(t, env.b.token, http.MethodPost, path, freshHeaders, body)
	if again.StatusCode != http.StatusOK || w.sendCalls != 2 {
		t.Fatal("separate copy retry must replay success")
	}
}
