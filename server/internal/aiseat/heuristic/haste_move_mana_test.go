package heuristic

import "testing"

// haste_move_mana_test.go covers Config.HasteMovePaysMana (#7283): a
// haste Equipment's move onto a summoning-sick creature is charged the
// mana its equip costs, and pins data28's two boards that were not
// captured at the time (curated 52210 A and 3-seat 56110 A), replayed
// from their seeds on develop.

const bootsToThopter = "Swiftfoot Boots: Equip {1} targeting Thopter"

// TestBootsStayOnGrumgullyForAThopter is curated 52210 A. Turn 5 is the
// issue's window; on turn 6 the same move came up again and develop took
// it in the game. Off, the {1} is free and the Boots move.
func TestBootsStayOnGrumgullyForAThopter(t *testing.T) {
	for _, id := range []string{"shield-move-82b70ecd-887-s2", "shield-move-82b70ecd-1115-s2"} {
		t.Run(id, func(t *testing.T) {
			in := loadStrengthPosition(t, id)
			if got := decidedLabel(t, DefaultConfig(), in); got != "Pass priority" {
				t.Errorf("on: chose %q, want the Boots kept on Grumgully", got)
			}
			off := DefaultConfig()
			off.HasteMovePaysMana = false
			if got := decidedLabel(t, off, in); got != bootsToThopter {
				t.Errorf("off: chose %q, want %q", got, bootsToThopter)
			}
		})
	}
}

// TestAFreeEquipStillMovesToTheThopter is the guard: the turn-6 board
// with an equip that costs no mana. Two damage in the air outweighs
// hexproof on a 3/3 that is not the commander, so the move is still made.
func TestAFreeEquipStillMovesToTheThopter(t *testing.T) {
	in := loadStrengthPosition(t, "shield-move-82b70ecd-1115-s2")
	free := 0
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Swiftfoot Boots" {
			continue
		}
		for j := range c.ActivatedAbilities {
			if c.ActivatedAbilities[j].Equip {
				c.ActivatedAbilities[j].ManaCost = "{0}"
				c.ActivatedAbilities[j].ChargedManaCost = nil
				free++
			}
		}
	}
	if free == 0 {
		t.Fatal("no equip row found on Swiftfoot Boots")
	}
	if got := decidedLabel(t, DefaultConfig(), in); got != bootsToThopter {
		t.Errorf("chose %q, want the free equip onto the Thopter", got)
	}
}

// TestGreavesStayOnOjutai is 3-seat 56110 A, turn 6. Ojutai is the bot's
// commander, and #7207's planner rule already keeps the Greaves there;
// the move came from pricing Archmage Emeritus' attack alone.
func TestGreavesStayOnOjutai(t *testing.T) {
	const move = "Lightning Greaves: Equip {0} targeting Archmage Emeritus"
	in := loadStrengthPosition(t, "shield-move-b0377e37-563-s0")
	if got := decidedLabel(t, DefaultConfig(), in); got == move {
		t.Errorf("chose %q, want the Greaves kept on Ojutai", got)
	}
	off := DefaultConfig()
	off.MoveHasteByPlan = false
	if got := decidedLabel(t, off, in); got != move {
		t.Errorf("MoveHasteByPlan off: chose %q, want %q", got, move)
	}
}
