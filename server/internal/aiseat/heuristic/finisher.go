package heuristic

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// finisher.go — #6594: a spell or an enters effect that pumps the whole
// team, priced by the attack it makes this turn and by the kill.
//
// Overrun (+3/+3 and trample to the team) declared no purpose and was
// priced at the mana-value proxy, 1.80; Craterhoof Behemoth was a 5/5
// body. Both now declare the team pump on the card (Purpose.TeamPump,
// with TeamPumpPerCreature for the Hoof's +X/+X), and with
// Config.PriceFinishers a cast of one, in the bot's own main phase
// before combat, is worth in addition to what it was:
//
//   - the attack the pump adds to each of the bot's creatures that can
//     still swing (pumpAttackGain, team_pump.go's price for an activated
//     team pump), less each creature's own LethalBonus; and
//   - LethalBonus once, when the whole team pumped (and a hasty
//     Craterhoof among it) makes an all-in swing at some opponent lethal
//     that was not lethal without it, the defender blocking as well as it
//     can (unblockedPower). lethalPushAs pumps one creature at a time, and
//     a team pump's kill is often no single creature's.
//
// In the 30-game measurement the issue rests on, three own-main windows
// held a finisher that turned a short swing into a kill, and the bot
// cast Kodama's Reach, Nature's Lore and Old Gnawbone instead.

// finisherCastValue prices a cast of `card` by the team pump its card
// purpose declares: the attack it adds this turn and the kill. Zero and
// "" when the Config, the card or the window prices none.
func (p *Policy) finisherCastValue(st *state, card *protocol.CardView) (float64, string) {
	if !p.cfg.PriceFinishers || card == nil || card.Purpose == nil || card.Purpose.TeamPump == nil {
		return 0, ""
	}
	if !st.myTurn || (st.step != "precombat_main" && st.step != "begin_combat") {
		return 0, ""
	}
	pump := *card.Purpose.TeamPump
	pump.Keywords = slices.Clone(pump.Keywords)
	// The permanent itself, if it is one: it joins the team it pumps,
	// and swings this turn only with haste.
	var self *protocol.CardView
	if isCreature(card) {
		c := *card
		c.Controller = st.me
		c.Tapped = false
		c.SummoningSick = !hasKeyword(card, "haste")
		c.AttackingTarget = ""
		self = &c
	}
	if card.Purpose.TeamPumpPerCreature {
		n := 0
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && isCreature(c) {
				n++
			}
		}
		if self != nil {
			n++
		}
		pump.Power *= n
		pump.Toughness *= n
	}
	if self != nil {
		self = pumped(self, []*protocol.PurposeView{{Pump: &pump}})
	}
	// #7697: the mana creatures the payment taps don't swing
	// (finisher_payment.go). The check without the pump reads the board
	// as it is.
	board := st
	st = st.withTapped(p.finisherPayers(st, card, &pump))
	v := 0.0
	for _, c := range st.teamPumped(&pump) {
		gain, kills := p.pumpAttackGain(st, c, &pump)
		if kills {
			gain -= p.cfg.LethalBonus
		}
		v += gain
	}
	lethal := false
	for _, o := range st.opps {
		if !p.teamLethal(board, o, nil, nil) && p.teamLethal(st, o, &pump, self) {
			lethal = true
			break
		}
	}
	if lethal {
		return v + p.cfg.LethalBonus, fmt.Sprintf(" (team pump +%d/+%d for lethal)", pump.Power, pump.Toughness)
	}
	if v <= 0 {
		return 0, ""
	}
	return v, fmt.Sprintf(" (team pump +%d/+%d attack)", pump.Power, pump.Toughness)
}

// teamLethal reports whether every creature of the bot's that can join an
// attack on def this turn, each given `pump` (none when nil), and `extra`
// beside them, connects for def's life against def's best blocks:
// lethalPushAs with the whole team pumped rather than one stand-in.
func (p *Policy) teamLethal(st *state, def *SeatEval, pump *protocol.PumpView, extra *protocol.CardView) bool {
	if def.Life <= 0 || def.CantLoseLife {
		return false
	}
	hasty := pump != nil && slices.Contains(pump.Keywords, "haste")
	var attackers []*protocol.CardView
	add := func(c *protocol.CardView) {
		if pump != nil && c != extra {
			c = pumped(c, []*protocol.PurposeView{{Pump: pump}})
			if hasty {
				c.SummoningSick = false
			}
		}
		committed := c.AttackingTarget == def.ID
		joinable := c.AttackingTarget == "" && !c.Tapped && !c.SummoningSick && !hasKeyword(c, "defender")
		if committed || joinable {
			attackers = append(attackers, c)
		}
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && isCreature(c) {
			add(c)
		}
	}
	if extra != nil {
		add(extra)
	}
	if p.cfg.SearchLethal {
		// #6610: double strike and protection count (lethal_search.go).
		return lethalCombat(st, def.ID, attackers, defenderBlockers(st, def.ID)) >= def.Life
	}
	return unblockedPower(st, def.ID, attackers, defenderBlockers(st, def.ID)) >= def.Life
}

// xDrainCastValue prices a cast whose card declares that each opponent
// loses X life (Purpose.LoseLifeEachOpponentX, Exsanguinate, #6594): X
// at DamageToOpponent for each opponent it can hurt, and LethalBonus for
// each one it kills. Exsanguinate at X=4 into three opponents was the
// mana-value proxy, 2.40, and was cast once in 16 windows.
//
// #9573: a team on one life total loses X for each player, and is one
// kill (team_each_loss.go).
//
// #6724: a permanent whose enters drain counts the bot's devotion
// (Purpose.DevotionDrain, Gray Merchant) is priced the
// same way at that count (devotionDrain).
func (p *Policy) xDrainCastValue(st *state, card *protocol.CardView, x int) (float64, string) {
	if !p.cfg.PriceFinishers || card == nil || card.Purpose == nil {
		return 0, ""
	}
	v, kills := 0.0, 0
	if !card.Purpose.LoseLifeEachOpponentX {
		x = p.devotionDrain(st, card) + p.subtypeDrain(st, card) // #8385
		// #6699: and the life it gains the bot (return_aftermath.go).
		v = p.drainGainValue(st, x)
	}
	if x <= 0 {
		return 0, ""
	}
	for _, o := range st.oneLifeEach(st.opps) {
		if o.Eliminated || o.CantLoseLife {
			continue
		}
		// #9573: X from each player of a team's one life.
		n := x * st.eachLossOn(o.ID, false)
		v += p.cfg.DamageToOpponent * float64(min(n, max(o.Life, 0)))
		if o.Life > 0 && n >= o.Life {
			kills++
		}
	}
	if kills > 0 {
		return v + p.cfg.LethalBonus*float64(kills), fmt.Sprintf(" (drain %d for lethal)", x)
	}
	return v, ""
}

// castMakesKill reports whether m is a cast whose finisher price
// (finisherCastValue or xDrainCastValue) counts a kill this turn. The
// turn plan does not replace such a move with a set of other casts
// (plan.go): in the measurement a Craterhoof that made the kill lost to
// Courser of Kruphix then Hour of Promise, whose prices summed past it.
func (p *Policy) castMakesKill(st *state, m legal.Move) bool {
	if !p.cfg.PriceFinishers || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if _, why := p.finisherCastValue(st, card); strings.Contains(why, "lethal") {
		return true
	}
	_, why := p.xDrainCastValue(st, card, cp.XValue)
	return strings.Contains(why, "lethal")
}
