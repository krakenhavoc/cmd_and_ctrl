package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Xenagos's Scorn — Sorcery, no mana cost (Xenagos boss deck, tdag, #6479):
//
//	"Xenagos Ascended gains trample until end of turn and attacks this turn if
//	 able."
//
// Names the boss card Xenagos Ascended: each permanent with that name on the
// battlefield as the spell resolves gains trample until end of turn and an
// attack requirement (CR 508.1d). With none there, it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8584f219-8f9e-42b3-9b81-58dd117b5910",
		Name:         "Xenagos's Scorn",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if game.PermanentHasName(c, "Xenagos Ascended") {
					ids = append(ids, c.InstanceID)
				}
			}
			group := ctx.AsGroupMember()
			for _, id := range ids {
				if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Xenagos's Scorn — trample"}).Apply(group); err != nil {
					return err
				}
				if err := (effects.ScopedEffectFor{
					Target:   id,
					Mods:     []game.Mod{game.AddAttackRequirementMod(uuid.Nil)},
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    "Xenagos's Scorn — attacks this turn if able",
				}).Apply(group); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
