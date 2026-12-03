package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unbreakable Remnant — Creature — Spirit Soldier {W}, 2/1 (Alchemy: Streets of
// New Capenna, set ysos; S82 GAP7 batch f137, #6479):
//
//	"Escape—{1}{W}, Exile two other cards from your graveyard.
//	 When you cast this spell from your graveyard, all cards you own named
//	 Unbreakable Remnant perpetually get +1/+1."
//
// The trigger is a cast trigger of the spell itself, so it resolves above the
// spell on the stack. "All cards you own named Unbreakable Remnant" is every
// one in every zone, the spell on the stack and the permanents included
// (S7-06's OwnedCardsNamed, a token never); each gets +1/+1 perpetually
// (S7-04), which follows the card through every zone.
//
// No simplification.
func init() {
	const name = "Unbreakable Remnant"
	const label = "Unbreakable Remnant — all cards you own named Unbreakable Remnant perpetually get +1/+1"
	cast := effects.WhenYouCastThisSpell(label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, id := range effects.OwnedCardsNamed(g, item.Controller, name) {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
				return err
			}
		}
		return nil
	})
	cast.AppliesTo = func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		return effects.Self(ev, source, ch, g) && effects.YouCastASpellFromYourGraveyard(ev, source, ch, g)
	}
	effects.Register(effects.Spec{
		OracleID:         "ac055429-ae9f-474a-816c-264572992431",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Escape("{1}{W}", 2)},
		Triggered:        []game.TriggeredAbility{cast},
	})
}
