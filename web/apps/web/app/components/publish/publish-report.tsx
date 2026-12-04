// The account of what one publishing run achieved.
//
// A destination that failed is named, and the ones that succeeded are not sent
// again. A destination that succeeded can still carry a caveat — the content
// may already be on the channel, or the key can never be retried — and a plain
// tick would hide exactly the thing a reader needs in order not to post twice.
// Those caveats are read from the response's stable flags and said in Persian,
// never from the backend's English sentence.

export type PublishStatus =
  "idle" | "validating" | "publishing" | "success" | "partial" | "failure"

// DestinationResult is what one destination answered. A multi-channel publish
// reports these individually, so a partial success is never dressed up as a
// complete one.
export interface DestinationResult {
  label: string
  ok: boolean
  detail?: string
  // requestId is the id the API gave the attempt. It is shown so a reader can
  // report a problem, and carries nothing but that id.
  requestId?: string
  // notes are things that are true of a destination that published and that
  // the tick beside it would otherwise hide: the content may be there twice, or
  // the key can never be retried.
  notes?: string[]
  baseKey?: string
  operationKey?: string
  unknownReplay?: boolean
}

export function PublishReport({
  status,
  results,
  error,
  onSeparateCopy,
}: {
  status: PublishStatus
  results: DestinationResult[]
  error: string | null
  onSeparateCopy?: (result: DestinationResult) => void
}) {
  if (results.length === 0 && !error) return null
  return (
    <div className="border-t px-5 py-3">
      {error && (
        <p
          role="alert"
          className="mb-2 rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {error}
        </p>
      )}
      {results.length > 0 && (
        <ul className="flex flex-col gap-1 text-xs">
          {results.map((result, index) => (
            <li
              key={`${result.label}-${index}`}
              className="flex items-start gap-2"
            >
              <span aria-hidden="true">{result.ok ? "✓" : "✕"}</span>
              <span className="min-w-0 flex-1">
                <span className="font-medium">{result.label}</span>
                {result.detail && (
                  <span className="text-muted-foreground">
                    {" "}
                    — {result.detail}
                  </span>
                )}
                {result.unknownReplay && onSeparateCopy && (
                  <span className="block mt-2">
                    این پاسخ ارسال تازه‌ای آغاز نکرد. پیام قبلی ممکن است در مقصد وجود داشته باشد.
                    {" "}
                    <button type="button" className="underline" onClick={() => onSeparateCopy(result)}>
                      شروع یک ارسال جداگانه
                    </button>
                  </span>
                )}
                {result.requestId && (
                  <span
                    className="block text-[0.65rem] text-muted-foreground/70"
                    dir="ltr"
                  >
                    کد پیگیری: {result.requestId}
                  </span>
                )}
                {(result.notes ?? []).map((note) => (
                  <span key={note} role="note" className="block text-amber-800">
                    {note}
                  </span>
                ))}
                <span className="sr-only">
                  {result.ok ? " موفق" : " ناموفق"}
                </span>
              </span>
            </li>
          ))}
        </ul>
      )}
      {status === "partial" && (
        <p className="mt-2 text-xs text-muted-foreground">
          موارد موفق دوباره ارسال نمی‌شوند؛ متن و مقصدِ موارد ناموفق حفظ شده
          است.
        </p>
      )}
    </div>
  )
}
