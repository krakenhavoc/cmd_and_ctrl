package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g060_viconia_helpers.go — the Viconia specialize family (S82
// GAP8 batch g060, seam S8-34, #6479): Viconia, Nightsinger's Disciple and
// its five Disciples share "{1}: Exile target card from a graveyard." and
// read "cards exiled with this creature". Specializing changes the card,
// not the object (S7-07), so the cards exiled before it are still exiled
// with it afterwards (the Q16 definitions file, specialize).

// ViconiaExileFromAGraveyard is "{1}: Exile target card from a graveyard.",
// the exile linked to the creature (ExileTarget.Linked, CR 607.2a) so
// "cards exiled with this creature" reads it.
func ViconiaExileFromAGraveyard() ActivatedAbility {
	return ActivatedAbility{
		Label:   "{1}: Exile target card from a graveyard.",
		Purpose: game.Purpose{Answers: game.AnswerGraveyard},
		Cost:    ManaCost("{1}"),
		Targets: TargetCardInGraveyard("target card from a graveyard"),
		Effect:  ExileLinkedTargetsEffect,
	}
}

// ViconiaWhenThisSpecializesDuplicate is a Disciple's "When this creature
// specializes, conjure a duplicate of target creature card exiled with
// this creature into your hand. The duplicate perpetually gains prismatic
// <and more>": the target is a creature card in exile linked to this very
// object (ExiledWithThis); the duplicate (S7-13) gains prismatic (S8-34)
// and then `then`, when set, runs with its ID (the rest of the sentence).
func ViconiaWhenThisSpecializesDuplicate(label string, then func(ctx *Context, dup []game.Card) error) game.TriggeredAbility {
	return Targeting(
		WhenThisSpecializes(label, func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				ids, err := ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, t.ID)
				if err != nil || then == nil || len(ids) == 0 {
					return err
				}
				var dups []game.Card
				for _, id := range ids {
					if c, ok := g.LookupCardForEffect(id); ok {
						dups = append(dups, c)
					}
				}
				return then(ctx, dups)
			}
			return nil
		}),
		ExiledWithThis(TargetCardInExile("target creature card exiled with this creature", Creature())),
	)
}
