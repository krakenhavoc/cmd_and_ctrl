package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_animate_x.go is Config.AnimateLandForKill (#6610): a creature
// land whose animation row sizes it as an X/X is read by
// PriceLandAnimation (land_animate.go) too, and an animation that
// completes a kill this turn is not a mana sink (mana_sink.go), taken
// after every cast.
//
// animatedLand reads a printed size only, so Cactus Preserve's "{3}: Until
// end of turn, this land becomes an X/X green Plant creature with reach,
// where X is the greatest mana value among your commanders" kept the flat
// ActivateBase. In judged72's judged-67bf7446-1519-s0 (seed 7272206, round
// 8) heuristic1 was on 10 with no untapped creature, and Gonti (5/5
// trample) plus the Preserve as a 5/5 was exactly lethal with 7 mana
// open. The bot cast Perception Bobblehead and activated it for {3}
// instead, and swung with Gonti alone.
//
// The window had a second fault: SinkManaLast takes a mana-only
// activation after the turn's casts, so even priced at the kill the
// Preserve waited behind the 0.30 Bobblehead, whose {3} left it short.
//
// Two X/X sizes are read, and no other: "where X is the greatest mana
// value among your commanders" (the bot's commanders wherever they are,
// CR 903.3, as the card resolves it), and a row whose cost has {X} and
// whose label names no other X (Lair of the Hydra), at the move's X.

// animatedLandAt is animatedLand, and with the switch on animatedLandX
// at the move's X.
func (p *Policy) animatedLandAt(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, x int) *protocol.CardView {
	if a := animatedLand(src, row); a != nil || !p.cfg.AnimateLandForKill {
		return a
	}
	return st.animatedLandX(src, row, x)
}

// landAnimationKills reports, with the switch on, whether row animates
// the bot's untapped creature land src into the body that completes a
// kill in its own precombat main phase or beginning of combat.
func (p *Policy) landAnimationKills(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, x int) bool {
	if !p.cfg.AnimateLandForKill || !p.cfg.PriceLandAnimation || src == nil || src.Tapped ||
		!st.myTurn || (st.step != "precombat_main" && st.step != "begin_combat") {
		return false
	}
	animated := p.animatedLandAt(st, src, row, x)
	if animated == nil {
		return false
	}
	if !hasKeyword(animated, "haste") && st.enteredThisTurn(src.InstanceID) {
		animated.SummoningSick = true
	}
	return couldAttack(animated) && p.landCompletesKill(st, animated, row)
}

// commanderMVClause is the clause that sizes Cactus Preserve.
const commanderMVClause = "where x is the greatest mana value among your commanders"

// animatedLandX is land src as an X/X animation row leaves it, or nil
// when the row is not one animatedLandX reads.
func (st *state) animatedLandX(src *protocol.CardView, row *protocol.ActivatedAbilityView, x int) *protocol.CardView {
	if src == nil || row == nil || !isLand(src) || isCreature(src) || !animatesItselfThisTurn(row) {
		return nil
	}
	l := strings.ToLower(row.Label)
	_, rest, ok := strings.Cut(l, " becomes an x/x ")
	if !ok {
		return nil
	}
	switch {
	case strings.Contains(l, commanderMVClause):
		x = st.greatestCommanderMV(st.me)
	case strings.Contains(strings.ToUpper(row.ManaCost), "{X}") && !strings.Contains(l, "where x"):
	default:
		return nil
	}
	if x <= 0 {
		// A 0/0 dies as a state-based action (CR 704.5f).
		return nil
	}
	if i := strings.IndexAny(rest, "\".,"); i >= 0 {
		rest = rest[:i]
	}
	var kws []string
	if _, with, ok := strings.Cut(rest, " with "); ok {
		for _, kw := range landAnimateKeywords {
			if strings.Contains(with, kw) {
				kws = append(kws, kw)
			}
		}
	}
	return animatedAs(src, &protocol.PumpView{Power: x, Toughness: x, Keywords: kws})
}

// greatestCommanderMV is the greatest mana value among the commanders
// seat owns that the view shows: on the battlefield, in the command zone,
// in its graveyard or in exile. 0 for none.
func (st *state) greatestCommanderMV(seat string) int {
	best := 0
	// own is a zone of seat's, where a card's owner may be left blank.
	see := func(cards []protocol.CardView, own bool) {
		for i := range cards {
			if c := &cards[i]; c.IsCommander && (c.Owner == seat || own && c.Owner == "") {
				best = max(best, manaValue(c.ManaCost, 0))
			}
		}
	}
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == seat {
			see(s.Command.Cards, true)
			see(s.Graveyard.Cards, true)
		}
	}
	see(st.view.Battlefield.Cards, false)
	see(st.view.Exile.Cards, false)
	return best
}
