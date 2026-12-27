package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8501 at a Two-Headed Giant table (CR 805.10d): the attackers that
// draw a blocker are the whole team's, at either player of the defending
// team, as declaredAgainst counts them. A flier the ground blocker can't
// stop draws nothing.
func TestTheTeamsDeclaredAttackersDrawBlocks(t *testing.T) {
	in := teamTurnInput(0, 0, "declare_attackers", nil)
	s := in.View.Seats
	at := func(ctrl, target int, kw ...string) protocol.CardView {
		c := protocol.CardView{
			InstanceID: uuid.NewString(), Controller: s[ctrl].ID, Owner: s[ctrl].ID, TypeLine: "Creature — Bear",
			Power: 2, Toughness: 2, Abilities: kw,
		}
		if target >= 0 {
			c.AttackingTarget, c.Tapped = s[target].ID, true
		}
		return c
	}
	in.View.Battlefield.Cards = []protocol.CardView{
		at(0, -1),          // the attacker being priced
		at(0, 2),           // the bot's
		at(1, 3),           // the teammate's, at the other defender
		at(1, 2, "flying"), // the teammate's flier
		at(2, -1),          // the blocker
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	bf := st.view.Battlefield.Cards
	got := blockableDeclared(st, s[2].ID, &bf[0], []*protocol.CardView{&bf[4]}, true)
	if len(got) != 2 || got[0] != &bf[1] || got[1] != &bf[2] {
		t.Errorf("%d declared attackers draw the blocker, want the bot's and its teammate's ground creatures", len(got))
	}
}
