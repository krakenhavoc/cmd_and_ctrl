package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_steal_team_test.go is #10091 (own_steal.go): with Config.TeamAware a
// steal whose every target is the teammate's permanent takes nothing from
// the other team, like one at the bot's own.

// twoHeadedGiant seats the bot (0) with seat 1 against seats 2 and 3.
func twoHeadedGiant(v *protocol.GameView) {
	for i := range v.Seats {
		v.Seats[i].Team = 1 + i/2
	}
}

// The miss: data162's seed 16210006, turn 5. Connive at the teammate's
// Den Protector scored +1.60 at a Two-Headed Giant table, above the
// creature the bot could cast instead.
func TestConniveNotCastAtTheTeammatesCreature(t *testing.T) {
	den := creature(cardID(12), 1, "Den Protector", 2, 1)
	v, moves := conniveTable(t, den)
	twoHeadedGiant(&v)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got >= 0 {
		t.Errorf("Connive at the teammate's Den Protector scored %.2f, want below passing", got)
	}
	// The guard: the same steal at an opposing team's creature still pays.
	elf := creature(cardID(13), 2, "Llanowar Elves", 1, 1)
	v, moves = conniveTable(t, elf)
	twoHeadedGiant(&v)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got <= 0 {
		t.Errorf("Connive at an opponent's Llanowar Elves scored %.2f, want a steal worth making", got)
	}
	// Seat 1 is an opponent at a free-for-all table: unchanged there.
	v, moves = conniveTable(t, den)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got <= 0 {
		t.Errorf("Connive at a free-for-all opponent's Den Protector scored %.2f, want a steal worth making", got)
	}
}

// The row half: Captivating Vampire's steal at the teammate's creature.
func TestCaptivatingVampireDoesNotStealTheTeammatesCreature(t *testing.T) {
	morska := creature(cardID(20), 1, "Morska, Undersea Sleuth", 4, 4)
	v, moves := captivatingTable(t, morska)
	v.Seats = append(v.Seats, newSeat(2), newSeat(3))
	twoHeadedGiant(&v)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got >= 0 {
		t.Errorf("Captivating Vampire at the teammate's Morska scored %.2f, want below passing", got)
	}
	// The guard: the same row at an opposing team's creature still pays.
	foe := creature(cardID(21), 2, "Morska, Undersea Sleuth", 4, 4)
	v, moves = captivatingTable(t, foe)
	v.Seats = append(v.Seats, newSeat(2), newSeat(3))
	twoHeadedGiant(&v)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got <= 0 {
		t.Errorf("Captivating Vampire at an opponent's Morska scored %.2f, want a steal worth making", got)
	}
}

// The trigger half: data162's seed 16210203, turn 6. A kicked Thieving
// Skydiver's steal took the teammate's Arcane Signet at +0.40, tied with
// the bot's own Sword of the Animist (which the Skydiver would carry) and
// ahead of it in move order; the opponents' artifacts were worth nothing,
// their owners being dead that turn.
func TestSkydiverDoesNotStealTheTeammatesArtifact(t *testing.T) {
	skydiver := creature(cardID(60), 0, "Thieving Skydiver", 2, 1)
	label := "Thieving Skydiver — gain control of target artifact with mana value X or less. If that artifact is an Equipment, attach it to this creature"
	skydiver.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label}}
	signet := artifact(cardID(70), 1, "Arcane Signet")
	signet.ManaCost = "{2}"
	sword := protocol.CardView{InstanceID: cardID(71), Name: "Sword of the Animist", TypeLine: "Legendary Artifact — Equipment",
		ManaCost: "{2}", Owner: seatID(0).String(), Controller: seatID(0).String()}
	key := "skydiver|triggered|0|" + label + "|step0"
	in := batchPickInput(t, skydiver, key, false, []protocol.CardView{signet, sword}, nil)
	twoHeadedGiant(&in.View)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != sword.Name {
		t.Errorf("the steal took %q, want its own Sword of the Animist (carried) over the teammate's Arcane Signet", got)
	}
	// At a free-for-all table seat 1 is an opponent: its Signet is still
	// worth taking.
	in = batchPickInput(t, skydiver, key, false, []protocol.CardView{signet, sword}, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != signet.Name {
		t.Errorf("free-for-all: the steal took %q, want the opponent's Arcane Signet", got)
	}
}
