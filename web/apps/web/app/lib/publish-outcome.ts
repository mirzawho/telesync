// What a publish that succeeded still has to say.
//
// A publication can succeed and still not be what it looks like. The record
// that makes a retry safe may be missing, and the reservation may have taken
// over an attempt that never reported an outcome — in which case the content
// may already be on the channel. Neither is a failure, so neither belongs among
// the failures in publish-errors: they are caveats on a success, and a reader
// who sees a plain ✓ will act on the wrong belief.
//
// They are Persian for the same reason the failures are. The backend's own
// sentence is English and may change; the panel must not pour it into a Persian
// interface, and the stable `code` is what the contract carries.

// PublishOutcome is the "data" object an idempotent publish answers with. The
// two flags below are the only ones this file reads; the rest is the published
// result and is none of its business.
interface PublishOutcome {
  reclaimed?: unknown
  recorded?: unknown
  record_error_code?: unknown
}

// RECLAIMED is shown when this send took over an attempt whose outcome was
// never reported. That attempt may have reached the destination first, so the
// content can be on the channel twice: the reader is told to look before
// sending anything again.
const RECLAIMED =
  "این ارسال جایگزین تلاشی شد که نتیجه‌اش ثبت نشده بود؛ ممکن است همین محتوا پیش‌تر منتشر شده باشد."

// UNRECORDED is shown when the content went out but its outcome is not on
// record. Nothing is lost now, but the key answers a retry with "still in
// flight" until it is released — and a reader who works around that with a new
// key would publish the same content twice.
const UNRECORDED =
  "محتوا ارسال شد اما نتیجهٔ آن ثبت نشد؛ تلاش دوباره با همین کلید فعلاً پذیرفته نمی‌شود و ارسال دوباره ممکن است محتوا را دوبار منتشر کند."

// publishOutcomeNotes is what a reader is told beside a destination that
// published: one sentence per thing that is true and not obvious, in the order
// they matter. An empty list means the publish was exactly what it looks like.
export function publishOutcomeNotes(data: unknown): string[] {
  if (typeof data !== "object" || data === null) return []
  const outcome = data as PublishOutcome
  const notes: string[] = []
  if (outcome.reclaimed === true) notes.push(RECLAIMED)
  if (outcome.recorded === false) notes.push(UNRECORDED)
  return notes
}
