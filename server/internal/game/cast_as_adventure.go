package game

// cast_as_adventure.go — S82 GAP11 seam S11-09 (#6479): "Each creature card
// in your hand has a {1}{G} Adventure sorcery named Fetch Herbs with 'You
// gain 2 life.'" (Starting Town NPC). ADR 0034's faces are the printing's
// own, so a GRANTED Adventure is not a face: it is the cast-as declaration
// of seam S8-25 (cast_as.go), whose object IS the other spell while it is
// cast and on the stack (CR 715.3b: "only the alternative characteristics
// of the Adventure"), with one more rule:
//
//   - CR 715.3d. A card cast as a granted Adventure is an Adventure spell
//     (castAsAdventure reads CastAsRecord.Adventure), so as it resolves it
//     is exiled instead of going to the graveyard, and its controller may
//     cast it later from exile, as the card it prints (the exile ends the
//     cast-as record, CR 400.7; the permission names face 0, the card's
//     creature). Countered or fizzled, it is an ordinary card in its
//     owner's graveyard.
//
// The Adventure's characteristics are the granting card's data
// (GrantedAdventure), and its text is a catalog row of its own under Key,
// so the spell resolves through the ordinary catalog lookup. Nothing here
// is a func reachable from Game.

// GrantedAdventure is the Adventure a CastAsGrantedAdventure permission
// gives a card: its name, mana cost and type line, and the catalog key
// whose row is its rules text and resolves it.
type GrantedAdventure struct {
	Name, ManaCost, TypeLine string
	// Key is the catalog key of the Adventure's own row (its OnResolve).
	Key string
}

// template is the card the declaration stamps: the Adventure's printed
// characteristics, its colours those of its mana cost (CR 105.2).
func (a GrantedAdventure) template() Card {
	return Card{
		Name:     a.Name,
		ManaCost: a.ManaCost,
		TypeLine: a.TypeLine,
		OracleID: a.Key,
		Colors:   ColorsInManaCost(a.ManaCost),
	}
}
