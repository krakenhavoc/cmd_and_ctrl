package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_short_color.go: a land search prefers the colour the hand is
// short of and the land type a payoff on the board asks for (#7343,
// Config.SearchFillsShortColor).
//
// searchColorFit sums a land's colours, each at 1/(1+sources), so a
// land making three colours the deck already has outscored a dual for
// the one colour it lacked. judged33 found three windows:
//
//   - judged-f89d3a49-881-s1: Three Visits took Canopy Vista, a third
//     white source, over Overgrown Tomb, the second black source
//     Yawgmoth, Thran Physician's {B}{B} needs;
//   - judged-9d38fcd0-1535-s1: Farseek took Raffine's Tower (white,
//     blue, black, all present) over Sacred Foundry, the dual for red,
//     the colour The Ur-Dragon's deck had least of;
//   - judged-5cc7c03c-972-s3: Rampant Growth took an Island beside an
//     Island in hand, while Titania, Nature's Force on the battlefield
//     makes a 5/3 for every Forest that enters.
//
// With the switch on, three things change for a searched land:
//
//   - its colour fit is its best colour's, plus landColorUnneeded for
//     each other colour it makes, so a colour the deck lacks outweighs
//     two it has;
//   - each colour it makes that a single card the bot needs asks for
//     more often than the bot has sources (battlefield and lands in
//     hand, searchColorSources) earns searchShortColorBonus: the land
//     is the one that lets that card be cast at all;
//   - each of the bot's landfall rows that pays only for a land subtype
//     (`land_subtype`, Titania's Forest) adds its payout when the land
//     has that subtype, at full share rather than the share of the
//     bot's lands that have it.

// searchShortColorBonus is what a searched land earns for each colour
// it makes that some card the bot needs cannot yet be paid in. It is
// above the gap between an untapped and a tapped mana source (0.45):
// a land that enters tapped costs one mana this turn, while a card
// short of a colour stays uncastable until another source comes.
const searchShortColorBonus = 0.5

// searchShortColorValue is searchColorFit's replacement with the switch
// on: the best-colour fit, the short-colour bonus and the subtype
// payoff. ok is false with the switch off.
func (st *state) searchShortColorValue(cfg Config, c *protocol.CardView) (v float64, ok bool) {
	if !cfg.SearchFillsShortColor || !cfg.SearchColorsAhead || cfg.LandColorNeed == 0 || c == nil || !isLand(c) {
		return 0, false
	}
	return st.searchBestColorFit(cfg, c) + st.searchShortColorFill(c) + st.searchSubtypePayoff(cfg, c) + st.searchedColorlessFill(cfg, c), true
}

// searchBestColorFit is searchColorFit with only the land's best colour
// counted in full and each other colour at landColorUnneeded.
func (st *state) searchBestColorFit(cfg Config, c *protocol.CardView) float64 {
	if cfg.LandColorNeed == 0 {
		return 0
	}
	need, have := st.searchColorNeed(), st.searchColorSources(c)
	if cfg.SearchReadsLandMana {
		st.searchHybridNeed(need)
	}
	best, n := 0.0, 0
	for k := range producedColors(c) {
		n++
		f := landColorUnneeded
		if need[k] > 0 {
			f = 1 / float64(1+have[k])
		}
		best = max(best, f)
	}
	if n == 0 {
		return 0
	}
	return cfg.LandColorNeed * (best + landColorUnneeded*float64(n-1))
}

// searchShortColorFill is searchShortColorBonus for each colour c makes
// whose sources fall short of the most pips of it on one card the bot
// needs (searchColorPipsMax).
func (st *state) searchShortColorFill(c *protocol.CardView) float64 {
	most, have := st.searchColorPipsMax(), st.searchColorSources(c)
	var v float64
	for k := range producedColors(c) {
		if have[k] < most[k] {
			v += searchShortColorBonus
		}
	}
	return v
}

// searchColorPipsMax is, per colour, the most pips of it on one card of
// searchColorNeed's: a card in hand, in the command zone, or the bot's
// own commander on the battlefield.
func (st *state) searchColorPipsMax() map[string]int {
	most := map[string]int{}
	note := func(cost string) {
		for k, n := range colorPips(cost) {
			most[k] = max(most[k], n)
		}
	}
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			note(st.seat.Hand.Cards[i].ManaCost)
		}
		for i := range st.seat.Command.Cards {
			note(st.seat.Command.Cards[i].ManaCost)
		}
	}
	for _, b := range st.bf {
		if b.Controller == st.me && b.IsCommander {
			note(b.ManaCost)
		}
	}
	return most
}

// searchSubtypePayoff is what the bot's landfall rows that pay only for
// a land subtype pay when land c, which has it, enters: each row's
// payout at full share, times the triggers each land causes.
func (st *state) searchSubtypePayoff(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceLandfallPayoffs || !cfg.LandfallPayoffKinds || st.view == nil {
		return 0
	}
	var v float64
	cards := st.view.Battlefield.Cards
	for i := range cards {
		src := &cards[i]
		if src.Controller != st.me {
			continue
		}
		for _, r := range src.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.LandfallPayoff == nil {
				continue
			}
			l := *r.Purpose.LandfallPayoff
			if l.LandSubtype == "" || !hasSubtypeWord(c, strings.ToLower(l.LandSubtype)) {
				continue
			}
			l.LandSubtype = ""
			v += max(st.landfallRowValue(cfg, &l), 0)
		}
	}
	return v * float64(st.landfallTriggers(cfg))
}
