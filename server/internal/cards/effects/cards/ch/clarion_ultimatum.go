package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clarion Ultimatum — Sorcery {G}{G}{W}{W}{W}{U}{U} (Shards of Alara, #5588):
//
//	"Choose five permanents you control. For each of those permanents, you
//	 may search your library for a card with the same name as that
//	 permanent. Put those cards onto the battlefield tapped, then shuffle."
//
// The caster chooses five permanents they control (all of them with five or
// fewer: nothing to choose). Then one search, for up to one card per chosen
// permanent, each sharing a name with its own permanent (CR 201.2a;
// game.SearchRuleSameNameAsEach): two chosen Plains let you find two
// Plains. The finds may be left (CR 701.23b), enter the battlefield tapped
// together, and the library is shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5fbd39e9-8736-4722-bb9b-6a7da8e47c84",
		Name:         "Clarion Ultimatum",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			me := ctx.Controller()
			var mine []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == me {
					mine = append(mine, c.InstanceID)
				}
			}
			if len(mine) <= 5 {
				return clarionUltimatumSearch(ctx.Game, me, ctx.Source(), mine)
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  me,
				Source:   ctx.Source(),
				Question: "Clarion Ultimatum — choose five permanents you control",
				Cards:    mine,
				Min:      5,
				Max:      5,
				LiveZone: game.ZoneBattlefield,
				ThenKey:  clarionUltimatumChosen,
			})
			return nil
		},
	})
}

// clarionUltimatumChosen is the answer to "choose five permanents you
// control": the search for their names. An on-disk key: never renamed,
// never reused.
var clarionUltimatumChosen = game.RegisterChooseCardsThen("choose-cards/clarion-ultimatum-five-permanents", func(g *game.Game, r game.CardsChosen) error {
	return clarionUltimatumSearch(g, r.Chooser, r.Source, r.Picked)
})

// clarionUltimatumSearch searches for a card named like each chosen
// permanent still on the battlefield, read as the search begins.
func clarionUltimatumSearch(g *game.Game, me, source uuid.UUID, chosen []uuid.UUID) error {
	var slots [][]string
	for _, id := range chosen {
		if c, ok := g.LookupCardForEffect(id); ok && g.FindCardZoneForEffect(id) != nil && g.FindCardZoneForEffect(id).Kind == game.ZoneBattlefield {
			slots = append(slots, effects.S82SeamPermanentNames(c))
		}
	}
	return effects.S82SeamSearchSameNameAsEach(g, me, source, slots, false, true,
		"Clarion Ultimatum — for each chosen permanent, a card with the same name")
}
