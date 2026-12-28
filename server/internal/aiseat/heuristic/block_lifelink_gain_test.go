package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_lifelink_gain_test.go pins Config.BlockLifelinkGain
// (block_lifelink_gain.go, #9600) on boards cut down from bot269's games.
// Two blockers each kill the attacker and live. Only one has lifelink, so
// only its block gains the bot life.

func noLifelinkGain(c *heuristic.Config) { c.BlockLifelinkGain = false }

// Seed 12690901, turn 8: at 15 life a 1/1 Human comes at the bot. Felix
// Five-Boots (listed first) and Wurmcoil Engine both kill it for free, and
// Wurmcoil's lifelink gains 6.
func TestALifelinkBlockerTakesTheFreeKillAndTheLife(t *testing.T) {
	human := creature(cardID(900), 1, "Human", 1, 1)
	human.IsToken = true
	felix := creature(cardID(1), 0, "Felix Five-Boots", 5, 4)
	felix.Abilities = []string{"menace"}
	wurmcoil := creature(cardID(2), 0, "Wurmcoil Engine", 6, 6)
	wurmcoil.Abilities = []string{"deathtouch", "lifelink"}
	wurmcoil.ManaCost = "{6}"
	b := blockTable{life: 15, attackers: []protocol.CardView{human}, blockers: []protocol.CardView{felix, wurmcoil}}
	if got := b.decide(t, nil); got != "Block Human with Wurmcoil Engine" {
		t.Fatalf("chose %q; want Wurmcoil Engine, whose block also gains 6", got)
	}
	if got := b.decide(t, noLifelinkGain); got != "Block Human with Felix Five-Boots" {
		t.Fatalf("switch off: chose %q; want the old tie, taken by the first move", got)
	}
}

// Seed 12690306, turn 14: at 3 life Inspiring Overseer (2/1 flier) comes
// at the bot. Savage Ventmaw (listed first) and Betor, Ancestor's Voice
// both kill it and live. Betor's lifelink takes the bot from 1 to 4.
func TestALifelinkBlockerIsTheBlockAtThreeLife(t *testing.T) {
	overseer := creature(cardID(900), 1, "Inspiring Overseer", 2, 1)
	overseer.Abilities = []string{"flying"}
	ventmaw := creature(cardID(1), 0, "Savage Ventmaw", 5, 5)
	ventmaw.Abilities = []string{"flying"}
	betor := creature(cardID(2), 0, "Betor, Ancestor's Voice", 3, 5)
	betor.Abilities = []string{"flying", "lifelink"}
	b := blockTable{life: 3, attackers: []protocol.CardView{overseer}, blockers: []protocol.CardView{ventmaw, betor}}
	if got := b.decide(t, nil); got != "Block Inspiring Overseer with Betor, Ancestor's Voice" {
		t.Fatalf("chose %q; want Betor, whose 3 life the bot on 3 needs", got)
	}
	if got := b.decide(t, noLifelinkGain); got != "Block Inspiring Overseer with Savage Ventmaw" {
		t.Fatalf("switch off: chose %q; want the old pick", got)
	}
}

// A lifelinker that a first striker kills before it deals damage gains
// nothing. So the gain does not turn a losing chump of a first striker
// into a block at a comfortable total.
func TestALifelinkChumpOfAFirstStrikerGainsNothing(t *testing.T) {
	knight := creature(cardID(900), 1, "Knight of the White Orchid", 4, 4)
	knight.Abilities = []string{"first strike"}
	vamp := creature(cardID(1), 0, "Vampire", 3, 3)
	vamp.Abilities = []string{"lifelink"}
	vamp.IsToken = true
	b := blockTable{life: 30, attackers: []protocol.CardView{knight}, blockers: []protocol.CardView{vamp}}
	on, off := b.decide(t, nil), b.decide(t, noLifelinkGain)
	if on != off {
		t.Fatalf("switch on chose %q, off %q; a lifelinker killed first gains nothing", on, off)
	}
}
