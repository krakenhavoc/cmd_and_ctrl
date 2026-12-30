package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_flicker.go is #8029's Config.ModeFlickerPicks: a modal trigger's
// bullet that declares a flicker of its pick (TargetPurpose.Flickers or
// FlickersLater) is priced by what the flicker does to its best pick.
//
// Charming Prince's third bullet, "Exile another target creature you own.
// Return it to the battlefield under your control at the beginning of the
// next end step", declared nothing, so mode_pick.go priced it at nothing
// (its clause can pick the bot's own, so its direction was unknown) and
// the bot took Scry 2 over flickering a creature with an enters trigger.
// Once declared, the bullet is worth its best pick as flicker_later.go and
// flicker_picks.go price one: a token costs what it is worth (CR 111.7),
// an enters trigger is worth what it does again (CR 400.7, entersValue),
// and a pick with nothing to repeat gains nothing. So the bullet is chosen
// only for a pick worth flickering, and never for a token alone.
//
// The trigger's pick_target that follows names the bullet's declared
// purpose (target_mode_purpose, #8029), which the trigger's row doesn't
// carry, and prices its picks the same way, so the card the bullet was
// chosen for is the one it flickers.

// modeFlickerEntry is the bullet's entry for clause slot when it declares a
// flicker and the switch is on; nil otherwise.
func (p *Policy) modeFlickerEntry(pu *protocol.PurposeView, slot int) *protocol.TargetPurposeView {
	if !p.cfg.ModeFlickerPicks {
		return nil
	}
	if e := entryAt(pu, slot); e != nil && (e.Flickers || e.FlickersLater) {
		return e
	}
	return nil
}

// modeFlickerPick prices one pick of a declared flicker entry: as
// flickerValue or delayedFlickerValue prices it, and at nothing when
// neither does (a switch of theirs off).
func (p *Policy) modeFlickerPick(st *state, t targetRef, e *protocol.TargetPurposeView) float64 {
	if v, ok := p.flickerValue(st, t, e); ok {
		return v
	}
	if v, ok := p.delayedFlickerValue(st, t, e); ok {
		return v
	}
	return 0
}

// modeFlickerClause is what the best legal picks of a bullet's flicker
// clause are worth: its Min required picks, the best first, then any more
// up to Max worth something, as bestClausePicks counts them.
func (p *Policy) modeFlickerClause(st *state, c *protocol.LegalTargetsView, e *protocol.TargetPurposeView) float64 {
	vals := make([]float64, 0, len(c.Cards))
	for _, id := range c.Cards {
		vals = append(vals, p.modeFlickerPick(st, targetRef{Kind: "card", ID: id}, e))
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(vals)))
	hi := c.Max
	if hi <= 0 || hi > len(vals) {
		hi = len(vals)
	}
	var v float64
	for i := 0; i < hi; i++ {
		if i >= c.Min && vals[i] <= 0 {
			break
		}
		v += vals[i]
	}
	return v
}

// modeFlickerTargetValue prices a modal trigger's pick_target whose bullet
// declares a flicker of its picks. False when the prompt names no such
// bullet.
func (p *Policy) modeFlickerTargetValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if ch == nil || len(targets) == 0 {
		return 0, false
	}
	e := p.modeFlickerEntry(ch.TargetModePurpose, ch.TargetModeSlot)
	if e == nil {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		if t.Kind != "card" {
			return 0, false
		}
		v += p.modeFlickerPick(st, t, e)
	}
	return v, true
}
