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
func (p *Policy) searchEntryValue(st *state, c *protocol.CardView, ch *protocol.PendingChoiceView) float64 {
	if !p.cfg.SearchUntappedLands || c == nil || !isLand(c) {
		return 0
	}
	if v, ok := p.searchDestEntryValue(st, c, ch); ok {
		return v
	}
	gap := st.w.ManaSource - st.w.TappedManaSource
	entry := p.searchedLandEntry(st, c) // #7266
	if entry == "tapped" {
		return -gap + p.nextTurnUnlockAnyEntry(st, c)
	}
	if p.cfg.SearchLandFit && entry == "pay_life" {
		if !st.untappedManaBuysSomething(false) {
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
	return p.nextTurnUnlockDrop(st, land, false)
}

// nextTurnUnlockDrop is nextTurnUnlock. With Config.NextTurnHandLand
// (#7184) next turn's land drop is counted too: one land from the hand
// that can enter untapped (landEntersUntapped, or a shockland's
// pay_life) is played beside what the bot controls, the best one for
// each card, both without the searched land and with it. A card one of
// those lands casts anyway is no unlock. landIsTheDrop marks a searched
// land headed for the hand that is itself next turn's land drop, so no
// second land joins it. judged-4e4c3f58-458-s3 (judged24): Kodama's
// Reach's Plains "unlocked" Atraxa ({G}{W}{U}{B}) next turn, but the
// Godless Shrine in hand casts her as well, and only a Forest fixed the
// deck's green.
func (p *Policy) nextTurnUnlockDrop(st *state, land *protocol.CardView, landIsTheDrop bool) bool {
	if st.seat == nil {
		return false
	}
	mm := p.manaModel(st)
	before := [][]manaUnit{st.nextTurnWith().manaAvailable(mm)}
	after := [][]manaUnit{st.nextTurnWith(land).manaAvailable(mm)}
	if p.cfg.NextTurnHandLand {
		for i := range st.seat.Hand.Cards {
			h := &st.seat.Hand.Cards[i]
			if !isLand(h) || h.InstanceID == land.InstanceID || !p.handLandUntappedNextTurn(st, h) {
				continue
			}
			before = append(before, st.nextTurnWith(h).manaAvailable(mm))
			if !landIsTheDrop {
				after = append(after, st.nextTurnWith(land, h).manaAvailable(mm))
			}
		}
	}
	pays := func(pools [][]manaUnit, cost manaCost) bool {
		for _, pool := range pools {
			if _, ok := payMana(append([]manaUnit(nil), pool...), cost, nil); ok {
				return true
			}
		}
		return false
	}
	unlocks := func(card *protocol.CardView, zone string, tax int) bool {
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil || strings.Contains(card.ManaCost, "{X}") {
			return false
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.generic += tax
		cost.admits = st.castAdmits(card, zone, card.ActiveFace, 0)
		return !pays(before, cost) && pays(after, cost)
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
	if !p.cfg.SearchNextTurnAnyEntry || !p.cfg.SearchLandFit || st.untappedManaBuysSomething(false) || !p.nextTurnUnlock(st, c) {
		return 0
	}
	return landUnlockBonus
}

// searchDestEntryValue is searchEntryValue for a search whose prompt
// says where the land goes, when that leaves it no use this turn
// (Config.SearchReadsDest, #7184). ok is false where searchEntryValue's
// own reading stands: the switch off, a prompt that does not say, a
// land the search puts onto the battlefield as its own text says, and a
// land headed for the hand while a land drop is left to play it.
//
//   - Onto the battlefield tapped by the search's own text (Cultivate's
//     and Kodama's Reach's first land, Rampant Growth): every option
//     enters tapped, so a land's own enters-tapped clause costs it
//     nothing more and none unlocks a card this turn; only the next-turn
//     unlock (nextTurnUnlock) is counted.
//   - Into the hand with the turn's land drops spent: the land is played
//     next turn at the earliest. judged-0ffa0b68-1280-s2 (judged23):
//     Kodama's Reach's second basic went to the hand after the land drop,
//     and a Swamp "unlocked" Liliana, Dreadhorde General this turn
//     (landUnlocksSpell), so it beat the Forest the deck's only colour
//     gap asked for. Its own enters-tapped clause still costs the tapped
//     gap, as the land drop will pay it next turn, and a shockland
//     still ties below an otherwise equal land (searchEntryTie).
func (p *Policy) searchDestEntryValue(st *state, c *protocol.CardView, ch *protocol.PendingChoiceView) (float64, bool) {
	if !p.cfg.SearchReadsDest || ch == nil || st.seat == nil {
		return 0, false
	}
	var next float64
	if p.cfg.SearchLandFit && p.nextTurnUnlockDrop(st, c, ch.SearchDest == "hand") {
		next = landUnlockBonus
	}
	switch ch.SearchDest {
	case "battlefield":
		if !ch.SearchEntersTapped {
			return 0, false
		}
		if p.untapsEnteringLands(st) && p.ownLandEntry(st, c) != "tapped" && p.landUnlocksSpell(st, c) {
			// #7631: it is untapped at once, so what it casts is cast now.
			return landUnlockBonus, true
		}
		return next, true
	case "hand":
		if st.seat.LandsPlayedThisTurn < st.seat.LandDropsPerTurn {
			return 0, false
		}
		if c.Purpose != nil {
			entry := c.Purpose.LandEntry
			if p.cfg.PriceLandWorth {
				// #7612: next turn's entry, by the board and the hand.
				entry = p.searchedLandEntry(st, c)
			}
			switch entry {
			case "tapped":
				return -(st.w.ManaSource - st.w.TappedManaSource) + next, true
			case "pay_life":
				return -searchEntryTie + next, true
			}
		}
		return next, true
	}
	return 0, false
}

// handLandUntappedNextTurn reports that a land in the bot's hand can be
// played untapped next turn: it enters untapped (landEntersUntapped), or
// it asks for life to (a shockland's land_entry "pay_life").
func (p *Policy) handLandUntappedNextTurn(st *state, h *protocol.CardView) bool {
	if h.Purpose != nil && h.Purpose.LandEntry == "pay_life" {
		return true
	}
	return p.landEntersUntapped(st, h)
}
