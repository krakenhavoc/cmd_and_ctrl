package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Loose in the Park — Enchantment — Aura {1}{G} (Alchemy: Streets of New
// Capenna, Arena; S82 gap7 batch f212, #6479):
//
//	"Enchant land
//	 When this enchantment enters, draw a card, then draft a card from this
//	 enchantment's spellbook and exile it.
//	 {3}: Enchanted land becomes a copy of the exiled card until end of turn and
//	 gains haste. It's still a land."
//
// The draw, then the S7-18 draft (spellbooks.go); its keyed tail exiles the
// drafted card linked to this Aura as the object it is (CR 607.2a). The ability
// reads the enchanted land as it resolves (CR 608.2h) and the card exiled with
// the Aura (the one linked card: it is only exiled once per Aura), and makes the
// land a copy of it until end of turn (CR 707.2, a layer-1 copy effect, "except
// it's still a land": the Land type stays), then gives it haste for the same
// time. With nothing exiled, or no enchanted land, nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5c944bd7-0478-4002-a8dd-f9f03bd56ee7",
		Name:         "Loose in the Park",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Loose in the Park — draw a card, then draft a card from this enchantment's spellbook and exile it",
				effects.Do(effects.DrawCards{N: 1}, effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Loose in the Park"), ThenTail: looseInTheParkExile})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Enchanted land becomes a copy of the exiled card until end of turn and gains haste. It's still a land.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Cost:    effects.ManaCost("{3}"),
			Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				host, ok := effects.EnchantedCreatureAsItResolves(ctx)
				if !ok {
					return nil
				}
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				linked := ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref))
				if len(linked) == 0 {
					return nil
				}
				copied, err := effects.BecomeCopy{
					Targets:  []uuid.UUID{host},
					Of:       linked[len(linked)-1].InstanceID,
					Duration: effects.CopyUntilEndOfTurn,
					Except:   func(v *game.PrintedValues) { v.AddCardType("Land") },
					Label:    "Loose in the Park — enchanted land becomes a copy of the exiled card",
				}.ApplyReports(ctx)
				if err != nil || !copied {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: host, Keywords: []string{"haste"}, Label: "Loose in the Park — enchanted land gains haste"}.Apply(ctx)
			})),
		}},
	})
}

// looseInTheParkExile exiles the drafted card, linked to the Aura. An on-disk
// key: never renamed, never reused.
var looseInTheParkExile = effects.CardTail("spellbook/loose-in-the-park-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	for _, id := range o.IDs {
		if err := ctx.Game.ExileLinkedForEffect(ref, id); err != nil {
			return err
		}
	}
	return nil
})
