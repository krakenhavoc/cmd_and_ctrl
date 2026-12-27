package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_put.go is Config.PriceExilePuts (#3615 judged21): a choose_cards
// pick that puts one of the bot's own exiled cards onto the battlefield
// (Winter, Cynical Opportunist's delirium: "put a permanent card from
// among them onto the battlefield with a finality counter on it").
//
// No other rule reads such a pick: valuePutOntoBattlefield wants the
// cards in hand and valueTakenFromGraveyard in the graveyard, so it fell
// to choose_cards' flat price and the enumerator's order chose. judged21
// saw Winter put Walking Ballista onto the battlefield, a 0/0 with X = 0
// that dies at once, over Demolisher Spawn, a 7/7 trample haste
// (judged-74c8f391-1827-s2).
//
// The pick is priced as valueTakenFromGraveyard prices a graveyard
// return, the take floor plus the card's cardValue, with one exception:
// a creature card whose printed toughness is 0 and whose mana cost has
// an {X} ("enters with X +1/+1 counters": Walking Ballista, Hangarback
// Walker) enters with X = 0 when it is put rather than cast, so it dies
// to state-based actions and is worth the floor.
// The prompt must declare the battlefield (game.ChooseOntoBattlefield),
// and every candidate must be in exile and owned by the bot. Off, as the
// arena's `heuristic-exileputflat`, the pick keeps the flat price.

// The pick before it, which cards to exile, was priced as a graveyard
// take: valueTakenFromGraveyard adds every named card's cardValue, so the
// bot exiled its whole graveyard (nine cards) where three cards of four
// types held the same best permanent (judged-b68c3f9c-1039-s1), and lost
// delirium and every later graveyard use for nothing. With the switch on
// that pick is priced by what it leads to: the best permanent among the
// named cards, as the put prices it, less exiledYardCost for each card
// exiled. The rule keys on the question's wording
// (WinterExileQuestionSuffix), as the hideaway rule does, and an aiseat
// test drives the real card to pin it.

// WinterExileQuestionSuffix ends the question Winter, Cynical
// Opportunist's delirium trigger asks before its put.
const WinterExileQuestionSuffix = "from your graveyard with four or more card types among them"

// exiledYardCost is what one card exiled from the bot's own graveyard
// costs it: small, so the smallest set holding the best permanent wins,
// and far under any card's worth on the battlefield.
const exiledYardCost = 0.05

// valueExileForPut scores one answer to Winter's exile pick; the second
// return is false when the rule has no opinion.
func (p *Policy) valueExileForPut(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceExilePuts || ch == nil || len(ch.Options) == 0 || st.seat == nil ||
		!strings.HasSuffix(ch.Reason, WinterExileQuestionSuffix) {
		return 0, false
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		o := &ch.Options[i]
		if st.graveyard[o.InstanceID] == nil || o.Owner != st.me {
			return 0, false
		}
		opts[o.InstanceID] = o
	}
	if len(named) == 0 {
		return 0, true
	}
	best := 0.0
	var put *protocol.CardView
	gone := make(map[string]bool, len(named))
	for _, id := range named {
		gone[id] = true
		c := opts[id]
		if c == nil || !isPermanentSpell(c) {
			continue
		}
		if p.putMillsShort(st, st.graveyard[id]) {
			// #8646 (enters_self_mill.go): the put may take it, and its
			// enters mill empties the library.
			return putMillsShortValue, true
		}
		v := libraryTakeFloor
		if !entersDeadWithoutX(c) {
			v += p.exiledPutWorth(st, c, false)
		}
		if v > best {
			best, put = v, st.graveyard[id]
		}
	}
	// #7643 (exile_put_board.go): and what the permanent put returns from
	// the graveyard this set leaves.
	best += p.enterReturnWorth(st, put, gone)
	return best - exiledYardCost*float64(len(named)), true
}

// valueExilePut scores one answer to such a pick; the second return is
// false when the rule has no opinion.
func (p *Policy) valueExilePut(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceExilePuts || ch == nil || len(ch.Options) == 0 || st.seat == nil {
		return 0, false
	}
	switch ch.ChooseDestination {
	case chooseOntoBattlefield, chooseOntoBattlefieldTapped:
	default:
		return 0, false
	}
	tapped := ch.ChooseDestination == chooseOntoBattlefieldTapped
	foreign := p.takesForeignExile(ch)
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		o := &ch.Options[i]
		if st.exile[o.InstanceID] == nil || (o.Owner != st.me && !foreign) {
			return 0, false
		}
		opts[o.InstanceID] = o
	}
	var v float64
	for _, id := range named {
		c := opts[id]
		if c == nil {
			continue
		}
		v += libraryTakeFloor
		if entersDeadWithoutX(c) {
			continue
		}
		v += p.exiledPutWorth(st, c, tapped)
	}
	return v, true
}

// TakeUnderYourControl ends the question of a put that takes another
// player's exiled cards for the chooser: Oblivion Sower's "put any number
// of these land cards onto the battlefield under your control".
const TakeUnderYourControl = "onto the battlefield under your control"

// takesForeignExile reports whether a battlefield put from exile takes
// the cards it names for the bot whoever owns them
// (Config.PriceForeignExilePuts, #6764 judged22). Oblivion Sower offers
// the lands an opponent owns in exile; each one named is a land the bot
// gets for nothing, so it is priced as the bot's own exiled card is.
// Without the switch, or for a put that does not say "under your
// control", another player's card keeps the rule out, as before: the
// pick then has choose_cards' flat price and the enumerator's first
// offer, choosing nothing, wins (judged-4edd8c21-588-s0).
func (p *Policy) takesForeignExile(ch *protocol.PendingChoiceView) bool {
	return p.cfg.PriceForeignExilePuts && strings.HasSuffix(ch.Reason, TakeUnderYourControl)
}

// entersDeadWithoutX reports whether a creature card put onto the
// battlefield, not cast, enters as a 0-toughness creature: printed
// toughness 0 and an {X} in its mana cost, so its "enters with X
// counters" counts zero. A permanent whose view carries counters or a
// positive toughness is never one.
func entersDeadWithoutX(c *protocol.CardView) bool {
	return isCreature(c) && c.Toughness == 0 && len(c.Counters) == 0 &&
		strings.Contains(c.ManaCost, "{X}")
}
