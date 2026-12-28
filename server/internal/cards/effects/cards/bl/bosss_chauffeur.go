package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Boss's Chauffeur — Creature — Elf Citizen {4}{W}, 0/0 (#5368):
//
//	"This creature enters with a number of +1/+1 counters on it equal to
//	 one plus the number of other creatures you control.
//	 Alliance — Whenever another creature you control enters, put a +1/+1
//	 counter on this creature.
//	 When this creature dies, create a 1/1 green and white Citizen creature
//	 token for each +1/+1 counter on it."
//
// The entry counters are a CR 614.1c replacement counted as the creature
// enters (Dawn of a New Age's shape), the other creatures its controller
// controls plus one. Alliance is Good-Fortune Unicorn's "another creature
// you control enters". The death trigger reads the counters the creature
// had as it last existed on the battlefield (CR 603.10a), so one with none
// makes none.
//
// No simplification.
func init() {
	// #8820: a Citizen per +1/+1 counter, declared.
	dies := effects.TriggerWithPurpose(effects.WhenThisDies("Boss's Chauffeur — create a 1/1 Citizen for each +1/+1 counter on it",
		effects.Do(effects.CreateTokensForItemAmount{Template: effects.TokenCard("1/1 green and white Citizen"), OrSourcePlusOneCounters: true})),
		game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1})
	// #8743: the count is frozen on the item, as Hangarback Walker's is. An
	// item saved before then reads the counters as it resolves, as the row did.
	dies.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, dies.Key)
		item.Params.Amount = effects.LastKnownPlusOneCounters(g, source.InstanceID)
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "5a6176cc-98bf-43ac-815a-1f19c4e9329c",
		Name:         "Boss's Chauffeur",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted(game.CounterPlusOne, func(g *game.Game, src *game.Card) int {
				n := 1
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.InstanceID != src.InstanceID && c.IsCreature() && c.Controller == src.Controller {
						n++
					}
				}
				return n
			}, "Boss's Chauffeur: enters with one plus the number of other creatures you control +1/+1 counters"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B13AnotherCreatureYouControlEntered(ev, source, g)
			}, "Boss's Chauffeur — put a +1/+1 counter on this creature", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
			dies,
		},
	})
}
