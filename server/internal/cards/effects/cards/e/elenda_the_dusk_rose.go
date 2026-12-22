package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elenda, the Dusk Rose — Legendary Creature — Vampire Knight
// {2}{W}{B}, 1/1:
//
//	"Lifelink
//	 Whenever another creature dies, put a +1/+1 counter on Elenda.
//	 When Elenda dies, create X 1/1 white Vampire creature tokens with
//	 lifelink, where X is Elenda's power."
//
// "Another creature" is anyone's creature, token or card
// (AnotherCreatureDied), and each death is its own trigger, so a wrath
// that kills five creatures with Elenda on the table gives her five
// counters if she survives it. A creature that dies in the same event as
// Elenda still triggers her (CR 603.10a looks back), but she is gone by
// resolution and a counter has no permanent to land on, as printed.
//
// X IS ELENDA'S LAST-KNOWN POWER (CR 603.10, 608.2h): the layer-applied
// power she had on the battlefield with every +1/+1 counter and anthem
// counted, not the printed 1 and not the card in the graveyard.
// b13LastKnownPower is that read, and it is taken when the trigger is
// built, so a later change cannot move it. X of zero or less makes
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ce35f262-b93f-4409-8b33-26a7ed7abac8",
		Name:            "Elenda, the Dusk Rose",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			// #7141: a death payoff that grows Elenda herself, on any
			// player's creature but her own death, so a block prices the
			// counter its deaths feed her.
			effects.TriggerWithPurpose(effects.On(game.EventLTB, effects.AnotherCreatureDied, "Elenda, the Dusk Rose — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
				game.Purpose{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, SourceCounters: 1}),
			{
				Watches: []game.EventKind{game.EventLTB},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.CardDied(ev, source)
				},
				Key: "Elenda, the Dusk Rose — a lifelink Vampire for each point of her power",
				// #6796: the bot prices her death as paying out.
				Dies: true,
				// #6917: a 1/1 Vampire per point of her power, so a bot's
				// kill of her is priced less what she leaves.
				Purpose: game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePower, CreatureTokenPower: 1, CreatureTokenToughness: 1},
				Build: func(_ game.Event, source *game.Card, lki game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, "Elenda, the Dusk Rose — a lifelink Vampire for each point of her power")
					item.Params.Amount = effects.B13LastKnownPower(g, source.InstanceID, lki)
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if item.Params.Amount <= 0 {
						return nil
					}
					return effects.CreateToken{Controller: item.Controller, Template: effects.B36WhiteVampireLifelinkToken(), N: item.Params.Amount}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
