package heuristic_test

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_life_doublers_test.go pins #10114's Config.CrackBackLifeDoublers
// (crack_life_doublers.go): the crack-back reads an opponent's swing under
// its own-turn life doublers and its lifelink drains.

// doublerBoard is look29's seed 2929302 (round 11, seq 2100) cut down:
// mardu-vampires' three fliers, tapped from its last swing, against the
// bot's one flying blocker. withBloodletter declares Bloodletter of
// Aclazotz's ×2; drain gives the opponent Vito's gain-drain row and the
// Nighthawk lifelink instead.
func doublerBoard(life int, withBloodletter, drain bool) protocol.GameView {
	letter := creature(cardID(900), 1, "Bloodletter of Aclazotz", 2, 4, keywords("flying"), tapped())
	if withBloodletter {
		letter.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2, OpponentsLifeOnOwnTurn: true}}
	}
	hawk := creature(cardID(901), 1, "Vampire Nighthawk", 2, 3, keywords("flying", "deathtouch"), tapped())
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Moonstone Eulogist", 4, 4, keywords("flying")),
		creature(cardID(2), 0, "Squirrel Mob", 3, 3),
		creature(cardID(3), 0, "Bear", 2, 2),
		letter, hawk,
		creature(cardID(902), 1, "Falkenrath Noble", 2, 2, keywords("flying"), tapped()),
	}
	if drain {
		cards[4].Abilities = append(cards[4].Abilities, "lifelink")
		cards = append(cards, creature(cardID(903), 1, "Vito, Thorn of the Dusk Rose", 1, 3, tapped(), func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever you gain life, target opponent loses that much life.",
				Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
		}))
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(14)), newSeat(2, withEliminated()), newSeat(3, withEliminated())}
	return newView(seats, withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
}

func doublerInput(t *testing.T, v protocol.GameView) aiseat.Input {
	moves := []legal.Move{passMove(0)}
	for _, c := range v.Battlefield.Cards {
		if c.Controller == v.Seats[0].ID && c.AttackingTarget == "" {
			moves = append(moves, attackMove(t, 0, c.InstanceID, 1))
		}
	}
	return input(0, v, moves...)
}

// playOutAttacks plays the bot's attack declaration out: each chosen
// attacker is declared and the bot asked again, until it passes. It
// returns the names of the creatures that attack.
func playOutAttacks(t *testing.T, v protocol.GameView, tweak func(*heuristic.Config)) []string {
	t.Helper()
	var out []string
	for range 10 {
		in := doublerInput(t, v)
		m := in.Moves[decideWith(t, in, tweak).Index]
		if m.Kind != legal.KindAttack {
			return out
		}
		for i := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[i]; c.InstanceID == m.Source.String() {
				c.AttackingTarget, c.Tapped = seatID(1).String(), true
				out = append(out, c.Name)
			}
		}
	}
	return out
}

func noCrackLifeDoublers(c *heuristic.Config) { c.CrackBackLifeDoublers = false }

// At 14 life the three fliers' 6 is a swing the bot shrugs off and the
// Eulogist attacks; under Bloodletter they are 12, and the Eulogist stays
// home to block one.
func TestTheCrackBackReadsAnOwnTurnLifeDoubler(t *testing.T) {
	for _, life := range []int{14, 17} {
		if got := playOutAttacks(t, doublerBoard(life, true, false), nil); slices.Contains(got, "Moonstone Eulogist") {
			t.Errorf("on %d under Bloodletter: attacked with %v, want the Eulogist home", life, got)
		}
		if got := playOutAttacks(t, doublerBoard(life, true, false), noCrackLifeDoublers); !slices.Contains(got, "Moonstone Eulogist") {
			t.Errorf("on %d, switch off: attacked with %v; the test no longer shows the difference", life, got)
		}
		// Guard: without the doubler the switch changes nothing.
		on, off := playOutAttacks(t, doublerBoard(life, false, false), nil), playOutAttacks(t, doublerBoard(life, false, false), noCrackLifeDoublers)
		if !slices.Equal(on, off) || !slices.Contains(on, "Moonstone Eulogist") {
			t.Errorf("on %d, no doubler: attacked with %v on and %v off, want the Eulogist both times", life, on, off)
		}
	}
	// With plenty of life the doubled swing is no threat either.
	if got := playOutAttacks(t, doublerBoard(28, true, false), nil); !slices.Contains(got, "Moonstone Eulogist") {
		t.Errorf("on 28 under Bloodletter: attacked with %v, want the Eulogist too", got)
	}
}

// Vito's "whenever you gain life, target opponent loses that much life"
// turns the lifelink Nighthawk's 2 into 4: at 16 life the swing of
// 9, not 7, keeps the Eulogist home.
func TestTheCrackBackReadsALifelinkDrain(t *testing.T) {
	if got := playOutAttacks(t, doublerBoard(16, false, true), nil); slices.Contains(got, "Moonstone Eulogist") {
		t.Errorf("under Vito: attacked with %v, want the Eulogist home", got)
	}
	if got := playOutAttacks(t, doublerBoard(16, false, true), noCrackLifeDoublers); !slices.Contains(got, "Moonstone Eulogist") {
		t.Errorf("switch off: attacked with %v; the test no longer shows the difference", got)
	}
}
