package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Hellrider pings once per declared attacker, a token put onto the
// battlefield attacking fires nothing, and a Hellrider the stack already
// kills pings nothing.
func TestAttackPingsPerDeclaredAttacker(t *testing.T) {
	hell := protocol.CardView{InstanceID: "h", Name: "Hellrider", Controller: "me", TypeLine: "Creature — Devil", Power: 3, Toughness: 3, Colors: []string{"R"},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "creature_attacks", DamageDefender: 1}}}}
	gob := &protocol.CardView{InstanceID: "g", Controller: "me", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1}
	tok := &protocol.CardView{InstanceID: "attack-token:x:0:0", Controller: "me", TypeLine: "Token Creature", Power: 1, Toughness: 1}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{hell, *gob}}}
	st := &state{me: "me", myTurn: true, attackPings: true, step: "precombat_main", view: v,
		bf: map[string]*protocol.CardView{"h": &v.Battlefield.Cards[0], "g": &v.Battlefield.Cards[1]}, stack: map[string]*protocol.CardView{}}
	if got := attackPings(st, []*protocol.CardView{gob, tok}, nil); got != 1 {
		t.Errorf("a Goblin and an attacking token: %d pings, want 1 (Hellrider at home still pings)", got)
	}
	if got := attackPings(st, []*protocol.CardView{&v.Battlefield.Cards[0], gob}, nil); got != 2 {
		t.Errorf("Hellrider and a Goblin: %d pings, want 2", got)
	}
	torbran := protocol.CardView{InstanceID: "t", Controller: "me", TypeLine: "Creature", Colors: []string{"R"},
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "R"}}}
	st.damageAmps = true
	v.Battlefield.Cards = append(v.Battlefield.Cards, torbran)
	if got := attackPings(st, []*protocol.CardView{gob}, nil); got != 3 {
		t.Errorf("with Torbran: %d, want 3 for one attacker", got)
	}
	v.Battlefield.Cards = v.Battlefield.Cards[:2]

	// Another seat's 4 damage at Hellrider is on the stack.
	bolt := protocol.CardView{InstanceID: "b", Name: "Bolt", Controller: "them", TypeLine: "Instant",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 4}}}}
	v.Stack = protocol.ZoneView{Cards: []protocol.CardView{bolt}}
	v.StackItems = []protocol.StackItemView{{ID: "i", Kind: "spell", Controller: "them", SourceCardID: "b", Targets: []protocol.TargetRefView{{Kind: "card", ID: "h"}}}}
	st.stack["b"] = &v.Stack.Cards[0]
	if got := attackPings(st, []*protocol.CardView{gob}, nil); got != 0 {
		t.Errorf("Hellrider is doomed on the stack: %d pings, want 0", got)
	}
	st.attackPings = false
	v.Stack, v.StackItems = protocol.ZoneView{}, nil
	if got := attackPings(st, []*protocol.CardView{gob}, nil); got != 0 {
		t.Errorf("knob off: %d pings, want 0", got)
	}
}
