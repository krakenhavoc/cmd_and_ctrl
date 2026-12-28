package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Myth Unbound: "Whenever your commander is put into the command zone from
// anywhere, draw a card." A commander spell countered to its owner's library
// (Memory Lapse) that its owner puts into the command zone instead arrives
// from the stack; one countered to the graveyard (Counterspell) arrives by
// the state-based action. Each is one card, and a commander left where the
// counterspell put it is none.
func TestMythUnboundDrawsForACommanderCounteredIntoTheCommandZone(t *testing.T) {
	const (
		mythUnbound  = "83e047ac-aaa9-4bd8-9ea0-49761d39139c"
		memoryLapse  = "bbfb3e4a-b389-4391-8141-13b68c0ef2e0"
		counterspell = "cc187110-1148-4090-bbb8-e205694a39f5"
	)
	for _, tc := range []struct {
		name, counter, oracle string
		accept                bool
		draws                 int
	}{
		{"Memory Lapse, command zone", "Memory Lapse", memoryLapse, true, 1},
		{"Memory Lapse, library", "Memory Lapse", memoryLapse, false, 0},
		{"Counterspell, command zone", "Counterspell", counterspell, true, 1},
		{"Counterspell, graveyard", "Counterspell", counterspell, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, them := g.Seats[0], g.Seats[1]
			effectstest.ToMainForCost(t, g)
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Myth Unbound",
				TypeLine: "Enchantment", OracleID: mythUnbound, Owner: me.ID, Controller: me.ID})
			cmdr := game.NewCard("Test Commander", me.ID)
			cmdr.TypeLine, cmdr.IsCommander, cmdr.Power, cmdr.Toughness = "Legendary Creature — Human", true, 3, 3
			me.Command.PushTop(cmdr)
			if err := g.CastSpell(me.ID, cmdr.InstanceID, game.CastSpellParams{FromZone: "command"}); err != nil {
				t.Fatalf("casting the commander: %v", err)
			}
			hand := me.Hand.Size()
			effectstest.CastFromSeat(t, g, them, tc.counter, "Instant", tc.oracle,
				[]game.TargetRef{{Kind: game.TargetCard, ID: cmdr.InstanceID}})
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.OptionalOffer(g, me) != nil {
				effectstest.AnswerOptional(t, g, me, tc.accept)
			} else {
				effectstest.AnswerCommanderReturn(t, g, me.ID, tc.accept)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := me.Command.Contains(cmdr.InstanceID); got != tc.accept {
				t.Fatalf("commander in the command zone = %v, want %v", got, tc.accept)
			}
			if got := me.Hand.Size() - hand; got != tc.draws {
				t.Errorf("Myth Unbound drew %d, want %d", got, tc.draws)
			}
		})
	}
}
