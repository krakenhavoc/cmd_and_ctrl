package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_death_drains_test.go pins Config.AttackDeathDrainKills: a swing
// whose blocked attackers die into the bot's own death drains.

// drainSwingBoard is judged106's seed 10600107, turn 8: the bot has Teysa
// Karlov, a Falkenrath Noble cast this turn and six 1/1 Vampire tokens.
// The other side is on 3 with nine untapped blockers, six of them 2/2
// fliers. Each Vampire either connects for 1 or is blocked and dies, and
// its death drains 2 (the Noble, twice for Teysa). Seven attackers make at
// least 6, so the swing kills whatever the blocks.
func drainSwingBoard(t *testing.T, teams bool) aiseat.Input {
	t.Helper()
	teysa := creature(cardID(1), 0, "Teysa Karlov", 2, 4)
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	noble := falkenrathNoble(cardID(2))
	noble.Controller, noble.Owner = seatID(0).String(), seatID(0).String()
	noble.Abilities, noble.SummoningSick = []string{"flying"}, true
	cards := []protocol.CardView{teysa, noble}
	attackers := []string{teysa.InstanceID}
	for i := 0; i < 6; i++ {
		v := asToken(creature(cardID(10+i), 0, "Vampire", 1, 1))
		cards = append(cards, v)
		attackers = append(attackers, v.InstanceID)
	}
	defSeat := 1
	if teams {
		defSeat = 2
	}
	for i := 0; i < 6; i++ {
		cards = append(cards, asToken(creature(cardID(30+i), defSeat, "Drake", 2, 2, keywords("flying"))))
	}
	cards = append(cards,
		creature(cardID(40), defSeat, "Grumgully, the Generous", 3, 3),
		creature(cardID(41), defSeat, "Talrand, Sky Summoner", 2, 2),
		creature(cardID(42), defSeat, "Incubation Druid", 4, 6))
	var seats []protocol.PlayerView
	targets := []int{1}
	if teams {
		seats = teamSeats(29, 3)
		targets = []int{2, 3}
	} else {
		seats = []protocol.PlayerView{newSeat(0, withLife(29)), newSeat(1, withLife(3)), newSeat(2, withLife(30)), newSeat(3, withLife(30))}
	}
	moves := []legal.Move{passMove(0)}
	for _, a := range attackers {
		for _, s := range targets {
			moves = append(moves, attackMove(t, 0, a, s))
		}
	}
	return input(0, newView(seats, withBattlefield(cards...), withTurn(8, 0, "declare_attackers")), moves...)
}

var drainSwingOff = func(c *heuristic.Config) { c.AttackDeathDrainKills = false }

func TestBlockedAttackersDrainTheKill(t *testing.T) {
	for _, teams := range []bool{false, true} {
		in := drainSwingBoard(t, teams)
		d := decideWith(t, in, nil)
		if got := chose(t, in, d); !strings.HasPrefix(got, "Attack") {
			t.Errorf("teams=%v: chose %q (%s), want the swing whose blocks drain the rest", teams, got, d.Reason)
		}
		off := decideWith(t, in, drainSwingOff)
		if got := chose(t, in, off); strings.HasPrefix(got, "Attack") {
			t.Errorf("teams=%v: switch off chose %q (%s); the test no longer shows the difference", teams, got, off.Reason)
		}
	}
}

// A blocker that stops a Vampire and lives makes the drain unsure: the
// defender puts its 0/5 in front of one and the count can't promise the
// rest, so the bound adds nothing and the bot still holds.
func TestADrainSwingNeedsBlocksThatKill(t *testing.T) {
	in := drainSwingBoard(t, false)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Incubation Druid" {
			c.Power, c.Toughness, c.Name = 0, 5, "Wall of Stone"
		}
	}
	if got := chose(t, in, decideWith(t, in, nil)); strings.HasPrefix(got, "Attack") {
		t.Errorf("chose %q with a 0/5 that survives a Vampire, want no attack", got)
	}
}
