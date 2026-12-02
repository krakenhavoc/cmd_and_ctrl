package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scrounge — Sorcery {2}{B} (Darksteel, S82 OLD gap batch d067, #5605):
//
//	"Target opponent chooses an artifact card in their graveyard. Put that card
//	 onto the battlefield under your control."
//
// Dredge the Mire's choose-from-their-own-graveyard prompt, for the one targeted
// opponent: it is that opponent, over their own graveyard, who picks (a graveyard
// without an artifact card asks nothing), and the card is put onto the battlefield
// under the caster's control if it is still there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6f0d7a9-41bd-4297-a07a-b81554a30262",
		Name:         "Scrounge",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			opp := effects.TargetedPlayerOf(ctx)
			p := ctx.Game.PlayerByIDForEffect(opp)
			if opp == uuid.Nil || p == nil || p.Graveyard == nil {
				return nil
			}
			var cards []uuid.UUID
			for _, c := range p.Graveyard.Cards {
				if c.IsArtifact() {
					cards = append(cards, c.InstanceID)
				}
			}
			if len(cards) == 0 {
				return nil
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:    opp,
				FromPlayer: opp,
				Source:     ctx.Source(),
				Question:   "Scrounge — choose an artifact card in your graveyard: its controller puts it onto the battlefield",
				Cards:      cards,
				Min:        1,
				Max:        1,
				Zone:       game.ZoneGraveyard,
				ThenKey:    scroungePicked,
				Asked:      game.NewAskedItem(item),
			})
			return nil
		},
	})
}

// scroungePicked puts the chosen card onto the battlefield under the caster's
// control, if it is still in its owner's graveyard. An on-disk key: never renamed,
// never reused.
var scroungePicked = effects.AskedPick("choose-cards/old-d067-scrounge-picked", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) != 1 {
		return nil
	}
	if z := ctx.Game.FindCardZoneForEffect(r.Picked[0]); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return effects.ReturnFromGraveyard{Target: r.Picked[0], Dest: game.ZoneBattlefield, Controller: ctx.Controller()}.Apply(ctx)
})
