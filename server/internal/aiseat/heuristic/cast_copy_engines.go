package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cast_copy_engines.go is Config.PriceCastCopyEngines (#9665, trig128): an
// instant or sorcery cast beside one of the bot's own copy-on-cast engines
// is priced with the copies the engine makes of it.
//
// Storm's copies have been priced since #8334 (storm_copies.go), but a
// permanent that copies the spell declared nothing, so Lightning Bolt
// under Swarm Intelligence ("Whenever you cast an instant or sorcery
// spell, you may copy that spell") was priced as one Bolt. The engine
// rows now declare CastPayoff.Copies: Swarm Intelligence 1, Double Vision
// and Chandra, Hope's Beacon 1 on the turn's first instant or sorcery
// (FirstEachTurn), and Thousand-Year Storm one for each other instant and
// sorcery the bot cast before it this turn (CopiesEarlierCasts).
//
// Each copy is priced the way a storm copy is, at StormCopyWeight of the
// spell's resolved value and its picks' harm (a copy pays no cost), and
// the two prices share StormCopyCap. A spell worth nothing, or worse,
// gets nothing for its copies. Thousand-Year Storm's count is read off the
// log's recent tail (the bot's own instant and sorcery casts this turn),
// so an earlier cast that has left the tail is not counted and the price
// is a floor. A copy is created, not cast (CR 707.10), so it sets off no
// other cast payoff and adds nothing to any count.

// castCopyEngineCopies is how many copies the bot's own copy-on-cast
// engines make of card cast now.
func (p *Policy) castCopyEngineCopies(st *state, card *protocol.CardView) int {
	if !p.cfg.PriceCastCopyEngines || card == nil || st.seat == nil {
		return 0
	}
	n := 0
	earlier := -1
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil {
				continue
			}
			pay := r.Purpose.CastPayoff
			if pay == nil || pay.Copies <= 0 && !pay.CopiesEarlierCasts || !castIsOfKind(card, pay.Spells) {
				continue
			}
			if pay.MinManaValue > 0 && manaValue(card.ManaCost, 0) < pay.MinManaValue {
				continue
			}
			if pay.FirstEachTurn && st.castPayoffSpentThisTurn(b, card) {
				continue
			}
			n += max(pay.Copies, 0)
			if pay.CopiesEarlierCasts {
				if earlier < 0 {
					earlier = st.ownCastsOfKindThisTurn(card, pay.Spells)
				}
				n += earlier
			}
		}
	}
	return n
}

// ownCastsOfKindThisTurn counts the bot's casts this turn, other than
// card, of spells of the kind a cast payoff names, as the log's recent
// tail shows them.
func (st *state) ownCastsOfKindThisTurn(card *protocol.CardView, kind string) int {
	if st.view == nil || st.seat == nil {
		return 0
	}
	turn := st.view.Turn.Seq
	n := 0
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn != turn || e.Seat != st.seat.Seat || e.Kind != protocol.LogCast || e.CardID == card.InstanceID {
			continue
		}
		if c := st.loggedCard(e.CardID); c != nil && castIsOfKind(c, kind) {
			n++
		}
	}
	return n
}

// castCopyEnginesValue is what the bot's copy-on-cast engines add to a
// cast of card worth effectV on resolution and targetV at its picks, with
// stormCopies already priced by storm. Zero with the switch off.
func (p *Policy) castCopyEnginesValue(st *state, card *protocol.CardView, effectV, targetV float64, stormCopies int) float64 {
	n := p.castCopyEngineCopies(st, card)
	if n <= 0 {
		return 0
	}
	n = min(n, max(p.cfg.StormCopyCap-stormCopies, 0))
	per := (effectV + max(0, targetV)) * p.cfg.StormCopyWeight
	if n <= 0 || per <= 0 {
		return 0
	}
	return float64(n) * per
}
