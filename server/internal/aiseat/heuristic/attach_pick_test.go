package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_pick_test.go — #7205's judged windows: the attachment's own
// trigger (attach_pick.go), the shield on a commander, a move that adds
// nothing (attach_host.go) and the attacker's own tokens in the kill check
// (self_attack_tokens.go).

func flatAttachHosts() Config {
	c := DefaultConfig()
	c.PriceAttachHosts = false
	return c
}

// TestEmbercleaveGoesOnAurelia is judged37's window (seed 975811, round
// 10): Embercleave's enters trigger, at the bot's beginning of combat, with
// a 14/14 flying Aurelia nothing can block and a 2/1 Thalia.
func TestEmbercleaveGoesOnAurelia(t *testing.T) {
	in := loadStrengthPosition(t, "judged-f00883cd-1647-s0")
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "Aurelia, the Law Above") {
		t.Errorf("on: chose %q, want Aurelia", got)
	}
	if got := decidedLabel(t, flatAttachHosts(), in); !strings.HasSuffix(got, "Thalia, Guardian of Thraben") {
		t.Errorf("off: chose %q, want Thalia as before", got)
	}
}

// embercleaveInCombat is judged37's window moved past the declaration of
// attackers, with only Thalia sent.
func embercleaveInCombat(t *testing.T) aiseat.Input {
	in := loadStrengthPosition(t, "judged-f00883cd-1647-s0")
	in.View.Turn.Step = "declare_attackers"
	seat := in.View.Seats[1].ID
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; strings.HasPrefix(c.Name, "Thalia") {
			c.AttackingTarget, c.Tapped = seat, true
		}
	}
	return in
}

// TestEmbercleaveInCombatGoesOnAnAttacker: cast after attackers, the
// Equipment does nothing this turn on a creature at home, however big.
func TestEmbercleaveInCombatGoesOnAnAttacker(t *testing.T) {
	in := embercleaveInCombat(t)
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "Thalia, Guardian of Thraben") {
		t.Errorf("chose %q, want the attacking Thalia", got)
	}
	// With both attacking, Aurelia again.
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; strings.HasPrefix(c.Name, "Aurelia") {
			c.AttackingTarget = in.View.Seats[1].ID
		}
	}
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "Aurelia, the Law Above") {
		t.Errorf("both attacking: chose %q, want Aurelia", got)
	}
}

// TestBootsGoOnTheCommanderKaust is the position the first cut of #7205
// missed (judged27, judged-19ca84f3-546-s0): Swiftfoot Boots on a 1/1
// Thelonite Hermit cast this turn, for one damage, over the commander.
func TestBootsGoOnTheCommanderKaust(t *testing.T) {
	in := loadStrengthPosition(t, "judged-19ca84f3-546-s0")
	if got := decidedLabel(t, DefaultConfig(), in); got != "Swiftfoot Boots: Equip {1} targeting Kaust, Eyes of the Glade" {
		t.Errorf("chose %q, want the Boots on Kaust", got)
	}
}

// TestGreavesDoNotMoveOntoAHostInBoots is judged27's
// judged-7293f785-2945-s1: Kynaios and Tiro wear Swiftfoot Boots, so
// Lightning Greaves would add only a shroud over their hexproof.
func TestGreavesDoNotMoveOntoAHostInBoots(t *testing.T) {
	const move = "Lightning Greaves: Equip {0} targeting Kynaios and Tiro of Meletis"
	in := loadStrengthPosition(t, "judged-7293f785-2945-s1")
	if got := decidedLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("on: chose %q, want a pass", got)
	}
	if got := decidedLabel(t, flatAttachHosts(), in); got != move {
		t.Errorf("off: chose %q, want %q", got, move)
	}
	// Without the Boots' keywords the move adds something, and is left to
	// the host comparison (equip_move.go).
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; strings.HasPrefix(c.Name, "Kynaios") {
			c.Abilities = nil
		}
	}
	for _, r := range NewWithConfig(DefaultConfig()).Rank(context.Background(), in) {
		if in.Moves[r.Index].Label == move && strings.Contains(r.Reason, "already has what it gives") {
			t.Errorf("without the Boots the move is still priced %q", r.Reason)
		}
	}
}

// animistWindow is judged27's judged-14dde8be-1593-s0 (seed 285308, round
// 10) with Ainok Strike Leader's trigger declared as the catalog declares
// it now. The frozen view predates the declaration, so the suite position
// itself stays a known miss.
func animistWindow(t *testing.T) aiseat.Input {
	in := loadStrengthPosition(t, "judged-14dde8be-1593-s0")
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Ainok Strike Leader" {
			continue
		}
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; r.Kind == "triggered" {
				r.Purpose = &protocol.PurposeView{Fires: "self_attacks", Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, PerOpponent: true}
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no Ainok Strike Leader trigger in the window")
	}
	return in
}

// TestSwordOfTheAnimistMakesTheKill: attackers of 3, 3, 2, 1 and the
// Strike Leader's Goblin into two blockers at 5 life. +1/+1 on the 2 or the
// 1 puts exactly 5 through; on a 3, only 4; on the summoning-sick Phoenix,
// nothing.
func TestSwordOfTheAnimistMakesTheKill(t *testing.T) {
	const sword = "Sword of the Animist: Equip {2} targeting "
	in := animistWindow(t)
	if got := decidedLabel(t, DefaultConfig(), in); got != sword+"Serene Sleuth" && got != sword+"Phyrexian Germ" {
		t.Errorf("on: chose %q, want the Sword on the Sleuth or the Germ", got)
	}
	for name, off := range map[string]func(*Config){
		"PriceAttachHosts":       func(c *Config) { c.PriceAttachHosts = false },
		"SelfAttackTokensInKill": func(c *Config) { c.SelfAttackTokensInKill = false },
	} {
		cfg := DefaultConfig()
		off(&cfg)
		if got := decidedLabel(t, cfg, in); got != sword+"Ashcloud Phoenix" {
			t.Errorf("%s off: chose %q, want the Sword on the Phoenix", name, got)
		}
	}
}

// TestSelfAttackTokensCountOnlyWithTheirSource: the Goblin joins the swing
// only when the Strike Leader is in it, and once its token is on the
// battlefield it is not counted twice.
func TestSelfAttackTokensCountOnlyWithTheirSource(t *testing.T) {
	leader := protocol.CardView{InstanceID: "leader", Controller: "me", TypeLine: "Creature — Dog Warrior", Power: 3, Toughness: 3,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", CreatureTokens: 1, PerOpponent: true}}}}
	bear := protocol.CardView{InstanceID: "bear", Controller: "me", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	token := protocol.CardView{InstanceID: "goblin", Controller: "me", TypeLine: "Token Creature — Goblin", IsToken: true, Power: 1, Toughness: 1, AttackingTarget: "opp"}
	view := &protocol.GameView{}
	st := &state{me: "me", view: view}
	if n := len(st.selfAttackTokens("opp", []*protocol.CardView{&bear})); n != 0 {
		t.Errorf("without its source the swing has %d tokens, want 0", n)
	}
	if n := len(st.selfAttackTokens("opp", []*protocol.CardView{&bear, &leader})); n != 1 {
		t.Errorf("with its source the swing has %d tokens, want 1", n)
	}
	sent := leader
	sent.AttackingTarget = "opp"
	if n := len(st.selfAttackTokens("opp", []*protocol.CardView{&sent})); n != 1 {
		t.Errorf("sent, its token still to come: %d tokens, want 1", n)
	}
	view.Battlefield.Cards = []protocol.CardView{token}
	if n := len(st.selfAttackTokens("opp", []*protocol.CardView{&sent})); n != 0 {
		t.Errorf("sent, its token attacking: %d more tokens, want 0", n)
	}
}
