package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_pick_answer.go is Config.LookPicksPriceAnswers (#7623): removal
// taken from a look into the bot's hand is worth what it removes.
//
// libraryPickValue prices an instant or sorcery by its mana value, so a
// one-mana removal spell was worth one card (1.20) whatever faced the bot.
// At 12 life, with Aurelia, the Law Above having hit it for 8, Dragonlord
// Ojutai took an Esper Sentinel over Pongify (judged-391e1346-1611-s3 with
// the look's purposes stamped).
//
// With the switch on, a removal spell the bot can cast is worth at least
// the removal price (cardTargetValue, the price its cast will get) of the
// best opposing creature it can remove. Each removal spell already in hand,
// or named earlier in the same answer, is taken to answer a better one
// first, so a second is priced at the second-best creature.
//
// That price holds an opposing commander at its tax and one turn of its
// body, because it comes back. One that has hit the bot and kills it by
// life within commanderClockHits more hits is worth its hits' share of the
// price without the cap, as clockedRemovalValue has it for commander damage.
//
// A look's options carry their legal targets (#7147), so a creature the
// spell can't target (Doom Blade and a black one) is not counted. Nor is a trade that gives back as much
// as it removes: Pongify's 3/3 for a 2/2.
//
// Left at the old price:
//
//   - a "permanent" target: lookAnswerValue (look_answer.go) prices it by
//     the option's legal targets, which leave out what Naturalize can't hit;
//   - a bounce, a bite, a shrink, and damage of a variable amount;
//   - every pick while the bot still needs its next land (fewer than
//     LandsWanted sources and no land in hand);
//   - a search of the whole library, where only this one class of card
//     would be priced by the board.

// answerPickValue is the removal price of the best opposing creature that
// removal c, taken into hand, is left to answer. `named` is how many
// removal spells the same answer has already named. Zero when the rule has
// no opinion on c.
func (st *state) answerPickValue(cfg Config, ch *protocol.PendingChoiceView, c *protocol.CardView, named int) float64 {
	if !cfg.LookPicksPriceAnswers || ch.Kind == choiceSearchLibrary || !isCreatureRemoval(c) {
		return 0
	}
	sources := st.manaSources()
	if st.manaShort(cfg, c, sources, "") > 0 {
		return 0
	}
	lands, held := 0, named
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		switch {
		case isLand(h):
			lands++
		case isRemovalSpell(h) && h.TargetMode != "" && h.TargetMode != "stack_spell" && h.TargetMode != "stack_item" && st.manaShort(cfg, h, sources, "") == 0:
			held++
		}
	}
	if lands == 0 && sources < cfg.LandsWanted {
		return 0
	}
	var prices []float64
	for i := range st.view.Battlefield.Cards {
		if b := &st.view.Battlefield.Cards[i]; st.opposes(b) && removesCreature(c, b) && (c.LegalTargets == nil || slices.Contains(c.LegalTargets.Cards, b.InstanceID)) {
			prices = append(prices, st.answerPrice(cfg, b))
		}
	}
	if held >= len(prices) {
		return 0
	}
	slices.Sort(prices)
	best := prices[len(prices)-1-held]
	if best <= st.removalReturnPrice(cfg, c) {
		return 0
	}
	return best
}

// opposes reports whether a live opponent controls b.
func (st *state) opposes(b *protocol.CardView) bool {
	for _, o := range st.opps {
		if o.ID == b.Controller {
			return !o.Eliminated
		}
	}
	return false
}

// isCreatureRemoval reports whether c is an instant or sorcery whose one
// declared effect on a target creature is to remove it, for good or by a
// fixed amount of damage.
func isCreatureRemoval(c *protocol.CardView) bool {
	if c == nil || !isRemovalSpell(c) || c.TargetMode != "creature" && c.TargetMode != "any" || c.Purpose.RemovesByBounce {
		return false
	}
	e := entryAt(c.Purpose, 0)
	if e == nil {
		// "Any target" is damage, and damage with no amount is unknown.
		return c.TargetMode == "creature"
	}
	return !e.DamageIsX && e.DamagePerTapped == 0 && !e.Bites && e.UntilEndOfTurn == "" && e.Lasting == "" && !e.Flickers && !e.PhasesOut &&
		(e.Damage > 0 || c.TargetMode == "creature")
}

// removesCreature reports whether creature removal c, cast by the bot,
// removes opposing permanent b.
func removesCreature(c, b *protocol.CardView) bool {
	if !isCreature(b) || hasKeyword(b, "hexproof") || hasKeyword(b, "shroud") || protectedFrom(b, c) {
		return false
	}
	if e := entryAt(c.Purpose, 0); e != nil && e.Damage > 0 {
		return damageKills(c, b, e.Damage)
	}
	return c.Purpose.RemovesByExile || !hasKeyword(b, "indestructible")
}

// answerPrice is opposing creature b's removal price, with the commander
// cap eased for one on a life clock (see the file comment).
func (st *state) answerPrice(cfg Config, b *protocol.CardView) float64 {
	capped := st.cardTargetValue(cfg, b.InstanceID)
	p := combatPower(b)
	if !cfg.NetRemoval || !b.IsCommander || st.seat == nil || p <= 0 || st.seat.CommanderDamage[b.InstanceID] <= 0 {
		return capped
	}
	hits := (max(st.seat.Life, 1) + p - 1) / p
	if hits > commanderClockHits {
		return capped
	}
	open := cfg
	open.NetRemoval = false
	return capped + max(st.cardTargetValue(open, b.InstanceID)-capped, 0)/float64(hits)
}
