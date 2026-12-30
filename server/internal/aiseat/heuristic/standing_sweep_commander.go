package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// standing_sweep_commander.go is bot247's
// Config.CommanderWaitsOutStandingSweep (#9035): the bot's commander is not
// cast from the command zone into a sweep an opponent has ready on the
// battlefield.
//
// The cast price read the bot's own held wipe (held_sweep_body.go, #8078)
// and nothing of an opponent's. In seed 24700205, round 14, Gonti, Canny
// Acquisitor was cast a third time (+7.32) beside an opponent's Nevinyrral's
// Disk. The Disk untapped and fired the next round, and Gonti went home with
// the next cast at {6} more (CR 903.8). Three of 239 command-zone casts in
// bot247's 32 games went into an opposing Disk, all of them recasts.
//
// With the switch on, a cast of the bot's own commander from the command
// zone pays for the worst opposing activated sweep that takes it and that
// its controller can activate before the bot's next turn:
//
//   - a loyalty ability whose cost the walker's loyalty pays now (a −X is
//     read at X = 0 and takes nothing),
//   - any other row whose mana value is no more than its controller's mana
//     sources, which untap before the bot's next turn. A tapped Disk counts.
//
// The charge is what the commander's death to it costs, at the share of
// it the sweep removes (sweepRemoves: a partial sweep, such as the Disk's,
// is read at half): its body as the cast prices it (sick), CommanderBonus,
// and the recast's CommanderTax for this cast and each one before it, as
// sacrifice_loss.go prices a commander given up. The cast keeps what its
// enters triggers do, which the wipe does not undo, so a commander cast for
// its enters trigger still comes down. Both opposing Disks that stayed on
// the battlefield in bot247's games fired within a round, so the death is
// not discounted further. A cast from hand is not read here.

// standingSweepCommanderCost is what a cast of card from the command zone
// is charged for a ready opposing sweep, and the reason's suffix.
func (p *Policy) standingSweepCommanderCost(st *state, card *protocol.CardView, cp castParams) (float64, string) {
	if !p.cfg.CommanderWaitsOutStandingSweep || card == nil || cp.FromZone != "command" ||
		!card.IsCommander || card.Owner != st.me || !isPermanentSpell(card) || isLand(card) {
		return 0, ""
	}
	body := *card
	body.Controller = st.me
	share, name := 0.0, ""
	for _, c := range st.bfCards() {
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		for i := range c.ActivatedAbilities {
			a := &c.ActivatedAbilities[i]
			if a.Purpose == nil || a.Purpose.Sweep == nil || !st.standingSweepReady(c, a) {
				continue
			}
			s := st.sweepRemoves(&body, a.Purpose.Sweep, c.Controller, 0)
			if s > share || (s == share && s > 0 && c.Name < name) {
				share, name = s, c.Name
			}
		}
	}
	if share <= 0 {
		return 0, ""
	}
	death := st.w.permanentValue(p.countedBody(st, &body))*st.w.SickCreature +
		p.cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(card.InstanceID))
	cost := share * death
	return cost, fmt.Sprintf(" (less %.2f: an opponent's %s is ready to sweep it)", cost, name)
}

// standingSweepReady reports whether opposing permanent c can activate its
// row a before the bot's next turn.
func (st *state) standingSweepReady(c *protocol.CardView, a *protocol.ActivatedAbilityView) bool {
	if a.LoyaltyCost != nil {
		return !a.LoyaltyCostX && c.Counters["loyalty"]+*a.LoyaltyCost >= 0
	}
	sources := 0
	for _, o := range st.bfCards() {
		if o.Controller == c.Controller && len(o.ManaAbilities) > 0 && o.InstanceID != c.InstanceID {
			sources++
		}
	}
	return manaValue(a.ManaCost, 0) <= sources
}
