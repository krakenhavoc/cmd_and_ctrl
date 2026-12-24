package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_win_test.go is #6610's Config.DrainWinsNow (drain_win.go).

func noDrainWin() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DrainWinsNow = false })
}

// elendaRose is Elenda, the Dusk Rose at 1/1, as the catalog declares
// her: a counter per other creature that dies, and on her own death a
// 1/1 for each point of her power.
func elendaRose(id string) protocol.CardView {
	c := creature(id, 0, "Elenda, the Dusk Rose", 1, 1, keywords("lifelink"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Put a +1/+1 counter on it",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, SourceCounters: 1}}}
	return selfDiesTokens(c, "source_power", 0, 1, 1)
}

// drainWinTable is judged-1fead797-1582-s2 cut down, on seat 1's turn:
// the bot has Teysa Karlov, Blood Artist, a 1/1 Elenda, two Spirit
// tokens and Carrion Feeder, against seat 1 at life.
//
// Each Spirit drains 2 and puts two counters on Elenda (4 drained,
// Elenda 5/5). Elenda drains 2 and makes 10 Vampires, which drain 20.
// Blood Artist's own death drains 2, and Teysa's nothing: 28 in all.
func drainWinTable(t *testing.T, life int, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	spirits := []protocol.CardView{asToken(creature(cardID(5), 0, "Spirit", 1, 1)), asToken(creature(cardID(6), 0, "Spirit", 1, 1))}
	board := append(swamps(2, 40), teysa(cardID(1)), drainer(cardID(2), 0, "Blood Artist", 0, 1), feeder(cardID(3), 0),
		elendaRose(cardID(4)), spirits[0], spirits[1])
	board = append(board, extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(life))},
		withBattlefield(board...), withTurn(8, 1, "precombat_main"))
	v.Seats[0].Library.Count = 40
	moves := []legal.Move{passMove(0)}
	for i, name := range []string{"Teysa Karlov", "Blood Artist", "Carrion Feeder", "Elenda", "Spirit", "Spirit"} {
		moves = append(moves, sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice "+name, cardID(i+1)))
	}
	return v, moves
}

func wantDrainWin(t *testing.T, what string, v protocol.GameView, moves []legal.Move, want bool) {
	t.Helper()
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if got := strings.Contains(why, "drain win"); got != want {
		t.Errorf("%s: chose %q (%s), want a drain win %v", what, moves[i].Label, why, want)
	}
}

// At exactly what the deaths drain, the bot starts on the opponent's
// turn, a Spirit first; with the switch off it does not.
func TestADrainWinStartsOnTheOpponentsTurn(t *testing.T) {
	v, moves := drainWinTable(t, 28)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 5 && i != 6 || !strings.Contains(why, "drain win") {
		t.Fatalf("chose %q (%s), want a Spirit sacrificed for the win", moves[i].Label, why)
	}
	if i, why := decideOn(t, noDrainWin(), v, moves...); i != 0 {
		t.Errorf("with DrainWinsNow off chose %q (%s); the switch is not what starts it", moves[i].Label, why)
	}
}

// One drain short, the bot keeps its board.
func TestNoDrainWinOneDrainShort(t *testing.T) {
	v, moves := drainWinTable(t, 29)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("at 29, one more than the deaths drain, chose %q (%s), want pass", moves[i].Label, why)
	}
}

// A second opponent the drains don't reach, and one who can't lose to
// life, each stop the line: it spends the whole board.
func TestNoDrainWinThatLeavesAnOpponent(t *testing.T) {
	v, moves := drainWinTable(t, 10)
	wantDrainWin(t, "one opponent on 10", v, moves, true)
	v.Seats = append(v.Seats, newSeat(2, withLife(40)))
	wantDrainWin(t, "a second opponent on 40", v, moves, false)
	v.Seats[2].Life = 10
	wantDrainWin(t, "a second opponent on 10", v, moves, true)
	v.Seats[2].CantLose = []string{"life"}
	wantDrainWin(t, "a second opponent who can't lose to life", v, moves, false)
}

// What the opponents' rows give back or take comes off the count.
func TestDrainWinCountsWhatTheOpponentGains(t *testing.T) {
	artist := drainer(cardID(20), 1, "Blood Artist", 0, 1)
	artist.AbilityRows[0].Purpose.DeathPayoffAnyCreature = true
	v, moves := drainWinTable(t, 20, artist)
	wantDrainWin(t, "20 life and a Blood Artist", v, moves, false)
	v.Seats[1].Life = 10
	wantDrainWin(t, "10 life and a Blood Artist", v, moves, true)
	v.Seats[0].Life = 3
	wantDrainWin(t, "the bot dead first", v, moves, false)

	warden := creature(cardID(21), 1, "Soul Warden", 1, 1)
	warden.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "gain 1",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{LifeGain: 1}}}}
	v, moves = drainWinTable(t, 19, warden)
	wantDrainWin(t, "ten Vampires entering past Soul Warden", v, moves, false)
}

// A death draw the library can't pay for stops the line.
func TestNoDrainWinThatDecksTheBot(t *testing.T) {
	prophecy := enchantment(cardID(20), 0, "Dark Prophecy", "{B}{B}{B}")
	prophecy.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "draw", Purpose: &protocol.PurposeView{DeathPayoff: true, Draws: 1}}}
	v, moves := drainWinTable(t, 10, prophecy)
	wantDrainWin(t, "a full library", v, moves, true)
	v.Seats[0].Library.Count = 3
	wantDrainWin(t, "three cards left", v, moves, false)
}

// When the first sacrifice drains nothing (Rest in Peace exiles it), the
// bot makes no second one that turn. A drain still on the stack, or a
// life total that fell, lets it go on.
func TestADrainWinThatDrainsNothingStops(t *testing.T) {
	for _, tc := range []struct {
		name     string
		life     int
		trigger  bool
		wantNext bool
	}{
		{"nothing happened", 20, false, false},
		{"the drain is on the stack", 20, true, true},
		{"the drain resolved", 18, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pol := heuristic.New()
			v, moves := drainWinTable(t, 20)
			i, why := decideOn(t, pol, v, moves...)
			if !strings.Contains(why, "drain win") {
				t.Fatalf("chose %q (%s), want the first sacrifice", moves[i].Label, why)
			}
			gone := cardID(i)
			v, moves = drainWinTable(t, tc.life)
			kept := v.Battlefield.Cards[:0]
			for _, c := range v.Battlefield.Cards {
				if c.InstanceID == gone {
					continue
				}
				if c.Name == "Elenda, the Dusk Rose" {
					c.Power, c.Toughness = 3, 3
				}
				kept = append(kept, c)
			}
			v.Battlefield.Cards = kept
			moves = append(moves[:i:i], moves[i+1:]...)
			if tc.trigger {
				v.StackItems = []protocol.StackItemView{{ID: "t1", Kind: "triggered", Controller: seatID(0).String(), SourceCardID: cardID(2), Label: "drain"}}
			}
			j, why := decideOn(t, pol, v, moves...)
			if got := strings.Contains(why, "drain win"); got != tc.wantNext {
				t.Errorf("then chose %q (%s), want another sacrifice %v", moves[j].Label, why, tc.wantNext)
			}
		})
	}
}

// The count is one bounded pass: a board of token makers far past the
// bound is answered, not searched.
func TestDrainWinIsBounded(t *testing.T) {
	v, moves := drainWinTable(t, 100000)
	for i := range 60 {
		c := selfDiesTokens(creature(cardID(100+i), 0, fmt.Sprintf("Maker %d", i), 1, 1), "", 50, 1, 1)
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		moves = append(moves, sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice "+c.Name, c.InstanceID))
	}
	wantDrainWin(t, "a hundred thousand life", v, moves, false)
}

// The enumerator caps the moves on offer, not what the outlet can take:
// creatures only sacrifice_options names still count.
func TestDrainWinCountsCreaturesPastTheOfferCap(t *testing.T) {
	v, moves := drainWinTable(t, 28)
	all := []string{cardID(1), cardID(2), cardID(3), cardID(4), cardID(5), cardID(6)}
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.InstanceID == cardID(3) {
			c.ActivatedAbilities[0].SacrificeOptions = &protocol.LegalTargetsView{Cards: all, Min: 1, Max: 1}
		}
	}
	// Pass, one Spirit, and nothing else.
	wantDrainWin(t, "one Spirit on offer", v, []legal.Move{moves[0], moves[5]}, true)
	v.Seats[1].Life = 29
	wantDrainWin(t, "one Spirit on offer, one short", v, []legal.Move{moves[0], moves[5]}, false)
}
