package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gunk Slug — Creature — Slug {2}{B}, 2/3 (Mystery Booster 2 playtest):
//
//	"When Gunk Slug enters, create three Gunk token cards and shuffle them
//	 into target opponent's library. (Gunk is a colorless sorcery card with
//	 no mana cost that has cycling {4}.)"
//
// S82 seam S8-36 (#6479, Q18 (a)): Gunk is the token card the reminder
// text defines (DefineGunk); the three are owned by the target opponent
// (CR 400.3) and that library is shuffled (CreateTokenCards).
//
// No simplification.
func init() {
	const oracle = "638cb447-6648-4697-86b3-65a3f51ca95d"
	gunk := effects.DefineGunk(oracle)
	create := effects.CheckTokenCards("Gunk Slug", effects.CreateTokenCards{
		Name: gunk, N: 3, Zone: game.ZoneLibrary, Shuffle: true, IntoTargetPlayer: true,
	})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Gunk Slug",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventETB},
			AppliesTo: effects.B06SelfETB,
			Targets:   effects.TargetPlayer("target opponent", effects.Opponent()),
			Key:       "Gunk Slug — create three Gunk token cards and shuffle them into target opponent's library",
			Effect:    effects.Do(create),
		}},
	})
}
