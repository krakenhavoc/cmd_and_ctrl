package game

import "github.com/google/uuid"

// archenemy_sources_f215.go — the engine reads the Archenemy scheme cards
// of GAP7 batch f215 need (ADR 0231, #6479): a face-up scheme as a source
// of player abilities, "if you drew a card last turn", and "your
// commander" wherever it is. Plain data and plain walks; no route from
// Game to a func.

// faceUpSchemeSourcesLocked is p's face-up schemes, as pointers into
// p.Emblems valid under the lock the caller holds. A face-up scheme's
// abilities function from the command zone (CR 314.4), and its
// controller is its owner (CR 314.5).
//
// Caller must hold g.mu.
func (g *Game) faceUpSchemeSourcesLocked(p *Player) []*Card {
	if p == nil || p.Emblems == nil {
		return nil
	}
	var out []*Card
	for i := range p.Emblems.Cards {
		if IsScheme(p.Emblems.Cards[i]) {
			out = append(out, &p.Emblems.Cards[i])
		}
	}
	return out
}

// recordDrewLastTurnLocked writes Player.DrewLastTurn for every seat as a
// turn ends: whether that player drew a card during the turn ending.
//
// Caller must hold g.mu (write).
func (g *Game) recordDrewLastTurnLocked() {
	for _, p := range g.Seats {
		if p != nil {
			p.DrewLastTurn = len(g.DrawnThisTurn[p.ID]) > 0
		}
	}
}

// DrewACardLastTurnForEffect reports whether `player` drew a card during
// the last turn taken before this one (Mine Is the Only Truth).
//
// Caller must hold g.mu.
func (g *Game) DrewACardLastTurnForEffect(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	return p != nil && p.DrewLastTurn
}

// YourCommandersForEffect is every card `player` owns that carries the
// commander designation, wherever it is (CR 903.3, the designation stays
// with the card through every zone change), as copies. A token is never a
// commander (CR 707.2). CommandersOf is the locking, lobby-facing sibling.
//
// Caller must hold g.mu.
func (g *Game) YourCommandersForEffect(player uuid.UUID) []Card {
	var out []Card
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for _, c := range z.Cards {
			if c.CommanderForEffect() && c.CommanderPlayer() == player && !c.IsToken() {
				out = append(out, cloneCard(c))
			}
		}
		return false
	})
	return out
}
