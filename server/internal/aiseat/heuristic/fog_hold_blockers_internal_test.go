package heuristic

import "testing"

// fog_hold_blockers_internal_test.go pins #8274's
// Config.FogHoldSkipsAttackers on data94's seed 9494300, round 10
// (replayed on roll-up 102, seq 1520): at 11 life, with Commander's Sphere
// out and Riot Control's {2}{W} open, heuristic1 has 17 power on the
// table. The bot's three creatures can all attack this turn, so none of
// them is a blocker the hold expects home: the reach is the full 17 and
// the fog's mana is kept. Off, attackReach halved the non-evasive power
// for them and the bot tapped out for Ms. Bumbleflower.
func TestAFogHoldDoesNotCountWouldBeAttackersAsBlockers(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4b5ac5e0-1520-s0")
	if got := spareRockChose(t, in, DefaultConfig()); got != "Pass priority" {
		t.Errorf("chose %q, want Riot Control's mana kept", got)
	}
	off := DefaultConfig()
	off.FogHoldSkipsAttackers = false
	if got := spareRockChose(t, in, off); got != "Cast Ms. Bumbleflower from the command zone" {
		t.Errorf("switch off: chose %q, want the old Bumbleflower", got)
	}
}

// The guards: a creature with vigilance, or one that can't attack this
// turn, is still a blocker that stays home, and after combat every
// creature counts again.
func TestAFogHoldCountsBlockersThatStayHome(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4b5ac5e0-1520-s0")
	st := &state{view: &in.View, me: in.Seat.String(), myTurn: true, step: "precombat_main"}
	if n := st.homeBlockers(); n != 0 {
		t.Fatalf("precombat: %d blockers home, want 0 (all three can attack)", n)
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Kalonian Hydra" {
			c.Abilities = append(c.Abilities, "Vigilance")
		}
		if c.Name == "Exemplar of Light" {
			c.SummoningSick = true
		}
	}
	if n := st.homeBlockers(); n != 2 {
		t.Errorf("with vigilance and summoning sickness: %d blockers home, want 2", n)
	}
	st.step = "postcombat_main"
	if n := st.homeBlockers(); n != 3 {
		t.Errorf("after combat: %d blockers home, want 3", n)
	}
}
