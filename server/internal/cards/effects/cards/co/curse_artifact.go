package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Curse Artifact — Enchantment — Aura {2}{B}{B} (The Dark, S82 OLD b860, #5638):
//
//	"Enchant artifact
//	 At the beginning of the upkeep of enchanted artifact's controller, this Aura deals 2 damage to that
//	 player unless they sacrifice that artifact."
//
// The artifact's controller, the upkeep's player, chooses between taking 2 damage from the Aura (as it last
// existed, CR 608.2h) and sacrificing that artifact; "that artifact" is the permanent enchanted when the
// trigger fired, as the object it was (CR 400.7), and only its controller can sacrifice it. An Aura
// enchanting nothing never triggers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f08ae501-8b96-40ee-aa7b-c25293ddfa88",
		Name:         "Curse Artifact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant artifact", effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				"Curse Artifact — 2 damage to that player unless they sacrifice that artifact", curseArtifactUpkeep),
		},
	})
}

func curseArtifactUpkeep(g *game.Game, item *game.StackItem) error {
	artifact, player, ok := effects.OldB860EnchantedHost(g, item)
	if !ok {
		return nil
	}
	return effects.PickOption{
		Player:   player,
		Question: "Curse Artifact — take 2 damage, or sacrifice the enchanted artifact?",
		Options: []game.ChoiceOption{
			{Label: "Take 2 damage", LifeCost: 2},
			{Label: "Sacrifice the artifact", Harm: effects.SacrificeHarm(g, []uuid.UUID{artifact.ID}, 1)},
		},
		ThenKey: curseArtifactAnswer,
		Carry:   effects.OldB860CarryOf(artifact),
	}.Apply(effects.NewContext(g, item))
}

// curseArtifactAnswer is the choice made. On-disk key: never renamed, never reused.
var curseArtifactAnswer = effects.OptionPickThen("option-pick/s82-old-b860-curse-artifact", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index == 1 {
		if artifact, ok := effects.OldB860RefOf(r.Carry); ok && effects.OldB860StillThat(ctx.Game, artifact) {
			if c, found := ctx.Game.LookupCardForEffect(artifact.ID); found && c.Controller == r.Chooser {
				return effects.SacrificePermanent{Target: artifact.ID}.Apply(ctx)
			}
		}
	}
	return effects.DealDamage{Source: ctx.Source(), Target: r.Chooser, Amount: 2}.Apply(ctx)
})
