package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_count.go is Config.PriceGraveyardCount (#9163): a surveil or
// a discard that closes the graveyard count one of the bot's own
// creatures waits for is worth what that creature then gets.
//
// Seed 24920005, turn 3: Grim Flayer ("Delirium — gets +2/+2 as long as
// there are four or more card types among cards in your graveyard") was on
// the battlefield with an empty graveyard, and its surveil 3 showed Eternal
// Witness, a Forest and Demonic Covenant (a kindred enchantment): four card
// types. The bot kept all three on top, since a binned card was priced by
// its draw alone. The count is the creature's own `graveyard_count`,
// projected from its static (delirium: card_types 4; threshold: cards 7).
//
// Only a count the cards close is credited, with the P/T it adds and the
// keywords it grants its own source that it doesn't have yet, at the
// keyword table's price (bot374: Deathcap Cultivator's deathtouch in
// dsc-death-toll, Kessig Dire Swine's trample). An ability that waits for
// the count (Winter, Cynical Opportunist's end-step return) is not priced.

// graveyardCountGain is what putting binned into the bot's own graveyard
// adds through its creatures' graveyard counts.
func (p *Policy) graveyardCountGain(st *state, binned []*protocol.CardView) float64 {
	if !p.cfg.PriceGraveyardCount || len(binned) == 0 {
		return 0
	}
	gy := st.myGraveyardCards()
	var after []*protocol.CardView
	var v float64
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented || b.Purpose == nil || b.Purpose.GraveyardCount == nil || !isCreature(b) {
			continue
		}
		gc := b.Purpose.GraveyardCount
		kw := graveyardCountKeywordGain(st, b, *gc)
		if gc.Power <= 0 && gc.Toughness <= 0 && kw <= 0 {
			continue
		}
		if after == nil {
			after = append(slices.Clone(gy), binned...)
		}
		if graveyardCountMet(*gc, gy) || !graveyardCountMet(*gc, after) {
			continue
		}
		v += float64(gc.Power)*st.w.Power + float64(gc.Toughness)*st.w.Toughness + kw
	}
	return v
}

// graveyardCountKeywordGain is what gc's keywords add to b, at the
// keyword table's price, for each one b doesn't have already.
func graveyardCountKeywordGain(st *state, b *protocol.CardView, gc protocol.GraveyardCountView) float64 {
	if gc.Keywords == "" {
		return 0
	}
	var v float64
	for _, k := range strings.Split(gc.Keywords, ",") {
		if per := keywordTable[k]; per > 0 && !hasKeyword(b, k) {
			v += st.w.Keyword * per
		}
	}
	return v
}

// graveyardCountMet reports whether cards meet gc.
func graveyardCountMet(gc protocol.GraveyardCountView, cards []*protocol.CardView) bool {
	if gc.Cards > 0 && len(cards) < gc.Cards {
		return false
	}
	if gc.CardTypes > 0 {
		n := 0
		for _, t := range graveyardCardTypes {
			for _, c := range cards {
				if c != nil && typeLineWord(c.TypeLine, t) {
					n++
					break
				}
			}
		}
		if n < gc.CardTypes {
			return false
		}
	}
	return true
}

// graveyardCountDiscard is graveyardCountGain for the bot's own discard
// of named, when the discarded cards go to its graveyard.
func (p *Policy) graveyardCountDiscard(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	// discardGains' test of a discard: a discard_from_hand by its kind,
	// a pick over the hand by its prompt's words.
	if !p.cfg.PriceGraveyardCount || ch == nil || ch.FromPlayer != st.me || ch.ChooseDestination != "" ||
		(ch.Kind != choiceDiscardFromHand && !strings.Contains(strings.ToLower(ch.Reason), "discard")) ||
		st.exilesDiscards() != "" {
		return 0
	}
	var binned []*protocol.CardView
	for _, id := range named {
		if c := st.mine[id]; c != nil {
			binned = append(binned, c)
		}
	}
	return p.graveyardCountGain(st, binned)
}
