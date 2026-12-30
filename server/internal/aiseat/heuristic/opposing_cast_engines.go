package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opposing_cast_engines.go is Config.PriceOpposingCastEngines (#10033):
// an opposing "whenever you cast" engine, and a trigger doubler that
// makes it fire twice, are priced as removal targets with what they
// yield their controller.
//
// opposingYield (opposing_yield.go, #6719) counts an opposing row's
// firings by its `fires`, but had no case for `you_cast`. The bot's own
// cast engines are priced (cast_engines.go, #6696), but Third Path
// Iconoclast, Murmuring Mystic and Young Pyromancer on the other side
// were priced as their bodies. Veyran, Voice of Duality's
// InstantSorceryExtraTriggers was read only for the bot's own lethal
// search and draws. So in judged132's seed 13210404, round 6, Oblivion
// Ring took a vanilla 3/3 Elephant token (4.70) over Veyran (4.08) and
// Iconoclast (3.11). The izzet deck's next Frantic Search made two
// Soldiers, two Birds and two Veyran pumps, and it won with its tokens.
//
// With the switch on, yieldFor counts:
//
//   - a `you_cast` row at what one firing gives (opposingCastFiring, the
//     units cast_engines.go's castFiring uses, its team counters counted
//     on the controller's creatures) times engineCastsPerTurn over
//     engineTurns. If the row can fire on an instant or sorcery, it
//     fires once more for each of the controller's
//     InstantSorceryExtraTriggers;
//   - a trigger doubler at its InstantSorceryExtraTriggers times that
//     yield of each such row on the controller's other permanents, which
//     is what removing the doubler alone takes off.
//
// Both are weighed by opposingYieldShare with the rest. Nobody's hand
// is read: one cast a turn is a floor for a deck that runs these.

// opposingCastFiring is what one firing of a you_cast row pp gives
// seat, its controller.
func (st *state) opposingCastFiring(cfg Config, pp *protocol.PurposeView, seat string) float64 {
	once := st.firingValue(cfg, pp) + st.declaredTokenBodies(cfg, pp)
	if body := tokenBody(pp); body != nil && len(body.Abilities) > 0 {
		once += st.w.Keyword * keywordBonus(body) * float64(pp.CreatureTokens)
	}
	if pp.TeamCounters > 0 {
		n := 0
		for _, b := range st.bfCards() {
			if b.Controller == seat && isCreature(b) && !b.CantHaveCounters {
				n++
			}
		}
		once += float64(n*pp.TeamCounters) * (st.w.Power + st.w.Toughness)
	}
	return once + classImpulseShare*st.w.Hand*float64(pp.Impulse)
}

// castRowDoubled reports whether a you_cast row of kind can fire on an
// instant or sorcery, so that InstantSorceryExtraTriggers repeats it.
func castRowDoubled(pp *protocol.PurposeView) bool {
	switch pp.CastSpells {
	case "", "instant_or_sorcery", "noncreature":
		return true
	}
	return false
}

// instantSorceryExtra is the extra triggers seat's permanents give its
// instant and sorcery cast triggers (Veyran 1).
func (st *state) instantSorceryExtra(seat string) int {
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == seat && b.Purpose != nil {
			n += b.Purpose.InstantSorceryExtraTriggers
		}
	}
	return n
}

// castRowYield is what you_cast row pp yields seat over engineTurns,
// once per firing, before any doubler and before opposingYieldShare.
func (st *state) castRowYield(cfg Config, pp *protocol.PurposeView, seat string) float64 {
	once := st.opposingCastFiring(cfg, pp, seat)
	if once <= 0 {
		return 0
	}
	return once * float64(engineCastsPerTurn*engineTurns)
}

// opposingCastYield is what row pp, a you_cast row of seat's, yields
// over engineTurns with seat's doublers, before opposingYieldShare. Zero
// with the switch off and for any other row.
func (st *state) opposingCastYield(cfg Config, pp *protocol.PurposeView, seat string) float64 {
	if !cfg.PriceOpposingCastEngines || pp == nil || pp.Fires != "you_cast" {
		return 0
	}
	v := st.castRowYield(cfg, pp, seat)
	if v > 0 && castRowDoubled(pp) {
		v *= float64(1 + st.instantSorceryExtra(seat))
	}
	return v
}

// doublerYield is the extra firings trigger doubler c gives the you_cast
// rows of seat's other permanents, before opposingYieldShare. Zero with
// the switch off and for a permanent that doubles nothing.
func (st *state) doublerYield(cfg Config, c *protocol.CardView, seat string) float64 {
	if !cfg.PriceOpposingCastEngines || c == nil || c.Purpose == nil || c.Purpose.InstantSorceryExtraTriggers <= 0 {
		return 0
	}
	var v float64
	for _, b := range st.bfCards() {
		if b.Controller != seat || b.InstanceID == c.InstanceID || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; castEngineRow(r) && castRowDoubled(r.Purpose) {
				v += st.castRowYield(cfg, r.Purpose, seat)
			}
		}
	}
	return v * float64(c.Purpose.InstantSorceryExtraTriggers)
}
