package protocol

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_cost_view.go — #7322: CardView.CostOnBoard.
//
// Dire Fleet Daredevil exiles an instant or sorcery card from an
// opponent's graveyard and lets its controller cast it this turn, paying
// its cost. A seat deciding whether to cast the Daredevil asks whether
// that spell is still payable after it, and the printed cost is the
// wrong answer for a card that prices itself off the board: Blasphemous
// Act with six creatures out costs {2}{R}, not {8}{R}. A policy that may
// not import internal/game (ADR 0033 §3) cannot run the card's own
// modifier, so the view does, for the few graveyard spells that print one.

// stampGraveyardCostOnBoard stamps CostOnBoard on every face-up instant
// or sorcery card in a graveyard that prints its own cost modifier. The
// price is its owner's, from the graveyard, through the one pricer every
// cast reads. Caller holds g.mu, as the rest of the view builder does.
func stampGraveyardCostOnBoard(g *game.Game, seats []PlayerView) {
	for si := range seats {
		seat := g.PlayerByIDForEffect(mustParseSeatID(seats[si].ID))
		if seat == nil || seat.Graveyard == nil {
			continue
		}
		live := seat.Graveyard.Cards
		zone := &seats[si].Graveyard
		if len(zone.Cards) != len(live) {
			continue
		}
		for i := range live {
			c := &live[i]
			if c.FaceDown || c.ManaCost == "" || !isInstantOrSorcery(c.TypeLine) || len(game.SelfCostModifiersFor(*c)) == 0 {
				continue
			}
			base, err := game.ParseCost(c.ManaCost)
			if err != nil {
				continue
			}
			cost, err := g.ApplyCostModifiersForEffect(base, game.CostQuery{Card: *c, Controller: c.Owner, FromZone: game.ZoneGraveyard})
			if err != nil {
				continue
			}
			if out := cost.String(); out != "" {
				zone.Cards[i].CostOnBoard = out
			} else {
				zone.Cards[i].CostOnBoard = "{0}"
			}
		}
	}
}

// isInstantOrSorcery reports whether a type line names an instant or a
// sorcery on any face.
func isInstantOrSorcery(typeLine string) bool {
	tl := strings.ToLower(typeLine)
	return strings.Contains(tl, "instant") || strings.Contains(tl, "sorcery")
}
