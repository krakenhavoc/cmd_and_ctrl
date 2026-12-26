package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// purpose_top_of_library.go — #8393: what a "you may play / cast … from
// the top of your library" permanent lets its controller play, on the
// card's purpose.
//
// The permission is a CastPermission on the card's def (effects
// PlayFromTopOfYourLibrary), and nothing on a card in hand said so: the
// bot priced Mystic Forge as a bare 4-mana artifact. The summary below
// is projected from the permission's own filter, never declared, in a
// small vocabulary a reader can test against a card's type line. A
// filter clause outside it sets Narrow, so a reader knows the share it
// counts is an upper bound.

// TopOfLibraryPlay is Purpose.TopOfLibraryPlay.
type TopOfLibraryPlay struct {
	// Lands: a land card on top may be played (Courser of Kruphix,
	// Future Sight).
	Lands bool
	// Spells: a spell on top may be cast.
	Spells bool
	// Types are the card types, space-separated, of which a spell must
	// have one; empty is any spell. "colorless" stands for a colourless
	// spell (Mystic Forge's "artifact spells and colorless spells") and
	// "noncreature" for a spell that is not a creature.
	Types string
	// CreatureTypes are the creature types, space-separated, of which a
	// spell must also have one (Vizier's "creature spells", Bird
	// Admirers' "Bird spells"). Empty is no such clause.
	CreatureTypes string
	// Narrow: the filter has a clause this summary does not say
	// (historic, snow, a rarity, a keyword, a chosen type), so fewer
	// cards qualify than Types and CreatureTypes admit.
	Narrow bool
}

// topOfLibraryPlayOf summarises d's standing top-of-library permissions,
// nil when it has none. A gated permission (GatedCastPermissions) is
// left out: it may not be on.
func topOfLibraryPlayOf(d *CardDef) *TopOfLibraryPlay {
	var out *TopOfLibraryPlay
	for i := range d.CastPermissions {
		perm := &d.CastPermissions[i]
		if perm.Zone != ZoneLibrary || !perm.TopOfLibraryOnly || perm.ZoneOwner != uuid.Nil {
			continue
		}
		t := topOfLibraryPlayOfFilter(perm.Filter, perm.CastOnly)
		if out == nil {
			out = &t
			continue
		}
		// Two permissions on one card: what either opens.
		if t.Spells && out.Spells && (t.Types != out.Types || t.CreatureTypes != out.CreatureTypes) {
			out.Types, out.CreatureTypes = unionWords(out.Types, t.Types), unionWords(out.CreatureTypes, t.CreatureTypes)
		} else if t.Spells && !out.Spells {
			out.Types, out.CreatureTypes = t.Types, t.CreatureTypes
		}
		out.Lands, out.Spells, out.Narrow = out.Lands || t.Lands, out.Spells || t.Spells, out.Narrow || t.Narrow
	}
	return out
}

// unionWords is the space-separated union of two word lists, where an
// empty list is "any" and absorbs the other.
func unionWords(a, b string) string {
	if a == "" || b == "" {
		return ""
	}
	ws := strings.Fields(a)
	for _, w := range strings.Fields(b) {
		if !slices.Contains(ws, w) {
			ws = append(ws, w)
		}
	}
	return strings.Join(ws, " ")
}

// topOfLibraryPlayOfFilter summarises one permission's filter. Each
// clause it reads is cleared from a copy; anything left over is Narrow.
func topOfLibraryPlayOfFilter(f PermissionFilter, castOnly bool) TopOfLibraryPlay {
	t := TopOfLibraryPlay{Lands: !castOnly, Spells: true}
	var types, subtypes []string
	rest := f
	rest.CardInZone = false
	if rest.LandsOnly {
		t.Spells, rest.LandsOnly = false, false
	}
	if rest.NonLandOnly {
		t.Lands, rest.NonLandOnly = false, false
	}
	switch {
	case rest.CreatureOnly:
		types, rest.CreatureOnly = []string{"creature"}, false
	case rest.InstantOrSorceryOnly:
		types, rest.InstantOrSorceryOnly = []string{"instant", "sorcery"}, false
	case rest.ArtifactInstantOrSorceryOnly:
		types, rest.ArtifactInstantOrSorceryOnly = []string{"artifact", "instant", "sorcery"}, false
	case rest.NoncreatureOnly:
		types, rest.NoncreatureOnly = []string{"noncreature"}, false
	case rest.ArtifactOrColorlessOnly:
		types, rest.ArtifactOrColorlessOnly = []string{"artifact", "colorless"}, false
	case rest.ColorlessOnly:
		types, rest.ColorlessOnly = []string{"colorless"}, false
	case rest.CardType != "":
		types, rest.CardType = []string{strings.ToLower(rest.CardType)}, ""
	case rest.CardTypesAny != "":
		types, rest.CardTypesAny = strings.Fields(strings.ToLower(rest.CardTypesAny)), ""
	}
	if rest.CreatureType != "" {
		subtypes, rest.CreatureType = []string{rest.CreatureType}, ""
	}
	if rest.CreatureTypesAny != ([2]string{}) {
		for _, s := range rest.CreatureTypesAny {
			if s != "" {
				subtypes = append(subtypes, s)
			}
		}
		rest.CreatureTypesAny = [2]string{}
	}
	if len(types) > 0 || len(subtypes) > 0 {
		// A typed play permission opens lands only when it names lands.
		t.Lands = t.Lands && slices.Contains(types, "land")
		types = slices.DeleteFunc(types, func(w string) bool { return w == "land" })
		t.Spells = t.Spells && (len(types) > 0 || len(subtypes) > 0)
	}
	t.Types, t.CreatureTypes = strings.Join(types, " "), strings.Join(subtypes, " ")
	t.Narrow = rest != (PermissionFilter{})
	return t
}
