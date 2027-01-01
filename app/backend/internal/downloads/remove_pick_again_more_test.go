package downloads

import (
	"context"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// Removed in the Downloader itself with replacing off, the Slot waits for a
// person, who can pick that Release again (#3541).
func TestVanishedAndNotReplacedCanBePickedAgain(t *testing.T) {
	w, m := setup(t)
	w.setting(t, SettingReplaceVanished, "false")
	grabbed(t, w, m)
	w.fake.drop(hash)
	for range missedSyncs {
		w.advance(missWindow)
		_, _ = m.SyncOnce(context.Background())
	}
	if r := w.release(t); r.State != "passed_over" || r.Verdict["removed_by_hand"] != true {
		t.Fatalf("release %s %v, want passed over by hand", r.State, r.Verdict)
	}
}

// A season pack taken a few episodes at a time and left in the Downloader is
// not offered again: sending it would take up that torrent as a new one, and an
// error then removes it with its files (#3541).
func TestRemoveLeavingAPackThereKeepsItChosen(t *testing.T) {
	for _, c := range []struct{ in, want string }{{InClientLeave, "chosen"}, {InClientRemove, "passed_over"}} {
		w, m, _ := packWindowWorld(t, true)
		letChange(t, m)
		ctx := context.Background()
		id, err := m.Grab(ctx, w.slotID, w.relID, domain.System)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Remove(ctx, id, RemoveChoice{InClient: c.in}, luis, "luis"); err != nil {
			t.Fatal(err)
		}
		if r := w.release(t); r.State != c.want {
			t.Fatalf("%s: release %s, want %s", c.in, r.State, c.want)
		}
	}
}

// A Release another Slot is still chosen for is about to be sent, so it stays.
func TestRemoveKeepsAReleaseStillChosenForASlot(t *testing.T) {
	w, m := setup(t)
	letChange(t, m)
	id := grabbed(t, w, m)
	w.exec(t, `INSERT INTO items (created_at, created_by, updated_at, updated_by, title_id, kind)
		SELECT created_at, created_by, updated_at, updated_by, title_id, kind FROM items LIMIT 1`)
	w.exec(t, `INSERT INTO slots (created_at, created_by, updated_at, updated_by, item_id, version_id, state, chosen_release_id)
		SELECT created_at, created_by, updated_at, updated_by, (SELECT max(id) FROM items), version_id, 'chosen', ? FROM slots WHERE id = ?`, w.relID, w.slotID)
	if err := m.Remove(context.Background(), id, RemoveChoice{InClient: InClientRemove}, luis, "luis"); err != nil {
		t.Fatal(err)
	}
	if r := w.release(t); r.State != "chosen" {
		t.Fatalf("release %s, want chosen", r.State)
	}
}
