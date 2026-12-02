package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Drill-Skimmer — Artifact Creature — Thopter {4}, 2/1 (Darksteel, S82 OLD, #5605):
//
//	"Flying
//	 This creature has shroud as long as you control another artifact creature.
//	 (It can't be the target of spells or abilities.)"
//
// Flying is printed. The shroud is a layer 6 grant to the Skimmer alone, read
// continuously: it is there exactly while its controller controls another
// artifact creature (the Skimmer never counts as its own other).
//
// No simplification.
func init() {
	grant := effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
		if !effects.SelfOnly(target, g, source) {
			return false
		}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.InstanceID != source.InstanceID && c.Controller == source.Controller && c.IsCreature() && c.IsArtifact() {
				return true
			}
		}
		return false
	}, "shroud")
	grant.Label = "This creature has shroud as long as you control another artifact creature."
	effects.Register(effects.Spec{
		OracleID:        "45657f7f-9760-41f9-bcf7-9fbd2bbdb918",
		Name:            "Drill-Skimmer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static:          []game.StaticAbility{grant},
	})
}
