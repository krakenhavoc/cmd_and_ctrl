package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_gearhulk_9881_test.go — #9881 (judged125, 12500301
// T9 and 12500304 T8): Noxious Gearhulk's "you may destroy another target
// creature. If a creature is destroyed this way, you gain life equal to its
// toughness" was a closure, so beside Garruk's Uprising's draw it asked
// "The game can't yet compare Noxious Gearhulk's trigger with the others".
// It now declares a destroy of its target and a gain of that target's
// toughness (ADR 0018's hundred and fifty-second amendment). Beside
// Cathars' Crusade with my own creature as the target it still asks: the
// Crusade's counter first makes the toughness, and so the life, one more.

// t9881Settle settles the stack: it answers every target pick with want
// (or the first offered card), every "you may" with yes, and every order
// prompt in the order offered. It returns the first order prompt.
func t9881Settle(t *testing.T, g *game.Game, want uuid.UUID) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoicePickTarget:
				pick := want
				found := false
				for _, id := range c.PickTargetCards {
					found = found || id == want
				}
				if !found && len(c.PickTargetCards) > 0 {
					pick = c.PickTargetCards[0]
				}
				if err := g.ResolvePickTargets(c.ID, c.Chooser, []game.TargetRef{{Kind: game.TargetCard, ID: pick}}); err != nil {
					t.Fatalf("targets: %v", err)
				}
				answered = true
			case game.PendingChoiceTriggerPrompt:
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("may: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

func t9881OnBattlefield(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}

func TestNoxiousGearhulkDeclaresItsFootprint9881(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Noxious Gearhulk"))
	if len(rows) != 1 || len(rows[0].Footprint) != 2 ||
		rows[0].Footprint[0].Kind != game.FootprintDestroyTargets ||
		rows[0].Footprint[1].Kind != game.FootprintGainLife || !rows[0].Footprint[1].AmountFromTarget {
		t.Fatalf("Noxious Gearhulk's footprint %+v, want a destroy of its target and life equal to that target's toughness", firstFootprint(rows))
	}
}

// t9881Under casts a Noxious Gearhulk under the named enchantment or
// creature of mine, with an opponent's 2/3 Bear for its target, and
// returns the game, me, the Bear and the first order prompt.
func t9881Under(t *testing.T, name, typeLine string) (*game.Game, *game.Player, uuid.UUID, int, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, effectstest.OracleByName(name), false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	effectstest.ToMain(t, g)
	t9881Settle(t, g, bear)
	life := me.Life
	t9881CastGearhulk(t, g)
	return g, me, bear, life, t9881Settle(t, g, bear)
}

// The Gearhulk entering under Agate Instigator (12500304 T8): the destroy
// of an opponent's 2/3 and the Instigator's 1 damage to each opponent
// touch nothing in common, and the damage tells me nothing before I decide
// the Gearhulk's "you may".
func TestNoxiousGearhulkBesideAgateInstigatorDoesNotAsk9881(t *testing.T) {
	g, me, bear, life, ch := t9881Under(t, "Agate Instigator", "Creature — Frog Monk")
	if ch != nil {
		t.Fatalf("Noxious Gearhulk beside Agate Instigator asked: %q", ch.TriggerOrderWhy)
	}
	if t9881OnBattlefield(g, bear) {
		t.Error("the Bear is still on the battlefield, want it destroyed")
	}
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3 (the Bear's toughness)", life, me.Life)
	}
	for _, p := range g.Seats[1:] {
		if p.Life != 39 {
			t.Errorf("seat life %d, want 39 after the Instigator's 1", p.Life)
		}
	}
}

// Under Garruk's Uprising (12500301 T9) it still asks, but no longer
// because the game can't compare the Gearhulk: the Uprising's draw first
// would show me a card before I decide the Gearhulk's "you may" (#7821),
// as Rhystic Study beside Niv-Mizzet does.
func TestNoxiousGearhulkBesideGarruksUprisingAsksOnlyForItsMay9881(t *testing.T) {
	_, _, _, _, ch := t9881Under(t, "Garruk's Uprising", "Enchantment")
	if ch == nil {
		t.Fatal("Noxious Gearhulk beside Garruk's Uprising didn't ask: the draw first changes what I know when I decide the \"you may\"")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Fatalf("it still asks because the Gearhulk has no footprint: %q", ch.TriggerOrderWhy)
	}
}

// With my own 2/2 as the target, Cathars' Crusade's counter on it first
// makes the life gained 3, not 2: the order shows.
func TestNoxiousGearhulkBesideCatharsCrusadeOnMyCreatureStillAsks9881(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.OracleByName("Cathars' Crusade"), false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ToMain(t, g)
	t9881Settle(t, g, bear)
	t9881CastGearhulk(t, g)
	ch := t9881Settle(t, g, bear)
	if ch == nil {
		t.Fatal("Noxious Gearhulk targeting my creature beside Cathars' Crusade didn't ask: the Crusade's counter changes its toughness")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Fatalf("it asks only because the Gearhulk has no footprint: %q", ch.TriggerOrderWhy)
	}
}

// t9881CastGearhulk casts a 5/4 Noxious Gearhulk for the active seat.
func t9881CastGearhulk(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastCreatureSpellForCopy(t, g, "Noxious Gearhulk", "Artifact Creature — Construct", effectstest.OracleByName("Noxious Gearhulk"), 5, 4)
}
