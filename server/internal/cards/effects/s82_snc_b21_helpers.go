package effects

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_snc_b21_helpers.go — shared pieces of the Streets of New Capenna
// Commander spell-copy batch (S82, #5491). Append-only.

// s82SncEquipmentAttachedTo counts the Equipment attached to the permanent
// `host`, read through the layered view of each attachment.
func S82SncEquipmentAttachedTo(g *game.Game, viewer, host uuid.UUID) int {
	n := 0
	for _, a := range g.BattlefieldCardsForEffect() {
		if !g.SeesForEffect(viewer, &a) {
			continue
		}
		if a.IsAttachedTo(host) && a.HasSubtype("Equipment") {
			n++
		}
	}
	return n
}

// s82SncCounterKindsAmongYourPermanents is "each kind of counter among
// permanents you control": the distinct counter names with at least one
// counter on a permanent `player` controls, sorted so a log reads the same
// way every time.
func S82SncCounterKindsAmongYourPermanents(g *game.Game, player uuid.UUID) []string {
	seen := map[string]bool{}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != player {
			continue
		}
		for kind, n := range c.Counters {
			if n > 0 {
				seen[kind] = true
			}
		}
	}
	kinds := make([]string, 0, len(seen))
	for k := range seen {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return kinds
}

// RetiredGrantedReplicateRow is the replicate row a permanent that gives
// spells replicate used to carry (Djinn Illuminatus, Hatchery Sliver, Hugh,
// Ian Chesterton, Threefold Signal). The trigger is the spell's own ability
// (CR 702.56a) and the engine's now (game/granted_replicate.go). The row
// never triggers: it keeps its key and its resolution in the same place on
// the card, because a game saved with that trigger on the stack names the
// row by key (ADR 0041 P9, #522; RetiredFlankingRow is the model). Never
// add it to a new card.
func RetiredGrantedReplicateRow(label string) game.TriggeredAbility {
	row := On(game.EventCast, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool {
		return false
	}, label, func(g *game.Game, item *game.StackItem) error {
		if item.Params.Amount <= 0 {
			return nil
		}
		return CopySpell{
			StackID:          item.Params.Object.ID,
			Controller:       item.Controller,
			Count:            item.Params.Amount,
			ChooseNewTargets: true,
			FromLastKnown:    true,
		}.Apply(NewContext(g, item))
	})
	row.Keyword = KeywordReplicate
	return row
}

// s82SncFirstInstantOrSorceryThisTurn is "the first instant or sorcery spell
// you cast each turn", read as the spell is announced, before the cast is
// tallied (CR 601.2b): the card is an instant or sorcery and the caster has
// cast none yet this turn.
func S82SncFirstInstantOrSorceryThisTurn(g *game.Game, caster uuid.UUID, spell game.Card) bool {
	return (spell.IsInstant() || spell.IsSorcery()) && g.CastTallyFor(caster).InstantSorcery == 0
}

// s82SncExactlyThreeColors is "a spell that's exactly three colors".
func S82SncExactlyThreeColors(_ *game.Game, _ uuid.UUID, spell game.Card) bool {
	return ColorsOf(spell) == 3
}

// s82SncSpellWasNotCast is "a spell that wasn't cast": a copy created on the
// stack (CR 707.10), which is never cast. A copy of a card (CR 707.12) and a
// prepared spell (CR 722.3c) are copies that were cast, so neither is one.
func S82SncSpellWasNotCast(g *game.Game, _ uuid.UUID, spell game.Card) bool {
	item := g.StackItemForEffect(spell.InstanceID)
	return item != nil && !item.WasCast()
}
