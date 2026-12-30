package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_first_minor.go is #6655's Config.RampFirstMinor: ramp_first.go's
// rule for turns 2 and 3, applied to what is worth no more than the small
// creature the owner's decision of 2026-12-21 puts ramp ahead of.
//
//   - A Vehicle the bot has no creature to crew neither attacks nor
//     blocks (CR 702.122a), so it is less than a small creature. The bot
//     cast Aethersphere Harvester onto an empty board
//     (judged-344461ff-435-s3).
//   - Removal at a trinket, a noncreature permanent whose every ability
//     spends it (a Clue, a Food, a Treasure), answers less than removal
//     at a small creature. A mana rock, an Equipment or an engine (a
//     static or triggered ability) is no trinket, and the removal still
//     goes first. With Config.TrinketSkipsSpentRows (#7711) a triggered
//     row the view marks as spent (rowSpent: it fired as its object was
//     cast, entered or was turned face up) does not make an engine: Ransom
//     Note, a Clue whose "when this enters, surveil 1" is long gone, under
//     Kolaghan's Command in judged-1a87e343-417-s2.
//   - Cracking a permanent that sacrifices itself for a land (Wayfarer's
//     Bauble, already on the battlefield) is a ramp spell the bot has
//     half paid for, so it counts as one.

// crewlessVehicle reports whether c, a card being cast, is a noncreature
// Vehicle and the bot controls no creature with power to crew it.
func (p *Policy) crewlessVehicle(st *state, c *protocol.CardView) bool {
	if !p.cfg.RampFirstMinor || isCreature(c) || !isType(c, "vehicle") {
		return false
	}
	for _, m := range st.bfCards() {
		if m.Controller == st.me && isCreature(m) && m.Power > 0 {
			return false
		}
	}
	return true
}

// trinket reports whether c is a noncreature permanent with at least one
// activated or mana ability, every one of which sacrifices it, and no
// other ability row: a static or triggered one makes it an engine, unless
// the triggered row is spent and Config.TrinketSkipsSpentRows is on.
func (p *Policy) trinket(c *protocol.CardView) bool {
	if !p.cfg.RampFirstMinor || isCreature(c) || isLand(c) || c.IsCommander || isType(c, "planeswalker") {
		return false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && p.cfg.TrinketSkipsSpentRows && rowSpent(r) {
			continue
		}
		if r.Kind != "activated" {
			return false
		}
	}
	for i := range c.ActivatedAbilities {
		if !c.ActivatedAbilities[i].SacrificeSelf {
			return false
		}
	}
	for i := range c.ManaAbilities {
		if !c.ManaAbilities[i].SacrificeCost {
			return false
		}
	}
	return len(c.ActivatedAbilities)+len(c.ManaAbilities) > 0
}

// rampCrackAmount is the lands an activation that sacrifices its own
// noncreature, nonland source puts onto the battlefield, while ADR 0126
// §2's deficit is open. Zero for any other move.
func (p *Policy) rampCrackAmount(st *state, m legal.Move) int {
	if !p.cfg.RampFirstMinor || m.Kind != legal.KindActivate {
		return 0
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || !row.SacrificeSelf || row.Purpose == nil || isLand(src) || isCreature(src) || src.IsCommander {
		return 0
	}
	if n := row.Purpose.Lands; n > 0 && p.rampFor(st, nil, n) > 0 {
		return n
	}
	return 0
}
