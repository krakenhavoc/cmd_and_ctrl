package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// next_spell_life.go — #6665: an activated row that declared nothing it
// does kept the flat ActivateBase, less its tapped creature, and was
// never used.
//
// Marshland Bloodcaster's "{1}{B}, {T}: Rather than pay the mana cost of
// the next spell you cast this turn, you may pay life equal to that
// spell's mana value." (judged13: offered in 86 windows, taken in none)
// now declares `next_spell_for_life` (Purpose.NextSpellForLife). Under
// Config.PriceNextSpellLife the row is worth the best card in the bot's
// hand it lets the bot cast this turn and could not otherwise: one whose
// mana value is more than the mana left after the activation, castable
// in this window (an instant or a flash card off the bot's main phase),
// and whose life leaves the bot at or above LifeFloor. That card is
// priced at NextSpellLifeShare of what it is worth (a permanent's board
// value, a spell's SpellPerMana per mana value), less the life it costs.
// With no such card the row buys nothing and is below passing.
//
// The cast itself is the engine's granted life offer
// (`granted-next-spell-life`), priced as any life cost is. The row is
// not worth the mana it saves on a card the bot can already pay for.

// idleNextSpellLife prices the row when nothing in hand needs it: below
// passing.
const idleNextSpellLife = -0.25

// nextSpellLifeValue prices activation m of row, and whether row
// declares a next spell paid in life under this Config.
func (p *Policy) nextSpellLifeValue(st *state, m legal.Move, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceNextSpellLife || row == nil || row.Purpose == nil || !row.Purpose.NextSpellForLife {
		return 0, false
	}
	left := st.myMana - st.manaSpentBy(m)
	life := st.myLife()
	best := 0.0
	found := false
	for _, c := range st.seatHand() {
		if isLand(&c) || c.ManaCost == "" {
			continue
		}
		mv := manaValue(c.ManaCost, 0)
		if mv <= left || life-mv < p.cfg.LifeFloor {
			continue
		}
		if !st.sorcerySpeed && !isType(&c, "instant") && !hasKeyword(&c, "flash") {
			continue
		}
		worth := p.cfg.SpellPerMana * float64(mv)
		if isCreature(&c) || isPermanentSpell(&c) {
			worth = st.w.permanentValue(&c)
		}
		v := p.cfg.NextSpellLifeShare*worth - st.w.LifeCostValue(life, mv)
		if !found || v > best {
			best, found = v, true
		}
	}
	if !found || best <= 0 {
		return idleNextSpellLife, true
	}
	return best, true
}
