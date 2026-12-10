package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Muraganda Eldrazi — Creature — Eldrazi Dinosaur {4}{W}, 6/5 (Mystery
// Booster 2 playtest, S82 GAP8b, #6479):
//
//	"Devoid (This card has no color.)
//	 Deworded (This creature counts as having no abilities.)
//	 When you cast this spell, put a primeval counter on target creature.
//	 (A creature with a primeval counter loses all abilities and can't gain
//	 abilities.)"
//
// Devoid is the printed CDA keyword (game/devoid.go). Deworded is the
// engine keyword game.KeywordDeworded: the Eldrazi counts as having no
// abilities to everything that asks (Muraganda Petroglyphs, Ruxa) while
// its abilities still work. The cast trigger resolves above the spell, so
// the counter goes on even if the Eldrazi is countered, and the counter's
// rule is the engine's (game/primeval_counters.go): every ability gone,
// and no grant of any timestamp gives one back.
//
// No simplification.
func init() {
	cast := effects.WhenYouCastThisSpell("Muraganda Eldrazi — put a primeval counter on target creature", effects.PutACounterOnTheTarget(game.CounterPrimeval))
	cast.Targets = effects.TargetCreature("target creature")
	effects.Register(effects.Spec{
		OracleID:        "e73e2f8a-44d8-4fc3-afa9-3eec2d61d88c",
		Name:            "Muraganda Eldrazi",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDevoid, game.KeywordDeworded},
		Triggered:       []game.TriggeredAbility{cast},
	})
}
