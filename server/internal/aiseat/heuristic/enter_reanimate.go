package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// enter_reanimate.go is Config.PriceEnterReanimation (#7900): a creature
// whose enters trigger returns a card from its controller's graveyard to
// the battlefield is priced with that return.
//
// bot66's graveyard games priced Phyrexian Delver at +2.85 on all 19 of
// its offers, from a graveyard holding Carrion Feeder alone to one
// holding Gray Merchant of Asphodel and Vindictive Vampire, and cast it
// at 7 life for a return that cost 3 of them. Metamorphosis Fanatic was
// +5.46 from any graveyard, an empty one included. The cast was priced
// by the body alone: resolvedValueFor reads an enters trigger's removal
// (#7040), edict (#7653) and destroy (#7716), and nothing read its
// reanimation. The cards now declare `enters_reanimates` with the types
// the trigger returns (Phyrexian Delver, Metamorphosis Fanatic, Karmic
// Guide, Sister Hospitaller: "creature"), and Phyrexian Delver
// `enters_reanimates_loses_life`.
//
// The return is priced as a declared reanimation prices its pick
// (reanimationValue): the best card of those types in the bot's own
// graveyard, other than the card being cast, as the permanent it
// becomes. For Phyrexian Delver that is less the life the return costs
// (LifeCostValue), and a card whose mana value would put the bot below
// LifeFloor is no pick. With nothing to return the trigger adds nothing.
//
// Off (the baseline and the arena's
// `heuristic-without:PriceEnterReanimation`) the trigger is left out, as
// before.

// #8238 (Config.EnterReanimateAnyGraveyard): Necromancy's trigger takes
// a creature card from any graveyard, and declares
// `enters_reanimates_any_graveyard` beside `enters_reanimates`. With the
// switch its return is the best such card in every graveyard: on seed
// 9292500 an opponent's held Drana, Liberator of Malakir and Ayara,
// First of Locthwain while the cast sat at the flat +0.90 of a bare
// enchantment, 22 offers and no cast. A cast at instant speed loses the
// enchantment, and the creature with it, at cleanup (flash_sacrifice.go),
// so the return is priced only on a cast that keeps it. Off, such a
// card's trigger is left out, as before.

// enterReanimateValue is what c's declared enters-trigger reanimation is
// worth: the best return from the bot's own graveyard (or every
// graveyard, for one that declares any), less the life it costs.
func (p *Policy) enterReanimateValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceEnterReanimation || c == nil || c.Unimplemented || c.Purpose == nil || c.Purpose.EntersReanimates == "" || st.seat == nil {
		return 0
	}
	yards := []*protocol.ZoneView{&st.seat.Graveyard}
	if c.Purpose.EntersReanimatesAnyGraveyard {
		if !p.cfg.EnterReanimateAnyGraveyard || printsFlashSacrifice(c) && !st.sorcerySpeed {
			return 0
		}
		yards = yards[:0]
		for i := range st.view.Seats {
			yards = append(yards, &st.view.Seats[i].Graveyard)
		}
	}
	life := st.myLife()
	best := 0.0
	for _, yard := range yards {
		best = max(best, p.bestEnterReturn(st, c, yard, life))
	}
	return best
}

// bestEnterReturn is the best return c's trigger makes from yard.
func (p *Policy) bestEnterReturn(st *state, c *protocol.CardView, yard *protocol.ZoneView, life int) float64 {
	best := 0.0
	for i := range yard.Cards {
		g := &yard.Cards[i]
		if g.InstanceID == c.InstanceID || !returnsKind(c.Purpose.EntersReanimates, g) {
			continue
		}
		var v float64
		if isCreature(g) {
			v = st.w.CreatureValue(g) + p.reanimatedBlockerValue(st, g)
		} else {
			v = st.w.permanentValue(g)
		}
		if c.Purpose.EntersReanimatesLosesLife {
			if mv := manaValue(g.ManaCost, 0); mv > 0 {
				if life-mv < p.cfg.LifeFloor {
					continue
				}
				v -= st.w.LifeCostValue(life, mv)
			}
		}
		best = max(best, v)
	}
	return best
}
