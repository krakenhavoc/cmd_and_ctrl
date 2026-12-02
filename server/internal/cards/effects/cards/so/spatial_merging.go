package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spatial Merging — Phenomenon (Planechase, GAP7 seam S7-01, #6479):
//
//	"When you encounter Spatial Merging, reveal cards from the top of your
//	 planar deck until you reveal two plane cards. Simultaneously
//	 planeswalk to both of them. Put all other cards revealed this way on
//	 the bottom of your planar deck in any order."
//
// A phenomenon (CR 312, ADR 0216 slice 5). The planar controller reveals
// from the top of the communal planar deck (CR 901.15c) until two plane
// cards are revealed, each named in the log, and planeswalks (CR
// 701.31b): away from every face-up card, this phenomenon included, then
// to both planes at once (game.PlaneswalkToRevealedForEffect), so each
// one's "when you planeswalk to" ability triggers and both are face up
// until the next planeswalk, which leaves both (CR 901.11c). The other
// revealed cards (phenomena) go to the bottom in the order the planar
// controller chooses, one question per card while more than one is left;
// the cards still to place ride the prompt as data. Only the planar
// controller may planeswalk (CR 701.31a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aa166578-b13b-4adb-a78e-d5183e987112",
		Name:         "Spatial Merging",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Spatial Merging — reveal until two planes and planeswalk to both",
				func(g *game.Game, item *game.StackItem) error {
					revealed := g.RevealPlanarCardsUntilPlanesForEffect(item.Controller, 2)
					var planes, others []uuid.UUID
					for _, id := range revealed {
						c, ok := g.PlanarDeckCardForEffect(id)
						if !ok {
							continue
						}
						if game.IsPhenomenonCard(&c) {
							others = append(others, id)
						} else {
							planes = append(planes, id)
						}
					}
					g.PlaneswalkToRevealedForEffect(item.Controller, planes)
					return spatialMergingBottomNext(effects.NewContext(g, item), others)
				}),
		},
	})
}

// spatialMergingBottomNext puts the remaining revealed cards on the
// bottom, asking the planar controller which goes next while there is a
// choice.
func spatialMergingBottomNext(ctx *effects.Context, rest []uuid.UUID) error {
	g, item := ctx.Game, ctx.Item
	var still []game.Card
	for _, id := range rest {
		if c, ok := g.PlanarDeckCardForEffect(id); ok {
			still = append(still, c)
		}
	}
	if len(still) <= 1 {
		if len(still) == 1 {
			g.PutPlanarCardsOnBottomForEffect([]uuid.UUID{still[0].InstanceID})
		}
		return nil
	}
	options := make([]game.ChoiceOption, len(still))
	ids := make([]uuid.UUID, len(still))
	for i, c := range still {
		options[i] = game.ChoiceOption{Label: c.Name + " goes to the bottom next"}
		ids[i] = c.InstanceID
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Spatial Merging — put the other revealed cards on the bottom of the planar deck in any order. Which goes first?",
		Options:  options,
		ThenKey:  spatialMergingBottom,
		Carry:    append([]uuid.UUID{item.Controller}, ids...),
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// spatialMergingBottom places the chosen card and asks again. Registered
// in init because it asks again under the same key. Unanswered, the cards
// go in the order they were revealed.
var spatialMergingBottom game.OptionPickThen

func init() {
	spatialMergingBottom = effects.OptionPickThen("option-pick/spatial-merging-bottom-order", func(ctx *effects.Context, r game.OptionPicked) error {
		rest := append([]uuid.UUID(nil), r.Carry...)
		if len(rest) == 0 {
			return nil
		}
		pick := 0
		if r.Option != nil && r.Index >= 0 && r.Index < len(rest) {
			pick = r.Index
		}
		ctx.Game.PutPlanarCardsOnBottomForEffect([]uuid.UUID{rest[pick]})
		return spatialMergingBottomNext(ctx, append(rest[:pick:pick], rest[pick+1:]...))
	})
}
