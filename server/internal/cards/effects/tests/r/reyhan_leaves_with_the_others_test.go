package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	reyhanLeavesReyhan = "3e7df01c-75af-440d-97fd-1b1b794281b9"
	reyhanLeavesMyr    = "f90fe86c-5cca-483b-93c2-6e856fa01c88"
)

// reyhanLeavesBoard is seat 1 with Reyhan (three +1/+1 counters), a second
// creature with ten, both commanders or neither, in either battlefield order,
// and an indestructible Myr to take the counters.
func reyhanLeavesBoard(t *testing.T, reyhanFirst, commanders bool) (g *game.Game, me, them *game.Player, myr uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, them = g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	push := func(name, typeLine, oracle string, counters int, commander bool) uuid.UUID {
		id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine,
			OracleID: oracle, Power: 1, Toughness: 1, IsCommander: commander, Owner: them.ID, Controller: them.ID})
		if counters > 0 {
			effectstest.SetCountersOn(g, id, map[string]int{game.CounterPlusOne: counters})
		}
		return id
	}
	reyhan := func() {
		push("Reyhan, Last of the Abzan", "Legendary Creature — Human Warrior", reyhanLeavesReyhan, 3, commanders)
	}
	if reyhanFirst {
		reyhan()
	}
	push("Test Partner", "Legendary Creature — Bird", "", 10, commanders)
	if !reyhanFirst {
		reyhan()
	}
	myr = push("Darksteel Myr", "Artifact Creature — Myr", reyhanLeavesMyr, 0, false)
	return g, me, them, myr
}

// reyhanLeavesSettle aims every Reyhan trigger at the Myr and takes it.
func reyhanLeavesSettle(t *testing.T, g *game.Game, myr uuid.UUID) {
	t.Helper()
	for i := 0; i < 20; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 {
			return
		}
		c := g.PendingChoices[0]
		switch c.Kind {
		case game.PendingChoicePickTarget:
			effectstest.AnswerPickTarget(t, g, myr)
		case game.PendingChoiceTriggerPrompt:
			if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
		default:
			t.Fatalf("unexpected prompt %s", c.Kind)
		}
	}
	t.Fatal("the prompts did not settle")
}

// Reyhan, Last of the Abzan: "Whenever a creature you control dies or is put
// into the command zone, if it had one or more +1/+1 counters on it, you may
// put that many +1/+1 counters on target creature." In a board wipe she dies
// with the others and sees them die, whichever left first, and "that many" is
// what each had on the battlefield.
func TestReyhanWipedWithACreatureReadsItsCounters(t *testing.T) {
	for name, first := range map[string]bool{"Reyhan first": true, "Reyhan last": false} {
		t.Run(name, func(t *testing.T) {
			g, _, _, myr := reyhanLeavesBoard(t, first, false)
			effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", "34515b16-c9a4-4f98-8c77-416a7a523407", nil)
			reyhanLeavesSettle(t, g, myr)
			if got := effectstest.PlusOnes(g, myr); got != 13 {
				t.Errorf("the Myr has %d +1/+1 counters, want 13 (3 from Reyhan, 10 from the other)", got)
			}
		})
	}
}

// Leadership Vacuum: "Target player returns each commander they control from
// the battlefield to the command zone. Draw a card." Partners go together,
// so Reyhan sees the other one go whichever entered first.
func TestLeadershipVacuumReturnsPartnersTogether(t *testing.T) {
	for name, first := range map[string]bool{"Reyhan first": true, "Reyhan last": false} {
		t.Run(name, func(t *testing.T) {
			g, me, them, myr := reyhanLeavesBoard(t, first, true)
			hand := me.Hand.Size()
			effectstest.CastCatalogSpell(t, g, "Leadership Vacuum", "Instant", "5f9dd005-1648-451e-b888-69ef81331c95",
				[]game.TargetRef{{Kind: game.TargetPlayer, ID: them.ID}})
			reyhanLeavesSettle(t, g, myr)
			if got := them.Command.Size(); got != 2 {
				t.Fatalf("%d cards in the command zone, want both commanders", got)
			}
			if got := me.Hand.Size() - hand; got != 1 {
				t.Errorf("Leadership Vacuum drew %d, want 1", got)
			}
			if got := effectstest.PlusOnes(g, myr); got != 13 {
				t.Errorf("the Myr has %d +1/+1 counters, want 13 (3 from Reyhan, 10 from her partner)", got)
			}
		})
	}
}
