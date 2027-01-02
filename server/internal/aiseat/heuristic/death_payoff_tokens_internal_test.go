package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_payoff_tokens_internal_test.go is #9480 (death_payoff_tokens.go):
// the per-death payoff count leaves a token-only row out of a nontoken's
// death, in the sacrifice cost and an edict's pick credit.
func TestATokenOnlyPayoffCountsATokensDeathAlone9480(t *testing.T) {
	me := "me"
	blade := protocol.CardView{InstanceID: "nb", Name: "Nadier's Nightblade", Controller: me, TypeLine: "Creature — Elf Warrior",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffTokensOnly: true, TokenDeathLoseLifeEachOpponent: 1}}}}
	artist := protocol.CardView{InstanceID: "ba", Name: "Blood Artist", Controller: me, TypeLine: "Creature — Vampire",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1}}}}
	strider := protocol.CardView{InstanceID: "ws", Name: "Woe Strider", Controller: me, TypeLine: "Creature — Horror"}
	goat := protocol.CardView{InstanceID: "goat", Name: "Goat", Controller: me, TypeLine: "Token Creature — Goat", IsToken: true}
	p := New()
	st := &state{me: me, bf: map[string]*protocol.CardView{}}
	for _, c := range []*protocol.CardView{&blade, &artist, &strider, &goat} {
		st.bf[c.InstanceID] = c
	}
	if got := st.deathPayoffRowsFor([]string{"ws"}, &strider); got != 1 {
		t.Errorf("Woe Strider's death pays %d rows, want 1 (Blood Artist alone)", got)
	}
	if got := st.deathPayoffRowsFor([]string{"goat"}, &goat); got != 2 {
		t.Errorf("the Goat's death pays %d rows, want 2", got)
	}
	if got, want := p.sacrificePickPayoffs(st, []string{"ws"}), p.cfg.DeathPayoff; got != want {
		t.Errorf("an edict's pick of Woe Strider is credited %.2f, want %.2f", got, want)
	}
	if got, want := p.sacrificePickPayoffs(st, []string{"goat"}), 2*p.cfg.DeathPayoff; got != want {
		t.Errorf("an edict's pick of the Goat is credited %.2f, want %.2f", got, want)
	}
	// The unmarked row (the wire before #9480) is counted for both.
	blade.AbilityRows[0].Purpose.DeathPayoffTokensOnly = false
	if got := st.deathPayoffRowsFor([]string{"ws"}, &strider); got != 2 {
		t.Errorf("unmarked: Woe Strider's death pays %d rows, want 2", got)
	}
}
