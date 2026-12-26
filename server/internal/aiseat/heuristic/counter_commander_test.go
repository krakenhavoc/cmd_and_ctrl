package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_commander_test.go is Config.CounterSavesCommander (#8568,
// judged98): a counter at removal aimed at the bot's own commander saves
// the commander's tax, not its body alone.

func withoutCounterSavesCommander() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterSavesCommander = false
	return heuristic.NewWithConfig(c)
}

// infernalGrasp is an opponent's declared removal spell.
func infernalGrasp() protocol.CardView {
	g := spell(cardID(30), 1, "Infernal Grasp", "{1}{B}")
	g.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return g
}

// judged98's e208fb75 round 7: Infernal Grasp at the bot's attacking
// commander Veyran, Swan Song in hand. The Bird is a small price for the
// commander and its tax.
func TestSwanSongSavesTheCommander8568(t *testing.T) {
	swan := paying(spell(cardID(1), 0, "Swan Song", "{U}"), protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2})
	veyran := creature(cardID(10), 0, "Veyran, Voice of Duality", 2, 2, tapped(), commander())
	veyran.ManaCost = "{1}{U}{R}"
	in := paybackTable(t, swan, infernalGrasp(), []protocol.TargetRefView{{Kind: "card", ID: veyran.InstanceID}}, 38, 3, veyran)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("the heuristic chose %q, want Swan Song to keep the commander", got)
	}
	if got := chose(t, in, decide(t, withoutCounterSavesCommander(), in)); got != "Pass priority" {
		t.Errorf("with CounterSavesCommander off the heuristic chose %q; the test no longer shows #8568", got)
	}
}

// The credit is the commander's only: the same removal at an ordinary
// tapped 2/2 is still not worth the Bird.
func TestSwanSongKeptOffRemovalAtAnOrdinaryCreature8568(t *testing.T) {
	swan := paying(spell(cardID(1), 0, "Swan Song", "{U}"), protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2})
	bear := creature(cardID(10), 0, "Bear", 2, 2, tapped())
	in := paybackTable(t, swan, infernalGrasp(), []protocol.TargetRefView{{Kind: "card", ID: bear.InstanceID}}, 38, 3, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want Swan Song kept off a 2/2", got)
	}
}

// Damage that doesn't kill the commander takes nothing from the command
// zone: a Shock at a 5/5 commander gets no credit.
func TestSwanSongKeptOffDamageTheCommanderSurvives8568(t *testing.T) {
	swan := paying(spell(cardID(1), 0, "Swan Song", "{U}"), protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2})
	big := creature(cardID(10), 0, "Big Commander", 5, 5, tapped(), commander())
	shock := spell(cardID(30), 1, "Shock", "{R}")
	shock.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 2}}}
	in := paybackTable(t, swan, shock, []protocol.TargetRefView{{Kind: "card", ID: big.InstanceID}}, 38, 3, big)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withoutCounterSavesCommander(), in))
	if on != off {
		t.Errorf("a Shock the 5/5 commander survives changed the choice: %q on, %q off", on, off)
	}
}
