package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reach of Branches — Kindred Instant — Treefolk {4}{G} (Morningtide, #5592):
//
//	"Create a 2/5 green Treefolk Shaman creature token.
//	 Whenever a Forest you control enters, you may return this card from your
//	 graveyard to your hand."
//
// Sosuke's Summons' shape: the token, and a triggered ability that functions from the
// graveyard (CR 113.6k) offering the return when a Forest enters under the controller's
// control, the Forest type being a land type any Forest has (a basic or not, an
// animated one entering too), read through the effective subtypes. A card that has left
// the graveyard by the time the ability resolves is not returned (CR 400.7).
//
// No simplification.
func init() {
	const name = "Reach of Branches"
	back := effects.Optional(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
		return ok && c.HasSubtypeWord(source.TextSubtype("Forest"))
	}, name+" — return this card from your graveyard to your hand", effects.ReturnThisCardFromYourGraveyardToYourHand),
		name+" — return this card from your graveyard to your hand?")
	back.Zones = []game.ZoneKind{game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:     "951b59c5-6d5a-4fca-b3ae-e783814e7e7a",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
		OnResolve:    effects.ResolveSteps(effects.CreateToken{Template: effects.TokenCard("2/5 green Treefolk Shaman"), N: 1}),
		Triggered:    []game.TriggeredAbility{back},
	})
}
