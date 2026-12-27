package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSignaturePumpAtItsAttack8615 pins judged102's Oathbreaker window
// (#8615): seed 10200302 round 4, Overrun the signature spell, a lone 1/1
// Arbor Elf to attack a seat on 15. With Config.SignaturePumpAtItsAttack
// the spell is worth the 3 damage it adds, and the bot develops instead;
// off, the mana-value proxy rides beside the pump and it casts Overrun,
// as develop did.
func TestSignaturePumpAtItsAttack8615(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-31a08980-656-s1"), func(c *heuristic.Config) { c.SignaturePumpAtItsAttack = false })
}

// TestSignaturePumpKeepsItsKill8615 is the same game's round 7: the pumped
// team kills a seat on 6, so the lethal Overrun keeps its price and is
// still cast with the switch on.
func TestSignaturePumpKeepsItsKill8615(t *testing.T) {
	pos := issue7652Position(t, "judged-31a08980-1064-s1")
	if ok, chose := agrees7652(pos, heuristic.DefaultConfig()); !ok {
		t.Errorf("today's heuristic chose %s; want the lethal Overrun", chose)
	}
}
