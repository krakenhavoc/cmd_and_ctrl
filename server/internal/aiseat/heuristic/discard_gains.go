package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_gains.go is #7242's Config.DiscardSeesGains: what a discard GETS
// the bot, beside the discard payoffs of its other permanents
// (discard_payoff.go). A discard was priced by what the card is worth in
// hand alone, so the bot could not see that
//
//   - the row asking for the discard draws more for some cards: Lord
//     Windgrace's +2 draws two for a land (judged-7effab8e-569-s1). The
//     row declares it (`discard_payoff.draws`).
//   - a land in the graveyard can still be played, under Titania, Nature's
//     Force (judged-14a6038e-1834-s1), or put onto the battlefield, by
//     Windgrace's −3. It keeps FuelRecast of its worth, as a flashback
//     card does.
//   - a creature in the graveyard is a reanimation spell's target:
//     Persist, in hand with the mana to cast it, makes the most expensive
//     creature the discard (judged-935cfff3-971-s3). The best creature
//     named is worth its body on the battlefield, less what the spell
//     could already return.
//
// Which cards, and by what, the server says in the seat's
// `hand_from_graveyard`: the engine's own permissions and target clauses,
// so a legendary creature is no gain for Persist. A permanent that exiles
// the bot's discards (`exiles_discard`) takes the last two away; where it
// may (Currency Converter), the bot keeps the creature it means to return.

// discardGains is what discarding the cards `named` gets the bot, for the
// prompt ch, or for the cleanup discard with ch nil.
func (p *Policy) discardGains(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.DiscardSeesGains || len(named) == 0 || st.seat == nil {
		return 0
	}
	forced := false
	if ch != nil {
		// A discard_from_hand is a discard by its kind. A choose_cards over
		// the hand can ask for something else with no destination declared
		// (a card to exile), so there the prompt's own words decide, as
		// for a rummage's draws (rummage.go).
		if ch.FromPlayer != st.me || ch.ChooseDestination != "" ||
			(ch.Kind != choiceDiscardFromHand && !strings.Contains(strings.ToLower(ch.Reason), "discard")) {
			return 0
		}
		forced = st.opponentForcedDiscard(ch)
	}
	v := p.discardRowDraws(st, ch, named)
	exiled := st.exilesDiscards()
	if exiled == exilesDiscardAlways {
		return v
	}
	best := 0.0
	for i := range st.seat.HandFromGraveyard {
		use := &st.seat.HandFromGraveyard[i]
		c := st.mine[use.Card]
		if c == nil || !slices.Contains(named, use.Card) || (forced && c.DiscardByOpponent != "" && c.DiscardByOpponent != "trigger") {
			continue
		}
		if isLand(c) {
			if p.cfg.DiscardLandBeforeDrop && st.replaysLand(c) {
				// Counted already: keepFromDiscard (discard_land_first.go)
				// charges next to nothing for giving it up.
				continue
			}
			if exiled == "" && (use.Playable || slices.ContainsFunc(use.ReturnedBy, st.returnsAnotherLand)) {
				v += p.cfg.FuelRecast * st.handKeepValue(p.cfg, c)
			}
			continue
		}
		for _, by := range use.ReturnedBy {
			if slices.Contains(named, by) {
				continue // the reanimation is discarded too
			}
			if lt := st.reanimationReady(p.cfg, by); lt != nil {
				// A card that returns itself comes back once: the larger
				// of the two credits, not both (discard_return.go).
				best = max(best, st.returnedWorth(c)-st.bestReturnable(lt)-st.returnCredit(p.cfg, c))
				continue
			}
			// #8543 (conditional_returns.go): Victimize, by what it
			// would return more, less its sacrifice.
			if gain := p.returnTermsDiscardGain(st, by, c); gain > 0 {
				best = max(best, gain-st.returnCredit(p.cfg, c))
			}
		}
	}
	return v + best
}

// discardRowDraws is what the cards the asking row draws for this discard,
// on top of the ones it always draws, are worth: Weights.Unknown each, by
// the library clock (rummage.go).
func (p *Policy) discardRowDraws(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if ch == nil {
		return 0
	}
	src := st.bf[ch.Source]
	if src == nil {
		return 0
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID != ch.Source || it.Controller != st.me || it.Kind != "activated" {
			continue
		}
		for j := range src.ActivatedAbilities {
			row := &src.ActivatedAbilities[j]
			if row.Label != it.Label || row.Purpose == nil || row.Purpose.DiscardPayoff == nil || row.Purpose.DiscardPayoff.Draws <= 0 {
				continue
			}
			d := row.Purpose.DiscardPayoff
			if !slices.ContainsFunc(named, func(id string) bool { return st.mine[id] != nil && discardPayoffMatches(d, st.mine[id]) }) {
				return 0
			}
			base, _ := p.libraryDraws(st, float64(row.Purpose.Draws))
			kept, decks := p.libraryDraws(st, float64(row.Purpose.Draws+d.Draws))
			if decks {
				return suicideValue
			}
			return st.w.Unknown * (kept - base)
		}
		return 0
	}
	return 0
}

// The values of PurposeView.ExilesDiscard.
const (
	exilesDiscardMay    = "may"
	exilesDiscardAlways = "always"
)

// exilesDiscards is whether a permanent the bot controls exiles what the
// bot discards: "always", "may", or "" for none.
func (st *state) exilesDiscards() string {
	out := ""
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		switch rowExilesDiscard(c) {
		case exilesDiscardAlways:
			return exilesDiscardAlways
		case exilesDiscardMay:
			out = exilesDiscardMay
		}
	}
	return out
}

func rowExilesDiscard(c *protocol.CardView) string {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Purpose != nil && r.Purpose.ExilesDiscard != "" {
			return r.Purpose.ExilesDiscard
		}
	}
	return ""
}

// reanimatingRow is the activated row of permanent c that declares a
// reanimation and that the bot can pay on its next turn: a loyalty cost
// its counters cover, or mana (and a tap) its sources make. Nil if none.
func (st *state) reanimatingRow(c *protocol.CardView) *protocol.ActivatedAbilityView {
	for i := range c.ActivatedAbilities {
		r := &c.ActivatedAbilities[i]
		if r.LegalTargets == nil || !purposeReanimates(r.Purpose) {
			continue
		}
		if r.LoyaltyCost != nil {
			if !r.LoyaltyCostX && c.Counters["loyalty"]+*r.LoyaltyCost >= 0 {
				return r
			}
			continue
		}
		cost := r.ManaCost
		if r.ChargedManaCost != nil {
			cost = *r.ChargedManaCost
		}
		if rowCostsOnlyManaAndTaps(r) && manaValue(cost, 0) <= st.manaSources() {
			return r
		}
	}
	return nil
}

// reanimationReady is the legal targets now of the reanimation `id`, a card
// in the bot's hand its mana can cast or a permanent of its own, or nil
// when it can't use it.
func (st *state) reanimationReady(cfg Config, id string) *protocol.LegalTargetsView {
	if c := st.bf[id]; c != nil {
		if r := st.reanimatingRow(c); r != nil {
			return r.LegalTargets
		}
		return nil
	}
	c := st.mine[id]
	if c == nil || c.AdditionalCost != nil || !reanimates(c) || st.manaShort(cfg, c, st.manaSources(), "") > 0 {
		return nil
	}
	if c.LegalTargets == nil {
		return &protocol.LegalTargetsView{}
	}
	return c.LegalTargets
}

// returnsAnotherLand reports whether the bot's permanent `id` can return
// one more land than the bot's graveyard already gives it.
func (st *state) returnsAnotherLand(id string) bool {
	c := st.bf[id]
	if c == nil {
		return false
	}
	r := st.reanimatingRow(c)
	if r == nil {
		return false
	}
	lands := 0
	for _, t := range r.LegalTargets.Cards {
		if g := st.graveyard[t]; g != nil && isLand(g) {
			lands++
		}
	}
	return r.LegalTargets.Max == 0 || lands < r.LegalTargets.Max
}

// returnedWorth is what c is worth on the battlefield, reanimationValue's
// price.
func (st *state) returnedWorth(c *protocol.CardView) float64 {
	if isCreature(c) {
		return st.w.CreatureValue(c)
	}
	return st.w.permanentValue(c)
}

// bestReturnable is the worth of the best card a reanimation could return
// already.
func (st *state) bestReturnable(lt *protocol.LegalTargetsView) float64 {
	best := 0.0
	for _, id := range lt.Cards {
		if g := st.graveyard[id]; g != nil {
			best = max(best, st.returnedWorth(g))
		}
	}
	return best
}

// keepsDiscardToReturn reports whether a "you may exile that card from
// your graveyard" (Currency Converter) should be declined: the card is the
// best the bot's reanimation can return, and worth more on the battlefield
// than the token exiling it buys.
func (p *Policy) keepsDiscardToReturn(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.DiscardSeesGains || ch == nil || ch.Subject == nil || st.seat == nil {
		return false
	}
	src, c := st.bf[ch.Source], st.graveyard[ch.Subject.InstanceID]
	if src == nil || c == nil || isLand(c) || rowExilesDiscard(src) != exilesDiscardMay {
		return false
	}
	worth := st.returnedWorth(c)
	if worth <= st.convertTokenValue(p.cfg, false) {
		return false
	}
	returns := func(id string) bool {
		lt := st.reanimationReady(p.cfg, id)
		return lt != nil && slices.Contains(lt.Cards, c.InstanceID) && worth >= st.bestReturnable(lt)
	}
	for i := range st.seat.Hand.Cards {
		id := st.seat.Hand.Cards[i].InstanceID
		if returns(id) || p.returnTermsKeepGain(st, id, c) > st.convertTokenValue(p.cfg, false) {
			return true
		}
	}
	for _, b := range st.bfCards() {
		id := b.InstanceID
		if b.Controller == st.me && returns(id) {
			return true
		}
	}
	return false
}
