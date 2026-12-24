package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Braids, Cabal Minion — Legendary Creature — Human Minion {2}{B}{B} 2/2 (Modern Horizons 2, S82 older-set gap c005, #5501):
//
//	"At the beginning of each player's upkeep, that player sacrifices an
//	 artifact, creature, or land of their choice."
//
// Ruthless Winnower's upkeep edict with the three types as the pool. A player
// with one or more choices is asked, even with exactly one (Braids itself is
// the only choice of a player with nothing else); with none nothing happens. A
// permanent that can't be sacrificed is not offered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d85aa59b-c6aa-4b2f-885c-59d6e5e6e8b9",
		Name:         "Braids, Cabal Minion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictEventActor, effects.AtEachUpkeep("Braids, Cabal Minion — that player sacrifices an artifact, creature, or land of their choice", braidsCabalMinionUpkeep)),
		},
	})
}

func braidsCabalMinionUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	player := ctx.Trigger().Event.Actor
	var candidates []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && (c.IsArtifact() || c.IsCreature() || c.IsLand()) && !g.CantBeSacrificedForEffect(c.InstanceID) {
			candidates = append(candidates, c.InstanceID)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return effects.SacrificeChoice{
		Player:     player,
		Candidates: candidates,
		Question:   "Braids, Cabal Minion — sacrifice an artifact, creature, or land",
	}.Apply(ctx)
}
