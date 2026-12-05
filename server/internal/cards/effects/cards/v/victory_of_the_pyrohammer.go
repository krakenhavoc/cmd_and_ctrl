package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Victory of the Pyrohammer — Enchantment — Saga {3}{R}{R} (Alchemy: Wilds of
// Eldraine, S82 GAP7 f101, #6479):
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	 Sacrifice after III.)
//	 I — Victory of the Pyrohammer deals 4 damage to each creature and each
//	 planeswalker. Victory of the Pyrohammer gains "Damage isn't removed from
//	 creatures during cleanup steps."
//	 II, III — Victory of the Pyrohammer deals 1 damage to each creature and
//	 each planeswalker."
//
// The damage is dealt by the Saga to every creature and planeswalker at once.
// The gained ability is a duration grant with no stated duration (CR 611.2a),
// pinned to this Saga as Down in the Valley's is: the bundle carries
// DamageStaysOnAllCreatures, which the cleanup step (CR 514.2) reads off the
// battlefield, so no creature loses its marked damage at any cleanup step
// until the Saga leaves. A Saga that left and came back is a new object and
// has no such ability (CR 400.7), so the grant is made only to the same
// object that made the chapter. Damage that stays is still marked, so the
// 1 damage of chapters II and III adds to it, and it still counts toward
// lethal damage.
//
// No simplification.
const victoryOfThePyrohammerGrant = "victory-of-the-pyrohammer/damage-stays"

func init() {
	const name = "Victory of the Pyrohammer"
	wipe := func(n int, text string) game.TriggeredAbility {
		return effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, text), victoryOfThePyrohammerChapter(n, true))
	}
	first := wipe(4, "4 damage to each creature and each planeswalker; this Saga gains \"Damage isn't removed from creatures during cleanup steps.\"")
	first.Purpose = game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 4}}
	later := func(chapter int) game.TriggeredAbility {
		t := effects.ChapterTrigger(chapter, effects.SagaChapterLabel(name, chapter, "1 damage to each creature and each planeswalker"), victoryOfThePyrohammerChapter(1, false))
		t.Purpose = game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1}}
		return t
	}
	effects.Register(effects.Spec{
		OracleID:     "72a32d3b-0a7f-469b-9dbb-5bae25917d5a",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:                       victoryOfThePyrohammerGrant,
			DamageStaysOnAllCreatures: true,
			Text:                      "Damage isn't removed from creatures during cleanup steps.",
		}},
		Triggered: []game.TriggeredAbility{first, later(2), later(3)},
	})
}

// victoryOfThePyrohammerChapter deals n damage to each creature and each
// planeswalker and, in chapter I, gives the Saga its ability.
func victoryOfThePyrohammerChapter(n int, grant bool) effects.Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		if err := effects.DamageEachMatching(ctx, effects.Or(effects.Creature(), effects.Planeswalker()), n); err != nil {
			return err
		}
		if !grant || effects.SourceIsNewObject(g, item) {
			return nil
		}
		saga := item.SourceCardID
		return effects.GrantAbilitiesFor{
			Target:   saga,
			Keys:     []string{victoryOfThePyrohammerGrant},
			Duration: g.PinnedTo(game.IndefiniteDuration(), saga),
			Label:    "Victory of the Pyrohammer — damage isn't removed from creatures during cleanup steps",
		}.Apply(ctx)
	}
}
