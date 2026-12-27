package deck

import (
	"slices"
	"strings"
	"testing"
)

const atraxa = "Atraxa, Praetors' Voice"

// assertShape checks that a list reads as one commander and three cards.
func assertShape(t *testing.T, src string) {
	t.Helper()
	entries, err := ParseText(src)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, e := range entries {
		row := e.Name
		switch {
		case e.IsCommander:
			row += " cmdr"
		case e.IsSideboard:
			row += " side"
		case e.IsCompanion:
			row += " companion"
		}
		if e.Count != 1 {
			t.Errorf("%s: count %d, want 1", e.Name, e.Count)
		}
		got = append(got, row)
	}
	// The commander may be listed first or last.
	slices.Sort(got)
	want := atraxa + " cmdr|Counterspell|Forest|Sol Ring"
	if strings.Join(got, "|") != want {
		t.Errorf("got  %s\nwant %s\nlist:\n%s", strings.Join(got, "|"), want, src)
	}
}

// #8759: the headings and labels deck sites and people write.
func TestParseTextReadsTheHeadingsPeoplePaste(t *testing.T) {
	cards := "1 Sol Ring\n1 Counterspell\n1 Forest\n"
	for name, src := range map[string]string{
		"counts":               "Commander (1)\n1 " + atraxa + "\n\nDeck (3)\n" + cards,
		"counts after a colon": "Commander: 1\n1 " + atraxa + "\n\nDeck: 3\n" + cards,
		"slashes, no space":    "//Commander\n1 " + atraxa + "\n\n//Mainboard\n" + cards,
		"brackets":             "[Commander]\n1 " + atraxa + "\n\n[Deck]\n" + cards,
		"markdown":             "**Commander**\n1 " + atraxa + "\n\n=== Deck ===\n" + cards,
		"row beside heading":   "Commander: 1 " + atraxa + "\n\n" + cards,
		"name beside heading":  "Commander: " + atraxa + "\n\n" + cards,
		"no deck heading":      "Commander:\n1 " + atraxa + "\n\n" + cards,
		"card types":           "Commander:\n1 " + atraxa + "\n\nArtifacts (1)\n1 Sol Ring\n\nInstants\n1 Counterspell\n\nLands:\n1 Forest\n",
		"categories":           "Commander:\n1 " + atraxa + "\n\nRamp\n1 Sol Ring\n\nInteraction\n1 Counterspell\n1 Forest\n",
		"maybeboard":           "Commander:\n1 " + atraxa + "\n\nDeck:\n" + cards + "\nMaybeboard:\n1 Rhystic Study\n\nConsidering (1)\n1 Mystic Remora\n",
		"tokens":               "Commander:\n1 " + atraxa + "\n\nDeck:\n" + cards + "\nTokens:\n1 Treasure\n",
		"commander last":       cards + "\nMaybeboard:\n1 Rhystic Study\n\n1 " + atraxa + "\n",
		"marker case":          "1 " + atraxa + " *cmdr* *F*\n" + cards,
		"category labels": "1x " + atraxa + " (cmm) 341 [Commander{top}] ^Have,#37d67a^\n1x Sol Ring (cmm) 396 [Ramp]\n" +
			"1x Counterspell [Interaction,Blue]\n1x Forest [Land]\n1x Rhystic Study (jmp) 169 [Maybeboard{noDeck}{noPrice},Draw]\n1x Treasure [Tokens & Extras{noDeck}]\n",
		"tags":        "1 " + atraxa + " #!Commander\n1 Sol Ring #ramp #!best\n1 Counterspell #no\n1 Forest\n",
		"front print": "1 [CMM#341] " + atraxa + " *CMDR*\n1 [CMM] Sol Ring\n1 [cmm] Counterspell\n1 Forest\n",
	} {
		t.Run(name, func(t *testing.T) { assertShape(t, src) })
	}
}

// #8760: rows with no quantity.
func TestParseTextReadsRowsWithNoQuantity(t *testing.T) {
	bare := "Sol Ring\nCounterspell\nForest\n"
	for name, src := range map[string]string{
		"bare names":            "Commander:\n" + atraxa + "\n\nDeck:\n" + bare,
		"bare names, last":      bare + "\n" + atraxa + "\n",
		"bare commander only":   "Commander:\n" + atraxa + "\n\nDeck:\n1 Sol Ring\n1 Counterspell\n1 Forest\n",
		"bullets":               "Commander:\n- 1 " + atraxa + "\n\nDeck:\n- 1 Sol Ring\n* 1 Counterspell\n• 1 Forest\n",
		"x on its own":          "Commander:\n1 x " + atraxa + "\n\nDeck:\n1 x Sol Ring\n1 X Counterspell\n1x Forest\n",
		"hard spaces and a BOM": "\ufeffCommander:\r\n1\u00a0" + atraxa + "\r\n\r\nDeck:\r\n1\u00a0Sol Ring\r\n1 Counterspell\r\n1 Forest\r\n",
		"prose between counted rows": "Commander:\n1 " + atraxa + "\n\nMy ramp package\n1 Sol Ring\n1 Counterspell\n" +
			"these are the lands\n1 Forest\n-----\nhttps://example.com/deck\n",
	} {
		t.Run(name, func(t *testing.T) { assertShape(t, src) })
	}
}

// Two commanders split by a blank line are still two commanders, and a
// comment above the commander does not close its section.
func TestParseTextKeepsAPairOfCommanders(t *testing.T) {
	entries, err := ParseText("Commander:\n// my pair\n1 Tymna the Weaver\n\n1 Thrasios, Triton Hero\n\nDeck:\n1 Sol Ring\n1 Forest\n1 Plains\n")
	if err != nil {
		t.Fatal(err)
	}
	if n, names := countEntries(entries, func(e Entry) bool { return e.IsCommander }); n != 2 {
		t.Errorf("commanders %v, want both partners", names)
	}
}

func TestParseTextFrontPrintingNamesTheSet(t *testing.T) {
	entries, err := ParseText("1 [CMM#396] Sol Ring\n")
	if err != nil {
		t.Fatal(err)
	}
	assertEntries(t, []Entry{{Name: "Sol Ring", Count: 1, SetCode: "CMM", CollectorNo: "396"}}, entries)
}

// A link's text is not a category label: the name is kept whole.
func TestParseTextKeepsALinkInAName(t *testing.T) {
	entries, err := ParseText("1 Mystery [Card](https://evil.example)\n")
	if err != nil {
		t.Fatal(err)
	}
	assertEntries(t, []Entry{{Name: "Mystery [Card](https://evil.example)", Count: 1}}, entries)
}

// #8761: Archidekt's own flag says which categories are the deck.
func TestArchidektLeavesOutCategoriesNotInTheDeck(t *testing.T) {
	raw := `{"name":"Tokens","categories":[
		{"name":"Commander","includedInDeck":true},{"name":"Ramp","includedInDeck":true},
		{"name":"Sideboard","includedInDeck":false},
		{"name":"Tokens & Extras","includedInDeck":false},{"name":"Cuts","includedInDeck":false}],
	"cards":[
		{"quantity":1,"categories":["Commander"],"card":{"oracleCard":{"name":"The Ur-Dragon"}}},
		{"quantity":1,"categories":["Ramp","Cuts"],"card":{"oracleCard":{"name":"Sol Ring"}}},
		{"quantity":1,"categories":["Sideboard"],"card":{"oracleCard":{"name":"Duress"}}},
		{"quantity":1,"categories":["Tokens & Extras"],"card":{"oracleCard":{"name":"Treasure"}}},
		{"quantity":1,"categories":["Cuts","Ramp"],"card":{"oracleCard":{"name":"Manalith"}}},
		{"quantity":1,"categories":[],"card":{"oracleCard":{"name":"Forest"}}}]}`
	_, entries, err := ParseArchidekt([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	assertEntries(t, []Entry{
		{Name: "The Ur-Dragon", Count: 1, IsCommander: true},
		{Name: "Sol Ring", Count: 1},
		{Name: "Duress", Count: 1, IsSideboard: true},
		{Name: "Forest", Count: 1},
	}, entries)
}
