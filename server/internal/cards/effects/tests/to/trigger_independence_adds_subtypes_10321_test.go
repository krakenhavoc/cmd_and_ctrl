package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_adds_subtypes_10321_test.go — #10321, trig199's
// audit (seed 199202, turns 8 and 9): two Combat Calligrapher Inklings
// asked "Emeria Angel watches permanents entering the battlefield". The
// Inklings are creature tokens, never lands, but Gourmand's Talent was on
// the board, and its "artifacts you control are Foods" is a layer-4
// static, so the check read it as able to make any token a land. Food is
// an artifact type: the static now declares AddsSubtypes, as do Gemcutter
// Buccaneer's Treasures-are-Equipment and Earl of Squirrel's Squirrels.

const (
	t10321EmeriaOracle    = "ea6616e4-db8d-4905-80f8-cb0162906850"
	t10321GourmandOracle  = "e802bf11-d3c7-4aad-8e85-99b39ff50d70"
	t10321GemcutterOracle = "68e45c07-96c5-4f87-a816-d9fa4f119740"
	t10321LifeLimbOracle  = "d0d7250b-70d2-43f9-ae15-837227061ccb"
)

// t10321Inklings puts my two Combat Calligraphers and Emeria Angel on
// the board with the extra permanents given (seed 199202's board had a
// Calligrapher and its token copy), attacks seat 1, and returns the
// prompt I'm asked, if any: two different Calligraphers' Inklings.
func t10321Inklings(t *testing.T, extra func(g *game.Game, me, opp *game.Player)) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	for range 2 {
		effectstest.B12Push(g, me.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	}
	effectstest.B12Push(g, me.ID, "Emeria Angel", "Creature — Angel", t10321EmeriaOracle, 3, 3)
	extra(g, me, opp)
	return g, t82Attack(t, g, me, []uuid.UUID{opp.ID})
}

func TestInklingsBesideEmeriaUnderSubtypeAddersDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		place func(g *game.Game, me, opp *game.Player)
	}{
		{"an opponent's Gourmand's Talent", func(g *game.Game, _, opp *game.Player) {
			effectstest.PushCatalogPermanent(g, opp.ID, "Gourmand's Talent", "Enchantment — Class", t10321GourmandOracle, false)
		}},
		{"my Gourmand's Talent", func(g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Gourmand's Talent", "Enchantment — Class", t10321GourmandOracle, false)
		}},
		{"an opponent's Gemcutter Buccaneer", func(g *game.Game, _, opp *game.Player) {
			effectstest.B12Push(g, opp.ID, "Gemcutter Buccaneer", "Creature — Orc Pirate Artificer", t10321GemcutterOracle, 3, 3)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, ch := t10321Inklings(t, c.place)
			if ch != nil {
				t.Fatalf("two Inklings beside Emeria Angel under %s asked: %q", c.name, ch.TriggerOrderWhy)
			}
			for range 3 {
				effectstest.PassPriorityAroundTable(t, g)
			}
			me := g.Seats[0]
			inklings, birds := 0, 0
			for _, card := range g.Battlefield.Cards {
				if card.IsToken() && card.Controller == me.ID {
					switch {
					case card.HasSubtypeWord("Inkling"):
						inklings++
					case card.HasSubtypeWord("Bird"):
						birds++
					}
				}
			}
			if inklings != 2 || birds != 0 {
				t.Errorf("%d Inklings and %d Birds, want 2 Inklings and no Bird (no land entered)", inklings, birds)
			}
		})
	}
}

// Life and Limb changes card types ("all Saprolings are Forest lands"):
// beside it the Inklings still ask, since the check doesn't read which
// tokens it reaches.
func TestInklingsBesideEmeriaUnderLifeAndLimbStillAsk(t *testing.T) {
	_, ch := t10321Inklings(t, func(g *game.Game, _, opp *game.Player) {
		effectstest.PushCatalogPermanent(g, opp.ID, "Life and Limb", "Enchantment", t10321LifeLimbOracle, false)
	})
	if ch == nil {
		t.Fatal("two Inklings beside Emeria Angel under Life and Limb did not ask")
	}
}

const (
	t10321SqueakOracle = "6ede28a7-57ea-47d6-a5fb-b0f061da2689"
	t10321EarlOracle   = "edc4d1fb-f482-4f2b-985e-1e4d5941e574"
)

// The same audit board, read from the attacker who held Sword of the
// Squeak ("whenever a Hamster, Mouse, Rat, or Squirrel you control
// enters"): Gourmand's Talent gives Foods, never one of those, so the
// Inklings don't ask. Earl of Squirrel makes creature tokens Squirrels,
// so beside it they still do.
func TestInklingsBesideSwordOfTheSqueak(t *testing.T) {
	for _, c := range []struct {
		name, adder, typeLine, oracle string
		creature, want                bool
	}{
		{"Gourmand's Talent", "Gourmand's Talent", "Enchantment — Class", t10321GourmandOracle, false, false},
		{"Earl of Squirrel", "Earl of Squirrel", "Creature — Squirrel Noble Advisor", t10321EarlOracle, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[0], g.Seats[1]
			for range 2 {
				effectstest.B12Push(g, opp.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
			}
			effectstest.PushCatalogPermanent(g, me.ID, "Sword of the Squeak", "Artifact — Equipment", t10321SqueakOracle, false)
			if c.creature {
				effectstest.B12Push(g, me.ID, c.adder, c.typeLine, c.oracle, 4, 4)
			} else {
				effectstest.PushCatalogPermanent(g, me.ID, c.adder, c.typeLine, c.oracle, false)
			}
			ch := t82Attack(t, g, opp, []uuid.UUID{g.Seats[2].ID})
			if got := ch != nil; got != c.want {
				why := ""
				if ch != nil {
					why = ch.TriggerOrderWhy
				}
				t.Fatalf("two Inklings beside Sword of the Squeak under %s: asked %v (%q), want %v", c.name, got, why, c.want)
			}
		})
	}
}

// Played out: the two Inklings beside Emeria Angel under an opponent's
// Gourmand's Talent give the same game unasked as in either forced order.
func TestInklingsBesideEmeriaUnderGourmandsTalentGiveOneGame(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, opp *game.Player) {
			for range 2 {
				effectstest.B12Push(g, me.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
			}
			effectstest.B12Push(g, me.ID, "Emeria Angel", "Creature — Angel", t10321EmeriaOracle, 3, 3)
			effectstest.PushCatalogPermanent(g, opp.ID, "Gourmand's Talent", "Enchantment — Class", t10321GourmandOracle, false)
		},
		act: func(t *testing.T, g *game.Game, me, opp *game.Player) {
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(bear, opp.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			effectstest.LockInAttacks(t, g)
		},
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}
