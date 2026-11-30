package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Drafna's Restoration — Sorcery {U} (Antiquities, S82 OLD b888, #5640):
//
//	"Put any number of target artifact cards from target player's graveyard on top of their library in
//	 any order."
//
// The player is the first target and the cards a second clause that must come from that player's graveyard
// (FromTargetPlayersGraveyard), any number of them, each judged again as the spell resolves (CR 608.2b). The
// caster names the order (CR 401.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "24a78116-d5e0-4e30-b192-d8bffe347a0c",
		Name:         "Drafna's Restoration",
		Completeness: effects.CompletenessFull,
		Targets:      effects.OldB888DrafnasRestorationTargets(),
		OnResolve:    effects.OldB888DrafnasRestoration,
	})
}
