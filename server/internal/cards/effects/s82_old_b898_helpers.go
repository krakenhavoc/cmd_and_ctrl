package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b898_helpers.go — shared shapes of Limited Edition Alpha batch 898
// (S82 OLD, #5642): instants and sorceries.

// OldB898TargetBecomesColor is "target spell or permanent becomes <colour>"
// (Chaoslace, Deathlace, Lifelace, Purelace, Thoughtlace): the colour change
// has no duration (CR 611.2a), a layer 5 effect (CR 613.1e) on the first
// legal target. A spell on the stack is pinned to that stack object, and a
// target that has left does nothing (CR 608.2b).
func OldB898TargetBecomesColor(ctx *Context, color, label string) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if ctx.Game.StackItemForEffect(t.ID) != nil {
			ctx.Game.SetSpellColorsForEffect(ctx.Source(), t.ID, []string{color}, game.IndefiniteDuration(), label)
			return nil
		}
		return ScopedEffectFor{
			Target:   t.ID,
			Mods:     []game.Mod{game.SetColorsMod(color)},
			Duration: game.IndefiniteDuration(),
			Label:    label,
		}.Apply(ctx)
	}
	return nil
}

// FalseOrdersResolve is False Orders: "Remove target creature defending
// player controls from combat. Creatures it was blocking that had become
// blocked by only that creature this combat become unblocked. You may have it
// block an attacking creature of your choice." Balduvian Warlord's removal,
// with the re-block optional.
func FalseOrdersResolve(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	creature, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	g.RemoveBlockerUnblockingForEffect(creature)
	return ChoosePermanents{
		Question: "False Orders — you may have it block an attacking creature of your choice",
		Candidates: func(g *game.Game, _ uuid.UUID) ([]uuid.UUID, int, int) {
			var ids []uuid.UUID
			for _, a := range AttackingCreatures(g) {
				if g.CanBlockByEffectForEffect(creature, a) {
					ids = append(ids, a)
				}
			}
			return ids, 0, 1
		},
		Keyed: falseOrdersChosen,
		Carry: []uuid.UUID{creature},
	}.Apply(ctx)
}

var falseOrdersChosen = RegisterPermanentsPick("prompt-run/old-b898-false-orders-block", PermanentsDef{
	ThenRun: func(ctx *Context, picked game.PromptedPicks, r game.RunDone) error {
		chosen := picked.Cards()
		if len(chosen) == 0 || len(r.Carry) == 0 {
			return nil
		}
		ctx.Game.BlockAttackersForEffect(r.Carry[0], chosen[:1])
		return nil
	},
})

// NaturalSelectionResolve is Natural Selection: look at the top three cards of
// target player's library, put them back in any order, then the caster may
// have that player shuffle.
func NaturalSelectionResolve(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		tail := ctx.Tail(naturalSelectionAskShuffle)
		tail.Carry = []uuid.UUID{t.ID}
		return LookAtLibraryThenPlace{
			Owner:     t.ID,
			N:         3,
			Placement: game.LibraryPlaceTop,
			Label:     "Natural Selection — put them back in any order",
			ThenTail:  tail,
		}.Apply(ctx)
	}
	return nil
}

var naturalSelectionAskShuffle = CardTail("old-b898/natural-selection-ask-shuffle", func(ctx *Context, o game.TailOutcome) error {
	return MayChoice{
		Question: "Natural Selection — have that player shuffle their library?",
		YesLabel: "Shuffle",
		NoLabel:  "Keep that order",
		Then:     naturalSelectionShuffle,
		Carry:    o.Tail.Carry,

		AcceptShufflesOrderedTop: true,
	}.Apply(ctx)
})

var naturalSelectionShuffle = MayAnswer("confirm/old-b898-natural-selection-shuffle", func(ctx *Context, r game.ConfirmAnswer) error {
	if !r.Accepted || len(r.Carry) == 0 {
		return nil
	}
	return ctx.Game.ShuffleLibraryForEffect(r.Carry[0])
})
