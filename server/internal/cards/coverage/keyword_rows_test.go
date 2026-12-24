package coverage

import (
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// keywordRowsOnTheBattlefield are the keyword abilities (CR 702) that do
// something on the battlefield and that the engine keeps as catalog rows
// rather than as ability tokens. A permanent that is lent one ("has all
// printed keyword abilities of", thoughtweft; "distribute the sacrificed
// creature's keyword abilities", Some Disassembly Required) must get those
// rows, so every catalogued card that prints one must mark at least one row
// with its name (game.RowKeywordsOf, keyword_abilities.go).
var keywordRowsOnTheBattlefield = map[string]bool{
	"afflict": true, "afterlife": true, "amplify": true, "aura swap": true,
	"backup": true, "battle cry": true, "bloodthirst": true, "boast": true,
	"bushido": true, "champion": true, "crew": true, "cumulative upkeep": true,
	"dethrone": true, "devour": true, "echo": true, "equip": true,
	"exhaust": true, "exploit": true, "extort": true, "fabricate": true,
	"fading": true, "firebending": true, "for mirrodin!": true, "fortify": true,
	"graft": true, "haunt": true, "hideaway": true,
	"increment": true, "job select": true, "level up": true,
	"living weapon": true, "max speed": true, "mentor": true, "mobilize": true,
	"myriad": true, "outlast": true, "power-up": true, "provoke": true,
	"ravenous": true, "reconfigure": true, "saddle": true, "soulshift": true,
	"station": true, "training": true, "transfigure": true, "tribute": true,
	"vanishing": true, "ward": true,
}

// keywordNamesOffTheBattlefield are the keyword abilities that do nothing
// on a permanent that is lent one, with the reason. A lend gives such a
// keyword by name only (a keyword part with no rows), so it needs no row.
var keywordNamesOffTheBattlefield = map[string]string{
	// CR 113.6: they function from the hand, the graveyard, exile, the
	// stack or outside the game.
	"aftermath": "stack", "awaken": "stack", "bestow": "hand/stack",
	"buyback": "stack", "cascade": "stack", "cleave": "stack",
	"companion": "outside the game", "conspire": "stack", "convoke": "stack",
	"craft": "battlefield to exile, then exile", "delve": "stack",
	"demonstrate": "stack", "disguise": "hand/stack", "dredge": "graveyard",
	"embalm": "graveyard", "emerge": "stack", "encore": "graveyard",
	"entwine": "stack", "epic": "stack", "escalate": "stack",
	"escape": "graveyard", "eternalize": "graveyard", "flashback": "graveyard",
	"forecast": "hand", "freerunning": "stack", "fuse": "hand/stack",
	"gravestorm": "stack", "harmonize": "graveyard", "hidden agenda": "command zone",
	"improvise": "stack", "jump-start": "graveyard", "mayhem": "graveyard",
	"miracle": "hand", "morph": "hand/stack", "megamorph": "hand/stack",
	"ninjutsu": "hand", "overload": "stack", "prowl": "stack",
	"recover": "graveyard", "reinforce": "hand", "replicate": "stack",
	"retrace": "graveyard", "ripple": "stack", "scavenge": "graveyard",
	"sneak": "stack", "splice": "hand", "spectacle": "stack", "spree": "stack",
	"storm": "stack", "surge": "stack", "teamwork": "stack", "tiered": "stack",
	"transmute": "hand", "undaunted": "stack", "unearth": "graveyard",
	"warp": "hand/stack", "web-slinging": "stack", "affinity": "stack",
	"offering": "stack", "mutate": "stack", "prototype": "hand/stack",
	"typecycling": "hand", "landwalk": "Scryfall's family name beside the landwalk token printed",
	// CR 607: linked to a cost paid for THIS object, which a permanent
	// lent the keyword never paid, so the lent rows can never apply.
	"bargain": "linked to its cast", "blitz": "linked to its cast",
	"casualty": "linked to its cast", "compleated": "linked to its cast",
	"dash": "linked to its cast", "evoke": "linked to its cast",
	"gift": "linked to its cast", "kicker": "linked to its cast",
	"multikicker": "linked to its cast", "offspring": "linked to its cast",
	"squad": "linked to its cast",
	// CR 702.176a: impending's battlefield abilities apply only "as long
	// as this permanent's impending cost was paid".
	"impending": "linked to its cast",
	// Linked to a designation only the object itself can have.
	"solved": "the Case's own solved designation (CR 702.169)",
	// CR 303.4d / 702.5a: enchant restricts what an Aura enchants; a
	// creature cannot be one that is attached.
	"enchant": "restricts an Aura",
	// CR 702.89a: umbra armor replaces the destruction of the permanent
	// the Aura enchants; a creature enchants nothing.
	"umbra armor": "works only on an Aura",
	// CR 702.11d: the token is read off the printed line, "hexproof
	// from <quality>".
	"hexproof from": "an ability token",
	// Deck-construction keywords (CR 702.124 partner variants): they say
	// what may be your commander, outside the game.
	"choose a background": "deck construction", "doctor's companion": "deck construction",
}

// keywordRowExceptions are catalogued cards Scryfall lists a battlefield
// keyword for that this guard does not hold, by oracle ID, with the reason.
var keywordRowExceptions = map[string]string{
	// "Max speed — You may cast this card from your graveyard.": its only
	// max speed ability works from the graveyard (CR 113.6).
	"17fae94e-558f-449a-b30c-e3c37a068b79": "Lightwheel Enhancements",
	// Registered as "Slumbering Waterways" under Omenpath to Naya's oracle
	// ID: the entry is another card's text, which a keyword mark cannot
	// fix. Its own vanishing is not in the catalog at all.
	"271264fb-965c-4fe3-baec-2217de20f8b5": "Omenpath to Naya",
}

// TestEveryPrintedKeywordAbilityIsATokenOrAMarkedRow holds the catalog to
// keyword_abilities.go's promise (S82 GAP12): a keyword ability a
// catalogued card prints that works on the battlefield is an ability
// token or has a row marked with its name, so a lend of the keyword lends
// all of it. And every keyword ability Scryfall lists is classified here,
// so a new one is decided once rather than lent silently by name.
func TestEveryPrintedKeywordAbilityIsATokenOrAMarkedRow(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("CMDCTRL_SCRYFALL_DUMP unset; the keyword marks are checked against the dump nightly")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	missing := map[string][]string{}
	unclassified := map[string][]string{}
	idx.EachOracle(func(c cards.Card, _ int) {
		id := c.OracleID.String()
		packed, ok := effects.Registry[id]
		if !ok {
			return
		}
		spec := packed.Spec()
		if reason := keywordRowExceptions[id]; reason != "" {
			return
		}
		var marks []string
		for key, d := range effects.Defs {
			if key == id || strings.HasPrefix(key, id+"#") {
				marks = append(marks, game.RowKeywordsOf(d)...)
			}
		}
		// A sticker sheet's keywords are the grants it puts on a
		// permanent (Ancestral Hot Dog Minotaur's afflict 2).
		for _, gr := range spec.Grants {
			marks = append(marks, game.RowKeywordsOf(effects.Defs[game.GrantKey(gr.Key)])...)
		}
		for _, raw := range c.Keywords {
			name := strings.ToLower(strings.TrimSpace(raw))
			if !game.IsKeywordAbilityName(name) {
				continue
			}
			if _, ok := game.CanonicalKeywords(raw); ok || isTokenFamily(name) || slices.Contains(spec.PrintedKeywords, name) {
				continue
			}
			switch {
			case keywordRowsOnTheBattlefield[name]:
				if !slices.Contains(marks, name) {
					missing[name] = append(missing[name], c.Name+" ("+id+")")
				}
			case keywordNamesOffTheBattlefield[name] != "":
			case strings.HasSuffix(name, "cycling"):
				// Typecycling (CR 702.29e) works from the hand.
			default:
				unclassified[name] = append(unclassified[name], c.Name)
			}
		}
	})
	report := func(what string, m map[string][]string) {
		names := make([]string, 0, len(m))
		for n := range m {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			sort.Strings(m[n])
			t.Errorf("%s %q (%d): %s", what, n, len(m[n]), strings.Join(m[n], "; "))
		}
	}
	report("no row marked", missing)
	report("keyword ability not classified in keyword_rows_test.go", unclassified)
}

// isTokenFamily reports whether a keyword's name is the family of an
// engine token that carries a parameter Scryfall's list leaves out
// (protection, toxic, annihilator, ...): the token is the ability.
func isTokenFamily(name string) bool {
	for _, k := range game.CanonicalKeywordTable() {
		if k == name {
			return true
		}
	}
	return false
}
