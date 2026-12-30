package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// land_mana_fast.go — #10286: the land look-ahead's mana, without a board.
//
// The land rules price a drop by the mana the bot would have after it:
// st.withUntappedLand(land).manaAvailable(mm) now, and
// st.nextTurnWith(land, next).manaAvailable(mm) at its next main phase.
// Each of those copied the whole battlefield to add one card and untap
// the bot's, and landNextTurnScore asks the second once for every pair of
// lands in hand. On the 90–120-permanent boards of seeds 20703000–20703001
// (perf9) that made the land drop the slowest decision left, 0.6–0.8 s.
//
// manaAfterLands reads the same answer off the board as it stands:
// manaAvailable reads each permanent alone (addManaOf), in battlefield
// order, and runs the filters after, so the board with lands appended is
// the board's own units, then each land's, then every filter in the same
// order. Only the cards whose reading the copy changes are copied: the
// bot's tapped or summoning-sick permanents next turn, and the lands. It
// is the old answer unit for unit (TestManaAfterLandsIsTheCopiedBoards).

// manaAfterLands is st.withUntappedLand(lands[0]).withUntappedLand(lands[1])…
// .manaAvailable(mm), or with nextTurn st.nextTurnWith(lands...).manaAvailable(mm).
// A nil land is skipped, as nextTurnWith skips it.
func (st *state) manaAfterLands(mm manaModel, nextTurn bool, lands ...*protocol.CardView) []manaUnit {
	units := st.poolUnits(mm)
	var filters []manaSource
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if nextTurn && c.Controller == st.me && (c.Tapped || c.SummoningSick) {
			untapped := *c
			untapped.Tapped, untapped.SummoningSick = false, false
			c = &untapped
		}
		units, filters = st.addManaOf(mm, c, units, filters)
	}
	for _, l := range lands {
		if l == nil {
			continue
		}
		added := *l
		added.Controller, added.Tapped = st.me, false
		added.SummoningSick = isCreature(&added) && !hasKeyword(&added, "haste")
		units, filters = st.addManaOf(mm, &added, units, filters)
	}
	for _, f := range filters {
		units = addSource(units, f, nil)
	}
	return units
}
