package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_conditions.go is Config.PriceVentureConditions (#8338): the
// triggered venturers whose firing depends on the board, priced as
// venture_triggers.go prices the ones that don't.
//
// Zombie Ogre was a 3/5 for four, Delver's Torch an Equipment that gives
// +1/+1 and Thorough Investigation an enchantment with no body, whatever
// room they reach. Their rows now declare Ventures beside a frequency or a
// condition (Purpose.FiresIf), and each is worth one venture for each
// firing expected over engineTurns, read from the view:
//
//   - your_end_step if a creature died: half the turns, while a creature
//     other than the card itself is on the battlefield;
//   - your_end_step if a land entered: one turn for each land in hand, and
//     one more for a land already played this turn;
//   - self_attacks with pack tactics: as an attack trigger, once the bot's
//     creatures that can attack, the card included, have 6 power;
//   - host_attacks: one turn fewer than an attack trigger, for the equip,
//     and nothing without a creature to carry it;
//   - self_damaged and self_untaps: half a firing in all. Whether Zalto is
//     blocked is an opponent's choice, and Immovable Rod untaps only after
//     its {3}{W} row has tapped it;
//   - your_creature_card_binned: half the turns, while the bot has another
//     creature that could die;
//   - you_sacrifice_clue: the Clues it controls, and the one each attack
//     makes (Thorough Investigation's own row) while it has an attacker.
//
// The counts lean low: a venture that doesn't come is a body or a cast
// overpaid for.
//
// An Equipment's host is ranked by the same venture (hostGrant), where an
// undeclared "whenever equipped creature attacks" has a flat price.

// ventureHalf is the share of a firing the board can't settle.
const ventureHalf = 0.5

// packTacticsPower is the attacking power pack tactics asks for.
const packTacticsPower = 6

// ventureConditionValue is what card's rows add to its cast: zero with a
// switch off, and for a card with none.
func (p *Policy) ventureConditionValue(st *state, card *protocol.CardView) float64 {
	if !p.cfg.PriceVentureTriggers || !p.cfg.PriceVentureConditions || st.seat == nil {
		return 0
	}
	var firings float64
	for i := range card.AbilityRows {
		r := &card.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Ventures > 0 {
			firings += float64(r.Purpose.Ventures) * st.conditionalFirings(card, r.Purpose)
		}
	}
	if firings == 0 {
		return 0
	}
	return firings * p.ventureValue(st, 1)
}

// conditionalFirings is how often a row this file prices is expected to
// fire over the window with card cast, and zero for any other row.
func (st *state) conditionalFirings(card *protocol.CardView, pp *protocol.PurposeView) float64 {
	attackers, power, others, clues, anyCreature := 0, 0, 0, 0, false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		mine := c.Controller == st.me
		if mine && hasSubtype(c.TypeLine, "clue") {
			clues++
		}
		if !isCreature(c) || c.InstanceID == card.InstanceID {
			continue
		}
		anyCreature = true
		if !mine {
			continue
		}
		if !c.IsToken {
			others++
		}
		if canCarryAnAttack(c) {
			attackers++
			power += c.Power
		}
	}
	if isCreature(card) && canCarryAnAttack(card) {
		attackers++
		power += card.Power
	}
	switch {
	case pp.Fires == "your_end_step" && pp.FiresIf == "creature_died":
		if anyCreature {
			return engineTurns * ventureHalf
		}
	case pp.Fires == "your_end_step" && pp.FiresIf == "land_entered":
		lands := 0
		for i := range st.seat.Hand.Cards {
			if isLand(&st.seat.Hand.Cards[i]) {
				lands++
			}
		}
		if st.myTurn && st.seat.LandsPlayedThisTurn > 0 {
			lands++
		}
		return float64(min(lands, engineTurns))
	case pp.Fires == "self_attacks" && pp.FiresIf == "pack_tactics":
		if power >= packTacticsPower {
			return engineTurns * engineCombatShare
		}
	case pp.FiresIf != "":
		return 0
	case pp.Fires == "host_attacks":
		if attackers > 0 {
			return (engineTurns - 1) * engineCombatShare
		}
	case pp.Fires == "self_damaged", pp.Fires == "self_untaps":
		return ventureHalf
	case pp.Fires == "your_creature_card_binned":
		if others > 0 {
			return engineTurns * ventureHalf
		}
	case pp.Fires == "you_sacrifice_clue":
		n := float64(clues)
		if attackers > 0 {
			n += engineTurns * engineCombatShare
		}
		return min(n, engineTurns)
	}
	return 0
}

// canCarryAnAttack reports whether c is a creature that could attack on a
// later turn.
func canCarryAnAttack(c *protocol.CardView) bool {
	return c.Power > 0 && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack")
}
