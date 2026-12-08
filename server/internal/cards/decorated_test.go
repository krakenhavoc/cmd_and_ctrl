package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestLoadDerivesAlternateFramesAndArt is S82 gap9 Q26 (#6479, owner answer
// Q26 a): Load stamps each printing's alternate frame (a showcase,
// extended-art or inverted frame effect, a borderless border, full art, or
// a frame older than its set's usual frame) and alternate art (an
// illustration other than the card's first printing's), and Decorated adds
// the foil mark and the promo flag.
func TestLoadDerivesAlternateFramesAndArt(t *testing.T) {
	const oracle = "22222222-2222-2222-2222-222222222222"
	type r struct{ id, set, no, date, frame, art, extra string }
	recs := []r{
		// The first printing: the earliest release, art A.
		{"00000000-0000-0000-0000-000000000011", "old", "5", "2003-01-01", "2003", "aaaaaaaa-0000-0000-0000-000000000001", ``},
		// A plain reprint with the first printing's art in a 2015-frame set.
		{"00000000-0000-0000-0000-000000000012", "new", "7", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", ``},
		// New art in the same set: alternate art only.
		{"00000000-0000-0000-0000-000000000013", "new", "300", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000002", ``},
		// A showcase frame with the first art.
		{"00000000-0000-0000-0000-000000000014", "new", "301", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"frame_effects":["showcase"]`},
		// A retro (1997) frame in the 2015-frame set.
		{"00000000-0000-0000-0000-000000000015", "new", "302", "2020-01-01", "1997", "aaaaaaaa-0000-0000-0000-000000000001", ``},
		// Borderless, full art, inverted, extended art.
		{"00000000-0000-0000-0000-000000000016", "new", "303", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"border_color":"borderless"`},
		{"00000000-0000-0000-0000-000000000017", "new", "304", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"full_art":true`},
		{"00000000-0000-0000-0000-000000000018", "new", "305", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"frame_effects":["inverted"]`},
		{"00000000-0000-0000-0000-000000000019", "new", "306", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"frame_effects":["extendedart","legendary"]`},
		// A frame effect that is not an alternate frame, and a promo.
		{"00000000-0000-0000-0000-000000000020", "new", "307", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"frame_effects":["legendary"]`},
		{"00000000-0000-0000-0000-000000000021", "new", "308", "2020-01-01", "2015", "aaaaaaaa-0000-0000-0000-000000000001", `,"promo":true`},
		// A Japanese printing older than the first English one is not the first printing.
		{"00000000-0000-0000-0000-000000000022", "jpn", "1", "2001-01-01", "2003", "aaaaaaaa-0000-0000-0000-000000000009", `,"lang":"ja"`},
	}
	var parts []string
	for _, x := range recs {
		parts = append(parts, `{"id":"`+x.id+`","oracle_id":"`+oracle+`","name":"Deco Card","set":"`+x.set+
			`","collector_number":"`+x.no+`","released_at":"`+x.date+`","layout":"normal","set_type":"expansion","type_line":"Artifact","border_color":"black","frame":"`+
			x.frame+`","illustration_id":"`+x.art+`"`+x.extra+`}`)
	}
	path := filepath.Join(t.TempDir(), "cards.json")
	if err := os.WriteFile(path, []byte("["+strings.Join(parts, ",")+"]"), 0o600); err != nil {
		t.Fatal(err)
	}
	var idx Index
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	want := map[string][2]bool{ // id suffix -> {alternate frame, alternate art}
		"11": {false, false}, "12": {false, false}, "13": {false, true}, "14": {true, false},
		"15": {true, false}, "16": {true, false}, "17": {true, false}, "18": {true, false},
		"19": {true, false}, "20": {false, false}, "21": {false, false}, "22": {false, true},
	}
	for suffix, w := range want {
		id := uuid.MustParse("00000000-0000-0000-0000-0000000000" + suffix)
		c, ok := idx.Get(id)
		if !ok {
			t.Fatalf("printing %s not found", suffix)
		}
		if c.AlternateFrame != w[0] || c.AlternateArt != w[1] {
			t.Errorf("printing %s: alternate frame %v art %v, want %v %v", suffix, c.AlternateFrame, c.AlternateArt, w[0], w[1])
		}
		wantDeco := w[0] || w[1] || suffix == "21"
		if c.Decorated() != wantDeco {
			t.Errorf("printing %s: Decorated %v, want %v", suffix, c.Decorated(), wantDeco)
		}
		c.Foil = true
		if !c.Decorated() {
			t.Errorf("printing %s: a foil-marked copy is not decorated", suffix)
		}
	}
	// The name and oracle lookups carry the derived facts too.
	byName, _ := idx.FindByName("Deco Card")
	byOracle, _ := idx.FindByOracleID(uuid.MustParse(oracle))
	for _, c := range []Card{byName, byOracle} {
		if p, _ := idx.Get(c.ID); p.AlternateFrame != c.AlternateFrame || p.AlternateArt != c.AlternateArt {
			t.Errorf("lookup of %s carries frame %v art %v, the printing %v %v", c.ID, c.AlternateFrame, c.AlternateArt, p.AlternateFrame, p.AlternateArt)
		}
	}
}

// A set split evenly between two frames takes the newer as its usual one, so
// no printing is called older on a tie.
func TestUsualFrameTieTakesTheNewerFrame(t *testing.T) {
	all := map[uuid.UUID]Card{
		uuid.New(): {SetCode: "tie", Frame: "1997"},
		uuid.New(): {SetCode: "tie", Frame: "2015"},
	}
	if got := printDecorations(all).usualFrame["tie"]; got != "2015" {
		t.Fatalf("usual frame %q, want 2015", got)
	}
	if alternateFrame(Card{Frame: "future"}, "2015") || alternateFrame(Card{Frame: "2015"}, "future") {
		t.Error("the future frame has no place in the age order")
	}
}
