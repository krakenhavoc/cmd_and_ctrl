package mcpseat

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waiting.go — #7582: who the table is waiting on, for a wait that timed
// out. In a game with people a wait can go on for minutes, and "nothing
// for you to decide yet" alone does not tell a player thinking from a
// stalled table. Everything here is public and read from the seat's own
// view. A choice is never described, only who owes it.

// waitingLine is one line: the turn, the step, the stack, whose turn it is
// and who the table is waiting on.
func waitingLine(v *protocol.GameView, me string) string {
	who, what := tableWaitsOn(v)
	waiting := "Nobody holds priority right now."
	if len(who) > 0 {
		names := make([]string, len(who))
		for i, w := range who {
			names[i] = w.text(v, me)
		}
		waiting = "Waiting on " + strings.Join(names, ", ") + " " + what + "."
	}
	// No turn has begun yet: the cursor's seat and step mean nothing.
	if v.OpeningRoll != nil {
		return "Opening roll. " + waiting
	}
	if v.MulligansOpen {
		return "Opening hands. " + waiting
	}
	head := fmt.Sprintf("Round %d", v.Turn.Number)
	if v.Turn.Seq > 0 {
		head = fmt.Sprintf("Turn %d (round %d)", v.Turn.Seq, v.Turn.Number)
	}
	if v.Turn.Step != "" {
		head += ", " + boardtext.StepName(v.Turn.Step)
	}
	switch n := len(v.StackItems); {
	case n == 1:
		head += ", 1 item on the stack"
	case n > 1:
		head += fmt.Sprintf(", %d items on the stack", n)
	}
	if active := v.TurnTakers(v.Turn.ActiveSeat); len(active) > 0 {
		names := make([]string, len(active))
		for i, p := range active {
			names[i] = seatRef(p, me)
		}
		word := "player"
		if len(names) > 1 {
			word = "players"
		}
		head += ". Active " + word + ": " + strings.Join(names, ", ")
	}
	return head + ". " + waiting
}

// waitedOn is a player the table waits on: by is who decides, and playing
// is the player they decide for when they control another (CR 723), else "".
type waitedOn struct{ by, playing string }

func (w waitedOn) text(v *protocol.GameView, me string) string {
	s := "a player"
	if p := seatByID(v, w.by); p != nil {
		s = seatRef(p, me)
	}
	if p := seatByID(v, w.playing); p != nil {
		s += ", playing for " + seatRef(p, me) + ","
	}
	return s
}

// tableWaitsOn is who holds the table up, in seat order, and what for. A
// decision somebody owes comes before priority: until it is made, whoever
// holds priority can do nothing. Empty when nobody owes anything and
// nobody holds priority, which is the engine between two steps.
func tableWaitsOn(v *protocol.GameView) (who []waitedOn, what string) {
	if r := v.OpeningRoll; r != nil {
		if r.Chooser != nil {
			return seatsWaitedOn(v, func(p *protocol.PlayerView) bool { return p.Seat == *r.Chooser }), "to choose who goes first"
		}
		if len(r.Rounds) == 0 {
			return nil, ""
		}
		round := r.Rounds[len(r.Rounds)-1]
		return seatsWaitedOn(v, func(p *protocol.PlayerView) bool {
			return slices.Contains(round.Seats, p.Seat) &&
				!slices.ContainsFunc(round.Rolls, func(d protocol.OpeningRollDieView) bool { return d.Seat == p.Seat })
		}), "to roll for the first turn"
	}
	if who = seatsWaitedOn(v, func(p *protocol.PlayerView) bool { return p.MulliganTurn }); len(who) > 0 {
		return who, "to keep or mulligan"
	}
	if who = choosersWaitedOn(v); len(who) > 0 {
		return who, "to answer a choice"
	}
	who = seatsWaitedOn(v, func(p *protocol.PlayerView) bool { return v.DiscardPending[p.ID] > 0 })
	if len(who) > 0 {
		return played(v, who), "to discard to hand size"
	}
	if who = seatsWaitedOn(v, func(p *protocol.PlayerView) bool { return slices.Contains(v.Turn.BlockPendingSeats, p.Seat) }); len(who) > 0 {
		// Master Warcraft: one player declares everybody's blocks (#4154).
		for _, d := range v.DeclarationControls {
			if d.Blockers {
				who = []waitedOn{{by: d.Declarer}}
			}
		}
		return who, "to finish declaring blockers"
	}
	if h := v.AttackHandoff; h != nil && h.Stage == "" && v.Turn.Step == stepDeclareAttackers {
		return []waitedOn{{by: h.Declarer}}, "to choose the attackers"
	}
	who = seatsWaitedOn(v, func(p *protocol.PlayerView) bool { return p.Seat == v.Turn.PriorityHolder })
	return played(v, who), "to use or pass priority"
}

// choosersWaitedOn is each player who owes a choice, once. While several
// players have triggered abilities to announce, only the one whose turn it
// is to announce holds the table up.
func choosersWaitedOn(v *protocol.GameView) []waitedOn {
	all := map[string]waitedOn{}
	now := map[string]waitedOn{}
	for _, c := range v.PendingChoices {
		owes := c.Chooser
		if c.OnBehalfOf != "" {
			owes = c.OnBehalfOf
		}
		w := waitedOn{by: c.Chooser, playing: c.OnBehalfOf}
		all[owes] = w
		if v.TriggerTurns == nil || !slices.Contains(v.TriggerTurns.Waiting, owes) {
			now[owes] = w
		}
	}
	if len(now) == 0 {
		now = all
	}
	var out []waitedOn
	for i := range v.Seats {
		if w, ok := now[v.Seats[i].ID]; ok {
			out = append(out, w)
		}
	}
	return out
}

// seatsWaitedOn is the seats still in the game that pick keeps.
func seatsWaitedOn(v *protocol.GameView, pick func(*protocol.PlayerView) bool) []waitedOn {
	var out []waitedOn
	for i := range v.Seats {
		if p := &v.Seats[i]; !p.Eliminated && pick(p) {
			out = append(out, waitedOn{by: p.ID})
		}
	}
	return out
}

// played hands each player's decision to whoever controls them for the
// turn or the combat (ADR 0167). A control that lasts one search or one
// resolution gives its controller prompts, not priority, and a prompt
// names its own chooser.
func played(v *protocol.GameView, who []waitedOn) []waitedOn {
	for i, w := range who {
		for _, c := range v.PlayerControls {
			if c.Controlled == w.by && (c.Until == "turn" || c.Until == "combat") {
				who[i] = waitedOn{by: c.Controller, playing: w.by}
			}
		}
	}
	return who
}

// seatRef names a player by name and seat: "you (seat N)", "«name» (seat
// N)", or "seat N" for one with no name. Two seats can share a name.
func seatRef(p *protocol.PlayerView, me string) string {
	if p.ID == me {
		return fmt.Sprintf("you (seat %d)", p.Seat)
	}
	name := p.DisplayName
	if name == "" {
		name = p.Name
	}
	if name == "" {
		return fmt.Sprintf("seat %d", p.Seat)
	}
	return fmt.Sprintf("%s (seat %d)", untrusted(name, maxNameLen), p.Seat)
}
