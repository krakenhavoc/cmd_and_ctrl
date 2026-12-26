package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Champions of Archery // Join the Group — an Adventure card (CR 715,
// Mystery Booster playtest 2019, S82 GAP7 batch f237, seam S7-22, #6479):
//
//	Champions of Archery — Legendary Creature — Human Archer {3}{R}, 1/4
//	  "Reach
//	   Commanders you control get +X/+0, where X is the number of
//	   commanders you control."
//	Join the Group — Sorcery — Adventure {2}{R}
//	  "You may put a legendary creature card from your hand into the
//	   command zone. It's also your commander."
//
// "Commanders you control" are permanents on the battlefield that are a
// commander (CR 903.3d), whatever their type; X is counted as the layer
// pass applies the bonus, so it moves as commanders come and go. The
// Champions count themselves when they are a commander.
//
// Join the Group asks for at most one legendary creature card in the
// caster's hand (the player may decline) and moves it into the command
// zone with the commander designation (S7-22's
// PutFromHandIntoCommandZoneAsCommanderForEffect): it is one more
// commander, every other commander stays one, and its tax starts at {0}.
// It can then be cast from the command zone like any commander. The card
// goes on an adventure afterwards, as every Adventure does.
//
// No simplification.
const championsOfArcheryOracleID = "4e658c56-ebf7-449c-909c-86053f8eaba6"

func init() {
	effects.Register(effects.Spec{
		OracleID:     championsOfArcheryOracleID,
		Name:         "Champions of Archery",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "Commanders you control get +X/+0, where X is the number of commanders you control.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.CommanderForEffect() && !target.IsToken() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				c.Power += len(effects.CommandersYouControl(g, source.Controller))
			},
		}},
	})
	effects.Register(effects.Spec{
		OracleID:     championsOfArcheryOracleID + "#1",
		Name:         "Join the Group",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
			if p == nil || p.Hand == nil {
				return nil
			}
			var candidates []uuid.UUID
			for _, c := range p.Hand.Cards {
				if c.IsCreature() && c.HasSupertype("Legendary") {
					candidates = append(candidates, c.InstanceID)
				}
			}
			if len(candidates) == 0 {
				return nil
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:    ctx.Controller(),
				FromPlayer: ctx.Controller(),
				Source:     ctx.Source(),
				Question:   "Join the Group — you may put a legendary creature card from your hand into the command zone. It's also your commander.",
				Cards:      candidates,
				Min:        0,
				Max:        1,
				LiveZone:   game.ZoneHand,
				ThenKey:    joinTheGroupPicked,
			})
			return nil
		},
	})
}

// joinTheGroupPicked moves the chosen card into the command zone as one
// more commander. An on-disk key: never renamed, never reused.
var joinTheGroupPicked = game.RegisterChooseCardsThen("choose-cards/join-the-group", func(g *game.Game, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if _, err := g.PutFromHandIntoCommandZoneAsCommanderForEffect(r.Chooser, id); err != nil {
			return err
		}
	}
	return nil
})
