package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_min_mana_value_10321_test.go — #10321 (trig199's
// audit, 199202 T9, the board trig204 left): Combat Calligrapher's Inklings
// for an attacking player with Sword of the Squeak asked "Sword of the
// Squeak watches permanents entering the battlefield". The Sword sees only
// Hamsters, Mice, Rats and Squirrels, and an Inkling is none, but Bello,
// Bard of the Brambles was on the same side, and "each … artifact and …
// enchantment you control with mana value 4 or greater is a 4/4 Elemental
// creature" reads as a static that could retype any entering token. It now
// declares StaticAbility.MinManaValue, and a token with no mana cost has
// mana value 0, so Bello can't reach an Inkling.

// TestMinManaValueStaticsReachNothingBelowIt holds every MinManaValue
// declaration to its promise: on its controller's turn, AppliesTo matches
// no permanent of that player's with a lower mana value, and matches some
// permanent at it.
func TestMinManaValueStaticsReachNothingBelowIt(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if st.MinManaValue <= 0 {
				continue
			}
			declared++
			if st.AppliesTo == nil {
				t.Errorf("%s static %d declares MinManaValue with no AppliesTo", spec.Name, i)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			src := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Legendary Creature — Bard", spec.OracleID, false)
			matchedAt := false
			for _, line := range []string{"Artifact", "Enchantment", "Artifact Creature — Golem", "Creature — Inkling", "Token Artifact — Treasure", "Artifact — Vehicle"} {
				for mv := 0; mv <= st.MinManaValue; mv++ {
					cost := ""
					if mv > 0 {
						cost = "{" + string(rune('0'+mv)) + "}"
					}
					id := uuid.New()
					g.WithWriteLock(func() {
						g.Battlefield.PushTop(game.Card{InstanceID: id, Name: "Probe " + line, TypeLine: line, ManaCost: cost, Owner: me.ID, Controller: me.ID, Power: 1, Toughness: 1})
						source := effectstest.CardByID(g, src)
						target := effectstest.CardByID(g, id)
						got := st.AppliesTo(&target, g, &source)
						if got && target.ManaValue() < st.MinManaValue {
							t.Errorf("%s static %d reaches a %s of mana value %d", spec.Name, i, line, target.ManaValue())
						}
						if got && mv == st.MinManaValue {
							matchedAt = true
						}
					})
				}
			}
			if !matchedAt {
				t.Errorf("%s static %d matched nothing at mana value %d: the probe proves nothing", spec.Name, i, st.MinManaValue)
			}
		}
	}
	if declared < 1 {
		t.Error("no declaration found: the test has lost sight of Bello, Bard of the Brambles")
	}
}

// t208SqueakBoard is 199202 T9's shape: seat 0 attacks seat 2 with Sword of
// the Squeak and Bello, Bard of the Brambles in play, and seat 1's two
// Combat Calligraphers each give seat 0 an Inkling attacking seat 2.
func t208SqueakBoard(t *testing.T, bello bool, more ...string) *game.PendingChoice {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	if len(g.Seats) < 4 {
		t.Skip("needs four seats")
	}
	effectstest.AdvanceToMain(t, g)
	me, owner := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Sword of the Squeak", "Artifact — Equipment", effectstest.OracleByName("Sword of the Squeak"), 0, 0)
	if bello {
		effectstest.B12Push(g, me.ID, "Bello, Bard of the Brambles", "Legendary Creature — Raccoon Bard", effectstest.OracleByName("Bello, Bard of the Brambles"), 3, 3)
	}
	for _, name := range more {
		effectstest.B12Push(g, me.ID, name, "Enchantment", effectstest.OracleByName(name), 0, 0)
	}
	effectstest.B12Push(g, owner.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	effectstest.B12Push(g, owner.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	ch := t82Attack(t, g, owner, []uuid.UUID{g.Seats[2].ID})
	if ch == nil {
		ch = effectstest.TriggerOrderPromptFor(g, me.ID)
	}
	return ch
}

func TestCalligrapherInklingsBesideSwordOfTheSqueakUnderBelloDoNotAsk10321(t *testing.T) {
	if ch := t208SqueakBoard(t, true); ch != nil {
		t.Fatalf("asked %q", ch.TriggerOrderWhy)
	}
}

// Earl of Squirrel makes creature tokens Squirrels, which the Sword sees:
// still asks.
func TestCalligrapherInklingsBesideSwordOfTheSqueakUnderEarlOfSquirrelStillAsks10321(t *testing.T) {
	if ch := t208SqueakBoard(t, true, "Earl of Squirrel"); ch == nil {
		t.Fatal("no prompt, but Earl of Squirrel makes the Inklings Squirrels")
	}
}
