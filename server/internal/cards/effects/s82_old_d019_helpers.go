package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d019_helpers.go — shapes Odyssey gap batch d019 (#5613).

// OldD019ShuffleAnyNumberOfCreatureCardsIntoLibrary is the whole Spec of
// "Shuffle any number of target creature cards from your graveyard into your
// library" (Piper's Melody): any number is zero or more targets (CR 115.2b),
// each shuffled in as the spell resolves, and the library shuffled.
func OldD019ShuffleAnyNumberOfCreatureCardsIntoLibrary(oracle, name string) Spec {
	return Spec{
		OracleID:     oracle,
		Name:         name,
		Completeness: CompletenessFull,
		Targets:      TargetCardInGraveyard("any number of target creature cards from your graveyard", YouOwn(), Creature()).WithCount(0, 0),
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *Context) error {
			return R38ShuffleTargetGraveyardCardsIntoLibrary(ctx.Game, item)
		},
	}
}
