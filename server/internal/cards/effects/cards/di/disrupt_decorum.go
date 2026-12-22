package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Disrupt Decorum — Sorcery, {2}{R}{R}:
//
//	"Goad all creatures you don't control. (Until your next turn,
//	those creatures attack each combat if able and attack a player
//	other than you if able.)"
//
// #1599: GoadAllMatching (goad.go) over every creature the caster
// doesn't control, evaluated at resolution — the affected set is
// whoever is out there right now, per CR 701.15's own "goad" (a
// one-shot marker, not a locked continuous effect). One delayed
// trigger clears every stamped creature's marker at the beginning of
// the caster's next turn, same as Alela's per-attack goad.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b084cd4-cc21-4f3a-9ac5-1e1160a31aa6",
		Name:         "Disrupt Decorum",
		Completeness: effects.CompletenessFull,
		// #7154: the bot prices the attacks the goad turns away.
		Purpose:   game.Purpose{GoadsOpponents: true},
		OnResolve: effects.GoadAllCreaturesYourOpponentsControl,
	})
}
