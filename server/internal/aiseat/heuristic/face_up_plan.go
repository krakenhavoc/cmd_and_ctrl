package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// face_up_plan.go is #10088: a turn-face-up paid in mana waits while the
// bot's own spell is on the stack, when paying it now would leave the
// turn plan's next member unpayable.
//
// The plan casts its first member and keeps sources for the next one.
// The window after has that member on the stack, and there the flip (a
// special action the bot may take whenever it has priority, CR 116.2b,
// 702.37e) was priced as it is anywhere and paid from the kept sources.
// In seed 11010801, T10, heuristic0 cast Hydra Omnivore for the plan
// Hydra → Deathmist Raptor → Glitch Interpreter (+17.37); with Hydra on
// the stack it turned Temur War Shaman up for {2}{G}{G} (+4.35) from the
// four sources kept for Raptor, and when the stack was empty again
// neither Raptor nor Glitch could be cast.
//
// Priority comes back once the bot's own item resolves (CR 117.3b), in
// the same main phase with the same flip on offer, and there the flip is
// weighed against the plan's casts for the same mana. So waiting costs
// nothing. The flip waits (waitsForMain's hold) when:
//
//   - it is the bot's own turn, and every item on the stack is the bot's
//     own, with no opponent's item threatening its permanents to answer;
//   - the flip is paid in mana alone (faceUpManaCost);
//   - the plan remembered for this phase (tax.go's planTail, with
//     Config.PlanWeighTaxes) has a next member that the open mana pays
//     now and that the flip's mana would leave unpayable
//     (planMemberStrandedBy, the test an opponent's tax gets).
//
// It rides on Config.FaceUpWaitsForMain until the lane that holds
// config_* adds its own switch (#10088).

// faceUpPlanOn is the switch faceUpStrandsPlan reads.
func (p *Policy) faceUpPlanOn() bool { return p.cfg.FaceUpWaitsForMain }

// faceUpStrandsPlan reports whether the turn-face-up m waits for the bot's
// own stack to resolve, because its mana is the plan's next member's (see
// the file comment).
func (p *Policy) faceUpStrandsPlan(st *state, m legal.Move) bool {
	if !p.faceUpPlanOn() || !st.myTurn || st.view == nil || !st.stackAllMine() {
		return false
	}
	cost, x, ok := faceUpManaCost(m)
	if !ok || manaValue(cost, x) == 0 {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		if _, threatened := st.threatsTo(c, p.cfg.RemovalConfidence); threatened {
			return false
		}
	}
	return p.planMemberStrandedBy(st, parseManaCost(cost, x)) != nil
}
