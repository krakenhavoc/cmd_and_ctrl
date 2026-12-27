package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap68_held_out_of_reach_test.go — tap68 (#8560). A held
// ability's colour demand kept a colour's sources back for an ability no
// payment could leave payable: Castle Ardenvale's {2}{W}{W} beside two
// Plains and Arcane Signet, paying {1}{W}{U}, kept both Plains and tapped
// the only Forest, though after either payment the Castle's ability can't
// be paid. Ordering only (#1212).

const tap68CastleOracle = "f8f4fc60-725d-46d8-8e8f-e68e00d20589"

// tap68Board is tap63LoneBoard with Castle Ardenvale among the names.
func tap68Board(t *testing.T, identity []string, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	var rest []string
	for _, n := range names {
		if n != "Castle Ardenvale" {
			rest = append(rest, n)
		}
	}
	g, me, restIDs := tap63LoneBoard(t, identity, rest...)
	ids := make([]uuid.UUID, 0, len(names))
	k := 0
	for _, n := range names {
		if n == "Castle Ardenvale" {
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, "Land", tap68CastleOracle, false))
			continue
		}
		ids = append(ids, restIDs[k])
		k++
	}
	return g, me, ids
}

func TestTap68HeldAbilityOutOfReachKeepsNoColour(t *testing.T) {
	names := []string{"Forest", "Plains", "Plains", "Arcane Signet", "Castle Ardenvale"}
	g, me, ids := tap68Board(t, []string{"G", "U", "W"}, names...)
	tap63LoneCast(t, g, me, "{1}{W}{U}")
	if n := tap63LoneTapped(t, g, ids, names, "Forest"); n != 0 {
		t.Errorf("Forest tapped for {1}{W}{U}: it is the only {G}, and the Castle's {2}{W}{W} can't be paid after either payment")
	}
	if n := tap63LoneTapped(t, g, ids, names, "Plains"); n != 2 {
		t.Errorf("%d Plains tapped for {1}{W}{U}, want 2", n)
	}
}

// The guard: when the ability is still in reach, its demand still
// decides (tap24). Forest, Plains ×2, Swamp ×3 and Castle Ardenvale
// paying {1}{B}: a Plains on the {1} leaves one {W} for the Castle's
// {2}{W}{W}, so a Swamp pays it, though the Plains come first on the
// board and each is a duplicated colour.
func TestTap68HeldAbilityInReachStillKeepsItsColour(t *testing.T) {
	names := []string{"Forest", "Plains", "Plains", "Swamp", "Swamp", "Swamp", "Castle Ardenvale"}
	g, me, ids := tap68Board(t, []string{"B", "G", "W"}, names...)
	tap63LoneCast(t, g, me, "{1}{B}")
	for name, want := range map[string]int{"Forest": 0, "Plains": 0, "Swamp": 2, "Castle Ardenvale": 0} {
		if n := tap63LoneTapped(t, g, ids, names, name); n != want {
			t.Errorf("%d %s tapped for {1}{B}, want %d", n, name, want)
		}
	}
}

// tap63's legal-deck probe: Shivan Gorge's {2}{R} beside two Mountains
// and the only Forest, paying {1}{R}. No payment leaves the Gorge's
// ability payable, so its {R} keeps no Mountain back.
func TestTap68GorgeOutOfReachSparesTheForest(t *testing.T) {
	names := []string{"Forest", "Mountain", "Mountain", "Shivan Gorge"}
	g, me, ids := tap63LoneBoard(t, []string{"G", "R"}, names...)
	tap63LoneCast(t, g, me, "{1}{R}")
	if n := tap63LoneTapped(t, g, ids, names, "Forest"); n != 0 {
		t.Errorf("Forest tapped for {1}{R}: it is the only {G}, and the Gorge's {2}{R} can't be paid after either payment")
	}
}

// The issue's other two boards, nothing held.
func TestTap68IssueBoardsSpareTheLoneColour(t *testing.T) {
	cases := []struct {
		name     string
		identity []string
		board    []string
		cost     string
		spared   string
	}{
		// Gruul, {2}: the Gorge and a Mountain pay; the only {G} stays.
		{"Gruul, Mountains, Shivan Gorge, Mind Stone and the Forest", []string{"G", "R"}, []string{"Mountain", "Mountain", "Shivan Gorge", "Mind Stone", "Forest"}, "{2}", "Forest"},
		// Bant, {1}: the Castle pays (its {2}{W}{W} is out of reach
		// either way); the only {U} stays.
		{"Bant, Island, Castle Ardenvale, Mind Stone and a Plains", []string{"G", "U", "W"}, []string{"Island", "Castle Ardenvale", "Mind Stone", "Plains"}, "{1}", "Island"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap68Board(t, tc.identity, tc.board...)
			tap63LoneCast(t, g, me, tc.cost)
			if n := tap63LoneTapped(t, g, ids, tc.board, tc.spared); n != 0 {
				var tapped []string
				for i, id := range ids {
					if c, ok := effectstest.AangCardOnBF(g, id); ok && c.Tapped {
						tapped = append(tapped, tc.board[i])
					}
				}
				t.Errorf("%s tapped for %s (tapped %v): it is the only source of its colour", tc.spared, tc.cost, tapped)
			}
		})
	}
}
