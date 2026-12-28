package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// warhammer is a loose Loxodon Warhammer: +3/+0, trample and lifelink,
// equip {3}, attached to host ("" for none).
func warhammer(host string) protocol.CardView {
	e := protocol.CardView{InstanceID: "hammer", Name: "Loxodon Warhammer", TypeLine: "Artifact — Equipment",
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "static", Label: "Equipped creature gets +3/+0."},
			{Kind: "static", Label: "Equipped creature has trample and lifelink."},
		},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Label: "Equip {3}", ManaCost: "{3}", Equip: true}}}
	if host != "" {
		e.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: host}
	}
	return e
}

// look18's seed 1018206, turn 11: Aurelia (4/4, flying, unblockable under
// Whispersilk Cloak) beside a loose Warhammer and six lands swings for 7.
func TestEquippedGrownAurelia(t *testing.T) {
	aurelia := protocol.CardView{InstanceID: "aurelia", TypeLine: "Legendary Creature — Angel", Power: 4, Toughness: 4,
		Abilities: []string{"flying"}, Restrictions: []string{"cant_be_blocked"}}
	bear := protocol.CardView{InstanceID: "bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	cases := []struct {
		name   string
		active int
		cards  []protocol.CardView
		gone   map[string]bool
		off    bool
		want   int // aurelia's power after
	}{
		{"six lands equip it", 0, append([]protocol.CardView{aurelia, bear, warhammer("")}, growthMana(6, false)...), nil, false, 7},
		{"switch off", 0, append([]protocol.CardView{aurelia, bear, warhammer("")}, growthMana(6, false)...), nil, true, 4},
		{"two lands don't", 0, append([]protocol.CardView{aurelia, bear, warhammer("")}, growthMana(2, false)...), nil, false, 4},
		{"tapped lands untap for their turn", 0, append([]protocol.CardView{aurelia, bear, warhammer("")}, growthMana(6, true)...), nil, false, 7},
		{"on their own turn tapped lands are spent", 1, append([]protocol.CardView{aurelia, bear, warhammer("")}, growthMana(6, true)...), nil, false, 4},
		{"already on Aurelia, it is in her power", 0, append([]protocol.CardView{aurelia, bear, warhammer("aurelia")}, growthMana(6, false)...), nil, false, 4},
		{"on a host that is gone it moves", 0, append([]protocol.CardView{aurelia, bear, warhammer("bear")}, growthMana(6, false)...), map[string]bool{"bear": true}, false, 7},
		{"a gone Equipment is not there", 0, append([]protocol.CardView{aurelia, bear, warhammer("")}, growthMana(6, false)...), map[string]bool{"hammer": true}, false, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := growthState(tc.active, tc.cards...)
			st.crackEquips = !tc.off
			theirs := []*protocol.CardView{st.bf["aurelia"]}
			if !tc.gone["bear"] {
				theirs = append(theirs, st.bf["bear"])
			}
			var gone []map[string]bool
			if tc.gone != nil {
				gone = append(gone, tc.gone)
			}
			out := st.equippedGrown("opp", theirs, gone...)
			if out[0].Power != tc.want {
				t.Fatalf("Aurelia's power %d, want %d", out[0].Power, tc.want)
			}
			if tc.want == 7 && (!hasKeyword(out[0], "trample") || !hasKeyword(out[0], "lifelink")) {
				t.Fatalf("the grant's keywords did not go with it: %v", out[0].Abilities)
			}
			if st.bf["aurelia"].Power != 4 {
				t.Fatal("the view was changed")
			}
		})
	}
}

// The grant goes on the hardest attacker to block, then the biggest.
func TestBestEquipHost(t *testing.T) {
	big := &protocol.CardView{InstanceID: "big", Power: 6}
	flier := &protocol.CardView{InstanceID: "flier", Power: 2, Abilities: []string{"flying"}}
	unbl := &protocol.CardView{InstanceID: "unbl", Power: 1, Restrictions: []string{"cant_be_blocked"}}
	if got := bestEquipHost([]*protocol.CardView{big, flier}); got != 1 {
		t.Fatalf("got %d, want the flier", got)
	}
	if got := bestEquipHost([]*protocol.CardView{big, flier, unbl}); got != 2 {
		t.Fatalf("got %d, want the unblockable one", got)
	}
	if got := bestEquipHost([]*protocol.CardView{{Power: 2}, big}); got != 1 {
		t.Fatalf("got %d, want the biggest", got)
	}
}
