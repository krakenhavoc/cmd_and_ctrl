package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #10156: what an own-turn animation reaches, and the counted damage of
// an attack trigger.
func TestOwnTurnAnimatedReach(t *testing.T) {
	bello := protocol.CardView{InstanceID: "bello", TypeLine: "Legendary Creature — Raccoon Bard", Power: 3, Toughness: 3,
		Purpose: &protocol.PurposeView{OwnTurnAnimates: &protocol.OwnTurnAnimationView{MinManaValue: 4, Power: 4, Toughness: 4, Keywords: []string{"haste"}}}}
	cards := []protocol.CardView{bello,
		{InstanceID: "rock", TypeLine: "Artifact", ManaCost: "{4}"},
		{InstanceID: "cheap", TypeLine: "Artifact", ManaCost: "{3}"},
		{InstanceID: "sword", TypeLine: "Artifact — Equipment", ManaCost: "{5}"},
		{InstanceID: "aura", TypeLine: "Enchantment — Aura", ManaCost: "{4}"},
		{InstanceID: "ench", TypeLine: "Enchantment", ManaCost: "{2}{G}{G}"},
		{InstanceID: "vehicle", TypeLine: "Artifact — Vehicle", ManaCost: "{7}", Power: 7, Toughness: 7},
		{InstanceID: "mine", Controller: "me", TypeLine: "Artifact", ManaCost: "{6}"},
	}
	st := growthState(0, cards...)
	theirs := []*protocol.CardView{st.bf["bello"]}
	out := st.ownTurnAnimated("opp", theirs)
	got := map[string]*protocol.CardView{}
	for _, c := range out[1:] {
		got[c.InstanceID] = c
	}
	for _, id := range []string{"rock", "ench", "vehicle"} {
		c := got[id]
		if c == nil || !isCreature(c) || !hasKeyword(c, "haste") {
			t.Errorf("%s: %+v, want a hasty creature", id, c)
		}
	}
	if c := got["rock"]; c != nil && (c.Power != 4 || c.Toughness != 4) {
		t.Errorf("rock is %d/%d, want 4/4", c.Power, c.Toughness)
	}
	if c := got["vehicle"]; c != nil && c.Power != 7 {
		t.Errorf("the pumped Vehicle is %d power, want its 7", c.Power)
	}
	if len(got) != 3 {
		t.Errorf("animated %d permanents, want 3 (not the cheap one, the Equipment, the Aura or the bot's own)", len(got))
	}
	if isCreature(st.bf["rock"]) {
		t.Errorf("the view's rock was changed")
	}
	if out := st.ownTurnAnimated("opp", theirs, map[string]bool{"bello": true}); len(out) != 1 {
		t.Errorf("Bello gone still animated %d", len(out)-1)
	}
	st.crackOwnTurn = false
	if out := st.ownTurnAnimated("opp", theirs); len(out) != 1 {
		t.Errorf("with CrackBackOwnTurn off it animated %d", len(out)-1)
	}
	st.crackOwnTurn, st.crackGrowth = true, false
	if out := st.ownTurnAnimated("opp", theirs); len(out) != 1 {
		t.Errorf("with CrackBackTeamGrowth off it animated %d", len(out)-1)
	}
}

func TestAttackTriggerCrackCountsTheRowsOwnTokens(t *testing.T) {
	sphere := protocol.CardView{InstanceID: "sphere", TypeLine: "Artifact Creature — Vehicle", Power: 6, Toughness: 6,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", CreatureTokens: 3, DamageAnyTargetPerType: "hamster"}}}}
	h := func(id string) protocol.CardView {
		return protocol.CardView{InstanceID: id, TypeLine: "Token Creature — Hamster", Power: 1, Toughness: 1}
	}
	st := growthState(0, sphere, h("h1"), h("h2"))
	if got := st.attackTriggerCrack([]*protocol.CardView{st.bf["sphere"]}); got != 5 {
		t.Errorf("X = %d, want 2 Hamsters + 3 made = 5", got)
	}
	if got := st.attackTriggerCrack([]*protocol.CardView{st.bf["sphere"]}, map[string]bool{"h1": true}); got != 4 {
		t.Errorf("with one Hamster gone X = %d, want 4", got)
	}
	if got := st.attackTriggerCrack([]*protocol.CardView{st.bf["h1"]}); got != 0 {
		t.Errorf("a Hamster's attack dealt %d", got)
	}
}
