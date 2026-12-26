package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_liesa_return_8462_test.go — #8462: Liesa,
// Forgotten Archangel's and Rienne, Angel of Rebirth's "whenever another
// creature you control dies, return that card to its owner's hand at the
// beginning of the next end step" were closures around
// ScheduleDelayedTrigger, so #8089's FootprintScheduleForEventCard never
// reached them and every death beside a draw asked ("The game can't yet
// compare Liesa's trigger with the others"): beside Morbid Opportunist and
// Vindictive Vampire in trig71's arena games (seed 7171000, T16) and
// beside Skullclamp (7172007, T11).

const (
	t71LiesaOracle  = "efcaadbe-24e3-4dfc-b08c-a910f003d427"
	t71RienneOracle = "1ef2415f-f88f-41fb-b084-ea52631a60c1"
)

// t71DeathBesideADraw is the named returner and Morbid Opportunist under
// the active player, and a creature of the active player's that dies.
func t71DeathBesideADraw(t *testing.T, name, typeLine, oracle, deadType string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Morbid Opportunist", "Creature — Human Rogue", effectstest.B02cMorbidOpportunistOracle, false)
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	dead := effectstest.PushDiesCreatureForTest(g, me.ID, "Bear", "", deadType, 2, 2)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == dead {
			// Rienne's "another multicolored creature".
			g.Battlefield.Cards[i].Colors = []string{"G", "W"}
		}
	}
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, dead)
	return g, me, dead
}

// The return names the dead card and the draw touches the library: every
// order is the same game, and the card still comes back at the end step.
func TestADeathReturnBesideADrawDoesNotAsk(t *testing.T) {
	for _, r := range []struct{ name, typeLine, oracle, deadType string }{
		{"Liesa, Forgotten Archangel", "Legendary Creature — Angel", t71LiesaOracle, "Creature — Bear"},
		{"Rienne, Angel of Rebirth", "Legendary Creature — Angel", t71RienneOracle, "Creature — Bear"},
	} {
		t.Run(r.name, func(t *testing.T) {
			g, me, _ := t71DeathBesideADraw(t, r.name, r.typeLine, r.oracle, r.deadType)
			hand := me.Hand.Size()
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if me.Hand.Size() != hand+1 {
				t.Errorf("hand %d → %d, want Morbid Opportunist's card", hand, me.Hand.Size())
			}
			if len(g.DelayedTriggers) != 1 {
				t.Errorf("%d delayed triggers, want the end-step return", len(g.DelayedTriggers))
			}
		})
	}
}

// An undying creature's own return writes the card Liesa's return reads:
// the check ties them and still asks.
func TestADeathReturnBesideTheCardsOwnUndyingStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Liesa, Forgotten Archangel", "Legendary Creature — Angel", t71LiesaOracle, false)
	dead := effectstest.PushDiesKeywordCreature(g, me.ID, "Undying Bear", 2, 2, "undying")
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, dead)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Liesa's return beside the dead card's own undying did not ask")
	}
}
