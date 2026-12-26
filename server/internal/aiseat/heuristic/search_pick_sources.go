package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// search_pick_sources.go: a search that takes two or more cards in one
// pick prices each land with the lands before it in the pick counted as
// the bot's sources (#8412, Config.SearchPickCountsEarlier).
//
// choiceSearchLibrary sums searchValue over the pick's cards. Each
// land's colour fit (searchColorFit, searchBestColorFit) and short-colour
// bonus (searchShortColorFill) read landSources, which counted the
// battlefield and the hand but not the land picked beside it. So both
// Forests of a Harrow were "the second green source", and two copies of
// one basic scored as high as two colours. data103 found it at seed
// 10310500, round 2: otc-desert-bloom's Harrow, with Temple of Triumph and
// a Forest out and a hand of Thrilling Discovery {R}{W}, Thrill of
// Possibility {1}{R}, Abrade {1}{R} and Hazezon {R}{G}{W}, took Forest
// Forest (+3.31) over Forest Plains and Forest Mountain (+3.26), and
// ended the next three rounds with two Forests untapped and the red and
// white spells uncastable.
//
// With the switch on, the cards are priced in the pick's order, and
// while each is priced colorSources and landSources count the lands
// before it. A colour's worth summed over the pick is the same in any
// order (1/(1+n) for the n sources before each), so two copies of one
// basic now score below two colours the hand asks for equally. A
// one-card pick, and a sequential search (Cultivate, Kodama's Reach),
// whose first land has moved by the time the second is asked, are
// unchanged.

// searchPickNext records the cards before c in a pick of n cards: called
// before each card is priced, it moves the one priced last into
// st.searchPicked. Nothing with the switch off or a one-card pick.
func (st *state) searchPickNext(cfg Config, n int, c *protocol.CardView) {
	if !cfg.SearchPickCountsEarlier || n < 2 {
		return
	}
	if st.searchPickLast != nil {
		st.searchPicked = append(st.searchPicked, st.searchPickLast)
	}
	st.searchPickLast = nil
	if c != nil && isLand(c) {
		st.searchPickLast = c
	}
}

// endSearchPick clears what searchPickNext recorded once the pick is
// priced.
func (st *state) endSearchPick() {
	st.searchPicked, st.searchPickLast = nil, nil
}
