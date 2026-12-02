package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wolf-Skull Shaman — {1}{G}, Creature — Elf Shaman, 2/2 (Morningtide, S82 OLD, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card
//	 of your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, create a 2/2 green Wolf creature token."
//
// The shared kinship upkeep trigger (KinshipUpkeep): a private look, a reveal
// offered only for a card that shares a creature type, and the consequence only
// when it is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c29724c7-dc2e-4a66-8371-449fd012d429",
		Name:         "Wolf-Skull Shaman",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.KinshipUpkeep("Wolf-Skull Shaman", wolfskullKinship, "create a 2/2 green Wolf creature token"),
		},
	})
}

// wolfskullKinship is the consequence of the reveal. An on-disk key: never renamed, never
// reused.
var wolfskullKinship = effects.AskedPick("choose-cards/s82-old-d062-wolf-skull-shaman-kinship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Wolf-Skull Shaman"); !ok || err != nil {
		return err
	}
	return effects.CreateToken{Template: effects.TokenCard("2/2 green Wolf"), N: 1}.Apply(ctx)
})
