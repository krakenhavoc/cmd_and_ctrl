package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_lands.go — #6809: Aftermath Analyst's "{3}{G}, Sacrifice this
// creature: Return all land cards from your graveyard to the battlefield
// tapped" declared only `value`, so it was a flat +0.20 whatever the
// graveyard held, and in 320 games it was offered 416 times and taken in
// none, though golgari-reanimator mills its lands. The row now declares
// `lands_from_graveyard` (Purpose.LandsFromGraveyard), and under
// Config.PriceGraveyardLands it is priced as that many lands put onto
// the battlefield tapped: the Lands a Harrow declares, counted from the
// bot's own graveyard at the window. It then pays for its sacrificed
// source as every purpose-priced row does. With no land in the
// graveyard it buys nothing and is below passing.

// idleGraveyardLands prices a return of the lands from an empty-of-lands
// graveyard: below passing.
const idleGraveyardLands = -0.25

// graveyardLands is how many land cards are in the bot's graveyard, and
// whether row declares that it returns them under this Config.
func (p *Policy) graveyardLands(st *state, row *protocol.ActivatedAbilityView) (int, bool) {
	if !p.cfg.PriceGraveyardLands || row == nil || row.Purpose == nil || !row.Purpose.LandsFromGraveyard {
		return 0, false
	}
	n := 0
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != st.me {
			continue
		}
		for j := range s.Graveyard.Cards {
			if isLand(&s.Graveyard.Cards[j]) {
				n++
			}
		}
	}
	return n, true
}
