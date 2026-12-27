package heuristic

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_exile_order.go is Config.GraveyardExileOrdersOwnLast (bot222).
//
// #8024's order (graveyard_target_order.go) ranks a graveyard card by
// its mana value whoever owns it, so a row that exiles "target card from
// a graveyard" still had the enumerator's cap of 12 filled with the
// bot's own big cards. Seed 222108 (golgari-reanimator,
// mono-green-stompy, orzhov-aristocrats, izzet-spellslinger), turns 8
// and 9: mono-green-stompy's Scavenging Ooze was offered its own Eternal
// Witness, Regal Force, Phyrexian Hydra and Hydra Broodmaster beside the
// opponents' Blasphemous Act and Treasure Cruise. It exiled all four of
// its own creature cards while Birds of Paradise and Selfless Spirit
// stayed in the opponents' graveyards, never offered.
//
// RemovalOrdersOwnLast (#7781) already puts the bot's own permanents
// after the opponents' for a removal spell. This does the same for
// graveyard cards when the source's rows declare that they exile the
// graveyard card they pick (TargetPurpose.Exiles) and none returns one.
// The bot's own nonland cards (and its teammate's, with TeamLosses) go
// after every opposing nonland card and before the lands, so the cap
// offers the opponents' cards first. Choosing among the cards offered
// is still Decide's (graveyardExileValue).

// ownGraveyardExileOrder is where the bot's own nonland graveyard card
// goes for an exiling source: below every opposing nonland card (whose
// order is zero or more) and above every land (graveyardLandOrder). Its
// own mana value still orders it among the bot's own cards, scaled so
// that no mana value reaches zero.
const ownGraveyardExileOrder = graveyardLandOrder / 2

// ownGraveyardExileScale scales the bot's own card's order into the gap
// between ownGraveyardExileOrder and zero.
const ownGraveyardExileScale = 0.01

// ownGraveyardExileLandOrder is the bot's own land's place: after every
// opposing land.
const ownGraveyardExileLandOrder = 2 * graveyardLandOrder

// graveyardExileOrder is graveyard card c's place in TargetOrder for a
// source that exiles what it picks, when c is the bot's own; ok is false
// otherwise, which keeps graveyardTargetOrder.
func (p *Policy) graveyardExileOrder(st *state, c *protocol.CardView, src uuid.UUID, seen map[uuid.UUID]bool) (float64, bool) {
	if !p.cfg.GraveyardExileOrdersOwnLast || c == nil {
		return 0, false
	}
	if c.Owner != st.me && !(p.cfg.TeamLosses && st.mate(c.Owner)) {
		return 0, false
	}
	if !p.exilesGraveyardPicks(st, src, seen) {
		return 0, false
	}
	if isLand(c) && !isCreature(c) {
		return ownGraveyardExileLandOrder, true
	}
	return ownGraveyardExileOrder + ownGraveyardExileScale*graveyardTargetOrder(c), true
}

// exilesGraveyardPicks reports whether source src declares a target that
// it exiles from a graveyard, with no target it returns or reanimates.
// A source with no declared target entry is not one.
func (p *Policy) exilesGraveyardPicks(st *state, src uuid.UUID, seen map[uuid.UUID]bool) bool {
	if src == uuid.Nil {
		return false
	}
	if r, ok := seen[src]; ok {
		return r
	}
	card := st.bf[src.String()]
	if card == nil {
		card = st.castSource(src.String())
	}
	r := card != nil && exilingTargets(card)
	seen[src] = r
	return r
}

// exilingTargets reports whether card's own purpose or its rows declare a
// target entry that exiles a graveyard card and none that returns one.
func exilingTargets(card *protocol.CardView) bool {
	exiles := false
	check := func(pv *protocol.PurposeView) bool {
		if pv == nil || pv.Targets == nil {
			return true
		}
		for i := range *pv.Targets {
			e := &(*pv.Targets)[i]
			if e.Reanimates || e.Returns != nil {
				return false
			}
			if e.Exiles {
				exiles = true
			}
		}
		return true
	}
	if !check(card.Purpose) {
		return false
	}
	for i := range card.AbilityRows {
		if !check(card.AbilityRows[i].Purpose) {
			return false
		}
	}
	return exiles
}
