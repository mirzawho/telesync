package publishing

import "testing"

func TestExplicitNewCopyHasDistinctStableTelegramIDs(t *testing.T) {
	var req Request
	req.Content.Text = "same"
	oldSingle, oldAlbum := randomIDFor(req), albumRandomID(req, 42)
	req.IdempotencyKey = "pub-new-v1-12345678"
	firstSingle, firstAlbum := randomIDFor(req), albumRandomID(req, 42)
	if firstSingle == oldSingle || firstAlbum == oldAlbum {
		t.Fatal("a confirmed new copy must not use the historical Telegram IDs")
	}
	if firstSingle != randomIDFor(req) || firstAlbum != albumRandomID(req, 42) {
		t.Fatal("retry must retain Telegram IDs")
	}
	req.IdempotencyKey = "pub-new-v1-87654321"
	if randomIDFor(req) == firstSingle || albumRandomID(req, 42) == firstAlbum {
		t.Fatal("separate new copies need distinct IDs")
	}
}
