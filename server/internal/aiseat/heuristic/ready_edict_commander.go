package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_edict_commander.go is Config.CommanderWaitsOutReadyEdict (#9684,
// bot277): the bot's commander is not cast from the command zone
// alone into an edict an opponent has ready on the battlefield.
//
// Seed 27700203 (dsc-death-toll beside m3c-eldrazi-incursion,
// blc-squirreled-away and lcc-veloci-ramp-tor), round 13: heuristic1 cast
// Hazel of the Rootbloom a third time (+5.06, {4} of tax) with no other
// creature, beside heuristic3's Professor Onyx at loyalty 6. Onyx's −3,
// "Each opponent sacrifices a creature with the greatest power among
// creatures that player controls", took Hazel on heuristic3's turn the same
// round, and the next cast costs {6} more (CR 903.8).
//
// PriceUpkeepEdicts (doomed_creatures.go, #7617) reads an edict that fires
// in an upkeep, Sheoldred's, and held both Aurelia and Atraxa through two
// rounds of it in seed 27700307. It reads no activated row: Onyx's −3
// declares no purpose, and edict_row.go reads it off its label for the
// bot's own Onyx only.
//
// With the switch on, a cast of the bot's own commander from the command
// zone is charged for an opposing activated row whose whole effect is
// "Each opponent sacrifices a creature" (edictLabel), targeting nothing,
// when its controller can activate it before the bot's next turn: a
// loyalty row the walker's loyalty pays now, or a row whose mana value its
// controller's other mana sources cover (they untap first). The commander
// is what such a row takes when nothing else is there to give up: the bot
// sacrifices its cheapest creature (CR 701.21a), so a creature it controls,
// a creature token the cast brings, or a cheaper creature in hand the mana
// left would cast keeps the commander. A greatest-power row takes it
// whenever its power is above each of those (a tie is the bot's choice).
//
// The charge is what the commander's death costs, as sacrifice_loss.go
// prices a commander given up: its body as the cast prices it (sick),
// CommanderBonus, and CommanderTax for this cast and each one before it,
// less what an upkeep edict already charged the same cast. The cast keeps
// what its enters triggers do. A cast from hand is not read here.

// readyEdictCommanderCost is what a cast of card from the command zone is
// charged for a ready opposing edict row that would take it, and the
// reason's suffix. fed is what upkeepEdictCost already charged the cast.
func (p *Policy) readyEdictCommanderCost(st *state, card *protocol.CardView, cp castParams, ps purposeSet, fed float64) (float64, string) {
	if !p.cfg.CommanderWaitsOutReadyEdict || card == nil || cp.FromZone != "command" ||
		!card.IsCommander || card.Owner != st.me || !isCreature(card) || ps.doomedBody {
		return 0, ""
	}
	name, ok := st.readyEdictTaking(p, card, cp, ps)
	if !ok {
		return 0, ""
	}
	body := *card
	body.Controller = st.me
	death := st.w.permanentValue(p.countedBody(st, &body))*st.w.SickCreature +
		p.cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(card.InstanceID))
	cost := death - fed
	if cost <= 0 {
		return 0, ""
	}
	return cost, fmt.Sprintf(" (less %.2f: an opponent's %s is ready to make the bot sacrifice it)", cost, name)
}

// readyEdictTaking names the opposing permanent whose ready edict row
// would take commander card cast now, and reports whether there is one.
func (st *state) readyEdictTaking(p *Policy, card *protocol.CardView, cp castParams, ps purposeSet) (string, bool) {
	// What else the bot could give up: its creatures, the cast's creature
	// tokens, and a cheaper hand creature the mana left casts too. Powers,
	// for a greatest-power row.
	var feed []int
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isCreature(c) && c.InstanceID != card.InstanceID {
			feed = append(feed, c.Power)
		}
	}
	for range ps.creatureTokens {
		power := 1
		if ps.tokenBody != nil {
			power = ps.tokenBody.Power
		}
		feed = append(feed, power)
	}
	if left := len(st.manaAvailable(p.manaModel(st))) - manaValue(card.ManaCost, cp.XValue); left > 0 {
		if c := st.cheapestHandCreature(card.InstanceID, left); c != nil {
			feed = append(feed, c.Power)
		}
	}
	// An upkeep edict eats one of them first.
	spare := len(feed) - st.upkeepEdicts()
	name := ""
	for _, c := range st.bfCards() {
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		for i := range c.ActivatedAbilities {
			a := &c.ActivatedAbilities[i]
			if (a.Purpose != nil && entryAt(a.Purpose, 0) != nil) || !edictLabel(a.Label) || !st.edictRowReady(c, a) {
				continue
			}
			taken := spare <= 0
			if !taken && greatestPowerEdict(a.Label) {
				taken = true
				for _, pw := range feed {
					if pw >= card.Power {
						taken = false
						break
					}
				}
			}
			if taken && (name == "" || c.Name < name) {
				name = c.Name
			}
		}
	}
	return name, name != ""
}

// edictRowReady reports whether opposing permanent c can activate its row
// a before the bot's next turn: a loyalty row its loyalty pays now (a −X
// is left out), or a row whose mana value its controller's other mana
// sources cover.
func (st *state) edictRowReady(c *protocol.CardView, a *protocol.ActivatedAbilityView) bool {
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
