package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_grant.go is Config.PriceCommanderGrants (#8402, ADR 0251): a
// Background is worth what it gives a commander creature.
//
// "Commander creatures you own have ..." does nothing by itself, and its
// static row was only a label, so in bot152's games Noble Heritage was
// +3.00 and Tavern Brawler and Inspiring Leader +3.30 in every window:
// with the commander on the battlefield, a turn away or out of reach. An
// opponent's removal read them the same flat way.
//
// The card now declares what one such creature gets
// (Purpose.CommanderGrant). The bot counts it for each commander creature
// the Background's controller owns on the battlefield, whoever controls
// it, since the granted ability works for that player. With none there it
// counts the nearest one in the command zone, scaled by how much of
// engineTurns is left once the seat's mana reaches it. With none in reach
// the cast keeps its flat price: a Background goes down on the turns before
// the commander can, and a discount there held it back (90 wins to 102 in
// 192 games, docs/bot-measurements/8402-backgrounds.md).
//
// With Config.GrantYieldsToCastableCommander (#8644), a commander creature
// the bot can cast now, but not beside the Background, earns the
// Background no credit for what the commander gets once out: cast first,
// the commander gets it from the next turn either way, when the Background
// follows it. Only a grant's firing as the commander enters (Noble
// Heritage's counters, Candlekeep Sage's draw) needs the Background out
// first, and keeps its share. Without it, Inspiring Leader at +4.75 and
// Knight of the White Orchid outbid Abdel Adrian at +7.06, and Abdel
// waited a turn (seed 213301, turn 6).
//
// Removal counts the ability's yield at opposingYieldShare, as
// opposing_yield.go does for every other engine, and an idle Background is
// a poor target: it keeps commanderGrantIdleShare of its flat price. The
// team pump is left to anthemLoss, which prices the declared anthem behind
// it.

// commanderGrantIdleShare is the share of a Background's flat price that
// it keeps as a removal target while no commander creature is out or in
// reach: it still waits for one.
const commanderGrantIdleShare = 0.5

// commanderGrantOf is the grant c declares, or nil.
func commanderGrantOf(cfg Config, c *protocol.CardView) *protocol.CommanderGrantView {
	if !cfg.PriceCommanderGrants || c == nil || c.Unimplemented || c.Purpose == nil {
		return nil
	}
	return c.Purpose.CommanderGrant
}

// commanderGrantCast is what casting Background c adds to its flat price:
// nothing with no commander creature in reach, and less than nothing when
// the thief of one gets it.
func (st *state) commanderGrantCast(cfg Config, c *protocol.CardView) float64 {
	g := commanderGrantOf(cfg, c)
	if g == nil || st.seat == nil {
		return 0
	}
	// hand_anthem.go has counted the team pump when the card's anthem
	// already reaches a creature.
	team := g.Team
	if cfg.PriceHandAnthems && slices.ContainsFunc(c.Anthems, func(a protocol.AnthemView) bool { return len(a.Creatures) > 0 }) {
		team = nil
	}
	v, found := 0.0, false
	for _, host := range st.commanderCreatures(st.me) {
		found = true
		gain := st.grantBodyGain(host, g.Pump) + st.grantTeamGain(host.Controller, team) + st.grantYield(cfg, g, host, false)
		if host.Controller != st.me {
			gain = -gain
		}
		v += gain
	}
	if found {
		return v
	}
	host, share := st.nextCommanderCreature(st.me, manaValue(c.ManaCost, 0))
	if host == nil {
		return 0
	}
	if share < 1 && st.commanderCastableNow(cfg, host) {
		// #8644: the commander could go down now instead, and the
		// Background next turn; the grant would start on the same turn.
		// Only what the commander's entry fires is gained by casting the
		// Background first.
		return share * (st.grantYield(cfg, g, host, true) - st.grantYield(cfg, g, host, false))
	}
	return share * (st.grantBodyGain(host, g.Pump) + st.grantTeamGain(st.me, team) + st.grantYield(cfg, g, host, true))
}

// commanderCastableNow reports, with Config.GrantYieldsToCastableCommander,
// whether the bot's mana pays for its commander creature host now, tax
// included, in its own main phase (#8644).
func (st *state) commanderCastableNow(cfg Config, host *protocol.CardView) bool {
	if !cfg.GrantYieldsToCastableCommander || !st.myTurn || host.Owner != st.me {
		return false
	}
	return st.myMana >= manaValue(host.ManaCost, 0)+2*st.commanderCastsOf(host)
}

// commanderGrantLoss is what removing opposing Background c takes from the
// commander creatures that carry its grant, or how much less it is worth
// than its flat price while none does.
func (st *state) commanderGrantLoss(cfg Config, c *protocol.CardView) float64 {
	g := commanderGrantOf(cfg, c)
	if g == nil || c.Controller == st.me {
		return 0
	}
	v, found := 0.0, false
	for _, host := range st.commanderCreatures(c.Controller) {
		found = true
		loss := st.grantBodyLoss(host, g.Pump) + opposingYieldShare*st.grantYield(cfg, g, host, false)
		if host.Controller == st.me {
			loss = -loss
		}
		v += loss
	}
	if found {
		return v
	}
	host, share := st.nextCommanderCreature(c.Controller, 0)
	if host != nil {
		v = share * (st.grantBodyGain(host, g.Pump) + opposingYieldShare*st.grantYield(cfg, g, host, true))
	}
	return v - (1-commanderGrantIdleShare)*(1-share)*st.permanentValue(c)
}

// commanderCreatures is the commander creatures on the battlefield that
// owner owns, whoever controls them.
func (st *state) commanderCreatures(owner string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.IsCommander && c.Owner == owner && isCreature(c) {
			out = append(out, c)
		}
	}
	return out
}

// nextCommanderCreature is the creature in seat's command zone it can cast
// soonest, with the share of engineTurns left once it can: a turn away at
// best, or at once when the bot's mana covers it beside the `spent` it
// pays now. Nil and 0 for none in the window.
func (st *state) nextCommanderCreature(seat string, spent int) (*protocol.CardView, float64) {
	var best *protocol.CardView
	turns := engineTurns
	sources := st.manaSourcesOf(seat)
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != seat {
			continue
		}
		for j := range s.Command.Cards {
			c := &s.Command.Cards[j]
			if !c.IsCommander || !isCreature(c) {
				continue
			}
			cost := manaValue(c.ManaCost, 0) + 2*st.commanderCastsOf(c)
			wait := max(cost-sources, 1)
			if seat == st.me && st.myTurn && st.myMana >= cost+spent {
				wait = 0
			}
			if wait < turns {
				best, turns = c, wait
			}
		}
	}
	return best, float64(engineTurns-turns) / engineTurns
}

// grantBodyGain is what pump adds to host, a creature without it yet.
func (st *state) grantBodyGain(host *protocol.CardView, pump *protocol.PumpView) float64 {
	if pump == nil {
		return 0
	}
	return st.w.CreatureValue(grantPumped(host, pump)) - st.w.CreatureValue(host)
}

// grantPumped is c with pump on it.
func grantPumped(c *protocol.CardView, pump *protocol.PumpView) *protocol.CardView {
	out := *c
	out.Power += pump.Power
	out.Toughness += pump.Toughness
	out.Abilities = slices.Clone(c.Abilities)
	for _, kw := range pump.Keywords {
		if !hasKeyword(&out, kw) {
			out.Abilities = append(out.Abilities, kw)
		}
	}
	return &out
}

// grantBodyLoss is what host, a creature that has pump, loses without it:
// all of it when the pump is what keeps it alive. A keyword it would keep
// from its own text is counted as lost, since the view does not say where
// a keyword comes from.
func (st *state) grantBodyLoss(host *protocol.CardView, pump *protocol.PumpView) float64 {
	if pump == nil {
		return 0
	}
	shrunk := *host
	shrunk.Power -= pump.Power
	shrunk.Toughness -= pump.Toughness
	if shrunk.Toughness-host.DamageMarked <= 0 {
		return st.w.CreatureValue(host)
	}
	shrunk.Abilities = slices.DeleteFunc(slices.Clone(host.Abilities), func(a string) bool { return slices.Contains(pump.Keywords, a) })
	return st.w.CreatureValue(host) - st.w.CreatureValue(&shrunk)
}

// grantTeamGain is what team adds to the creatures seat controls.
func (st *state) grantTeamGain(seat string, team *protocol.StandingGrantView) float64 {
	if team == nil {
		return 0
	}
	v := 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == seat && isCreature(c) && (c.IsToken || !team.TokensOnly) {
			v += st.grantBodyGain(c, &team.Pump)
		}
	}
	return v
}

// grantYield is what the granted trigger yields host's controller over
// engineTurns, and as host enters when it is still to enter.
func (st *state) grantYield(cfg Config, g *protocol.CommanderGrantView, host *protocol.CardView, enters bool) float64 {
	pp := g.Does
	if pp == nil {
		return 0
	}
	seat := host.Controller
	if seat == "" {
		seat = host.Owner
	}
	once := st.firingValue(cfg, pp) + classImpulseShare*st.w.Hand*float64(pp.Impulse) +
		(st.w.Power+st.w.Toughness)*float64(pp.SourceCounters+pp.TargetCounters)
	if pp.PerOpponent {
		once *= float64(st.liveOpponentsOf(seat))
	}
	firings := 0.0
	switch pp.Fires {
	case "your_upkeep":
		firings = engineTurns
	case "self_attacks":
		if !hasKeyword(host, "defender") && !hasRestriction(host, "cant_attack") {
			firings = engineTurns * engineCombatShare
		}
	case "combat_damage_to_player":
		firings = engineTurns * engineCombatShare
	}
	if enters && g.AsItEnters {
		firings++
	}
	return once * firings
}
