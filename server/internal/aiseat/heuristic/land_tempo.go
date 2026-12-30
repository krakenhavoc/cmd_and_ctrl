package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_tempo.go prices the land drop against this turn's mana (#6625,
// Config.LandDropByTurnMana). #4317 ordered the drop by what an untapped
// land unlocks; this adds the two cases it left:
//
//   - A land that gives no mana this turn (a tapland, a shockland whose
//     life the bot declines when the mana would go unused, a fetch that
//     puts its land onto the battlefield tapped) costs nothing on a turn
//     whose extra mana would buy nothing. Played now, it is untapped next
//     turn, and the untapped land in hand still gives its mana the turn
//     it is played.
//   - A bounce land returns a land. Played while every land is still
//     untapped, it returns mana the turn's casts could have spent; played
//     after them, it returns a tapped land and costs nothing.

// bounceAfterCasts is how far above passing a bounce land waits: below
// an ordinary cast, above passing, so it is still played once nothing
// better is left.
const bounceAfterCasts = 0.25

// landGivesNoManaNow reports that a land drop adds no mana this turn on
// structured catalog facts alone: an unconditional tapped entry, a
// shockland's life payment (declined when the mana buys nothing,
// entryPayLifeValue), or a land with no mana ability whose only use is
// a search that puts its land onto the battlefield tapped (Evolving
// Wilds, Terramorphic Expanse). A bounce land is not one: it returns a
// land, which bounceCostsACast prices.
func (p *Policy) landGivesNoManaNow(st *state, c *protocol.CardView) bool {
	if c.Purpose == nil || c.Purpose.ReturnsLandOnEntry {
		return false
	}
	switch p.landEntry(st, c) {
	case "tapped", "pay_life":
		return true
	case "untapped":
	default:
		return false
	}
	if len(c.ManaAbilities) > 0 {
		return false
	}
	fetch := false
	for _, r := range c.AbilityRows {
		if r.Purpose == nil || r.Purpose.Lands == 0 {
			continue
		}
		if r.Purpose.LandsUntapped >= r.Purpose.Lands {
			return false
		}
		fetch = true
	}
	return fetch
}

// idleTapland reports that m plays a land that gives no mana this turn
// while another land on offer would give mana that buys nothing this
// turn: no spell in hand and not the commander (tax included) becomes
// castable with it.
func (p *Policy) idleTapland(st *state, m legal.Move, c *protocol.CardView) bool {
	if !p.landGivesNoManaNow(st, c) {
		return false
	}
	// #9461 (land_two_drops.go): two untapped drops buy what one can't.
	if p.untappedPairBuysMore(st, m) {
		return false
	}
	idle := false
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](other.Params).InstanceID)
		if alt == nil || len(alt.ManaAbilities) == 0 {
			continue
		}
		if !p.landEntersUntapped(st, alt) && !p.shockOverTapland(st, alt, c) {
			continue
		}
		if !p.cfg.LandDropBySpend {
			if !p.landUnlocksSpell(st, alt) && !p.landUnlocksCommander(st, alt) {
				return true
			}
			continue
		}
		// #6765: idle only when no untapped land on offer buys a play,
		// or the play it buys waits a turn at no cost over two turns
		// (land_two_turns.go).
		if p.landBuysPlay(st, alt) && !p.taplandNowOverTwoTurns(st, c, alt) {
			return false
		}
		idle = true
	}
	return idle
}

// landUnlocksCommander is landUnlocksSpell for the command zone, with
// the commander tax added to the printed cost.
func (p *Policy) landUnlocksCommander(st *state, land *protocol.CardView) bool {
	if st.seat == nil || len(st.seat.Command.Cards) == 0 {
		return false
	}
	mm := p.manaModel(st)
	before := st.manaAvailable(mm)
	after := st.withUntappedLand(land).manaAvailable(mm)
	for i := range st.seat.Command.Cards {
		card := &st.seat.Command.Cards[i]
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil {
			continue
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.generic += 2 * st.seat.CommanderCasts[card.InstanceID]
		cost.admits = st.castAdmits(card, "command", card.ActiveFace, 0)
		if _, ok := payMana(append([]manaUnit(nil), before...), cost, nil); ok {
			continue
		}
		if _, ok := payMana(append([]manaUnit(nil), after...), cost, nil); ok {
			return true
		}
	}
	return false
}

// bounceCostsACast reports that a bounce land played now would return
// mana this turn's casts could spend: every land the bot controls is
// still untapped (so the one returned is untapped), and a spell is on
// offer to spend it on.
func bounceCostsACast(st *state) bool {
	lands := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isLand(c) {
			continue
		}
		if c.Tapped {
			return false
		}
		lands++
	}
	if lands == 0 {
		return false
	}
	for _, mv := range st.landChoices {
		if mv.Kind != legal.KindCast {
			continue
		}
		card := st.castSource(decode[castParams](mv.Params).InstanceID)
		if card != nil && !isLand(card) && manaValue(card.ManaCost, 0) > 0 {
			return true
		}
	}
	return false
}

// shockOverTapland reports that alt is a shockland that could enter
// untapped for its life while c only ever gives no mana this turn: a
// tapland or a fetch that finds a tapped land (#6776,
// Config.IdleTaplandBeforeShock). On a turn whose mana buys nothing the
// tapland goes first, and the shockland is kept for a turn that needs
// it untapped. Played now, the shockland enters tapped (its life is
// not worth paying for nothing) and the tapland still enters tapped
// next turn: a mana lost. Round 11's seeds 15002 and 15004 played
// Hallowed Fountain tapped on turn 1 and Bojuka Bog on turn 2, and
// Arcane Signet waited a turn.
func (p *Policy) shockOverTapland(st *state, alt, c *protocol.CardView) bool {
	return p.cfg.IdleTaplandBeforeShock && p.landEntry(st, alt) == "pay_life" && p.landEntry(st, c) != "pay_life"
}
