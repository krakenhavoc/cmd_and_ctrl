package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Primeval Bounty — Enchantment {5}{G} (EDHREC rank 2177):
//
//	"Whenever you cast a creature spell, create a 3/3 green Beast
//	 creature token.
//	 Whenever you cast a noncreature spell, put three +1/+1 counters
//	 on target creature you control.
//	 Landfall — Whenever a land you control enters, you gain 3 life."
//
// The six-mana value engine, three triggers. The two cast triggers
// read the spell off the stack, where its type line is intact
// (creatureSpellCastByYou / b10NoncreatureSpellCastByYou); the
// counter trigger targets a creature the controller controls, so
// with none on the battlefield it is removed (CR 603.3d) and the
// target is re-checked as it resolves. Landfall is a land entering
// under the controller's control from anywhere — a play, a fetch, a
// Cultivate — and gains 3 each time.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f633c16d-d943-421c-ad18-af35db9ec9fc",
		Name:         "Primeval Bounty",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CreatureSpellCastByYou(ev, source, g)
			}, "Primeval Bounty — create a 3/3 Beast", effects.Do(effects.CreateToken{Template: effects.TokenCard("3/3 green Beast"), N: 1})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsCreature, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 3, CreatureTokenToughness: 3}),
			{
				Watches:   []game.EventKind{game.EventCast},
				AppliesTo: effects.B10NoncreatureSpellCastByYou,
				Targets:   effects.TargetCreature("target creature you control", effects.YouControl()),
				Key:       "Primeval Bounty — put three +1/+1 counters on target creature you control",
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: id, Kind: "+1/+1", N: 3}.Apply(ctx)
				},
			},
			effects.LandfallPaying("Primeval Bounty — gain 3 life", game.LandfallPayoff{LifeGain: 3}, effects.Do(effects.GainLife{Amount: 3})),
		},
	})
}
