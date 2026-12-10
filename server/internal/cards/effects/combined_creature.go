package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// combined_creature.go — seam S8-18 (#6479): "put two target creature cards
// from graveyards onto the battlefield combined into one creature under
// your control" (Monster Mash-Up; Grusilda, Monster Masher's activated
// ability). The combine is game.CombineFromGraveyardsToBattlefieldForEffect
// (game/combined.go).

// TargetTwoCreatureCardsFromGraveyards is "two target creature cards from
// graveyards": exactly two, from any graveyard.
func TargetTwoCreatureCardsFromGraveyards() *game.TargetSpec {
	t := TargetCardInGraveyard("two target creature cards from graveyards", Creature())
	t.Min, t.Max = 2, 2
	return t
}

// CombineTwoTargetCreatureCards puts the stack item's two target creature
// cards onto the battlefield combined into one creature under its
// controller's control. When one target has become illegal, the spell
// does as much as it can (CR 608.2b): the legal card enters alone, under
// the same control.
func CombineTwoTargetCreatureCards(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ids := LegalTargetCardIDs(ctx)
	switch len(ids) {
	case 0:
		return nil
	case 1:
		return ReturnFromGraveyardTogether{Targets: ids, Controller: item.Controller}.Apply(ctx)
	}
	return g.CombineFromGraveyardsToBattlefieldForEffect(item.Controller, ids)
}

// IsCombinedCreature is "combined creatures": a creature made of several
// cards combined into one (S8-18) or a host an augment card was combined
// with (S7-09).
func IsCombinedCreature(c *game.Card) bool {
	return c != nil && c.IsCreature() && game.IsCombinedPtr(c)
}

// EntersAsCopyOfXDifferentCreatures is "You may have <name> enter as a copy
// of X different creatures on the battlefield" (It Came from Planet Glurg,
// S8-18): X picks among the creatures on the battlefield, X being the
// entering spell's X, and the copiable values are theirs combined (total
// power and toughness, combined mana costs, every text box and name).
func EntersAsCopyOfXDifferentCreatures(name string) game.ReplacementEffect {
	r := EntersAsCopyOf(name, AnyCreatureOnBattlefield, nil)
	r.RowLabel = "May enter as a copy of X different creatures."
	r.PromptQuestion = name + " — enter as a copy of X different creatures: choose one"
	r.CopySelector.CopyOfX = true
	return r
}
