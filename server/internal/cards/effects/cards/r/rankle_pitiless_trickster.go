package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rankle, Pitiless Trickster — Legendary Creature — Faerie Rogue {1}{B}{B},
// 1/3 (Alchemy: Outlaws of Thunder Junction, S82 GAP7 f129, #6479):
//
//	"Flying
//	 Rankle has lifelink and haste as long as an opponent controls no
//	 creatures.
//	 When Rankle enters, you may pay 1 life. When you do, each player
//	 discards a card and sacrifices a creature.
//	 Whenever a player discards a card, Rankle perpetually gets +1/+0."
//
// The keywords are two self statics read live. The payment is the "you may" of
// the enters trigger and "when you do" is a CR 603.12 reflexive trigger made
// only after the life was paid: each player in APNAP order picks a card to
// discard, then a creature to sacrifice (a player with none just discards).
// Rankle's own discard trigger sees every discard, including the ones this
// causes, and the change is the card's own (S7-04).
//
// No simplification.
func init() {
	const name = "Rankle, Pitiless Trickster"
	noOpponentCreatures := func(target *game.Card, g *game.Game, source *game.Card) bool {
		if target.InstanceID != source.InstanceID {
			return false
		}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.IsCreature() && g.IsOpponent(source.Controller, c.Controller) {
				return false
			}
		}
		return true
	}
	effects.Register(effects.Spec{
		OracleID:        "0546d1fb-2427-4b00-9a56-258a979dccd8",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{
			effects.KeywordGrant(noOpponentCreatures, "lifelink"),
			effects.KeywordGrant(noOpponentCreatures, "haste"),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdict(effects.WhenThisEnters(name+" — you may pay 1 life; when you do, each player discards a card and sacrifices a creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Pay:      effects.LifePayment(1),
						Question: name + " — pay 1 life? When you do, each player discards a card and sacrifices a creature.",
						Then:     ranklePaid,
					}.Apply(effects.NewContext(g, item))
				})),
			effects.On(game.EventDiscardCard, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
				name+" — perpetually gets +1/+0", effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(1, 0)}})),
		},
	})
}

// ranklePaid is the paid branch: the reflexive trigger. An on-disk key.
var ranklePaid = effects.PayUnlessBranches("pay-unless/rankle-pitiless-trickster",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.WhenYouDo("Rankle, Pitiless Trickster — each player discards a card and sacrifices a creature", rankleEveryoneBody).Apply(ctx)
	}, nil)

// rankleEveryoneBody is "each player discards a card and sacrifices a
// creature". An on-disk key.
var rankleEveryoneBody = game.SimpleDelayedBody("rankle-pitiless-trickster/each-player", func(g *game.Game, item *game.StackItem) error {
	g.EachPlayerDiscardsForEffect(uuid.Nil, game.DiscardPrompt{
		Source: item.SourceCardID, N: 1, Question: "Rankle, Pitiless Trickster — discard a card",
	})
	return effects.EachPlayerSacrifices{Match: effects.Creature(), Label: "a creature"}.Apply(effects.NewContext(g, item))
})
