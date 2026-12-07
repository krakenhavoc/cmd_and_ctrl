package game

import "github.com/google/uuid"

// last_turn_lands_draws.go — what a player did during the last turn THEY
// took, kept past the tally's reset (Simic, Value Engine, S8-30, #6479):
//
//	"if more lands entered the battlefield under your control this turn
//	 than an opponent had enter during their last turn, draw a card. Then,
//	 not counting that draw, if you drew more cards this turn than an
//	 opponent drew on their last turn, ..."
//
// The two numbers are the ending turn's PlayerTurnTally.LandsEntered and
// CardsDrawn for its active player, copied onto the Player as the turn ends
// (beside LastTurnCastOrPut) and kept until that player's next turn ends, so
// "their last turn" is read on any later turn, however many others came
// between.

// recordLastTurnLandsAndDrawsLocked folds the ending turn's lands entered
// and cards drawn by its active player into that player's
// LastTurnLandsEntered and LastTurnCardsDrawn. Caller must hold g.mu.
func (g *Game) recordLastTurnLandsAndDrawsLocked() {
	seat := g.Turn.ActiveSeat
	if seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return
	}
	p := g.Seats[seat]
	t := g.TurnTallyFor(p.ID)
	p.LastTurnLandsEntered = t.LandsEntered
	p.LastTurnCardsDrawn = t.CardsDrawn
}

// LastTurnLandsAndDrawsForEffect is how many lands entered under `player`'s
// control and how many cards they drew during the last turn they took, and
// whether they have taken one (ok false for a player who has begun no turn,
// or one not at the table). Caller must hold g.mu.
func (g *Game) LastTurnLandsAndDrawsForEffect(player uuid.UUID) (lands, draws int, ok bool) {
	p := g.playerByIDLocked(player)
	if p == nil || p.TurnsBegun == 0 {
		return 0, 0, false
	}
	return p.LastTurnLandsEntered, p.LastTurnCardsDrawn, true
}
