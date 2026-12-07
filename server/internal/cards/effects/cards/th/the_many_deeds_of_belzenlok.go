package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Many Deeds of Belzenlok — Enchantment — Saga {1}{B} (Mystery
// Booster 2 playtest):
//
//	"I — Exile up to one target Saga card from a graveyard. Copy its
//	     chapter I ability.
//	 II — Exile up to one target Saga card from a graveyard. Copy its
//	     chapter II ability.
//	 III — Exile up to one target Saga card from a graveyard. Copy its
//	     chapter III ability."
//
// Each chapter exiles its target, then puts a copy of that card's own
// chapter ability of the same number on the stack under this Saga's
// controller (game.CopyChapterAbilityOfCardForEffect, CR 707.10): the
// copy's targets are chosen as it goes on the stack, and its source is the
// exiled card (CR 707.10b). A Saga card with no chapter of that number
// gives nothing to copy. The copy follows the exile through a keyed tail,
// so an exile that stops on a replacement prompt copies once it is done;
// "its" is the targeted card wherever the exile put it.
//
// No simplification.
func init() {
	sagaCard := func() *game.TargetSpec {
		spec := effects.TargetCardInGraveyard("up to one target Saga card from a graveyard", effects.OfSubtype("Saga"))
		spec.Min = 0
		return spec
	}
	chapter := func(n int, tail game.TailRef) func(g *game.Game, item *game.StackItem) error {
		return func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				return effects.ExileTarget{Target: t.ID, ThenTail: ctx.ItemTail(tail)}.Apply(ctx)
			}
			return nil
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "db99d574-b082-4383-b7f4-70ae7b2c8a37",
		Name:         "The Many Deeds of Belzenlok",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTriggerTargeting(1, "The Many Deeds of Belzenlok — I: exile up to one target Saga card from a graveyard; copy its chapter I ability",
				sagaCard(), chapter(1, manyDeedsCopyChapter1)),
			effects.ChapterTriggerTargeting(2, "The Many Deeds of Belzenlok — II: exile up to one target Saga card from a graveyard; copy its chapter II ability",
				sagaCard(), chapter(2, manyDeedsCopyChapter2)),
			effects.ChapterTriggerTargeting(3, "The Many Deeds of Belzenlok — III: exile up to one target Saga card from a graveyard; copy its chapter III ability",
				sagaCard(), chapter(3, manyDeedsCopyChapter3)),
		},
	})
}

// manyDeedsCopyChapter is "Copy its chapter N ability" after the exile:
// the chapter's targeted card, wherever it now is.
func manyDeedsCopyChapter(ctx *effects.Context, n int) error {
	if ctx.Item == nil {
		return nil
	}
	for _, t := range ctx.Item.Targets {
		if t.Kind != game.TargetCard {
			continue
		}
		c, ok := ctx.Game.LookupCardForEffect(t.ID)
		if !ok {
			return nil
		}
		ctx.Game.CopyChapterAbilityOfCardForEffect(c, ctx.Controller(), n)
		return nil
	}
	return nil
}

// The three chapters' copies, run once the exile is done. On-disk keys:
// never renamed, never reused.
var (
	manyDeedsCopyChapter1 = effects.CardTail("then/many-deeds-of-belzenlok-copy-chapter-1", func(ctx *effects.Context, _ game.TailOutcome) error {
		return manyDeedsCopyChapter(ctx, 1)
	})
	manyDeedsCopyChapter2 = effects.CardTail("then/many-deeds-of-belzenlok-copy-chapter-2", func(ctx *effects.Context, _ game.TailOutcome) error {
		return manyDeedsCopyChapter(ctx, 2)
	})
	manyDeedsCopyChapter3 = effects.CardTail("then/many-deeds-of-belzenlok-copy-chapter-3", func(ctx *effects.Context, _ game.TailOutcome) error {
		return manyDeedsCopyChapter(ctx, 3)
	})
)
