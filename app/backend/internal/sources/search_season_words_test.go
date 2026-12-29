package sources

import (
	"net/url"
	"strings"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// Some Newznab sites find no season pack by its season number. A season nothing
// can be taken for is asked once more by words, and only then.
func TestSeasonWords(t *testing.T) {
	const pack = "Copper.Valley.S01.1080p.WEB-DL.H.264-QUILL"
	byWords := func(names ...string) func(url.Values) []string {
		return func(q url.Values) []string {
			if q.Get("t") == "search" && q.Get("q") == "Copper Valley S01" && !q.Has("season") {
				return names
			}
			return nil
		}
	}
	for _, c := range []struct {
		name   string
		answer func(url.Values) []string
		words  int
		taken  bool
	}{
		{"pack only found by words", byWords(pack), 1, true},
		{"another show and season are refused", byWords("Copper.Valley.Rising.S01.1080p.WEB-DL.H.264-QUILL", "Copper.Valley.S02.1080p.WEB-DL.H.264-QUILL"), 1, false},
		{"nothing anywhere", byWords(), 1, false},
		{"found by the normal search", func(url.Values) []string { return []string{pack} }, 0, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			ts := &tvServer{answer: c.answer}
			f := seedShow(t, ts.start(t), nil)
			j := searchSeasonOne(t, f, false)
			if n := seasonWordAsks(ts); n != c.words {
				t.Fatalf("want %d asks by words, got %d: %v", c.words, n, ts.queries)
			}
			for _, l := range []string{"S01E01", "S01E02", "S01E03"} {
				if st := f.state(t, l); (st == mediafiles.SlotChosen) != c.taken {
					t.Fatalf("%s is %s, taken should be %v: %v", l, st, c.taken, j.Result)
				}
			}
		})
	}
}

// By itself a season is asked by words about once a week. A person's search and
// list always ask, and a list does not use up the automatic one.
func TestSeasonWords_OnceAWeek(t *testing.T) {
	ts := &tvServer{answer: func(url.Values) []string { return nil }}
	f := seedShow(t, ts.start(t), nil)
	s := &Searcher{Store: f.s, PackReady: ready(true)}
	hand, list := map[string]any{"by_hand": true}, map[string]any{"by_hand": true, "choose": false}
	for i, c := range []struct {
		params map[string]any
		asks   int
	}{{list, 1}, {nil, 1}, {nil, 0}, {hand, 1}} {
		before := seasonWordAsks(ts)
		p := map[string]any{"version_id": f.verID}
		for k, v := range c.params {
			p[k] = v
		}
		runKind(t, f.fixture, s, jobs.KindSearchSeason, &domain.Subject{Type: "part", ID: f.parts[1]}, p)
		if n := seasonWordAsks(ts) - before; n != c.asks {
			t.Fatalf("search %d: want %d asks by words, got %d", i+1, c.asks, n)
		}
	}
}

// A person's list is topped up when it holds single episodes but no pack.
func TestSeasonWords_ListWithoutAPack(t *testing.T) {
	const one, pack = "Copper.Valley.S01E01.1080p.WEB-DL.H.264-QUILL", "Copper.Valley.S01.1080p.WEB-DL.H.264-QUILL"
	for _, first := range []string{one, pack} {
		ts := &tvServer{answer: func(q url.Values) []string {
			if q.Get("t") == "search" {
				return []string{one, pack}
			}
			return []string{first}
		}}
		f := seedShow(t, ts.start(t), nil)
		runKind(t, f.fixture, &Searcher{Store: f.s, PackReady: ready(true)}, jobs.KindSearchSeason, &domain.Subject{Type: "part", ID: f.parts[1]},
			map[string]any{"version_id": f.verID, "by_hand": true, "choose": false})
		relByName(t, f.fixture, pack)
		if n := seasonWordAsks(ts); (n == 1) != (first == one) {
			t.Fatalf("%s: %d asks by words", first, n)
		}
	}
}

func seasonWordAsks(ts *tvServer) int {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	n := 0
	for _, q := range ts.queries {
		if q.Get("t") == "search" && strings.HasSuffix(q.Get("q"), " S01") {
			n++
		}
	}
	return n
}
