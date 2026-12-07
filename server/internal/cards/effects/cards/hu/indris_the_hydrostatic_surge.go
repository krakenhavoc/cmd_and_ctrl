package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Indris, the Hydrostatic Surge — Legendary Creature — Otter Incarnation
// {4}{U}{R}, 5/5 (Alchemy: Bloomburrow, S82 GAP8 g006, #6479):
//
//	"When Indris, the Hydrostatic Surge enters, conjure four cards named
//	 Lightning Bolt into your library. They perpetually gain storm. Then
//	 shuffle.
//	 Whenever you cast an instant or sorcery spell, draw a card."
//
// Storm is a cast trigger (CR 702.40a) and so works from the stack: the
// gained storm is a bundle this card registers (ADR 0093) holding the keyword's
// own row (effects.Storm), granted perpetually and harvested from the stack
// when a Bolt is cast (game.perpetualFromStackTriggersOf). The four Bolts get
// it as they land, before the shuffle.
//
// No simplification.
func init() {
	const key = "indris-the-hydrostatic-surge/storm"
	landed := effects.CardTail("indris-the-hydrostatic-surge/conjured", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
		}
		return nil
	})
	conjure := effects.CheckConjure("Indris, the Hydrostatic Surge", effects.Conjure{
		Names:    []string{"Lightning Bolt", "Lightning Bolt", "Lightning Bolt", "Lightning Bolt"},
		Zone:     game.ZoneLibrary,
		Shuffle:  true,
		ThenTail: landed,
	})
	effects.Register(effects.Spec{
		OracleID:     "d14f7256-dfe3-47ce-bd1f-1e126dd00808",
		Name:         "Indris, the Hydrostatic Surge",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       key,
			Triggered: []game.TriggeredAbility{effects.Storm()},
			Text:      "Storm",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Indris, the Hydrostatic Surge — conjure four cards named Lightning Bolt into your library; they perpetually gain storm; then shuffle",
				effects.Do(conjure)),
			effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()), "Indris, the Hydrostatic Surge — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
