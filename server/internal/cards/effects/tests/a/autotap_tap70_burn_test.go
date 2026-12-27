package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap70_burn_test.go — tap70 (#8641). Under Yurlok of Scorch
// Thrash or a face-up Jace's Zendikar, "a player losing unspent mana
// causes that player to lose that much life". The auto-tapper read the
// mana a plan floats as free, so Sol Ring paid a {1} beside a Mind Stone
// it kept back for its draw, and the floated {C} cost a life at the end
// of the step. A painland's life already outranks a Keep source; burn is
// the same life. Ordering only (#1212).

const (
	tap70YurlokOracle    = "7baaf462-b0e6-4e21-86a7-73a883c4c9f7"
	tap70SolRingOracle   = "6ad8011d-3471-4369-9d68-b264cc027487"
	tap70MindStoneOracle = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

var tap70JacesZendikar = effectstest.PlaneFixture{Oracle: "da13491e-a6f6-49ec-bcc6-30d70f6c0224", Name: "Jace's Zendikar", TypeLine: "Plane — Zendikar"}

type tap70Static int

const (
	tap70None tap70Static = iota
	tap70Yurlok
	tap70Jace
)

// tap70Board seats the active player with `names` in order under
// `static`, an instant of each cost in `held` in hand.
func tap70Board(t *testing.T, static tap70Static, held []string, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	var g *game.Game
	if static == tap70Jace {
		g, _ = effectstest.NewPlaneGame(t, tap70JacesZendikar)
	} else {
		g = effectstest.NewCatalogGame(t)
	}
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	if static == tap70Yurlok {
		effectstest.PushCatalogPermanent(g, me.ID, "Yurlok of Scorch Thrash", "Legendary Creature — Human Warlock", tap70YurlokOracle, false)
	}
	for _, cost := range held {
		effectstest.PushHandCardWithManaCost(me, "Held Instant", "Instant", cost)
	}
	var ids []uuid.UUID
	for _, name := range names {
		switch name {
		case "Sol Ring":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap70SolRingOracle, false))
		case "Mind Stone":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap70MindStoneOracle, false))
		default:
			ids = append(ids, effectstest.PushLandFor(g, me.ID, name, "Basic Land — "+name))
		}
	}
	g.BumpLayerVersionForTest()
	return g, me, ids
}

// tap70Cast casts a sorcery of `cost` with the auto-tapper and returns
// the mana left floating.
func tap70Cast(t *testing.T, g *game.Game, me *game.Player, cost string) int {
	t.Helper()
	spell := effectstest.HandSpell(me, "Probe Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
	n := 0
	for _, tok := range me.ManaPool {
		n += tok.N()
	}
	return n
}

func TestTap70BurnPaysExactlyWithTheKeptRock(t *testing.T) {
	cases := []struct {
		name   string
		static tap70Static
		held   []string
		board  []string
		cost   string
		tapped []bool
		float  int
	}{
		// The issue's first board: Sol Ring floated a {C}.
		{"Yurlok {1}", tap70Yurlok, []string{"{B}"},
			[]string{"Swamp", "Sol Ring", "Mind Stone"}, "{1}",
			[]bool{false, false, true}, 0},
		// Island and Sol Ring floated a {C}; one Island stays for the held {U}.
		{"Yurlok {1}{U}", tap70Yurlok, []string{"{U}"},
			[]string{"Island", "Island", "Mind Stone", "Sol Ring"}, "{1}{U}",
			[]bool{true, false, true, false}, 0},
		// Sol Ring and the plane's {C} floated two; Mind Stone floats one.
		{"Jace's Zendikar {1}", tap70Jace, []string{"{B}"},
			[]string{"Swamp", "Sol Ring", "Mind Stone"}, "{1}",
			[]bool{false, false, true}, 1},
		{"Jace's Zendikar {2}", tap70Jace, []string{"{B}"},
			[]string{"Swamp", "Sol Ring", "Mind Stone"}, "{2}",
			[]bool{false, false, true}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap70Board(t, tc.static, tc.held, tc.board...)
			if float := tap70Cast(t, g, me, tc.cost); float != tc.float {
				t.Errorf("%d mana left floating, want %d", float, tc.float)
			}
			for i, name := range tc.board {
				assertTapped(t, g, ids[i], tc.tapped[i], name)
			}
		})
	}
}

// Guard: with no burn static a floated mana costs nothing, and Mind Stone
// stays back for its draw as before (#6690).
func TestTap70NoBurnKeepsTheRock(t *testing.T) {
	names := []string{"Swamp", "Sol Ring", "Mind Stone"}
	g, me, ids := tap70Board(t, tap70None, []string{"{B}"}, names...)
	tap70Cast(t, g, me, "{1}")
	assertTapped(t, g, ids[0], false, "Swamp")
	assertTapped(t, g, ids[1], true, "Sol Ring")
	assertTapped(t, g, ids[2], false, "Mind Stone")
}

// Guard: a held card is never stranded to save the floated mana. The
// Island alone pays {1} exactly, but it is the held {U}'s only source.
func TestTap70BurnNeverStrandsAHeldCard(t *testing.T) {
	g, me, ids := tap70Board(t, tap70Yurlok, []string{"{U}"}, "Island", "Sol Ring")
	tap70Cast(t, g, me, "{1}")
	assertTapped(t, g, ids[0], false, "Island")
	assertTapped(t, g, ids[1], true, "Sol Ring")
}

// The floated mana is life: Yurlok's controller loses what Sol Ring
// floats once the step ends, and nothing after the exact payment.
func TestTap70BurnSavesTheLife(t *testing.T) {
	g, me, _ := tap70Board(t, tap70Yurlok, []string{"{B}"}, "Swamp", "Sol Ring", "Mind Stone")
	life := me.Life
	tap70Cast(t, g, me, "{1}")
	effectstest.PassUntilSpellResolves(t, g)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if me.Life != life {
		t.Errorf("life %d -> %d after the step ended, want no burn", life, me.Life)
	}
}
