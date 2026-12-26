package teststo

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_modal_8381_test.go — #8381, ADR 0018's
// forty-sixth amendment: a modal trigger's bullets were chosen as it was
// put on the stack (CR 603.3c), so the order check reads the chosen
// bullets' declared footprints (game.ModeOption.Footprint). Before it,
// every modal row was undescribed, so Charming Prince beside Soul Warden
// asked whichever bullet was chosen.

// t64SettleModes runs the stack out, picking bullet `mode` on every mode
// prompt, answering every "you may" yes and counting trigger-order
// prompts (each answered in the offered order).
func t64SettleModes(t *testing.T, g *game.Game, mode int) (orders int) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				orders++
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceModePick:
				err = g.ResolveModePick(c.ID, c.Chooser, []int{mode})
			case game.PendingChoiceTriggerPrompt:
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
			return orders
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return orders
}

func t64CastPrince(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Charming Prince", "Creature — Human Noble", effectstest.CharmingPrinceOracle, nil)
}

func TestModalBulletsDeclareTheirFootprints(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.CharmingPrinceOracle)
	if len(rows) != 1 || rows[0].Modes == nil || len(rows[0].Modes.Options) != 3 {
		t.Fatalf("Charming Prince: rows %+v, want one modal row with three bullets", rows)
	}
	opts := rows[0].Modes.Options
	if len(opts[0].Footprint) != 1 || opts[0].Footprint[0].Kind != game.FootprintScry {
		t.Errorf("Scry 2: footprint %+v, want one scry step", opts[0].Footprint)
	}
	if len(opts[1].Footprint) != 1 || opts[1].Footprint[0].Kind != game.FootprintGainLife || opts[1].Footprint[0].N != 3 {
		t.Errorf("You gain 3 life: footprint %+v, want one gain of 3", opts[1].Footprint)
	}
	if opts[2].Footprint != nil {
		t.Errorf("the targeted exile bullet declares %+v, want none", opts[2].Footprint)
	}
	hydra := game.CatalogTriggers(effectstest.B25VoraciousHydraOracle)
	if len(hydra) != 1 || hydra[0].Modes == nil || len(hydra[0].Modes.Options) != 2 ||
		len(hydra[0].Modes.Options[0].Footprint) != 1 || hydra[0].Modes.Options[0].Footprint[0].Kind != game.FootprintDoubleCountersOnSource ||
		hydra[0].Modes.Options[1].Footprint != nil {
		t.Errorf("Voracious Hydra: rows %+v, want the doubling bullet described and the fight not", hydra)
	}
}

// The arena's batch (seed 64640901, turn 6): Charming Prince entering
// beside Soul Warden. With "You gain 3 life" chosen, two gains: 4 life in
// either order, no prompt.
func TestCharmingPrinceGainBesideSoulWardenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	life := me.Life
	t64CastPrince(t, g)
	if orders := t64SettleModes(t, g, 1); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if me.Life != life+4 {
		t.Errorf("life %d → %d, want +4", life, me.Life)
	}
}

// The targeted exile bullet has no footprint: the batch still asks.
func TestCharmingPrinceExileBesideSoulWardenStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.ToMain(t, g)
	t64CastPrince(t, g)
	orders := 0
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				orders++
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceModePick:
				err = g.ResolveModePick(c.ID, c.Chooser, []int{2})
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTargets(c.ID, c.Chooser, effectstest.CardRefs(bear))
			default:
				t.Fatalf("a %q prompt this test does not answer: %+v", c.Kind, c)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if orders == 0 {
		t.Error("Charming Prince's exile beside Soul Warden did not ask")
	}
}

// Voracious Hydra enters with X counters; "double the number of +1/+1
// counters on this creature" beside Soul Warden's gain: 3 → 6 and 1 life,
// in either order.
func TestVoraciousHydraDoublingBesideSoulWardenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	life := me.Life
	hydra := effectstest.CastXSpell(t, g, "Voracious Hydra", "Creature — Hydra", effectstest.B25VoraciousHydraOracle, "{X}{G}{G}", 3, nil)
	if orders := t64SettleModes(t, g, 0); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want +1", life, me.Life)
	}
	if got := t64Counters(g, hydra); got != 6 {
		t.Errorf("Voracious Hydra has %d counters, want 6", got)
	}
}
