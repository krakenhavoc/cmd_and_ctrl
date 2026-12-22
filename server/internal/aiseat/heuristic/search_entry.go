package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_entry.go: a land search weighs how the land enters (#6634,
// Config.SearchUntappedLands).
//
// landColorFit prices a searched land by the colours it makes, so a
// fetch with Infernal Grasp in hand and only a Mountain untapped took
// Raffine's Tower (three colours, enters tapped) over Underground Sea
// (two, enters untapped), and the Grasp could not be held up
// (judged-7d148c25-702-s1). Two prices now ride on top:
//
//   - a land that enters tapped by its own text (land_entry "tapped": a
//     tri-land, a gain land) costs the gap between Weights.ManaSource and
//     Weights.TappedManaSource, the price putGain already charges a land
//     put onto the battlefield tapped;
//   - a land that enters untapped (land_entry "untapped", or a basic)
//     and makes a card in hand castable that is not castable now earns
//     landUnlockBonus, the bonus the land drop already gives such a land
//     over a tapped one (land_order.go).
//
// A land whose entry the view does not state (a shock land's "unless
// you pay 2 life") gets neither. The view does not say where a search
// puts the card, so a search that puts every land onto the battlefield
// tapped (Evolving Wilds) is priced the same way; there the order among
// lands that meet the hand equally is all it changes.
//
// Config.SearchLandFit (#7184) adds two more:
//
//   - a land that asks for life to enter untapped (land_entry "pay_life":
//     Watery Grave) costs the cheaper of searchEntryLife life at
//     LifeCostValue and the tapped gap, whichever way the bot answers
//     the entry prompt, while one more untapped mana buys something
//     this turn (untappedManaBuysSomething, the entry prompt's own
//     test); otherwise it enters tapped for free and costs only
//     searchEntryTie, so Underground Sea beats it
//     (judged-6946637d-1115-s3) and a shockland still beats a basic
//     that makes one of its colours;
//   - the unlock is also read at the bot's next main phase, every source
//     it controls untapped and the commander counted (nextTurnUnlock).
//     In judged-ab85b87b-617-s0 the bot's lands were tapped when an
//     opponent's Path to Exile offered it a basic: an Island "unlocked"
//     a one-mana blue spell its untapped Hallowed Fountain casts next
//     turn anyway, while only a Forest casts Kynaios and Tiro. With both
//     unlocking something, landColorFit decides, and green is the colour
//     the bot has no source of.

// searchEntryLife is the life a shockland asks to enter untapped, the
// usual price of land_entry "pay_life" (the view does not carry it).
const searchEntryLife = 2

// searchEntryTie is what a pay_life entry costs when the bot would let
// the land enter tapped: below an otherwise equal land that asks
// nothing, and under any colour landColorFit tells apart.
const searchEntryTie = 0.02

// landUnlockBonus is land_order.go's bonus for an untapped land that
// makes a spell in hand castable.
const landUnlockBonus = 0.25

// searchEntryValue is what the way a searched card enters adds to its
// search price. Zero for a nonland and with the knob off.
func (p *Policy) searchEntryValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.SearchUntappedLands || c == nil || !isLand(c) {
		return 0
	}
	gap := st.w.ManaSource - st.w.TappedManaSource
	if c.Purpose != nil && c.Purpose.LandEntry == "tapped" {
		return -gap + p.nextTurnUnlockAnyEntry(st, c)
	}
	if p.cfg.SearchLandFit && c.Purpose != nil && c.Purpose.LandEntry == "pay_life" {
		if !st.untappedManaBuysSomething() {
			return -searchEntryTie + p.nextTurnUnlockAnyEntry(st, c)
		}
		return -min(gap, st.w.LifeCostValue(st.myLife(), searchEntryLife))
	}
	if p.landEntersUntapped(st, c) {
		if p.landUnlocksSpell(st, c) || p.cfg.SearchLandFit && p.nextTurnUnlock(st, c) {
			return landUnlockBonus
		}
		return 0
	}
	return p.nextTurnUnlockAnyEntry(st, c)
}

// nextTurnUnlock reports that land makes a card in hand, or the
// commander at its current tax, castable at the bot's next main phase
// (nextTurnWith: every permanent it controls untapped) that is not
// castable there without it. The same cost reading as landUnlocksSpell
// and landUnlocksCommander: printed costs only, no X, no additional cost.
func (p *Policy) nextTurnUnlock(st *state, land *protocol.CardView) bool {
	if st.seat == nil {
		return false
	}
	mm := p.manaModel(st)
	before := st.nextTurnWith().manaAvailable(mm)
	after := st.nextTurnWith(land).manaAvailable(mm)
	unlocks := func(card *protocol.CardView, zone string, tax int) bool {
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil || strings.Contains(card.ManaCost, "{X}") {
			return false
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.generic += tax
		cost.admits = st.castAdmits(card, zone, card.ActiveFace, 0)
		if _, ok := payMana(append([]manaUnit(nil), before...), cost, nil); ok {
			return false
		}
		_, ok := payMana(append([]manaUnit(nil), after...), cost, nil)
		return ok
	}
	for i := range st.seat.Hand.Cards {
		if unlocks(&st.seat.Hand.Cards[i], "hand", 0) {
			return true
		}
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if unlocks(c, "command", 2*st.seat.CommanderCasts[c.InstanceID]) {
			return true
		}
	}
	return false
}

// nextTurnUnlockAnyEntry is landUnlockBonus for a searched land that
// enters tapped (by its own text, a shockland let in tapped, or a search
// that puts it tapped) when it makes a card castable at the bot's next
// main phase (nextTurnUnlock), Config.SearchNextTurnAnyEntry (#7184).
// By then it is untapped like any other land. Without it the bonus went
// only to a land that enters untapped, so Three Visits took a Forest
// over Overgrown Tomb, which unlocks Tyvar next turn just the same and
// adds black (audit game 62968b88, seat 3, turn 2).
//
// Only while one more untapped mana buys nothing this turn
// (untappedManaBuysSomething), when entering tapped costs nothing. While
// it buys something, the land that enters untapped keeps the edge: in
// judged-7d148c25-702-s1 Underground Sea casts Infernal Grasp now, and
// Hallowed Fountain, which would only cast Teval next turn, must not tie
// it. Zero otherwise.
func (p *Policy) nextTurnUnlockAnyEntry(st *state, c *protocol.CardView) float64 {
	if !p.cfg.SearchNextTurnAnyEntry || !p.cfg.SearchLandFit || st.untappedManaBuysSomething() || !p.nextTurnUnlock(st, c) {
		return 0
	}
	return landUnlockBonus
}
