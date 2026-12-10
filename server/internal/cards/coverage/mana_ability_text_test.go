package coverage

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// knownManaAbilityDisagreements are the catalogued cards where the
// printed-text classifier (game.ManaAbilityInText, CR 605.1a/b) and the
// catalog's own declarations (a ManaAbilities row or a ManaTriggers row)
// disagree, each with the reason. The classifier is the source of truth
// for "a card with a mana ability" (#3943); this list is where it was
// checked against the catalog, card by card. A row that stops applying
// fails TestManaAbilityTextAgreesWithTheCatalog until it is deleted.
var knownManaAbilityDisagreements = map[string]string{
	// The classifier is right, the fixture can't show it: Dryad Arbor's
	// {T}: Add {G} is its Forest type's (CR 305.6), read off the type
	// line, which the fixture does not carry, and its reminder text is
	// not the bare "({T}: Add {G}.)" intrinsicTypeLine recognises.
	"Dryad Arbor": "a basic land type's intrinsic ability; the fixture has no type line",
	// Built Bear's "2 points → {T}: Add one mana of any color." is a Legacy
	// option: the seated card has it, as a granted bundle, only when its deck
	// circled it (deck/deck_choices_seat.go, S82 GAP10 seam S10-01).
	"Built Bear": "a deck-building option, granted as a bundle when circled; the card itself declares none",
	// Ice Cauldron's "{T}, Remove a charge counter from this artifact: Add
	// this artifact's last noted type and amount of mana." adds mana and has
	// no target, so it is a mana ability (CR 605.1a); the classifier does not
	// read "last noted type and amount of mana" as an amount of mana.
	"Ice Cauldron": "adds this artifact's last noted type and amount of mana, which the classifier does not read as mana",
	// Rainbow Dash's "Sonic Rainboom — {T}: If you're at least 100% cool,
	// add {W}{U}{B}{R}{G}, draw a card, and reset your coolness." has no
	// target and could add mana, so it is a mana ability (CR 605.1a); the
	// classifier does not read an "add" behind a leading "If ..." clause
	// (S82 #5458).
	"Rainbow Dash": "a conditional \"If you're at least 100% cool, add ...\" the classifier does not read as adding mana",
	// Selesnya Loft Gardens' "Whenever chaos ensues, until end of turn,
	// whenever you tap a land for mana, add one mana of any type that land
	// produced" is a triggered ability that CREATES a triggered mana ability
	// for the turn (CR 605.1b), as Bubbling Muck's spell does: the catalog
	// schedules it as a DelayedTrigger mana record when chaos ensues, so the
	// plane has no ManaTriggers row of its own (S82 gap7 f003, #6479).
	"Selesnya Loft Gardens": "its chaos ability creates a triggered mana ability for the turn; the plane itself has none",
	// Gem Bazaar's "{T}: Add to your mana pool one mana of the color last
	// chosen. Then choose a random color." adds mana and has no target, so it
	// is a mana ability (CR 605.1a); the classifier does not read the old
	// "add to your mana pool one mana of the color last chosen" wording (S82
	// gap7 f090, #6479).
	"Gem Bazaar": "the pre-Oracle wording \"Add to your mana pool one mana of the color last chosen\", which the classifier does not read as mana",
}

// intrinsicReminderRE is the reminder text Scryfall prints on a land
// whose mana comes from its basic land types: "({T}: Add {U} or {B}.)",
// "({T}: Add {G}, {W}, or {U}.)".
var intrinsicReminderRE = regexp.MustCompile(`(?m)^\(\{T\}: Add ((\{[WUBRG]\})(, or |, | or )?)+\.\)$`)

// intrinsicTypeLine recovers a land's basic land types from that
// reminder text, because the fixture records text and no type line, and
// ManaAbilityInText reads CR 305.6's intrinsic ability off the type line,
// as the importer gives it. "" when the text has no such reminder.
func intrinsicTypeLine(text string) string {
	m := intrinsicReminderRE.FindString(text)
	if m == "" {
		return ""
	}
	types := map[string]string{"W": "Plains", "U": "Island", "B": "Swamp", "R": "Mountain", "G": "Forest"}
	var subtypes []string
	for _, sym := range regexp.MustCompile(`\{([WUBRG])\}`).FindAllStringSubmatch(m, -1) {
		subtypes = append(subtypes, types[sym[1]])
	}
	return "Land — " + strings.Join(subtypes, " ")
}

// levelBandManaAbility: a leveler grants itself a mana ability in one of
// its level bands (Joraga Treespeaker's LEVEL 1-4 "{T}: Add {G}{G}."),
// a printed line of the card's own that it registers as a bundle behind
// the band's level check rather than a ManaAbilities row (#6032).
func levelBandManaAbility(spec effects.Spec) bool {
	for _, g := range LevelBandGrants(spec) {
		if len(g.Mana) > 0 {
			return true
		}
	}
	return false
}

// TestManaAbilityTextAgreesWithTheCatalog checks the printed-text
// classifier against every catalogued face. The catalog declares a mana
// ability where it runs one (a ManaAbilities row, a ManaTriggers row) and
// nowhere else, so for a catalogued card the two should agree; where they
// don't, one of them is wrong and the row in knownManaAbilityDisagreements
// says which.
func TestManaAbilityTextAgreesWithTheCatalog(t *testing.T) {
	fx := loadOracleFixture(t)
	live := map[string]bool{}
	checked, yes := 0, 0
	for _, spec := range effects.All() {
		base, face := BaseOracleID(spec.OracleID)
		card, ok := fx[base]
		if !ok {
			continue
		}
		faces := card.AllFaces()
		if face >= len(faces) {
			continue
		}
		text := faces[face].Text
		if spec.StickerSheet != nil {
			// A sticker sheet's mana ability is the ability sticker's
			// grant bundle (CR 123.7), given to the object the sticker
			// goes on; the sheet card is not a permanent and has none of
			// its own (#4307).
			var kept []string
			for _, line := range strings.Split(text, "\n") {
				if !strings.HasPrefix(line, "{TK}") {
					kept = append(kept, line)
				}
			}
			text = strings.Join(kept, "\n")
		}
		// The engine's view: the catalog's rows, plus the intrinsic
		// ability a basic land type gives a land (CR 305.6), which the
		// engine derives from the subtypes rather than the catalog.
		typeLine := intrinsicTypeLine(text)
		catalog := len(spec.ManaAbilities) > 0 || len(spec.ManaTriggers) > 0 || typeLine != "" ||
			levelBandManaAbility(spec)
		printed := game.ManaAbilityInText(typeLine, text)
		checked++
		if printed {
			yes++
		}
		if printed == catalog {
			continue
		}
		live[spec.Name] = true
		if _, ok := knownManaAbilityDisagreements[spec.Name]; ok {
			continue
		}
		t.Errorf("%s (%s): the printed text says mana ability = %v, the catalog declares %v\n\n%s\n\n"+
			"Read the card against CR 605.1a/b. Fix whichever is wrong, or pin it in\n"+
			"knownManaAbilityDisagreements with the reason.", spec.Name, spec.OracleID, printed, catalog, text)
	}
	var stale []string
	for name := range knownManaAbilityDisagreements {
		if !live[name] {
			stale = append(stale, name)
		}
	}
	sort.Strings(stale)
	for _, name := range stale {
		t.Errorf("knownManaAbilityDisagreements pins %q, which no longer disagrees; delete the row", name)
	}
	// Not vacuous: the catalog runs hundreds of mana abilities.
	if checked < 1000 || yes < 200 {
		t.Fatalf("the check compared almost nothing: %d faces, %d with a mana ability", checked, yes)
	}
	t.Logf("%d catalogued faces, %d with a printed mana ability, %d pinned", checked, yes, len(knownManaAbilityDisagreements))
}

// TestLevelBandManaAbilityIsTheCardsOwn: a band's self-granted mana
// bundle counts as the leveler's mana ability, and nothing else in a
// band does. A mana bundle granted only to other permanents, or a
// self-granted bundle with no mana ability in it, leaves the catalog
// declaring none, so a leveler whose printed band mana ability is
// registered as something else still disagrees with its text (#6032).
func TestLevelBandManaAbilityIsTheCardsOwn(t *testing.T) {
	mana := effects.TapForManaGrant("test/gg", "{G}{G}", "Add {G}{G}", "{T}: Add {G}{G}.")
	draw := effects.AbilityGrant{Key: "test/draw", Activated: []effects.ActivatedAbility{{Label: "{T}: Draw a card."}}}
	elves := effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Elf"}, YoursOnly: true}, "test/gg")
	elves.Label = `Elves you control have "{T}: Add {G}{G}."`
	selfGrant := func(key string) game.StaticAbility {
		return effects.Labelled(effects.GrantAbilities(effects.SelfOnly, key), "This creature has an ability.")
	}
	band := func(key string) effects.LevelBand {
		return effects.LevelBand{From: 1, To: 4, Power: 1, Toughness: 2, Statics: []game.StaticAbility{selfGrant(key)}}
	}
	for _, c := range []struct {
		name string
		spec effects.Spec
		want bool
	}{
		{"self-granted mana bundle", effects.Spec{Grants: []effects.AbilityGrant{mana}, Static: effects.LevelBands(band("test/gg"))}, true},
		{"self-granted bundle without mana", effects.Spec{Grants: []effects.AbilityGrant{draw}, Static: effects.LevelBands(band("test/draw"))}, false},
		{"mana bundle granted only to Elves", effects.Spec{Grants: []effects.AbilityGrant{mana}, Static: effects.LevelBands(
			effects.LevelBand{From: 5, Power: 1, Toughness: 4, Statics: []game.StaticAbility{elves}})}, false},
		{"mana bundle granted to itself outside a level band", effects.Spec{Grants: []effects.AbilityGrant{mana}, Static: []game.StaticAbility{selfGrant("test/gg")}}, false},
	} {
		if got := levelBandManaAbility(c.spec); got != c.want {
			t.Errorf("%s: levelBandManaAbility = %v, want %v", c.name, got, c.want)
		}
	}

	// Joraga Treespeaker, as registered, grants its LEVEL 1-4 mana
	// ability to itself.
	tree, ok := effects.Lookup("a011aefe-5853-4435-b686-179e931ba897")
	if !ok {
		t.Fatal("Joraga Treespeaker is not registered")
	}
	if !levelBandManaAbility(tree) {
		t.Fatal("Joraga Treespeaker's band mana ability is not counted as its own")
	}
}
