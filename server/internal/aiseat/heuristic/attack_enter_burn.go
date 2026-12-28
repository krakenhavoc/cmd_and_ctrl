package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_enter_burn.go is Config.SwingAtLethalBurn (#7640): the swing that
// stops an opponent's token burn from killing the bot next turn.
//
// In judged-ba69ea0d-1587-s3 the bot was at 8 life. heuristic0, on 11, has
// Krenko, Mob Boss and three more Goblins beside Purphoros, God of the
// Forge: four Goblins next turn, 2 damage each. No blocker stops that, yet
// the attack price charged Gemrazer and Ant Queen for leaving home and the
// bot passed. Their 14 power has to be blocked, only Goblins can block, and
// each Goblin that dies is one token fewer: 6 damage, not 8.
//
// The burn is the one enterBurnNextTurn (block_enter_burn.go) counts, read
// one opponent at a time. When an opponent's burn alone reaches the bot's
// life, the bot swings at that opponent if the swing changes it:
//
//   - the opponent dies to it however it blocks; or
//   - it lives only by blocking with creatures whose deaths bring the burn
//     below the bot's life.
//
// A creature that would survive some attacker it can block, or whose death
// takes nothing off the burn, is a blocker the opponent has for free; if
// those alone keep it alive the swing buys nothing, and the attack is priced
// as before. The biggest attackers go first, and only as many as the
// swing needs: the rest are priced one at a time and may stay home. An attack that
// costs mana is left out.

// enterBurnOf is the damage opponent seat's free token makers deal the bot
// through that seat's creature-enter payoffs, one activation each, with the
// permanents in gone off the battlefield.
func (st *state) enterBurnOf(seat string, gone map[string]bool) int {
	per := 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		if c := &cards[i]; c.Controller == seat && !gone[c.InstanceID] {
			per += enterDamage(c)
		}
	}
	if per <= 0 {
		return 0
	}
	per *= st.eachLossOn(st.me, true) // #9573
	n := 0
	for i := range cards {
		c := &cards[i]
		if c.Controller == seat && !gone[c.InstanceID] && !c.Unimplemented && !WontUntap(c) {
			n += per * st.freeTokensWithout(c, gone)
		}
	}
	return n
}

// burnSwing is the next attacker of a swing that keeps an opponent's token
// burn from killing the bot. False when no burn does, when no swing on offer
// helps, and once the attackers already declared are enough.
func (p *Policy) burnSwing(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.SwingAtLethalBurn || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife || st.myEval.NoDamage || st.myEval.Life <= 0 {
		return aiseat.Decision{}, false
	}
	life := st.myEval.Life
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.NoDamage {
			continue
		}
		burn := st.enterBurnOf(o.ID, nil)
		if burn < life {
			continue
		}
		swing := committedAttackers(st, o)
		if st.swingStopsBurn(o, swing, burn, life) {
			continue
		}
		type cand struct {
			i   int
			atk *protocol.CardView
		}
		var cands []cand
		for i := range moves {
			if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
				continue
			}
			ap := decode[attackParams](moves[i].Params)
			if atk := st.bf[ap.Attacker]; atk != nil && ap.Target == o.ID && combatPower(atk) > 0 {
				cands = append(cands, cand{i, atk})
			}
		}
		slices.SortStableFunc(cands, func(a, b cand) int { return combatPower(b.atk) - combatPower(a.atk) })
		for _, c := range cands {
			swing = append(swing, c.atk)
			if st.swingStopsBurn(o, swing, burn, life) {
				return aiseat.Decision{
					Index: cands[0].i,
					Reason: fmt.Sprintf("attack: their tokens burn me for %d at %d life next turn, and this swing kills them or the creatures that count",
						burn, life),
				}, true
			}
		}
	}
	return aiseat.Decision{}, false
}

// swingStopsBurn reports whether attackers, swung at def, kill it or make it
// block with enough of the creatures its burn counts to bring that burn
// below life.
func (st *state) swingStopsBurn(def *SeatEval, attackers []*protocol.CardView, burn, life int) bool {
	if len(attackers) == 0 {
		return false
	}
	// field starts as the blockers that cost the defender no burn.
	var field, chumps []*protocol.CardView
	after := map[string]int{}
	for _, b := range defenderBlockers(st, def.ID) {
		left := st.enterBurnOf(def.ID, map[string]bool{b.InstanceID: true})
		dies := true
		for _, a := range attackers {
			if couldBlock(st, def.ID, a, b) && !blockerDies(a, b) {
				dies = false
				break
			}
		}
		if left < burn && dies {
			after[b.InstanceID] = left
			chumps = append(chumps, b)
		} else {
			field = append(field, b)
		}
	}
	through := lethalCombat(st, def.ID, attackers, field)
	if through < def.Life {
		return false
	}
	// The defender gives up the creatures that cost it least burn first,
	// and of those the ones that absorb most.
	slices.SortStableFunc(chumps, func(a, b *protocol.CardView) int {
		if d := after[b.InstanceID] - after[a.InstanceID]; d != 0 {
			return d
		}
		return effectiveToughness(b) - effectiveToughness(a)
	})
	gone := map[string]bool{}
	for _, b := range chumps {
		field = append(field, b)
		now := lethalCombat(st, def.ID, attackers, field)
		if now < through {
			gone[b.InstanceID] = true
		}
		if through = now; through < def.Life {
			return st.enterBurnOf(def.ID, gone) < life
		}
	}
	return true
}
