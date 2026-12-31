package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// removal_saver.go is #10371, read under Config.PriceWastedTargets: a
// cast's pick at an opponent's creature that the opponent's own untapped
// saver can shield in response removes nothing.
//
// cardTargetValue prices every opposing creature a spell points at as
// removed. Mother of Runes answers that: her {T} gives the pick
// protection from the spell's colour, and the spell is countered on
// resolution for want of a legal target (CR 608.2b, CR 702.16b). data193
// counted 8 such casts in 48 variant games, and 7 fizzled: in Oathbreaker
// seed 19390003, liliana-grasp cast Infernal Grasp from the command zone
// into elspeth-swords' untapped Mother three times, at {1}{B}, {3}{B} and
// {5}{B} with 2 life each, and removed nothing.
//
// The attack side has read this since #10066 (attack_defender_grant.go),
// from public information only: the saver on the battlefield, its
// activation's declared purpose and legal targets, and the mana its
// controller has open (grantUsableBy). Here the same read prices a cast's
// pick: hexproof or shroud stops any targeted spell, and protection one
// with a colour. Indestructible is left to the destroy reads, since the
// view does not say what an undeclared spell does to its pick.
//
// Once the saver taps (it was used, it attacked, the bot's other spell
// drew it) the pick is priced in full again, so the bot casts then, or at
// another seat's creature now.

// saverShields reports whether target c of card is an opponent's creature
// that its controller can give hexproof, shroud or (card having a colour)
// protection now, with an untapped saver it controls.
func (p *Policy) saverShields(st *state, card, c *protocol.CardView) bool {
	if card == nil || c == nil || !isCreature(c) || c.Controller == st.me || st.mate(c.Controller) {
		return false
	}
	coloured := len(card.Colors) > 0
	for _, src := range st.bfCards() {
		if src.Controller != c.Controller || src.Unimplemented {
			continue
		}
		for i := range src.ActivatedAbilities {
			ab := &src.ActivatedAbilities[i]
			if !ab.TapCost {
				continue
			}
			pump := grantUsableBy(st, c.Controller, src, ab, c)
			if pump == nil {
				continue
			}
			for _, k := range pump.Keywords {
				switch k {
				case "hexproof", "shroud":
					return true
				case "protection":
					if coloured {
						return true
					}
				}
			}
		}
	}
	return false
}
