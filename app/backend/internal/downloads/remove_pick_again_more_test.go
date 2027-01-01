package downloads

import (
	"context"
	"fmt"
	"strings"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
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
	if _, err := (&sources.Searcher{Store: w.s}).Choose(context.Background(), w.relID, w.slotID, false, luis); err != nil {
		t.Fatalf("pick again: %v", err)
	}
	if _, err := m.Grab(context.Background(), w.slotID, w.relID, domain.System); err != nil {
		t.Fatalf("send again: %v", err)
	}
	if r, sl := w.release(t), w.slot(t); r.State != "chosen" || sl.State != mediafiles.SlotDownloading {
		t.Fatalf("release %s slot %s", r.State, sl.State)
	}
}

// A season pack left in the Downloader and sent again is not taken for a new
// torrent: no files are switched off, so a refused call removes nothing (#3771).
func TestPackLeftThereIsNeverDeletedWhenSentAgain(t *testing.T) {
	for _, later := range []bool{false, true} { // taken whole, the window switched on later
		for _, how := range []string{"pick", "search"} {
			t.Run(fmt.Sprintf("later=%v %s", later, how), func(t *testing.T) {
				w, m, slots := packWindowWorld(t, true)
				letChange(t, m)
				ctx := context.Background()
				if later {
					w.exec(t, "UPDATE titles SET pack_window = 0")
				}
				id, err := m.Grab(ctx, w.slotID, w.relID, domain.System)
				if err != nil {
					t.Fatal(err)
				}
				w.fake.set(hash, map[string]any{"name": "Lab.Show.S01.1080p", "category": "holyarrs", "state": "downloading", "progress": 0.2})
				if err := m.Remove(ctx, id, RemoveChoice{InClient: InClientLeave}, luis, "luis"); err != nil {
					t.Fatal(err)
				}
				w.exec(t, "UPDATE titles SET pack_window = 2")
				if how == "pick" {
					if _, err := (&sources.Searcher{Store: w.s}).Choose(ctx, w.relID, slots[0], false, luis); err != nil {
						t.Fatal(err)
					}
				} else { // what a search writes when it takes the Release itself
					w.exec(t, "UPDATE releases SET state = 'chosen' WHERE id = ?", w.relID)
					w.exec(t, "UPDATE slots SET state = 'chosen', chosen_release_id = ? WHERE id = ?", w.relID, slots[0])
				}
				w.fake.prioFails = true
				w.fake.steps = nil
				if _, err := m.Grab(ctx, slots[0], w.relID, domain.System); err != nil {
					t.Fatal(err)
				}
				if len(w.fake.deleted) != 0 {
					t.Fatalf("deleted %v", w.fake.deleted)
				}
				for _, s := range w.fake.steps {
					if strings.HasPrefix(s, "prio") {
						t.Fatalf("files were chosen in a torrent the person kept: %v", w.fake.steps)
					}
				}
			})
		}
	}
}

// Removed, picked again and then not sent, the Release can be picked once more,
// also while the removal still waits on the Downloader (#3541).
func TestPickAgainThatIsNotSentCanBePickedAgain(t *testing.T) {
	for _, pending := range []bool{false, true} {
		w, m := setup(t)
		letChange(t, m)
		ctx := context.Background()
		id := grabbed(t, w, m)
		if err := m.Remove(ctx, id, RemoveChoice{InClient: InClientRemove}, luis, "luis"); err != nil {
			t.Fatal(err)
		}
		if pending {
			w.exec(t, "UPDATE downloads SET removal_pending = 2 WHERE id = ?", id)
		}
		if _, err := (&sources.Searcher{Store: w.s}).Choose(ctx, w.relID, w.slotID, false, luis); err != nil {
			t.Fatal(err)
		}
		m.giveUp(ctx, w.slotID, w.relID, "the Downloader did not answer", false, luis)
		if r := w.release(t); r.State != "passed_over" {
			t.Fatalf("pending %v: release %s, want passed_over", pending, r.State)
		}
	}
}

// A season pack removed with one episode imported and one waiting in Review can
// be picked again: part of it is still missing.
func TestPartlyImportedRemovalCanBePickedAgain(t *testing.T) {
	w, m, id, ids := packWorld(t)
	letChange(t, m)
	w.exec(t, "UPDATE downloads SET state = 'finished' WHERE id = ?", id)
	w.exec(t, "UPDATE slots SET state = 'in_library' WHERE id = ?", ids[0])
	w.exec(t, "UPDATE slots SET state = 'needs_a_decision' WHERE id = ?", ids[1])
	w.exec(t, "UPDATE slots SET state = 'in_library' WHERE id = ?", ids[2])
	if err := m.Remove(context.Background(), id, RemoveChoice{InClient: InClientRemove}, luis, "luis"); err != nil {
		t.Fatal(err)
	}
	if r := w.release(t); r.State != "passed_over" {
		t.Fatalf("release %s, want passed_over", r.State)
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
