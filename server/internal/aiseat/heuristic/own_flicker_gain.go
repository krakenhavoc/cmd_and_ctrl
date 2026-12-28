package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_flicker_gain.go is what a declared flicker of the bot's own nontoken
// permanent gains it (TargetPurpose.Flickers, read by ownFlickerValue in
// flicker_picks.go):
//
//   - Config.OwnFlickerSaves (#8027, bot80): the permanent comes back as
//     a new object (CR 400.7), so a targeted opposing item on the stack
//     that would remove it has an illegal target and does nothing
//     (CR 608.2b). The save is priced as grantSave prices one: the chance
//     the bot loses the permanent times its value. A sweep is not
//     answered: the permanent is back before it resolves. On seed 6
//     turn 12 the bot held Ephemerate under a Path to Exile at its
//     commander Roon of the Hidden Realm and passed; Ephemerate,
//     Cloudshift and Essence Flux were cast 0 times in 2,016 offers.
//   - Config.OwnFlickerRepeatsEnters (#8029, bot80): a permanent with a
//     "when this enters" row (AbilityRowView.Enters) sets it off again,
//     priced by the card's declared enters effect (entersValue, as an
//     unearth prices it). Out of combat only: the flicker also takes an
//     attacker or blocker out of the combat. On seed 7 turn 7 Ghostly
//     Flicker was +1.40 on Roon and Cloudblazer, and on Roon and a
//     Forest.
//
// ok is false when neither applies, and the caller keeps its own price.
func (p *Policy) ownFlickerGain(st *state, c *protocol.CardView) (float64, bool) {
	if c == nil || c.IsToken || c.Controller != st.me {
		return 0, false
	}
	var v float64
	ok := false
	if p.cfg.OwnFlickerSaves && p.cfg.PriceAnswers && len(st.view.StackItems) > 0 {
		if t, threatened := st.threatsTo(c, p.cfg.RemovalConfidence); threatened && !t.sweep && !st.answeredFor(c.InstanceID, t.top) {
			v += t.chance * st.permanentValue(c)
			ok = true
		}
	}
	if p.cfg.OwnFlickerRepeatsEnters && c.AttackingTarget == "" && c.BlockingTarget == "" && selfEntersRow(c) {
		if e := p.entersValue(st, c, cardPurpose(c)); e > 0 {
			v += e
			ok = true
		}
	}
	return v, ok
}

// selfEntersRow reports whether c has a triggered row that triggers only
// as c itself enters (AbilityRowView.Enters, #7637).
func selfEntersRow(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Enters {
			return true
		}
	}
	return false
}

// flickerUntaps is what a trigger's flicker of the bot's own tapped rocks
// and lands is worth on its own turn (#8223): they come back untapped, so
// Brago's combat damage pays for the second main phase. Each keeps the flat
// own-permanent price. A spell gets nothing for it, or Ghostly Flicker would
// be cast on two tapped lands (#8029).
func (p *Policy) flickerUntaps(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.OwnFlickersPriced || !st.myTurn || st.step == "end" {
		return 0
	}
	var v float64
	for _, t := range targets {
		c, e := st.bf[t.ID], entryOf(t)
		if c != nil && e != nil && e.Flickers && c.Controller == st.me && c.Tapped && !c.IsToken && !isCreature(c) &&
			slices.ContainsFunc(c.ManaAbilities, func(a protocol.ManaAbilityView) bool { return a.TapCost }) {
			v += p.cfg.OwnPermanentTarget
		}
	}
	return v
}
