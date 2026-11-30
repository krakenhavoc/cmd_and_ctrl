package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Canal Dredger — Artifact Creature — Construct {4}, 1/5 (Conspiracy,
// #5557):
//
//	"Draft this card face up.
//	 Each player passes the last card from each booster pack to a player
//	 who drafted a card named Canal Dredger.
//	 {T}: Put target card from your graveyard on the bottom of your
//	 library."
//
// The draft-time lines are C2's draft's (internal/draft/conspiracy_flow.go,
// #6102, CR 905.2c): the last card of each pack goes to the nearest seat,
// in the passing direction, that drafted a Canal Dredger. The activated
// ability is Epitaph Golem's tuck with a tap cost; a target gone by
// resolution fizzles it (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb6bda0d-ddb8-47fa-be07-bbcd73a52830",
		Name:         "Canal Dredger",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Put target card from your graveyard on the bottom of your library.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCardInGraveyard("target card from your graveyard", effects.YouOwn()),
			Effect:  effects.TrekB27TuckTargetCardToBottom,
		}},
	})
}
