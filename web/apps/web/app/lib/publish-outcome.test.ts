// A publish can succeed and still not be what it looks like. The panel shows a
// plain tick for a success, so anything that changes what that tick means has
// to be said beside it — in Persian, from the response's stable flags, never
// from the backend's English sentence.
//
// Each caveat is asserted on a phrase only it uses. A test that accepted either
// sentence would pass with the two swapped, which would send a reader looking
// for a duplicate when the real warning is that the key cannot be retried.
import assert from "node:assert/strict"
import { test } from "node:test"

import { publishOutcomeNotes } from "@/lib/publish-outcome"

// Only the take-over caveat says this: the earlier attempt may have posted.
const TAKEN_OVER = /جایگزین تلاشی شد/
// Only the unrecorded caveat says this: there is nothing on record for the key.
const NOT_RECORDED = /نتیجهٔ آن ثبت نشد/

test("an ordinary publish says nothing beside it", () => {
  assert.deepEqual(
    publishOutcomeNotes({
      message: { id: 7 },
      destination: { client_key: "dest", channel_id: "777" },
    }),
    []
  )
})

test("a take-over is named, because the content may already be on the channel", () => {
  const notes = publishOutcomeNotes({ message: { id: 7 }, reclaimed: true })
  assert.equal(notes.length, 1)
  assert.match(notes[0], TAKEN_OVER)
  assert.doesNotMatch(notes[0], NOT_RECORDED)
})

test("an outcome that is not on record is named, because the key is not usable", () => {
  const notes = publishOutcomeNotes({
    message: { id: 7 },
    recorded: false,
    record_error_code: "publish_partial_failure",
  })
  assert.equal(notes.length, 1)
  assert.match(notes[0], NOT_RECORDED)
  assert.doesNotMatch(notes[0], TAKEN_OVER)
})

test("a take-over whose outcome is also unrecorded says both, each in its own words", () => {
  const notes = publishOutcomeNotes({ reclaimed: true, recorded: false })
  assert.equal(notes.length, 2)
  assert.match(notes[0], TAKEN_OVER)
  assert.match(notes[1], NOT_RECORDED)
  assert.notEqual(notes[0], notes[1])
})

test("a recorded outcome carries no recorded caveat", () => {
  assert.deepEqual(publishOutcomeNotes({ recorded: true, reclaimed: false }), [])
})

test("an answer that is not an object says nothing", () => {
  assert.deepEqual(publishOutcomeNotes(null), [])
  assert.deepEqual(publishOutcomeNotes(undefined), [])
  assert.deepEqual(publishOutcomeNotes("reclaimed"), [])
  assert.deepEqual(publishOutcomeNotes([]), [])
})
