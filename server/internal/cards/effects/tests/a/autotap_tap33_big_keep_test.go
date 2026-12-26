package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap33_big_keep_test.go — #7846: a {4} paid with a {C}{C}
// mana creature or utility rock and both lands, where two such sources
// pay and leave the lands for a held Grizzly Bears. tap12's rule (#7162)
// leaves every one-mana source out at once, but only when the idle
// source that makes more is a plain one.

const (
	tap33ChannelerOracle  = "33826f91-7680-4a4c-be39-db6c2c0bd465"
	tap33BearsOracle      = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"
	tap33ForgeOracle      = "6b75b94e-83b7-457e-ac41-7ca90b5a59aa"
	tap33ShrineOracle     = "8ea46945-d5ab-4209-b473-4769e7b8b962"
	tap33SmasherOracle    = "17c651c7-da4e-45e9-9a64-fad3e873123d"
	tap33SnowForestOracle = "5f0d3be8-e63e-4ade-ae58-6b0c14f2ce6d"
)

type tap33Source struct{ name, typeLine, oracle string }

var (
	tap33Channeler = tap33Source{"Kozilek's Channeler", "Creature — Eldrazi", tap33ChannelerOracle}
	tap33Archive   = tap33Source{"Hedron Archive", "Artifact", effectstest.B04HedronArchiveOracle}
	tap33SolRing   = tap33Source{"Sol Ring", "Artifact", effectstest.WishSolRingOracle}
)

// tap33Board seats the active player at main with `bigs`, then a
// Mountain and a Forest, and Grizzly Bears in hand when `held`.
func tap33Board(t *testing.T, held bool, bigs ...tap33Source) (*game.Game, *game.Player, []uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	var big []uuid.UUID
	for _, s := range bigs {
		big = append(big, effectstest.PushCatalogPermanent(g, me.ID, s.name, s.typeLine, s.oracle, false))
	}
	lands := []uuid.UUID{
		effectstest.PushCatalogPermanent(g, me.ID, "Mountain", "Basic Land — Mountain", "", false),
		effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false),
	}
	if held {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear",
			ManaCost: "{1}{G}", OracleID: tap33BearsOracle, Owner: me.ID, Controller: me.ID})
	}
	return g, me, big, lands
}

func tap33Tapped(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	c := effectstest.FindBattlefieldCardByID(g, id)
	if c == nil {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return c.Tapped
}

func TestAutoTapPaysWithTwoBigKeepSourcesToKeepAHeldCard(t *testing.T) {
	for _, tc := range []struct {
		name string
		bigs []tap33Source
	}{
		{"two Kozilek's Channelers", []tap33Source{tap33Channeler, tap33Channeler}},
		{"two Hedron Archives", []tap33Source{tap33Archive, tap33Archive}},
		{"a Channeler and a Hedron Archive", []tap33Source{tap33Channeler, tap33Archive}},
		{"a Channeler and Sol Ring", []tap33Source{tap33Channeler, tap33SolRing}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, big, lands := tap33Board(t, true, tc.bigs...)
			effectstest.CastFromHandForTest(t, g, me, "Hedron Archive", "Artifact", "{4}", effectstest.B04HedronArchiveOracle,
				game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "hand"})
			for _, id := range big {
				if !tap33Tapped(t, g, id) {
					t.Errorf("%s untapped: two {C}{C} sources pay {4}", effectstest.FindBattlefieldCardByID(g, id).Name)
				}
			}
			for _, id := range lands {
				if tap33Tapped(t, g, id) {
					t.Errorf("%s tapped: it and the other land keep Grizzly Bears {1}{G} payable", effectstest.FindBattlefieldCardByID(g, id).Name)
				}
			}
			if n := me.ManaPool.Total(); n != 0 {
				t.Errorf("pool = %v, want nothing floating", me.ManaPool)
			}
		})
	}
}

// The guard: with nothing held, the plan that taps fewer mana creatures
// still wins (#6690), so the lands pay beside one of them. Sol Ring is a
// plain rock, so with nothing held it and a Channeler would tap the same
// number of Keep sources as now.
//
// tap63 (#8507): two Hedron Archives are no longer in this guard. The
// Archive kept back beside two tapped lands has nothing left for its
// {2}, so keeping it keeps nothing; TestAutoTapTwoHedronArchivesPayWhenNothingLeftFundsEither
// has that board.
func TestAutoTapBigKeepSourcesNothingHeldStillTapsTheLands(t *testing.T) {
	for _, tc := range []struct {
		name string
		bigs []tap33Source
	}{
		{"two Kozilek's Channelers", []tap33Source{tap33Channeler, tap33Channeler}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, big, lands := tap33Board(t, false, tc.bigs...)
			effectstest.CastFromHandForTest(t, g, me, "Hedron Archive", "Artifact", "{4}", effectstest.B04HedronArchiveOracle,
				game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "hand"})
			n := 0
			for _, id := range big {
				if tap33Tapped(t, g, id) {
					n++
				}
			}
			if n != 1 {
				t.Errorf("%d of the {C}{C} sources tapped, want 1", n)
			}
			for _, id := range lands {
				if !tap33Tapped(t, g, id) {
					t.Errorf("%s untapped, want both lands tapped", effectstest.FindBattlefieldCardByID(g, id).Name)
				}
			}
		})
	}
}

// tap63 (#8507): {4} from two Hedron Archives, a Mountain and a Forest,
// nothing held. One Archive and both lands would leave the other Archive
// untapped with nothing to fund its {2}: both Archives pay, two taps,
// and the {R} and {G} stay open.
func TestAutoTapTwoHedronArchivesPayWhenNothingLeftFundsEither(t *testing.T) {
	g, me, big, lands := tap33Board(t, false, tap33Archive, tap33Archive)
	effectstest.CastFromHandForTest(t, g, me, "Hedron Archive", "Artifact", "{4}", effectstest.B04HedronArchiveOracle,
		game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "hand"})
	for _, id := range big {
		if !tap33Tapped(t, g, id) {
			t.Errorf("%s untapped: two {C}{C} sources pay {4}", effectstest.FindBattlefieldCardByID(g, id).Name)
		}
	}
	for _, id := range lands {
		if tap33Tapped(t, g, id) {
			t.Errorf("%s tapped: the two Archives pay {4} alone", effectstest.FindBattlefieldCardByID(g, id).Name)
		}
	}
}

// Reality Smasher {4}{C} beside Battlefield Forge, a Snow-Covered Forest,
// two Kozilek's Channelers and Shrine of the Forsaken Gods (five lands
// short of its {C}{C}), two Grizzly Bears held (tap33's random sweep):
// both Channelers and one of the {C} lands pay, and the other and the
// Forest are left for a Bears.
func TestAutoTapPaysWithTwoChannelersAndOneSmallSourceToKeepAHeldCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	forge := effectstest.PushCatalogPermanent(g, me.ID, "Battlefield Forge", "Land", tap33ForgeOracle, false)
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Snow-Covered Forest", "Basic Snow Land — Forest", tap33SnowForestOracle, false)
	a := effectstest.PushCatalogPermanent(g, me.ID, tap33Channeler.name, tap33Channeler.typeLine, tap33Channeler.oracle, false)
	shrine := effectstest.PushCatalogPermanent(g, me.ID, "Shrine of the Forsaken Gods", "Land", tap33ShrineOracle, false)
	b := effectstest.PushCatalogPermanent(g, me.ID, tap33Channeler.name, tap33Channeler.typeLine, tap33Channeler.oracle, false)
	for range 2 {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear",
			ManaCost: "{1}{G}", OracleID: tap33BearsOracle, Owner: me.ID, Controller: me.ID})
	}
	life := me.Life
	effectstest.CastFromHandForTest(t, g, me, "Reality Smasher", "Creature — Eldrazi", "{4}{C}", tap33SmasherOracle,
		game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "hand"})
	for name, id := range map[string]uuid.UUID{"the first Channeler": a, "the second Channeler": b} {
		if !tap33Tapped(t, g, id) {
			t.Errorf("%s untapped", name)
		}
	}
	if tap33Tapped(t, g, forest) {
		t.Error("Snow-Covered Forest tapped: it is the {G} a held Grizzly Bears needs")
	}
	// The third mana is a {C}: the Forge's painless row or the Shrine's,
	// and the other is left beside the Forest for the Bears' {1}.
	if tap33Tapped(t, g, forge) == tap33Tapped(t, g, shrine) {
		t.Errorf("Forge tapped %v, Shrine tapped %v: want exactly one of them", tap33Tapped(t, g, forge), tap33Tapped(t, g, shrine))
	}
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
}
