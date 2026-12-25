package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_untap_8151_test.go — #8151: Thermo-Alchemist's
// "whenever you cast an instant or sorcery spell, untap this creature"
// was a closure with no footprint, so every instant or sorcery cast
// beside another cast trigger asked (Veyran's pump, Third Path
// Iconoclast's Soldier, Kessig Flamebreather's ping).

const thermoAlchemistOracle8151 = "228fbae1-423e-461d-b8c3-55786938a3cb"

// untapWatcher8151 is a probe: "whenever a permanent becomes untapped,
// you gain 1 life", a watcher of the step's event.
const untapWatcher8151 = "test-8151-untap-watcher"

func tappedAlchemistAndProwess(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	alchemist := effectstest.PushCatalogPermanent(g, me.ID, "Thermo-Alchemist", "Creature — Human Shaman", thermoAlchemistOracle8151, false)
	effectstest.PushProwessCreature(g, me.ID, "Prowess Monk", 1, 1, "prowess")
	g.WithWriteLock(func() {
		if err := g.TapTargetForEffect(alchemist); err != nil {
			t.Fatalf("tapping the Alchemist: %v", err)
		}
	})
	return g, me, alchemist
}

func tapped(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Tapped
		}
	}
	return false
}

// An instant: the Alchemist's untap and the Monk's prowess touch two
// different objects.
func TestThermoAlchemistBesideProwessDoesNotAsk(t *testing.T) {
	g, _, alchemist := tappedAlchemistAndProwess(t)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if tapped(g, alchemist) {
		t.Error("the Alchemist is still tapped")
	}
}

// A watcher of untaps on the board sees the step's event: the prompt
// stays.
func TestThermoAlchemistStillAsksBesideAnUntapWatcher(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: untapWatcher8151, Name: "Untap Watcher Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventUntapCard, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
				"Untap Watcher Probe — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
	g, me, _ := tappedAlchemistAndProwess(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Untap Watcher Probe", "Enchantment", untapWatcher8151, false)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}
