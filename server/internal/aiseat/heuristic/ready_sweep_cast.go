package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_sweep_cast.go is Config.CastReadsReadySweep (#9894, the #8362
// look-ahead series, look20): a permanent's cast reads a wipe on an
// opponent's battlefield that is ready for that opponent's next turn.
//
// CastReadsSeenWipe (seen_wipe.go, #9262) charges a cast for a wipe the bot
// has seen in an opponent's hand. A wipe on the battlefield is plainer to
// see and was not read: in seed 102010107, round 13, mono-black on 8 life
// cast Butcher of Malakir (5/4) while esper's Elspeth, Sun's Champion sat
// at 5 loyalty, whose −3 destroys every creature with power 4 or greater.
// Removal reads such a row already (ready_sweep_removal.go, #9055); the
// cast beside it did not.
//
// With the switch on, a permanent's cast is charged seenWipeShare of its
// board value times the share an opposing permanent's sweep row removes of
// it, the largest over the rows, when the row is ready before the bot's
// next turn (sweepRowReady) and the sweep leaves its controller better off
// (sweepSuits, as the removal floor reads it). A row whose reach is "mana
// value equal to" its counters is skipped, as there.

// readySweepCastCost is what casting permanent card loses to an opposing
// sweep row on the battlefield. Zero with the switch off, for a land or a
// spell that is no permanent, and with no such row ready.
func (p *Policy) readySweepCastCost(st *state, card *protocol.CardView) float64 {
	if !p.cfg.CastReadsReadySweep || !p.cfg.PriceSweeps || card == nil || isLand(card) || !isPermanentSpell(card) || st.view == nil {
		return 0
	}
	body := *card
	body.Controller = st.me
	worth := st.permanentValue(&body)
	if worth <= 0 {
		return 0
	}
	most := 0.0
	for _, c := range st.bfCards() {
		if c == nil || c.Unimplemented || c.Controller == st.me || st.mate(c.Controller) {
			continue
		}
		for i := range c.ActivatedAbilities {
			a := &c.ActivatedAbilities[i]
			if a.Purpose == nil || a.Purpose.Sweep == nil || strings.Contains(a.Label, "mana value equal to") || !st.sweepRowReady(c, a) {
				continue
			}
			lost := seenWipeShare * st.sweepRemoves(&body, a.Purpose.Sweep, c.Controller, 0) * worth
			if lost > most && st.sweepSuits(p.cfg, a.Purpose.Sweep, c.Controller) {
				most = lost
			}
		}
	}
	return most
}

// sweepRowReady reports whether the controller of opposing permanent c can
// activate its row a before the bot's next turn: now, or in its own turn
// once its permanents untap. Unlike sweepRowAwaitsTurn it does not ask
// that the row be out of reach now, since a cast can't stop a response.
func (st *state) sweepRowReady(c *protocol.CardView, a *protocol.ActivatedAbilityView) bool {
	if a.Exhausted || a.PowerUpUsed || a.CantActivate != "" || !st.turnsBeforeMine(c.Controller) {
		return false
	}
	if a.LoyaltyCost != nil {
		return !a.LoyaltyCostX && c.Counters["loyalty"]+*a.LoyaltyCost >= 0
	}
	if a.TapCost && WontUntap(c) {
		return false
	}
	sources := 0
	for _, o := range st.bfCards() {
		if o.Controller == c.Controller && len(o.ManaAbilities) > 0 && o.InstanceID != c.InstanceID && !WontUntap(o) {
			sources++
		}
	}
	return manaValue(a.ManaCost, 0) <= sources
}
