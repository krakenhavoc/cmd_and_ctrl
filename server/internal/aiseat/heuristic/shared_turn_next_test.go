package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func sharedTurnOff(c *Config) { c.SharedTurnNext = false }

// Seed 9510000, second game, turn 5: the second player of a team, at 22 life
// with 13 coming in, gave Zulaport Cutthroat to a 5/5 because its teammate
// "swings next". Its team's turn is next, so the Cutthroat stays.
func TestNoChumpForTheTeammatesSwing(t *testing.T) {
	recordedPrompt(t, "9576-team-turn-next", sharedTurnOff, "Block Tributary Instructor with Zulaport Cutthroat", "No blocks")
}

// The five reads of "whose turn is next", for the second player of a team.
func TestTheTeamsNextTurnIsTheBots(t *testing.T) {
	read := func(on bool, me, active int, step string, next *int) (*Policy, *state) {
		cfg := DefaultConfig()
		cfg.SharedTurnNext = on
		in := teamTurnInput(me, active, step, next)
		for _, id := range []string{"a", "b", "c", "d"} {
			in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, protocol.CardView{InstanceID: id, Name: "Ogre",
				Controller: in.View.Seats[0].ID, Owner: in.View.Seats[0].ID, TypeLine: "Creature — Ogre", Power: 3, Toughness: 6})
		}
		p := NewWithConfig(cfg)
		return p, p.newState(in)
	}
	zero, two := 0, 2

	for _, on := range []bool{true, false} {
		// The other team's turn, the bot's team next.
		p, st := read(on, 1, 2, "postcombat_main", &zero)
		if n := len(st.seatsBeforeUntap()); (n == 0) != on {
			t.Errorf("switch %v: %d seats swing before the untap", on, n)
		}
		if st.tapIsFree() != on {
			t.Errorf("switch %v: tapIsFree %v", on, st.tapIsFree())
		}
		if v := p.forcedAttackAhead(st); (v == 0) != on {
			t.Errorf("switch %v: forcing the teammate's attack is worth %.2f", on, v)
		}
		// The team's own turn, with an extra one after it.
		if p, st = read(on, 1, 0, "precombat_main", &zero); p.ownTurnNext(st) != on {
			t.Errorf("switch %v: ownTurnNext %v before the team's extra turn", on, p.ownTurnNext(st))
		}
	}

	// The other team plays next: both of its players swing, and nobody else.
	p, st := read(true, 1, 0, "precombat_main", &two)
	if n := len(st.seatsBeforeUntap()); n != 2 || p.ownTurnNext(st) {
		t.Errorf("the other team next: %d seats swing, ownTurnNext %v; want 2 and false", n, p.ownTurnNext(st))
	}
	// So too when the view names no next seat: the seat after the active one
	// is its teammate, who is playing this turn already.
	p, st = read(true, 0, 0, "precombat_main", nil)
	if n := len(st.seatsBeforeUntap()); n != 2 || p.ownTurnNext(st) {
		t.Errorf("no next seat named: %d seats swing, ownTurnNext %v; want 2 and false", n, p.ownTurnNext(st))
	}
}

// A table that shares no turns reads as before.
func TestSharedTurnNextNeedsASharedTurn(t *testing.T) {
	next := 0
	for _, named := range []*int{&next, nil} {
		for active := range 4 {
			var seen [2]int
			var own [2]bool
			for i, on := range []bool{true, false} {
				cfg := DefaultConfig()
				cfg.SharedTurnNext = on
				in := teamTurnInput(1, active, "postcombat_main", named)
				for j := range in.View.Seats {
					in.View.Seats[j].Team = 0
				}
				in.View.Turn.ActiveTeam = 0
				st := NewWithConfig(cfg).newState(in)
				seen[i], own[i] = len(st.seatsBeforeUntap()), st.ourTurnNext()
			}
			if seen[0] != seen[1] || own[0] != own[1] {
				t.Errorf("seat %d active: %v and %v with the switch on and off", active, seen, own)
			}
		}
	}
}
