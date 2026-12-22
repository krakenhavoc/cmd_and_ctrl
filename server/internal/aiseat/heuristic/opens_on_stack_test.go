package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opens_on_stack_test.go is #6767's Config.OpensAttackOnEmptyStack: the
// attack a held removal's pick opens releases the cast only with the
// stack empty. judged17 (`judged-4871e3e6-1443-s2`): Abrade at a 3/3
// Cazur in response to the bot's own Chaos Warp on Baneslayer Angel; the
// judge let the Warp resolve and kept Abrade.

func opensOnStack() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.OpensAttackOnEmptyStack = false
	return heuristic.NewWithConfig(c)
}

// lethalOpening is TestInstantRemovalThatOpensTheAttackIsCastNow's board:
// the Ogre is the only blocker between the bot's 6/6 and a kill at 5.
func lethalOpening(v *protocol.GameView) {
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(5), 0, "Giant", 6, 6))
	v.Seats[1].Life = 5
}

func TestOpenedAttackWaitsForTheBotsOwnSpell(t *testing.T) {
	mySpell := withStack(spell(cardID(30), 0, "Divination", "{2}{U}"))
	in, label := holdTable(t, 0, "precombat_main", lethalOpening, mySpell)
	if got := chose(t, in, decide(t, opensOnStack(), in)); got != label {
		t.Fatalf("without OpensAttackOnEmptyStack the heuristic chose %q, want %q: the test shows nothing", got, label)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
		t.Errorf("chose %q (%q), want a pass: priority comes back once Divination resolves", got, d.Reason)
	}
}

// With the stack empty the opened attack still releases the cast.
func TestOpenedAttackOnAnEmptyStackIsCastNow(t *testing.T) {
	in, label := holdTable(t, 0, "precombat_main", lethalOpening)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q, want %q: the removal opens a lethal attack", got, label)
	}
}

func TestBaselineCastsForTheOpenedAttackOnAnyStack(t *testing.T) {
	if heuristic.BaselineConfig().OpensAttackOnEmptyStack || !heuristic.DefaultConfig().OpensAttackOnEmptyStack {
		t.Error("OpensAttackOnEmptyStack is on in DefaultConfig and off in BaselineConfig (#6767)")
	}
}
