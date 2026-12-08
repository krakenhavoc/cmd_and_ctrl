package game

import (
	"errors"

	"github.com/google/uuid"
)

// land_drop_cost.go — S10-15 (#6479): the {D} symbol.
//
// Boulder Jockey (Mystery Booster 2 playtest): "({D} is a land drop. You
// may give up one potential land drop this turn to pay for {D}.)" ParseCost
// counts each {D} on ParsedCost.LandDrops; it is paid by giving up one
// land play the player has left this turn (land_drops.go), and by nothing
// else: no mana pays it, so no solver, auto-tapper or reduction reads it,
// and a cast without paying the mana cost pays none.
//
// Giving one up is a one-turn grant of -1 on Game.ExtraLandDropsThisTurn,
// the record "you may play an additional land this turn" already writes
// and the turn boundary already clears, so the snapshot carries it with
// no new field. It is not a land played: nothing that counts lands played
// this turn sees it. Under "any number of lands" (Fastbond) the allowance
// stays unlimited, as an unbounded number less one is.

// ErrNoLandDropToGiveUp refuses a cost with more {D} than the player has
// land plays left this turn (CR 118.3: a cost can't be paid without the
// resources to pay it).
var ErrNoLandDropToGiveUp = errors.New("game: no land drop left this turn to pay {D}")

// CanGiveUpLandDropsLocked reports whether player has n land plays left
// this turn to give up. n <= 0 is always payable. Caller must hold g.mu.
func (g *Game) CanGiveUpLandDropsLocked(player uuid.UUID, n int) bool {
	return n <= 0 || g.LandDropsRemainingLocked(player) >= n
}

// CanGiveUpLandDropForEffect is CanGiveUpLandDropsLocked(player, 1) for a
// catalog effect ("you may pay {D}"). Caller must hold g.mu.
func (g *Game) CanGiveUpLandDropForEffect(player uuid.UUID) bool {
	return g.CanGiveUpLandDropsLocked(player, 1)
}

// GiveUpLandDropsLocked pays n {D}: the player's allowance this turn falls
// by n. It refuses, changing nothing, when they have fewer left. Caller
// must hold g.mu (write).
func (g *Game) GiveUpLandDropsLocked(player uuid.UUID, n int) error {
	if n <= 0 {
		return nil
	}
	if !g.CanGiveUpLandDropsLocked(player, n) {
		return ErrNoLandDropToGiveUp
	}
	if g.ExtraLandDropsThisTurn == nil {
		g.ExtraLandDropsThisTurn = make(map[uuid.UUID]int)
	}
	g.ExtraLandDropsThisTurn[player] -= n
	return nil
}

// GiveUpLandDropForEffect pays one {D} for a catalog effect ("you may pay
// {D}. If you do, ..."). Caller must hold g.mu (write).
func (g *Game) GiveUpLandDropForEffect(player uuid.UUID) error {
	return g.GiveUpLandDropsLocked(player, 1)
}
