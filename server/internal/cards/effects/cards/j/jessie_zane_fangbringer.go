package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jessie Zane, Fangbringer — Legendary Creature — Human Assassin {1}{G}{G},
// 3/4 (Alchemy: Outlaws of Thunder Junction, S82 GAP7 f128, #6479):
//
//	"Deathtouch
//	 When Jessie Zane enters and whenever you cast a Snake spell, conjure a
//	 card named Ambush Viper into the top six cards of your library at
//	 random. It perpetually gains 'When this creature enters, draw a card.'"
//
// One triggered ability with two conditions. The Viper lands at a random
// depth among the top six (the keyed pick stream, so a restore replays it),
// then the card gains a draw-on-enter bundle this card registers (ADR 0093),
// perpetually (S7-04): the Viper keeps it wherever it goes.
//
// No simplification.
func init() {
	const key = "jessie-zane-fangbringer/draw-on-enter"
	effects.Register(effects.Spec{
		OracleID:        "9c728e66-c065-42af-845f-191f33a31167",
		Name:            "Jessie Zane, Fangbringer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("This creature — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "When this creature enters, draw a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WithOwnEntry(effects.OnAny([]game.EventKind{game.EventETB, game.EventCast}, Gap7F128JessieTriggers,
				"Jessie Zane — conjure a card named Ambush Viper into the top six cards of your library at random; it perpetually gains \"When this creature enters, draw a card.\"",
				effects.Do(effects.CheckConjure("Jessie Zane, Fangbringer", effects.Conjure{Names: []string{"Ambush Viper"}, Zone: game.ZoneLibrary, RandomTopN: 6, ThenTail: jessieZaneVipers})))),
		},
	})
}

// Gap7F128JessieTriggers is "when Jessie Zane enters and whenever you cast a
// Snake spell".
func Gap7F128JessieTriggers(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventETB:
		return ev.CardID == source.InstanceID
	case game.EventCast:
		if ev.Actor != source.Controller {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.HasSubtype(source.TextSubtype("Snake"))
	}
	return false
}

// jessieZaneVipers gives each conjured Viper its ability. An on-disk key.
var jessieZaneVipers = effects.CardTail("jessie-zane/viper-draws-on-enter", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod("jessie-zane-fangbringer/draw-on-enter")); err != nil {
			return err
		}
	}
	return nil
})
