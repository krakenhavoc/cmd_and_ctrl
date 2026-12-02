package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d013_helpers.go — shapes the first Odyssey gap batch (d013, #5613)
// shares. Its own file so a concurrent batch never collides here.
//
// Append-only: add a builder, never change what one means.

// OldD013DiligentFarmhandOracleID is Diligent Farmhand's oracle id. Its
// printed second sentence, "If this card is in a graveyard, effects from
// spells named Muscle Burst count it as a card named Muscle Burst", is
// carried out by OldD013GraveyardCardsNamed.
const OldD013DiligentFarmhandOracleID = "5f6aa548-0ab3-451f-b291-10cac3f3ea1a"

// OldD013GraveyardCardsNamed is "the number of cards named <name> in all
// graveyards" as an effect of a spell named <name> reads it (Flame Burst,
// Life Burst, Mind Burst and, in its own batch, Muscle Burst). When the spell
// is Muscle Burst a Diligent Farmhand in a graveyard counts as a card named
// Muscle Burst, as the Farmhand's text says; nothing else is aliased.
func OldD013GraveyardCardsNamed(g *game.Game, name string) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.Name == name || (name == "Muscle Burst" && c.OracleID == OldD013DiligentFarmhandOracleID) {
				n++
			}
		}
	}
	return n
}

// OldD013RecruiterEnters is Dwarven Recruiter's (and Goblin Recruiter's)
// triggered ability: "When this creature enters, search your library for any
// number of <subtype> cards, reveal them, then shuffle and put those cards on
// top in any order." The limit is the library's size; a search with a stated
// quality may find fewer, or none (CR 701.23b).
func OldD013RecruiterEnters(card, subtype string) game.TriggeredAbility {
	return WhenThisEnters(card+" — search for any number of "+subtype+" cards, reveal them, shuffle and put them on top in any order",
		func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			limit := 0
			if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Library != nil {
				limit = p.Library.Size()
			}
			if limit == 0 {
				return nil
			}
			return SearchLibrary{
				Player: item.Controller,
				// The subtype is a word of the source's text; SearchLibrary lends it to each card (CR 612.2, #3984).
				Predicate: func(c game.Card) bool { return c.HasSubtypeWord(subtype) },
				Dest:      game.ZoneLibrary,
				ToTop:     true,
				Limit:     limit,
				Reveal:    true,
				Shuffle:   true,
				Reason:    card + " — any number of " + subtype + " cards",
				ThenTail:  ctx.ItemTail(S82GapB23RecruiterOrder),
			}.Apply(ctx)
		})
}

// OldD013ProtectionFromEachOfItsColors is the static of Earnest Fellowship:
// every creature has protection from each of its colors, read live at layer 6
// once colors are settled (layer 5). A colorless creature gets nothing.
func OldD013ProtectionFromEachOfItsColors(label string) game.StaticAbility {
	return game.StaticAbility{
		Label: label,
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
			return target.IsCreature()
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			for _, col := range c.Colors {
				if kw := game.ProtectionFromColor(col); kw != "" {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, kw)
				}
			}
		},
	}
}
