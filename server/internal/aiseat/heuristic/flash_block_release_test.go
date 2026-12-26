package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_block_release_test.go — #7791: Config.FlashReleaseNeedsABlock
// (flash_block_release.go). An opponent's attack releases a held flash
// creature only for a block worth making.

func flashReleaseOnAnyAttack() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FlashReleaseNeedsABlock = false
	return heuristic.NewWithConfig(c)
}

// Seed 7953405 turn 4 (dimir-ninjas against boros-voltron): Aurelia 4/4
// flying attacked the bot at 36. It flashed in Faerie Mastermind 2/1
// flying, which could only chump, and blocked nothing. Here Cathar
// Commando 3/1 against a 4/4 is the same chump: it waits for the end step.
func TestFlashCreatureHeldWhenItCanOnlyChump(t *testing.T) {
	angel := creature(cardID(30), 1, "Angel", 4, 4, attacking(0))
	in := flashTable(t, commando(cardID(20)), 1, "declare_attackers", angel)
	if got := chose(t, in, decide(t, flashReleaseOnAnyAttack(), in)); got != "Cast Cathar Commando" {
		t.Fatalf("with the switch off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("a chump at 40 life: the heuristic chose %q, want to keep holding for the end step", got)
	}
}

// A flier it cannot block at all is no reason either.
func TestFlashCreatureHeldWhenItCannotBlock(t *testing.T) {
	drake := creature(cardID(30), 1, "Drake", 2, 2, attacking(0), keywords("flying"))
	in := flashTable(t, commando(cardID(20)), 1, "declare_attackers", drake)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("an attacker it can't block: the heuristic chose %q, want to keep holding", got)
	}
}

// It still comes in for a block that kills the attacker, one it
// survives, and a chump when the attack is lethal.
func TestFlashCreatureReleasedForABlockWorthMaking(t *testing.T) {
	for name, tc := range map[string]struct {
		attacker protocol.CardView
		life     int
	}{
		// #8420: a trade the block takes. Commando for a 2/2 it refuses
		// (TestFlashReleaseAgreesWithTheBlock).
		"it trades for a 5/1":  {creature(cardID(30), 1, "Brute", 5, 1, attacking(0)), 40},
		"it survives":          {creature(cardID(30), 1, "Squire", 0, 3, attacking(0)), 40},
		"the attack is lethal": {creature(cardID(30), 1, "Angel", 5, 5, attacking(0)), 4},
	} {
		t.Run(name, func(t *testing.T) {
			in := flashTable(t, commando(cardID(20)), 1, "declare_attackers", tc.attacker)
			in.View.Seats[0].Life = tc.life
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Cathar Commando" {
				t.Errorf("the heuristic chose %q, want to flash in the blocker", got)
			}
		})
	}
}

func TestFlashReleaseNeedsABlockIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().FlashReleaseNeedsABlock {
		t.Error("DefaultConfig releases a held flash creature at any attack")
	}
	if heuristic.BaselineConfig().FlashReleaseNeedsABlock {
		t.Error("BaselineConfig gates the flash release on a block; want it off")
	}
}

func flashReleaseOnAnyTrade() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FlashReleaseSkipsRefusedTrades = false
	return heuristic.NewWithConfig(c)
}

// #8420, seed 1550001 turn 37 (azorius-counters at 32 life, three live
// opponents): Ghostly Pilferer 2/1 attacked, and the bot flashed in Valley
// Floodcaller 2/2, whose block kills the Pilferer and dies to it, then
// declared no blocks. Cathar Commando 3/1 against a 2/1 is the same trade:
// at 40 the block turns it down, so the attack does not release it.
func TestFlashCreatureHeldForATradeItsBlockRefuses(t *testing.T) {
	pilferer := creature(cardID(30), 1, "Ghostly Pilferer", 2, 1, attacking(0))
	in := flashTable(t, commando(cardID(20)), 1, "declare_attackers", pilferer)
	if got := chose(t, in, decide(t, flashReleaseOnAnyTrade(), in)); got != "Cast Cathar Commando" {
		t.Fatalf("with the switch off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("a trade its block refuses at 40 life: the heuristic chose %q, want to keep holding for the end step", got)
	}

}

// The release for a trade and the block decision agree: on each board the
// attack releases Cathar Commando 3/1 exactly when, on the battlefield, it
// would block the attacker. Each is a trade: the Commando kills it and dies.
func TestFlashReleaseAgreesWithTheBlock(t *testing.T) {
	for _, tc := range []struct {
		name       string
		power, tgh int
		life       int
	}{
		{"Bear", 2, 2, 40}, {"Bear", 2, 2, 18}, {"Ghostly Pilferer", 2, 1, 40}, {"Ogre", 3, 3, 40},
		{"Brute", 5, 1, 40}, {"Brute", 5, 1, 18}, {"Giant", 6, 3, 30},
	} {
		atk := creature(cardID(30), 1, tc.name, tc.power, tc.tgh, attacking(0))
		in := flashTable(t, commando(cardID(20)), 1, "declare_attackers", atk)
		in.View.Seats[0].Life = tc.life
		released := chose(t, in, decide(t, heuristic.New(), in)) == "Cast Cathar Commando"

		blk := flashTable(t, commando(cardID(20)), 1, "declare_blockers", atk, commando(cardID(20)))
		blk.View.Seats[0].Hand.Cards = nil
		blk.View.Seats[0].Hand.Count = 0
		blk.View.Seats[0].Life = tc.life
		blk.Moves = []legal.Move{blockMove(t, 0, cardID(20), cardID(30)), finishBlocksMove(0)}
		d := decide(t, heuristic.New(), blk)
		blocked := d.Index == 0
		if released != blocked {
			t.Errorf("%s %d/%d at %d life: released %v, but the block decision blocks %v (%s)", tc.name, tc.power, tc.tgh, tc.life, released, blocked, d.Reason)
		}
	}
}

func TestFlashReleaseSkipsRefusedTradesIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().FlashReleaseSkipsRefusedTrades {
		t.Error("DefaultConfig releases a held flash creature for any trade")
	}
	if heuristic.BaselineConfig().FlashReleaseSkipsRefusedTrades {
		t.Error("BaselineConfig gates the flash release on the trade; want it off")
	}
}
