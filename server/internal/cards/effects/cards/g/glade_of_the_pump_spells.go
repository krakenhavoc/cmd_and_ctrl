package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glade of the Pump Spells — Land {2}{G} (Mystery Booster 2 playtest,
// #5465):
//
//	"(You have to pay {2}{G} to play this land as your land drop. It's
//	 green.)
//	 When Glade of the Pump Spells enters the battlefield, up to one target
//	 creature gets +2/+2 and gains trample until end of turn.
//	 {T}: Add {G}{G}."
//
// Playing it costs its mana cost (Spec.LandPlayPaysManaCost): the land play
// pays {2}{G} as a spell's cost is paid, and an unpayable play is refused in
// strict mode with the card left in hand. It still uses the land drop and
// still does not use the stack (CR 305.1); put onto the battlefield any
// other way, it costs nothing. Its colour and mana value come from its mana
// cost (CR 105.2, CR 202.3). The enters trigger targets up to one creature.
//
// No simplification.
func init() {
	const name = "Glade of the Pump Spells"
	effects.Register(effects.Spec{
		OracleID:             "7bf6cb04-a987-4f8f-a070-7ba801ab01ac",
		Name:                 name,
		Completeness:         effects.CompletenessFull,
		LandPlayPaysManaCost: true,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters(name+" — up to one target creature gets +2/+2 and gains trample until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						for _, t := range ctx.LegalTargets() {
							if t.Kind != game.TargetCard {
								continue
							}
							if err := (effects.BoostUntilEOT{Target: t.ID, Power: 2, Toughness: 2, Label: name + " — +2/+2 until end of turn"}).Apply(ctx); err != nil {
								return err
							}
							return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"trample"}, Label: name + " — trample until end of turn"}.Apply(ctx)
						}
						return nil
					}),
				effects.TargetCreature("up to one target creature").WithCount(0, 1)),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}{G}",
			Label:    "Add {G}{G}",
		}},
	})
}
