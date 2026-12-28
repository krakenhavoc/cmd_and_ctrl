package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_payoff_tokens_internal_test.go is #9480 (trig124),
// Config.DeathPayoffTokensOnly (death_payoff_tokens.go): a death_payoff row
// declared death_payoff_tokens_only (Nadier's Nightblade) is counted for a
// token's death alone.

func noTokenOnlyPayoffs() Config {
	c := DefaultConfig()
	c.DeathPayoffTokensOnly = false
	return c
}

// tokenOnlyWindow is judged112's Carrion Feeder window (Teysa Karlov,
// Blood Artist, three 1/1 flying Spirit tokens, Carrion Feeder) with Blood
// Artist's row read as a token-only one, as Nadier's Nightblade's is.
func tokenOnlyWindow(t *testing.T, p *Policy) (st *state, payoff, spirit, feeder, teysa *protocol.CardView) {
	t.Helper()
	in := loadTestdataInput(t, "testdata/judged112-feeder-artist-spirits.json.gz")
	st = p.newState(in)
	for _, c := range st.bf {
		if c.Controller != st.me {
			continue
		}
		switch c.Name {
		case "Blood Artist":
			payoff = c
		case "Spirit":
			spirit = c
		case "Carrion Feeder":
			feeder = c
		case "Teysa Karlov":
			teysa = c
		}
	}
	if payoff == nil || spirit == nil || feeder == nil || teysa == nil {
		t.Fatal("the window lacks a card the test reads")
	}
	rows := 0
	payoff.AbilityRows = append([]protocol.AbilityRowView(nil), payoff.AbilityRows...)
	for i := range payoff.AbilityRows {
		r := &payoff.AbilityRows[i]
		if r.Purpose != nil && r.Purpose.DeathPayoff {
			pp := *r.Purpose
			pp.DeathPayoffTokensOnly = true
			r.Purpose = &pp
			rows++
		}
	}
	if rows != 1 {
		t.Fatalf("Blood Artist has %d death_payoff rows, want 1", rows)
	}
	return st, payoff, spirit, feeder, teysa
}

// The sacrifice cost and an edict's credit count the row for a token's
// death and not for Carrion Feeder's; off, for both.
func TestATokenOnlyPayoffCountsATokensDeathAlone9480(t *testing.T) {
	p := New()
	st, _, spirit, feeder, _ := tokenOnlyWindow(t, p)
	if got := st.deathPayoffRowsOn(nil, spirit); got != 1 {
		t.Errorf("a Spirit's death pays %d rows, want 1", got)
	}
	if got := st.deathPayoffRowsOn(nil, feeder); got != 0 {
		t.Errorf("Carrion Feeder's death pays %d rows, want 0", got)
	}
	if got, want := p.sacrificePickPayoffs(st, []string{feeder.InstanceID}), 0.0; got != want {
		t.Errorf("an edict's pick of Carrion Feeder is credited %.2f, want %.2f", got, want)
	}
	if got, want := p.sacrificePickPayoffs(st, []string{spirit.InstanceID}), p.cfg.DeathPayoff; got != want {
		t.Errorf("an edict's pick of a Spirit is credited %.2f, want %.2f", got, want)
	}
	off := NewWithConfig(noTokenOnlyPayoffs())
	stOff, _, _, feederOff, _ := tokenOnlyWindow(t, off)
	if got := stOff.deathPayoffRowsOn(nil, feederOff); got != 1 {
		t.Errorf("switch off: Carrion Feeder's death pays %d rows, want 1", got)
	}
}

// A kept token-only payoff drains for the tokens that stay: with the three
// Spirits it is charged as before, with none of them nothing.
func TestAKeptTokenOnlyPayoffDrainsForTheTokens9480(t *testing.T) {
	p := New()
	st, payoff, _, _, _ := tokenOnlyWindow(t, p)
	ids := []string{payoff.InstanceID}
	if got, want := p.keptPayoffCost(st, payoff, ids), p.cfg.DeathPayoff*2*outletFodderCap; got != want {
		t.Errorf("beside three Spirits and Teysa: %.2f, want %.2f", got, want)
	}
	for id, c := range st.bf {
		if c.Name == "Spirit" {
			delete(st.bf, id)
		}
	}
	if got := p.keptPayoffCost(st, payoff, ids); got != 0 {
		t.Errorf("beside no token, a sacrifice charges %.2f, want 0", got)
	}
	if got := p.edictPayoffCost(st, payoff, ids); got != 0 {
		t.Errorf("beside no token, an edict charges %.2f, want 0", got)
	}
	off := NewWithConfig(noTokenOnlyPayoffs())
	stOff, payoffOff, _, _, _ := tokenOnlyWindow(t, off)
	for id, c := range stOff.bf {
		if c.Name == "Spirit" {
			delete(stOff.bf, id)
		}
	}
	if got := off.keptPayoffCost(stOff, payoffOff, ids); got == 0 {
		t.Error("switch off: beside no token, a sacrifice charges nothing; the test no longer shows the difference")
	}
}

// The death count: a token-only row drains for a token's death and the
// tokens a death makes, not for a nontoken's.
func TestTheDeathCountSeesTokensAlone9480(t *testing.T) {
	bodies := []drainBody{
		{id: "nightblade", creature: true, rows: []drainRow{{each: 1, tokensOnly: true}}},
		{id: "strider", creature: true},
		{id: "spirit", creature: true, token: true},
	}
	if each, _ := drainOut(bodies); each != 1 {
		t.Errorf("three deaths, one a token's, drain %d each, want 1", each)
	}
	bodies[0].rows[0].tokensOnly = false
	if each, _ := drainOut(bodies); each != 3 {
		t.Errorf("an every-death row drains %d each, want 3", each)
	}
}

// What an opponent's token-only drain takes when the bot kills its
// creature: nothing for a nontoken, the drain for a token.
func TestAKillOfANontokenDoesNotSetOffATokenOnlyDrain9480(t *testing.T) {
	opp, me := "o", "me"
	nightblade := protocol.CardView{InstanceID: "nb", Name: "Nadier's Nightblade", Controller: opp, TypeLine: "Creature",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffTokensOnly: true, LoseLifeEachOpponent: 1, LifeGain: 1}}}}
	strider := protocol.CardView{InstanceID: "ws", Name: "Woe Strider", Controller: opp, TypeLine: "Creature"}
	goat := protocol.CardView{InstanceID: "goat", Name: "Goat", Controller: opp, TypeLine: "Creature", IsToken: true}
	for _, on := range []bool{true, false} {
		st := &state{me: me, tokenOnlyPayoffs: on, view: &protocol.GameView{}}
		st.view.Battlefield.Cards = []protocol.CardView{nightblade, strider, goat}
		want := 0
		if !on {
			want = 1
		}
		if got := st.killDrainLoss(&st.view.Battlefield.Cards[1], true); got != want {
			t.Errorf("switch %v: killing Woe Strider loses %d, want %d", on, got, want)
		}
		if got := st.killDrainLoss(&st.view.Battlefield.Cards[2], true); got != 1 {
			t.Errorf("switch %v: killing the Goat loses %d, want 1", on, got)
		}
	}
}

func TestDeathPayoffTokensOnlyDefaults9480(t *testing.T) {
	if BaselineConfig().DeathPayoffTokensOnly {
		t.Error("BaselineConfig has DeathPayoffTokensOnly on")
	}
	if !DefaultConfig().DeathPayoffTokensOnly {
		t.Error("DefaultConfig has DeathPayoffTokensOnly off")
	}
}
