package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Readers for the notes a face-up Conspiracy card makes as its drafter
// drafts a later card (CR 905.2c, #6102): a noted name, noted creature
// types, a card removed from the draft. Outside a draft nothing was
// noted, so each reads empty (conspiracy_draft_notes.go).

// DraftNotedNamesFor is every card name `player` noted for cards named
// `card`. Caller must hold g.mu.
func DraftNotedNamesFor(g *game.Game, player uuid.UUID, card string) []string {
	return g.DraftNotedNames(player, card)
}

// DraftNotedCreatureTypes is every creature type `player` noted for cards
// named `card`, each once. Caller must hold g.mu.
func DraftNotedCreatureTypes(g *game.Game, player uuid.UUID, card string) []string {
	var out []string
	for _, n := range g.DraftNotesFor(player, card, game.DraftNoteTypes) {
		for _, t := range n.Values {
			if !slices.Contains(out, t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// DraftRemovedCount is how many cards `player` removed from the draft
// with cards named `card`. Caller must hold g.mu.
func DraftRemovedCount(g *game.Game, player uuid.UUID, card string) int {
	return len(g.DraftNotesFor(player, card, game.DraftNoteRemoved))
}

// DraftRemovedCreatureHas reports whether `player` removed a creature card
// with `keyword` (lower case) from the draft with cards named `card`: the
// card's type line and its printed keywords, kept by the draft. Caller
// must hold g.mu.
func DraftRemovedCreatureHas(g *game.Game, player uuid.UUID, card, keyword string) bool {
	for _, n := range g.DraftNotesFor(player, card, game.DraftNoteRemoved) {
		front, _, _ := strings.Cut(n.TypeLine, "//")
		types, _, _ := strings.Cut(front, "—")
		if slices.Contains(strings.Fields(types), "Creature") && slices.Contains(n.Values, keyword) {
			return true
		}
	}
	return false
}

// youControlACreatureWithANotedName reports whether the source's
// controller controls a creature with a name they noted for cards named
// `card` (Noble Banneret). Read in the layer pass, so it asks the card's
// own name, as YouControlACreatureNamed does.
func youControlACreatureWithANotedName(g *game.Game, source *game.Card, card string) bool {
	names := g.DraftNotedNames(source.Controller, card)
	if len(names) == 0 {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == source.Controller && c.IsCreature() && hasANotedName(*c, names) {
			return true
		}
	}
	return false
}

func hasANotedName(c game.Card, names []string) bool {
	for _, n := range names {
		if game.CardNameMatches(c, n) {
			return true
		}
	}
	return false
}

// BanneretApplies is Noble Banneret's "As long as you control one or more
// creatures with a name you noted for cards named `card`, this creature
// and those creatures ...": the source and each creature its controller
// controls with a noted name, while there is at least one.
func BanneretApplies(card string) func(target *game.Card, g *game.Game, source *game.Card) bool {
	return func(target *game.Card, g *game.Game, source *game.Card) bool {
		if !target.IsCreature() || target.Controller != source.Controller {
			return false
		}
		if !youControlACreatureWithANotedName(g, source, card) {
			return false
		}
		return target.InstanceID == source.InstanceID || hasANotedName(*target, g.DraftNotedNames(source.Controller, card))
	}
}

// OtherCreaturesYouControlOfANotedType is Paliano Vanguard's "Other
// creatures you control of a type you noted for cards named `card`":
// effective creature types, so a changeling counts.
func OtherCreaturesYouControlOfANotedType(card string) func(target *game.Card, g *game.Game, source *game.Card) bool {
	return func(target *game.Card, g *game.Game, source *game.Card) bool {
		if target.InstanceID == source.InstanceID || !target.IsCreature() || target.Controller != source.Controller {
			return false
		}
		for _, t := range DraftNotedCreatureTypes(g, source.Controller, card) {
			if target.HasSubtype(t) {
				return true
			}
		}
		return false
	}
}

// KeywordsOfRemovedCreatures is Animus of Predation's "If you removed a
// creature card with <keyword> from the draft with cards named `card`,
// this creature has <keyword>", for each of `keywords`.
func KeywordsOfRemovedCreatures(card string, keywords ...string) game.StaticAbility {
	return game.StaticAbility{
		Label:     "Has each listed keyword a creature card removed from the draft with cards named " + card + " had.",
		Layer:     game.Layer6Ability,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			for _, kw := range keywords {
				if DraftRemovedCreatureHas(g, source.Controller, card, kw) {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, kw)
				}
			}
		},
	}
}
