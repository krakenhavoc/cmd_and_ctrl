package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Interplanar Tunnel — Phenomenon (Planechase Anthology, GAP7 seam S7-01,
// #6479):
//
//	"When you encounter Interplanar Tunnel, reveal cards from the top of
//	 your planar deck until you reveal five plane cards. Put a plane card
//	 from among them on top of your planar deck, then put the rest of the
//	 revealed cards on the bottom in a random order. (Then planeswalk away
//	 from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). The planar controller reveals
// from the top of the communal planar deck (CR 901.15c) until five plane
// cards are revealed, each one named in the log
// (game.RevealPlanarCardsUntilPlanesForEffect), and chooses one of those
// planes; it goes on top and every other revealed card, phenomena
// included, goes to the bottom in an order drawn at random from the
// planar stream. The revealed cards and the question ride the prompt as
// data, so a table waiting on it is a restore point. Then the planar
// controller planeswalks away from the phenomenon (CR 704.6f), to the
// plane they put on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7812174b-2dc1-43e8-b98f-639905e20ab7",
		Name:         "Interplanar Tunnel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Interplanar Tunnel — reveal until five planes, put one on top and the rest on the bottom at random",
				func(g *game.Game, item *game.StackItem) error {
					revealed := g.RevealPlanarCardsUntilPlanesForEffect(item.Controller, 5)
					planes := effects.RevealedPlanes(g, revealed)
					if len(planes) == 0 {
						g.PutPlanarCardOnTopRestBottomRandomForEffect(uuid.Nil, revealed)
						return nil
					}
					options := make([]game.ChoiceOption, len(planes))
					for i, c := range planes {
						options[i] = game.ChoiceOption{Label: c.Name}
					}
					g.QueueOptionPickForEffect(game.OptionPickPrompt{
						Chooser:  item.Controller,
						Source:   item.SourceCardID,
						Question: "Interplanar Tunnel — choose the plane to put on top of the planar deck. The rest of the revealed cards go to the bottom in a random order.",
						Options:  options,
						ThenKey:  interplanarTunnelPicked,
						Carry:    append([]uuid.UUID{item.Controller}, revealed...),
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

// interplanarTunnelPicked puts the chosen plane on top and the rest on the
// bottom. Unanswered (the planar controller left), the first revealed
// plane goes on top.
var interplanarTunnelPicked = effects.OptionPickThen("option-pick/interplanar-tunnel-top", func(ctx *effects.Context, r game.OptionPicked) error {
	revealed := r.Carry
	planes := effects.RevealedPlanes(ctx.Game, revealed)
	if len(planes) == 0 {
		ctx.Game.PutPlanarCardOnTopRestBottomRandomForEffect(uuid.Nil, revealed)
		return nil
	}
	pick := 0
	if r.Option != nil && r.Index >= 0 && r.Index < len(planes) {
		pick = r.Index
	}
	ctx.Game.PutPlanarCardOnTopRestBottomRandomForEffect(planes[pick].InstanceID, revealed)
	return nil
})
