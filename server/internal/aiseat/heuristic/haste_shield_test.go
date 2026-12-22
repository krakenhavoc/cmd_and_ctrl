package heuristic

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_shield_test.go covers Config.HasteMoveKeepsShield (#7283): a
// haste Equipment's move onto a summoning-sick creature is charged what
// the old host loses.

// TestHasteMoveKeepsTheCommandersShield pins #7283's boards (data28):
// Lightning Greaves on the commander, its only move onto a small
// summoning-sick creature. With the switch the Greaves stay; off, the
// attack alone moves them, as roll-up 33 did.
func TestHasteMoveKeepsTheCommandersShield(t *testing.T) {
	for _, c := range []struct{ id, move string }{
		{"shield-move-9fdf1921-1971-s3", "Lightning Greaves: Equip {0} targeting Zombie"},          // Atraxa, wide 53102 B T10
		{"shield-move-2bfd6638-1663-s1", "Lightning Greaves: Equip {0} targeting Thrummingbird"},   // Yuriko, wide 53106 B T9
		{"shield-move-d958c157-2410-s2", "Lightning Greaves: Equip {0} targeting Orzhov Advokist"}, // Kynaios and Tiro, wide 53108 A T10
	} {
		t.Run(c.id, func(t *testing.T) {
			in := loadStrengthPosition(t, c.id)
			if got := decidedLabel(t, DefaultConfig(), in); got == c.move {
				t.Errorf("on: chose %q, want the Greaves kept on the commander", got)
			}
			off := DefaultConfig()
			off.HasteMoveKeepsShield = false
			if got := decidedLabel(t, off, in); got != c.move {
				t.Errorf("off: chose %q, want roll-up 33's %q", got, c.move)
			}
		})
	}
}

// TestHasteMoveStillGoesToTeval is the guard: Ureni keeps its
// protection from white and black, and Teval's attack is worth more
// than the shroud and haste Ureni loses (judged-c442010a-1551-s2).
func TestHasteMoveStillGoesToTeval(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c442010a-1551-s2")
	if got := decidedLabel(t, DefaultConfig(), in); got != "Lightning Greaves: Equip {0} targeting Teval, Arbiter of Virtue" {
		t.Errorf("chose %q, want the equip onto Teval", got)
	}
}

func TestEquipGrantedKeywords(t *testing.T) {
	for _, c := range []struct {
		label string
		want  []string
	}{
		{"Attached creature has haste and shroud.", []string{"haste", "shroud"}},
		{"Equipped creature has hexproof and haste.", []string{"hexproof", "haste"}},
		{"Equipped creature has flying, first strike, and lifelink.", []string{"flying", "first strike", "lifelink"}},
		{"Equipped creature gets +2/+0.", nil},
	} {
		src := &protocol.CardView{AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: c.label}}}
		if got := equipGrantedKeywords(src); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.label, got, c.want)
		}
	}
}

// TestHostGrantLossTakesOneCopy: a granted keyword comes off once, and
// a host without the granted keywords loses nothing.
func TestHostGrantLossTakesOneCopy(t *testing.T) {
	w := DefaultWeights()
	greaves := &protocol.CardView{AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature has haste and shroud."}}}
	host := &protocol.CardView{TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Abilities: []string{"flying", "haste", "shroud"}}
	if got, want := hostGrantLoss(w, greaves, host), w.Keyword*(keywordTable["haste"]+keywordTable["shroud"]); math.Abs(got-want) > 1e-9 {
		t.Errorf("loss %.3f, want %.3f", got, want)
	}
	bare := &protocol.CardView{TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Abilities: []string{"flying"}}
	if got := hostGrantLoss(w, greaves, bare); got != 0 {
		t.Errorf("a host without the grants loses %.3f", got)
	}
	if !strings.Contains(strings.Join(host.Abilities, ","), "shroud") {
		t.Error("hostGrantLoss changed the host")
	}
}

func TestHasteMoveKeepsShieldIsOnOnlyInDefaultConfig(t *testing.T) {
	if !DefaultConfig().HasteMoveKeepsShield {
		t.Error("DefaultConfig: HasteMoveKeepsShield is off")
	}
	if BaselineConfig().HasteMoveKeepsShield {
		t.Error("BaselineConfig: HasteMoveKeepsShield is on")
	}
}
