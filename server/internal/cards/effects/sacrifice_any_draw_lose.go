package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// SacrificeAnyArtifactsOrCreaturesDrawAndLose is "you may sacrifice any
// number of artifacts or creatures. Draw that many cards and lose that
// much life." (Asmoranomardicadaistinaculdacar's Kitchen's chaos
// ability, #8746). The item's controller picks, as it resolves, among the
// artifacts and creatures they control then, none a legal pick; the draw
// and the loss are the number actually sacrificed.
//
// Its footprint is game.FootprintSacrificeAnyDrawAndLose.
type SacrificeAnyArtifactsOrCreaturesDrawAndLose struct {
	// Question is the prompt's header.
	Question string
}

func (s SacrificeAnyArtifactsOrCreaturesDrawAndLose) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	return ChoosePermanents{
		Question: s.Question,
		Keyed:    sacrificeAnyDrawAndLose,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			var out []uuid.UUID
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.Controller == of && (c.IsCreature() || c.IsArtifact()) {
					out = append(out, c.InstanceID)
				}
			}
			return out, 0, 0
		},
	}.Apply(ctx)
}

func (SacrificeAnyArtifactsOrCreaturesDrawAndLose) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSacrificeAnyDrawAndLose}, true
}

// sacrificeAnyDrawAndLose draws and loses life once the sacrifices have
// been made. An on-disk key, first registered by the Kitchen's own file:
// never renamed, never reused.
var sacrificeAnyDrawAndLose = RegisterPermanentsPick("prompt-run/asmoranomardicadaistinaculdacars-kitchen-sacrifice", PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *Context, picked game.PromptedPicks) error {
		n := picked.Count()
		if n == 0 {
			return nil
		}
		if err := (DrawCards{N: n}).Apply(ctx); err != nil {
			return err
		}
		return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -n)
	},
})
