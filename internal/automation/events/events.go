// Package events turns observed Telegram channel messages into durable
// automation events and fans them out to the automations that subscribe to
// them.
//
// Everything here is pure or takes a small interface, because the interesting
// behaviour — one event per message, no double automation for one logical
// message, no re-triggering of our own posts — has to be provable without a
// Telegram connection.
package events

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/rpc"
)

// Identity derives the stable id of one event from what makes it unique.
//
// The identity is (owner account, type, network, channel, message) and
// deliberately excludes the observing connection within one account: a replayed
// update from the same account describes one logical message and must not run
// an automation twice. A different network is a different identity even when
// its channel and message numbers coincide, which is why the network is in
// there.
//
// The account is in there because two users may deliberately watch the same
// remote channel on the same network. They are two subscriptions and two
// automations, and an identity that omitted the account would silently drop one
// user's work because another user had already seen the message. That is the
// v0.0.3 assumption this release removes.
//
// The id is derived and not generated, so a replayed update produces the same
// value and the database refuses it a second time.
func Identity(accountID string, eventType automation.EventType, networkKey string, telegramChannelID, messageID int64) string {
	var b strings.Builder
	b.WriteString(accountID)
	b.WriteByte(0)
	b.WriteString(string(eventType))
	b.WriteByte(0)
	b.WriteString(networkKey)
	b.WriteByte(0)
	b.WriteString(strconv.FormatInt(telegramChannelID, 10))
	b.WriteByte(0)
	b.WriteString(strconv.FormatInt(messageID, 10))
	sum := sha256.Sum256([]byte(b.String()))
	return automation.EventIDPrefix + hex.EncodeToString(sum[:16])
}

// Source is one message observed in one managed source channel.
//
// The identifiers are not interchangeable: ManagedChannelID is the local row
// and the only value a permission check may use, while TelegramChannelID and
// Message.ID are Telegram's own numbers and are meaningful only inside one
// NetworkKey.
type Source struct {
	// ClientKey is the connection that observed the message. It is recorded as
	// a possible media reader and is not part of the event identity.
	ClientKey  string
	UpdateType string
	// AccountID is the user-owned account that connection belongs to. It scopes
	// the event identity and is what makes two users' subscriptions independent.
	AccountID string
	// OwnerUserID is the Telesync user the account belongs to, carried so the
	// work scheduled from this event can be bound to an owner without a lookup.
	OwnerUserID       int64
	NetworkKey        string
	ManagedChannelID  int64
	TelegramChannelID int64
	Message           rpc.Message
	// GroupedID is the album a message belongs to, zero when it stands alone.
	// It is carried on the observation rather than in rpc.Message, which is the
	// channel messages API's shape and has never needed it.
	GroupedID int64
	// ReceivedAt is when this process saw it, which is not the same as the
	// message's own date: a recovered message is old and newly seen.
	ReceivedAt time.Time
}

// Event normalizes one observation.
//
// Media is metadata only. The bytes are never fetched here and never stored:
// the payload keeps what the channel messages API already reports plus the
// relative path an authorized caller reads them from. Fetching attachments
// during ingestion would put a network transfer on the update path and make
// every message pay for media most automations never use.
func (s Source) Event() automation.MessageEvent {
	occurred := s.Message.Date
	if occurred.IsZero() {
		occurred = s.ReceivedAt
	}
	payload := automation.MessagePayload{
		Message: s.Message,
	}
	if s.Message.Media != nil {
		payload.MediaURLPath = automation.MediaURLPath(s.ClientKey, s.TelegramChannelID, s.Message.ID)
	}

	var grouped *int64
	if s.GroupedID != 0 {
		g := s.GroupedID
		grouped = &g
	}

	// WithOwner is not decoration. Without it the event carries no owner, the
	// queue refuses every job scheduled from it as unowned work, and ingestion
	// reports the event as quarantined — which looks like a quiet system rather
	// than a dead one. The owner comes from the registration that resolved this
	// observation, so it is the account's real owner and not a second lookup.
	eventType := automation.EventMessageCreated
	id := Identity(s.AccountID, eventType, s.NetworkKey, s.TelegramChannelID, int64(s.Message.ID))
	revision := ""
	if s.UpdateType == "edited" {
		eventType = automation.EventMessageEdited
		content, _ := json.Marshal(s.Message)
		sum := sha256.Sum256(content)
		revision = hex.EncodeToString(sum[:16])
		id = Identity(s.AccountID, eventType, s.NetworkKey, s.TelegramChannelID, int64(s.Message.ID)) + "_" + revision
	}
	return automation.MessageEvent{
		ID:                id,
		Type:              eventType,
		EventRevision:     revision,
		NetworkKey:        s.NetworkKey,
		SourceClientKey:   s.ClientKey,
		AccountID:         s.AccountID,
		SourceAccountID:   s.AccountID,
		ManagedChannelID:  s.ManagedChannelID,
		TelegramChannelID: s.TelegramChannelID,
		MessageID:         int64(s.Message.ID),
		GroupedID:         grouped,
		OccurredAt:        occurred.UTC(),
		ReceivedAt:        s.ReceivedAt.UTC(),
		Payload:           payload,
	}.WithOwner(s.OwnerUserID)
}

// Outcome says what ingestion did with one observation. It is worth naming
// because two of the three outcomes are normal and must not look like errors.
type Outcome string

const (
	// OutcomeInserted is a new event, stored and fanned out.
	OutcomeInserted Outcome = "inserted"
	// OutcomeDuplicate is a message already known. The event is not created
	// again; idempotent fan-out is checked again so an earlier enqueue failure
	// can recover, while already accepted jobs remain unique.
	OutcomeDuplicate Outcome = "duplicate"
	// OutcomeSuppressed is a message this installation published. It is not
	// stored as an event at all: a workflow must not feed itself.
	OutcomeSuppressed Outcome = "suppressed"
	// OutcomeQuarantined is a message in a channel that has no owning account.
	// It is stored so an operator can see what is waiting, and nothing is
	// scheduled: there is no account the work could run under, and inventing one
	// would invent ownership.
	OutcomeQuarantined Outcome = "quarantined"
	// OutcomeUnmanaged is a message in a channel this installation does not
	// manage. Nothing is stored: automation reacts to managed source channels
	// only, and an unmanaged message is not a failure to record.
	OutcomeUnmanaged Outcome = "unmanaged"
)

// Ingestor accepts observations and turns them into durable work.
type Ingestor struct {
	events    automation.EventStore
	jobs      automation.JobEnqueuer
	webhooks  automation.WebhookSubscriptions
	workflows automation.WorkflowLookup
	outbound  automation.OutboundMarker
	edits     SourceEditPropagator
	logf      func(format string, args ...any)
}

// SourceEditPropagator schedules edits for destination messages that have a
// durable source-to-destination mapping.
type SourceEditPropagator interface {
	PropagateSourceEdit(context.Context, automation.MessageEvent) error
}

// NewIngestor wires the fan-out. Any of the last four may be nil in a test
// that only cares about storage; a nil subscriber simply contributes no jobs.
func NewIngestor(
	events automation.EventStore,
	jobs automation.JobEnqueuer,
	webhooks automation.WebhookSubscriptions,
	workflows automation.WorkflowLookup,
	outbound automation.OutboundMarker,
) *Ingestor {
	return &Ingestor{
		events: events, jobs: jobs, webhooks: webhooks,
		workflows: workflows, outbound: outbound,
		logf: func(string, ...any) {},
	}
}

// WithLogf receives one line per decision worth recording.
func (i *Ingestor) WithLogf(logf func(format string, args ...any)) *Ingestor {
	if logf != nil {
		i.logf = logf
	}
	return i
}

// WithSourceEditPropagator connects edit observations to copy mappings without
// making creation subscribers react to edit events.
func (i *Ingestor) WithSourceEditPropagator(propagator SourceEditPropagator) *Ingestor {
	i.edits = propagator
	return i
}

// Ingest stores one event and schedules the work it implies.
//
// The order matters. The event row is written first and the jobs after, so a
// crash in between leaves a stored event with no jobs; the reverse would leave
// jobs pointing at an event that does not exist. A gap is visible and can be
// repaired by re-ingesting the message, because ingestion is idempotent and
// re-running it reuses the same event id and the same unique job.
//
// An event with no owning account is stored and never fanned out. It describes
// a channel registered under a legacy central session, and there is no account
// its work could run under: choosing one would invent ownership, which the
// brief forbids. It stays visible so an operator can see what is waiting on an
// adoption.
func (i *Ingestor) Ingest(ctx context.Context, event automation.MessageEvent) (Outcome, error) {
	if i.outbound != nil {
		own, err := i.outbound.IsOwnPublication(ctx,
			event.NetworkKey, event.SourceClientKey, event.TelegramChannelID, event.MessageID)
		if err != nil {
			return "", fmt.Errorf("events: check own publication: %w", err)
		}
		if own {
			// Ours. Suppressing it here is what stops a workflow that
			// publishes into a monitored channel from feeding itself.
			i.logf("events: suppressed own publication event=%s channel=%d message=%d",
				event.ID, event.TelegramChannelID, event.MessageID)
			return OutcomeSuppressed, nil
		}
	}

	inserted, err := i.events.InsertMessageEvent(ctx, event)
	if err != nil {
		return "", fmt.Errorf("events: insert %s: %w", event.ID, err)
	}
	owner := automation.Owner{OwnerUserID: event.AccountOwnerUserID(), AccountID: event.AccountID}
	if !owner.Bound() {
		i.logf("events: event %s has no owning account; stored but not scheduled", event.ID)
		return OutcomeQuarantined, nil
	}

	if !inserted && event.Type != automation.EventMessageEdited {
		// The event row can commit while enqueueing one subscriber fails. A
		// replay must therefore retry the idempotent fan-out, not just the
		// event insert. Durable enqueue deduplicates jobs already accepted.
		if err := i.fanOut(ctx, event); err != nil {
			return OutcomeDuplicate, fmt.Errorf("events: retry fan out %s: %w", event.ID, err)
		}
		i.logf("events: duplicate event fan-out checked event_id=%q account_id=%q managed_channel_id=%d",
			event.ID, owner.AccountID, event.ManagedChannelID)
		return OutcomeDuplicate, nil
	}

	if event.Type == automation.EventMessageEdited {
		if i.edits == nil {
			return OutcomeInserted, nil
		}
		if err := i.edits.PropagateSourceEdit(ctx, event); err != nil {
			return OutcomeInserted, fmt.Errorf("events: propagate edit %s: %w", event.ID, err)
		}
		if inserted {
			return OutcomeInserted, nil
		}
		return OutcomeDuplicate, nil
	}

	if err := i.fanOut(ctx, event); err != nil {
		return OutcomeInserted, fmt.Errorf("events: fan out %s: %w", event.ID, err)
	}
	return OutcomeInserted, nil
}

// fanOut schedules one job per subscribed automation. A failure to reach one
// subscriber is reported but does not undo the others: the event is already
// durable, and the error names what was missed so it can be repaired.
//
// Every job is bound to the event's own owner and account. That binding is what
// a worker is claimed against, so a workflow scheduled for one user can never
// be executed by another user's session.
func (i *Ingestor) fanOut(ctx context.Context, event automation.MessageEvent) error {
	if event.Type == automation.EventMessageEdited {
		// Edited source messages must never re-run create subscribers (AI,
		// webhooks or publish workflows). The destination mapping handler is
		// installed separately once copy propagation is enabled.
		return nil
	}
	var problems []string
	owner := automation.Owner{
		OwnerUserID: event.AccountOwnerUserID(),
		AccountID:   event.AccountID,
	}

	if i.jobs != nil && i.webhooks != nil {
		ids, err := i.webhooks.WebhookIDsForChannel(ctx, event.ManagedChannelID)
		if err != nil {
			i.logf("events: webhook subscription lookup failed event_id=%q managed_channel_id=%d telegram_channel_id=%d message_id=%d error_type=%T",
				event.ID, event.ManagedChannelID, event.TelegramChannelID, event.MessageID, err)
			problems = append(problems, "webhooks: "+err.Error())
		}
		i.logf("events: webhook subscriptions matched event_id=%q managed_channel_id=%d telegram_channel_id=%d message_id=%d webhook_ids=%v",
			event.ID, event.ManagedChannelID, event.TelegramChannelID, event.MessageID, ids)
		for _, id := range ids {
			if err := i.jobs.EnqueueWebhookDelivery(ctx, event.ID, id, owner); err != nil {
				i.logf("events: webhook delivery scheduling failed webhook_id=%d event_id=%q account_id=%q managed_channel_id=%d message_id=%d error_type=%T",
					id, event.ID, owner.AccountID, event.ManagedChannelID, event.MessageID, err)
				problems = append(problems, fmt.Sprintf("webhook %d: %v", id, err))
			} else {
				i.logf("events: webhook delivery scheduled webhook_id=%d event_id=%q account_id=%q managed_channel_id=%d message_id=%d",
					id, event.ID, owner.AccountID, event.ManagedChannelID, event.MessageID)
			}
		}
	}

	if i.jobs != nil && i.workflows != nil {
		id, ok, err := i.workflows.WorkflowIDForChannel(ctx, event.ManagedChannelID)
		switch {
		case err != nil:
			problems = append(problems, "workflow: "+err.Error())
		case ok:
			if err := i.jobs.EnqueueWorkflowRun(ctx, event.ID, id, owner); err != nil {
				problems = append(problems, fmt.Sprintf("workflow %d: %v", id, err))
			}
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("event %s is stored but %d automation(s) could not be scheduled: %s",
			event.ID, len(problems), strings.Join(problems, "; "))
	}
	return nil
}

// JobsFor reports which automations would react to one channel, without
// storing anything. It exists for the status route and for tests that assert
// the subscription resolution itself.
func (i *Ingestor) JobsFor(ctx context.Context, managedChannelID int64) (webhookIDs []int64, workflowID int64, hasWorkflow bool, err error) {
	if i.webhooks != nil {
		webhookIDs, err = i.webhooks.WebhookIDsForChannel(ctx, managedChannelID)
		if err != nil {
			return nil, 0, false, err
		}
	}
	if i.workflows != nil {
		workflowID, hasWorkflow, err = i.workflows.WorkflowIDForChannel(ctx, managedChannelID)
		if err != nil {
			return nil, 0, false, err
		}
	}
	return webhookIDs, workflowID, hasWorkflow, nil
}
