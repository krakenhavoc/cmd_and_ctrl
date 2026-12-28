package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plaguecrafter — Creature — Human Shaman {2}{B}, 3/2 (EDHREC rank
// 636):
//
//	"When this creature enters, each player sacrifices a creature or
//	 planeswalker of their choice. Each player who can't discards a
//	 card."
//
// Fleshbag Marauder that also answers planeswalkers and never whiffs.
// The sacrifice half is the EachPlayerSacrifices primitive with the
// match widened to "a creature or planeswalker" — each player choosing
// from their own permanents, one at a time in APNAP order, and every
// choice sacrificed together after the last (#3664), the Plaguecrafter
// itself a legal answer to its own trigger. The
// "who can't" half is read from who sacrificed: a player who was asked for
// nothing, whether for want of a permanent or because an effect protects
// theirs, discards a card after the sacrifices.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2e3ee458-fa3f-4452-ab95-5a7fb5a0483b",
		Name:         "Plaguecrafter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdict(effects.WhenThisEnters("Plaguecrafter — each player sacrifices a creature or planeswalker", func(g *game.Game, item *game.StackItem) error {
				return effects.EachPlayerSacrifices{
					Match: effects.Or(effects.Creature(), effects.Planeswalker()),
					Label: "a creature or planeswalker",
					Keyed: plaguecrafterEdicted,
				}.Apply(effects.NewContext(g, item))
			})),
		},
	})
}

// plaguecrafterEdicted is the discard for each player who sacrificed
// nothing because they couldn't: no creature or planeswalker, or one an
// effect kept them from sacrificing (Sigarda, Host of Herons).
var plaguecrafterEdicted = effects.RegisterEdictThen("prompt-run/plaguecrafter-discard", func(ctx *effects.Context, sacrificed game.PromptedSacrifices) error {
	var couldNot []uuid.UUID
	for _, p := range effects.ApnapPlayers(ctx.Game) {
		if !sacrificed.Sacrificed(p) {
			couldNot = append(couldNot, p)
		}
	}
	if len(couldNot) == 0 {
		return nil
	}
	ctx.Game.PlayersDiscardForEffect(couldNot, game.DiscardPrompt{
		Source:   ctx.Source(),
		N:        1,
		Question: "Plaguecrafter — discard a card",
	})
	return nil
})
