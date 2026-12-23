package heuristic

import "testing"

// haste_commander_test.go covers Config.HasteMoveGuardsCommander
// (#7283): a haste Equipment's move off the bot's commander is charged
// the shield the commander loses at commanderShieldShare of its worth.

// TestGreavesStayOnTheCommanderForAOnePowerAttack pins data28's boards
// where the planner rule (#7207) still moved Lightning Greaves off the
// commander for a one-power attacker: Yuriko for Thrummingbird (wide
// 53106 B, turn 9) and Kynaios and Tiro for Orzhov Advokist (wide 53108
// A, turn 10). With the switch the Greaves stay; off, they move.
func TestGreavesStayOnTheCommanderForAOnePowerAttack(t *testing.T) {
	for _, c := range []struct{ id, move string }{
		{"shield-move-2bfd6638-1663-s1", "Lightning Greaves: Equip {0} targeting Thrummingbird"},
		{"shield-move-d958c157-2410-s2", "Lightning Greaves: Equip {0} targeting Orzhov Advokist"},
	} {
		t.Run(c.id, func(t *testing.T) {
			in := loadStrengthPosition(t, c.id)
			if got := decidedLabel(t, DefaultConfig(), in); got == c.move {
				t.Errorf("on: chose %q, want the Greaves kept on the commander", got)
			}
			off := DefaultConfig()
			off.HasteMoveGuardsCommander = false
			if got := decidedLabel(t, off, in); got != c.move {
				t.Errorf("off: chose %q, want %q", got, c.move)
			}
		})
	}
}

// TestGreavesStayOnAtraxa is data28's third commander board (wide 53102
// B, turn 10): the planner rule already keeps the Greaves on Atraxa
// rather than give a 2/2 Zombie token its attack, and still does.
func TestGreavesStayOnAtraxa(t *testing.T) {
	in := loadStrengthPosition(t, "shield-move-9fdf1921-1971-s3")
	if got := decidedLabel(t, DefaultConfig(), in); got == "Lightning Greaves: Equip {0} targeting Zombie" {
		t.Errorf("chose %q, want the Greaves kept on Atraxa", got)
	}
}

// TestGreavesStillLeaveANonCommanderForTeval is the guard: Ureni is not
// the commander, so its shield keeps the flat share, and Greaves still
// move to Teval (judged-c442010a-1551-s2, #7150).
func TestGreavesStillLeaveANonCommanderForTeval(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c442010a-1551-s2")
	if got := decidedLabel(t, DefaultConfig(), in); got != "Lightning Greaves: Equip {0} targeting Teval, Arbiter of Virtue" {
		t.Errorf("chose %q, want the equip onto Teval", got)
	}
}
