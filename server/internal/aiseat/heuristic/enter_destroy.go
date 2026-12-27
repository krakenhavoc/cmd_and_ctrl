package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_destroy.go is Config.PriceEnterDestroys (#7716): a permanent whose
// enters trigger destroys a target artifact or enchantment is priced with
// that removal.
//
// With 7 lands the bot cast Secret Arcade and a Talisman, which do almost
// nothing on an empty board, over Loran of the Third Path, whose enters
// trigger would have destroyed an opponent's Arcane Bombardment
// (judged-5707d650-1445-s3). The cast was priced by Loran's body and its
// tap row; the trigger was not read. The card now declares
// `enters_destroys` with the types its one target may be, and the
// trigger is priced as a removal spell's pick on the best opposing
// permanent of those types (targetsValue), as enter_removal.go prices a
// creature removal.
//
// Off (the baseline and the arena's `heuristic-without:PriceEnterDestroys`)
// the trigger is left out, as before.

// enterDestroyValue is what c's declared enters-trigger destroy is worth:
// the removal price of the best permanent of its types an opponent
// controls.
func (p *Policy) enterDestroyValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceEnterDestroys || c == nil || c.Purpose == nil || c.Purpose.EntersDestroys == "" || st.view == nil {
		return 0
	}
	kinds := strings.Split(c.Purpose.EntersDestroys, ",")
	best := 0.0
	for i := range st.view.Battlefield.Cards {
		t := &st.view.Battlefield.Cards[i]
		// #8643 (team_trigger_losses.go): not the teammate's either.
		if !p.opposingCard(st, t) || st.passesAway(t) || st.ownPasser(t) || !anyType(t, kinds) {
			continue
		}
		best = max(best, st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: t.InstanceID}}))
	}
	return best
}

// anyType reports whether c is one of the card types in kinds.
func anyType(c *protocol.CardView, kinds []string) bool {
	for _, k := range kinds {
		if isType(c, strings.TrimSpace(k)) {
			return true
		}
	}
	return false
}
