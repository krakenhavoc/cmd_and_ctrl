package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// False Dawn — Sorcery {1}{W} (Apocalypse, S82 #5614):
//
//	"Until end of turn, spells and abilities you control that would add
//	 colored mana instead add that much white mana. Until end of turn, you
//	 may spend white mana as though it were mana of any color.
//	 Draw a card."
//
// The first sentence is a CR 614.1a replacement on every mana production
// (CR 106.12b) by a spell or ability you control — a land's or a
// creature's mana ability, a spell's "Add …", a triggered mana ability —
// until end of turn (game.ModManaYouAddIsColor): each coloured mana it
// would add is white instead, so the amount is kept, and colourless mana
// is left alone (CR 106.1b). The second is a turn-long spend grant
// (game.ModSpendColorAsAnyColor, CR 609.4b): white mana pays any coloured
// symbol, the costs and the mana themselves unchanged, and it never pays a
// {C} or a snow {S}. Both last the turn whatever happens to False Dawn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "efd9cc25-f445-4de0-9a69-adab9f8878f4",
		Name:         "False Dawn",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ctx.Game.ManaYouAddIsColorThisTurnForEffect(ctx.Source(), ctx.Controller(), "W",
				"False Dawn — mana your spells and abilities would add is white instead")
			ctx.Game.SpendColorAsAnyColorThisTurnForEffect(ctx.Source(), ctx.Controller(), "W",
				"False Dawn — you may spend white mana as though it were mana of any color")
			return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
		},
	})
}
