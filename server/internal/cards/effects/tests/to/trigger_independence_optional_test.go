package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_optional_test.go — #7821, ADR 0018's amendment of
// 2026-12-24. A plain CR 603.5 "you may" is described by the footprint
// of its "yes", and the order check reads it only when no other item in
// the batch could change what its controller knows when deciding. Before
// it, every optional row was undescribed, so Emeria Angel beside
// Rampaging Baloths asked at every land, and Coastal Piracy beside
// Reconnaissance Mission at every hit.

func pushByName(t *testing.T, g *game.Game, owner *game.Player, name, typeLine string) uuid.UUID {
	t.Helper()
	o := effectstest.OracleByName(name)
	if o == "" {
		t.Fatalf("no catalog row for %s", name)
	}
	return effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, o, false)
}

// settleSayingYes runs the stack out, answering every "you may" yes and
// counting trigger-order prompts (each answered in the offered order).
func settleSayingYes(t *testing.T, g *game.Game) (orderPrompts, mays int) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				orderPrompts++
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceTriggerPrompt:
				mays++
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			default:
				t.Fatalf("a %q prompt this test does not answer: %+v", c.Kind, c)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return orderPrompts, mays
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return orderPrompts, mays
}

func TestPlainOptionalRowsDeclareTheirYesFootprint(t *testing.T) {
	for _, c := range []struct {
		name string
		kind game.FootprintKind
	}{
		{"Emeria Angel", game.FootprintCreateToken},
		{"Coastal Piracy", game.FootprintDraw},
		{"Reconnaissance Mission", game.FootprintDraw},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) != 1 || rows[0].OptionalPrompt == nil {
			t.Fatalf("%s: rows %+v, want one optional row", c.name, rows)
		}
		if fp := rows[0].Footprint; len(fp) != 1 || fp[0].Kind != c.kind || fp[0].N != 1 {
			t.Errorf("%s: footprint %+v, want one %s step of 1", c.name, fp, c.kind)
		}
	}
}

// Emeria Angel's "you may create a Bird" beside Rampaging Baloths' Beast:
// both only make a public token, so the board Emeria's controller decides
// on is known in every order. No prompt; a Bird and a Beast.
func TestEmeriaBesideBalothsDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pushByName(t, g, me, "Emeria Angel", "Creature — Angel")
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Plains", "Basic Land — Plains")
	orders, mays := settleSayingYes(t, g)
	if orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if mays != 1 {
		t.Errorf("%d \"you may\" prompts, want Emeria's one", mays)
	}
	if got := effectstest.CountOnBattlefield(g, "Bird", me.ID); got != 1 {
		t.Errorf("%d Birds, want 1", got)
	}
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 1 {
		t.Errorf("%d Beasts, want 1", got)
	}
}

// Two "you may draw a card" from one hit are the same two decisions in
// either order: no prompt, and two cards.
func TestCoastalPiracyBesideReconnaissanceMissionDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pushByName(t, g, me, "Coastal Piracy", "Enchantment")
	pushByName(t, g, me, "Reconnaissance Mission", "Enchantment")
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, bear)
	hand := me.Hand.Size()
	orders, mays := settleSayingYes(t, g)
	if orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if mays != 2 {
		t.Errorf("%d \"you may\" prompts, want 2", mays)
	}
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
}

// Ohran Frostfang's draw is mandatory: resolved first, it shows a card
// before Coastal Piracy's "you may draw" is decided. The order matters,
// so it asks.
func TestCoastalPiracyBesideFrostfangsDrawStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pushByName(t, g, me, "Coastal Piracy", "Enchantment")
	pushByName(t, g, me, "Ohran Frostfang", "Creature — Snake")
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, bear)
	if orders, _ := settleSayingYes(t, g); orders != 1 {
		t.Errorf("%d trigger-order prompts, want 1", orders)
	}
}

// A drawn card is something Emeria's controller could decide on: Emeria
// Angel beside Tatyova's draw (and gain) on one land still asks.
func TestEmeriaBesideARevealStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pushByName(t, g, me, "Emeria Angel", "Creature — Angel")
	effectstest.PushCatalogPermanent(g, me.ID, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", effectstest.TatyovaOracle, false)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Plains", "Basic Land — Plains")
	if orders, _ := settleSayingYes(t, g); orders != 1 {
		t.Errorf("%d trigger-order prompts, want 1", orders)
	}
}
