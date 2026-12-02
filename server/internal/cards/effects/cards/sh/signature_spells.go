package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Signature Spells — Enchantment {4}{U}{U} (Historic Horizons, S82 GAP7
// batch f104, #6479):
//
//	"When Signature Spells enters the battlefield, seek two instant and/or
//	 sorcery cards with mana value 3, then exile them.
//	 At the beginning of your upkeep, you may copy a card exiled with
//	 Signature Spells. You may cast the copy without paying its mana cost."
//
// The entry trigger seeks (seek.go, seam S7-03): two different instant or
// sorcery cards with mana value 3 from the library, chosen at random
// (fewer when fewer match), and exiles them face up, straight from the
// library as the seek's named zone. They are exiled linked to this object
// (CR 607.2a), so only this Signature Spells' upkeep trigger reads them; a
// Signature Spells that left before the trigger resolved still exiles the
// cards, linked to nothing (CR 400.7). The upkeep trigger is Panoptic
// Mirror's: a "you may" copy of one card exiled with it (the controller
// picks when there are two) and a free cast of the copy (CR 707.12). The
// card stays in exile, so it is copied again next upkeep.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9aa6d116-b7a0-4f3a-90fc-5bbee8c0c3da",
		Name:         "Signature Spells",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Signature Spells — seek two instant and/or sorcery cards with mana value 3, then exile them",
				signatureSpellsSeekAndExile),
			effects.Optional(effects.AtYourUpkeep("Signature Spells — you may copy a card exiled with it and cast the copy without paying its mana cost",
				effects.CopyExiledWithAndCast),
				"Signature Spells — copy a card exiled with it?"),
		},
	})
}

// signatureSpellsSeekAndExile is the entry trigger as it resolves.
func signatureSpellsSeekAndExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ids := effects.SeekPick(ctx, item.Controller, signatureSpellsSeeks, 2)
	var link game.ObjectRef
	if ref, ok := ctx.SourceRef(); ok && effects.SourceIsStillThisPermanent(g, item) {
		link = ref
	}
	for _, id := range ids {
		if err := g.ExileLinkedForEffect(link, id); err != nil {
			return err
		}
	}
	return nil
}

// signatureSpellsSeeks is "instant and/or sorcery cards with mana value 3".
func signatureSpellsSeeks(c game.Card) bool {
	return (c.IsInstant() || c.IsSorcery()) && c.ManaValue() == 3
}
