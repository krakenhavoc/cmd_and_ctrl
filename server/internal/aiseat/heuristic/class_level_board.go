package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// class_level_board.go — #7080, the fourth slice
// (Config.PriceClassLevelBoard): a Class level whose worth is counted
// from the bot's own board, hand and graveyard.
//
// The slices before it price a level's life-gain, "becomes level N" and
// "whenever you cast" triggers. What was left kept the flat ActivateBase.
// Each kind below is counted at the low end of what it plainly yields
// over engineTurns, and a level that yields nothing now keeps the flat
// price and its place among the mana sinks:
//
//   - a spell paid with Treasure mana (cast_spells treasure_paid,
//     Alchemist's Talent 3): treasurePaidCasts;
//   - a card drawn (you_draw, Wizard Class 3): the draw step's one a
//     turn, no draw spell counted;
//   - an attack (you_attack with target_counters, Ranger Class 2): on
//     engineCombatShare of the turns, as firingRowYield counts it;
//   - a life gain (life_gain_payoff, Cleric Class 2): the events
//     levelFirings counts;
//   - a discard (discard_payoff, Cool but Rude 2): one on
//     engineCombatShare of the turns with a creature to attack with and a
//     card in hand, since Cool but Rude's own first level rummages on
//     each attack, and no other discard is counted;
//   - an opponent's artifact dying (opponent_artifact_dies, Party Dude
//     2): the artifact tokens they hold that sacrifice themselves (Foods,
//     Treasures, Clues), at most one a turn;
//   - a card back from the graveyard (graveyard_return: Cleric Class 3,
//     Builder's Talent 3, Stormchaser's Talent 2, Does Machines 2) and a
//     copy of a token (copies_token: Caretaker's Talent 2): once, at the
//     best card or token there is now;
//   - a static: an anthem at what it adds to the creatures it would reach
//     now (level_anthems: Paladin Class 2, Caretaker's Talent 3, Ninja
//     Teen 2), a land play as a cast that adds one is priced (Druid
//     Class 2), and Treasures that make more mana (Alchemist's Talent 2).

// classLevelBoardRow reports whether only PriceClassLevelBoard reads pp.
func classLevelBoardRow(pp *protocol.PurposeView) bool {
	return pp.CastSpells == "treasure_paid" || pp.Fires == "you_draw" || pp.Fires == "opponent_artifact_dies" ||
		pp.TargetCounters > 0 || pp.LifeGainPayoff != nil || pp.DiscardPayoff != nil ||
		pp.GraveyardReturn != nil || pp.CopiesToken || pp.TreasureExtraMana > 0 || pp.ExtraLandDrops > 0
}

// classLevelBoardValue is what the rows and anthems of a level-up that
// this slice prices add; zero with the switch off.
func (p *Policy) classLevelBoardValue(st *state, self *protocol.CardView, row *protocol.ActivatedAbilityView) float64 {
	if !p.cfg.PriceClassLevelBoard || st.view == nil || st.seat == nil {
		return 0
	}
	v := 0.0
	for i := range row.LevelAdds {
		if pp := &row.LevelAdds[i]; classLevelBoardRow(pp) {
			v += p.classLevelBoardRowValue(st, self, row, pp)
		}
	}
	for _, a := range row.LevelAnthems {
		for _, id := range a.Creatures {
			c := st.bf[id]
			if c == nil || !isCreature(c) {
				continue
			}
			grown := *c
			grown.Power += a.Power
			grown.Toughness += a.Toughness
			d := st.w.CreatureValue(&grown) - st.w.CreatureValue(c)
			if c.Controller != st.me {
				d = -d
			}
			v += d
		}
	}
	return max(v, 0)
}

func (p *Policy) classLevelBoardRowValue(st *state, self *protocol.CardView, row *protocol.ActivatedAbilityView, pp *protocol.PurposeView) float64 {
	counter := 0.0
	if st.canCounterACreature() {
		counter = (st.w.Power + st.w.Toughness) * float64(st.counterMultiplier())
	}
	switch {
	case pp.TreasureExtraMana > 0:
		// One more one-shot mana per Treasure, priced as another
		// Treasure is (foodTreasureValue).
		n, _ := st.treasuresAfter(row)
		each := st.w.ManaSource / 2
		if st.handNeedsMana() {
			each = st.w.ManaSource
		}
		return each * float64(n*pp.TreasureExtraMana)
	case pp.ExtraLandDrops > 0:
		return p.extraLandDropValue(st, pp.ExtraLandDrops, self)
	case pp.LifeGainPayoff != nil:
		l := protocol.LandfallPayoffView(*pp.LifeGainPayoff)
		if counter == 0 {
			l.Counters = 0
		}
		return st.levelFirings(p.cfg, self, &protocol.PurposeView{Fires: "life_gain"}) * st.landfallRowValue(p.cfg, &l)
	case pp.DiscardPayoff != nil:
		if len(st.seat.Hand.Cards) == 0 || !st.hasAttackers(self) {
			return 0
		}
		d := pp.DiscardPayoff
		once := p.cfg.TokenWeight*float64(d.Tokens) + p.cfg.DamageToOpponent*float64(d.DamageEachOpponent*len(st.opps))
		return once * engineTurns * engineCombatShare
	case pp.GraveyardReturn != nil:
		return st.graveyardReturnValue(pp.GraveyardReturn)
	case pp.CopiesToken:
		return st.bestOwnTokenValue()
	case pp.CastSpells == "treasure_paid":
		v := 0.0
		for _, mv := range st.treasurePaidCasts(self, row) {
			once := st.firingValue(p.cfg, pp)
			if pp.DamageEachOpponentCastMV {
				once += p.cfg.DamageToOpponent * float64(mv*len(st.opps))
			}
			v += once
		}
		return v
	}
	once := st.firingValue(p.cfg, pp) + float64(pp.TargetCounters)*counter
	switch pp.Fires {
	case "you_draw":
		return once * engineTurns
	case "you_attack":
		if !st.hasAttackers(self) {
			return 0
		}
		return once * engineTurns * engineCombatShare
	case "opponent_artifact_dies":
		return once * float64(min(st.opponentsCrackableTokens(), engineTurns))
	}
	return 0
}

// canCounterACreature reports whether the bot controls a creature that
// can have a counter put on it.
func (st *state) canCounterACreature() bool {
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isCreature(b) && !b.CantHaveCounters {
			return true
		}
	}
	return false
}

// treasuresAfter is the Treasures the bot has left once it has paid for
// row, and the mana one makes. The payment takes the untapped repeatable
// sources first and a Treasure only for the rest, as the engine's
// auto-tapper does. A tapped Treasure (Alchemist's Talent's own two enter
// tapped) is kept: it untaps for the next turn.
func (st *state) treasuresAfter(row *protocol.ActivatedAbilityView) (n, each int) {
	open := 0
	untapped := 0
	each = 1
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		if hasSubtypeWord(c, "treasure") {
			for i := range c.ManaAbilities {
				if ab := &c.ManaAbilities[i]; ab.SacrificeCost && !ab.AddsNoMana {
					each = max(each, manaAmount(ab.Produced))
				}
			}
			n++
			if !c.Tapped {
				untapped++
			}
			continue
		}
		if !c.Tapped && !(isCreature(c) && c.SummoningSick && !hasKeyword(c, "haste")) {
			open += repeatableMana(c)
		}
	}
	short := max(manaValue(row.ManaCost, 0)-open, 0)
	return n - min((short+each-1)/each, untapped), each
}

// treasurePaidCasts is the mana value of each spell the bot expects to
// pay for with Treasure mana over engineTurns, with its Class levelled
// through row. The auto-tapper cracks a Treasure only for mana the
// repeatable sources cannot make, so a turn's spells are paid from those
// first and only the ones past them count. Each turn takes the dearest
// nonland cards in hand it can pay for, at most classCastsPerTurn. No
// Treasure yet to be made, card yet to be drawn or commander is counted.
func (st *state) treasurePaidCasts(self *protocol.CardView, row *protocol.ActivatedAbilityView) []int {
	treasures, each := st.treasuresAfter(row)
	if treasures <= 0 {
		return nil
	}
	var hand []int
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if mv := manaValue(c.ManaCost, 0); c.InstanceID != self.InstanceID && !isLand(c) && mv > 0 {
			hand = append(hand, mv)
		}
	}
	slices.Sort(hand)
	slices.Reverse(hand)
	repeatable := st.manaSources()
	var paid []int
	for turn := 0; turn < engineTurns && treasures > 0; turn++ {
		budget := repeatable + treasures*each
		spent, casts := 0, 0
		var left []int
		for _, mv := range hand {
			if casts == classCastsPerTurn || spent+mv > budget {
				left = append(left, mv)
				continue
			}
			spent += mv
			casts++
			if spent > repeatable {
				paid = append(paid, mv)
			}
		}
		hand = left
		treasures -= (max(spent-repeatable, 0) + each - 1) / each
	}
	return paid
}

// graveyardReturnValue is what the cards r takes from the bot's own
// graveyard are worth: a card to hand at Weights.Hand, a permanent put
// onto the battlefield at its board value, the best first.
func (st *state) graveyardReturnValue(r *protocol.GraveyardReturnView) float64 {
	var vals []float64
	for i := range st.seat.Graveyard.Cards {
		c := &st.seat.Graveyard.Cards[i]
		if !returnKindMatches(c, r.Kind) {
			continue
		}
		if r.ToHand {
			vals = append(vals, st.w.Hand)
		} else {
			vals = append(vals, st.w.permanentValue(c))
		}
	}
	slices.Sort(vals)
	slices.Reverse(vals)
	v := 0.0
	for _, x := range vals[:min(len(vals), r.Cards)] {
		v += max(x, 0)
	}
	return v
}

// returnKindMatches reports whether graveyard card c is of a
// GraveyardReturn's kind.
func returnKindMatches(c *protocol.CardView, kind string) bool {
	switch kind {
	case "creature":
		return isCreature(c)
	case "artifact":
		return isType(c, "artifact")
	case "instant_or_sorcery":
		return isType(c, "instant") || isType(c, "sorcery")
	case "noncreature_nonland_permanent":
		return !isCreature(c) && !isLand(c) && isPermanentSpell(c)
	case "card":
		// #7975: any card (Den Protector's turned-face-up return).
		return true
	}
	return false
}

// bestOwnTokenValue is the board value of the best token the bot
// controls, a legendary one left out: its copy would leave only one of
// the two (CR 704.5j).
func (st *state) bestOwnTokenValue() float64 {
	best := 0.0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.IsToken && !isLegendaryLine(b.TypeLine) {
			best = max(best, st.permanentValue(b))
		}
	}
	return best
}

// opponentsCrackableTokens is the artifact tokens the bot's living
// opponents control that sacrifice themselves for an ability.
func (st *state) opponentsCrackableTokens() int {
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me || !b.IsToken || !isType(b, "artifact") || isCreature(b) {
			continue
		}
		if ev := st.evals[b.Controller]; ev == nil || ev.Eliminated {
			continue
		}
		cracks := slices.ContainsFunc(b.ActivatedAbilities, func(r protocol.ActivatedAbilityView) bool { return r.SacrificeSelf }) ||
			slices.ContainsFunc(b.ManaAbilities, func(r protocol.ManaAbilityView) bool { return r.SacrificeCost })
		if cracks {
			n++
		}
	}
	return n
}
