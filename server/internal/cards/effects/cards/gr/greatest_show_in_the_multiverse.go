package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Greatest Show in the Multiverse — {7} Artifact Enchantment — Saga
// (Unfinity, S82 GAP12, #6479):
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	 Sacrifice after III.)
//	 As an additional cost to cast this spell, exile five instant and/or
//	 sorcery cards you own with the same artist and different names from
//	 outside the game.
//	 I, II, III — Choose one of the exiled cards at random. You may cast it
//	 without paying its mana cost."
//
// The additional cost is the exile-N-cards clause read against the
// caster's own outside-the-game container (effects.ExileFromOutsideCost,
// game.ExileCost with From ZoneOutside): a seated sideboard (ADR 0191), or,
// for a deck with none, cards named from the card database with the
// outside_cost_name action, which mints the named printings by one artist
// into the container (ADR 0198). The caster names five on cast_spell's
// exile_ids; the engine refuses any five that are not all instant or
// sorcery cards, that share no illustrator (a credit "A & B" credits each)
// or that repeat a name, and a container with no such five greys the cast
// (CR 118.3). The five are exiled while the Saga is cast (CR 601.2h), so a
// countered Saga does not give them back, and they are linked to the spell
// and then to the Saga it becomes (CR 607.2a, 607.2q): "the exiled cards".
//
// Each chapter draws one of the cards still linked from the game's keyed
// random stream and offers its controller a free cast of it during the
// resolution (CR 608.2g); declining leaves it in exile, still linked. A card
// cast leaves exile, so a later chapter draws from the ones left.
//
// No simplification.
func init() {
	const name = "Greatest Show in the Multiverse"
	label := "choose one of the exiled cards at random; you may cast it without paying its mana cost"
	instantOrSorcery := func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }
	effects.Register(effects.Spec{
		OracleID:     "9f020b18-83dd-4e95-a0a3-4e4f5d0dc6d0",
		Name:         name,
		Completeness: effects.CompletenessFull,
		AdditionalCost: effects.ExileFromOutsideCost(5,
			"five instant and/or sorcery cards you own with the same artist and different names from outside the game",
			instantOrSorcery, true, true),
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, label), effects.CastRandomExiledWithThisFree),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, label), effects.CastRandomExiledWithThisFree),
			effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, label), effects.CastRandomExiledWithThisFree),
		},
	})
}
