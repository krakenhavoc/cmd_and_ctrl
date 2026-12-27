package deck

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam S9-07 (#6479): deck-building choices on a deck row, and the deck
// rules that judge a card by its printing.

const (
	spiresText  = "As you create your deck, circle two of the colors below.\nThis land enters tapped.\n{T}: Add one mana of either of the circled colors."
	shoresText  = "When building your deck, choose white, blue, black, red, or green (Circle it to indicate your selection.)\n{T}: Add one mana of the chosen color.\n{1}, {T}: Add 1 mana of any color."
	roverText   = "Before the game beings, choose a Strixhaven college and a Lorwyn creature type (Elemental, Elf, Faerie, Giant, Goblin, Kithkin, Merfolk, or Treefolk.)\nThis card has the color identity of the college chosen this way."
	histText    = "Before the game begins, if The Generational Historian is your commander, choose a year. Your deck can contain only cards released in that year."
	mysteryText = "Rulebreaker companion — A deck with this commander or companion can have ONLY cards from any Mystery Booster set and playtest cards of any color identity, as well as any basic land cards."
)

func choiceIndex(cs ...cards.Card) *cards.Index {
	idx := cards.NewIndex()
	for _, c := range cs {
		if c.OracleID == uuid.Nil {
			c.OracleID = uuid.New()
		}
		idx.Put(c)
	}
	return idx
}

func TestDeckChoiceMarkerParsesAndRoundTrips(t *testing.T) {
	spires := withText(basicLegal("Cryptic Spires", "Land"), spiresText)
	spires.OracleID = uuid.New()
	idx := choiceIndex(spires, basicLegal("Wastes", "Basic Land"))
	entries, err := ParseText("1 Cryptic Spires {choice: blue, w}\n1 Wastes\n")
	if err != nil {
		t.Fatal(err)
	}
	if !entries[0].HasChoice || entries[0].Choice != "blue, w" || entries[0].Name != "Cryptic Spires" {
		t.Fatalf("entry %+v", entries[0])
	}
	list, err := Resolve(idx, "", entries)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.DeckChoiceOf(list.Mainboard[0]); !slices.Equal(got, []string{"W", "U"}) {
		t.Fatalf("normalised choice %v, want [W U]", got)
	}
	if !strings.Contains(list.Text(), "1 Cryptic Spires {choice: W, U}\n") {
		t.Errorf("Text() lost the choice:\n%s", list.Text())
	}
	for _, gc := range list.ToGameCards() {
		want := []string(nil)
		if gc.Name == "Cryptic Spires" {
			want = []string{"W", "U"}
		}
		if !slices.Equal(gc.DeckChoices, want) {
			t.Errorf("%s DeckChoices %v, want %v", gc.Name, gc.DeckChoices, want)
		}
	}
	if v := deckChoiceViolations(list); len(v) != 0 {
		t.Errorf("violations %v", v)
	}
}

func TestDeckChoiceMarkerAfterAPrinting(t *testing.T) {
	e, _, ok, err := parseLine("1 Unknown Event Shores (UNK) 99 {choice: Green}", sectionMain)
	if err != nil || !ok {
		t.Fatal(err)
	}
	if e.Name != "Unknown Event Shores" || e.SetCode != "UNK" || e.CollectorNo != "99" || e.Choice != "Green" {
		t.Errorf("entry %+v", e)
	}
}

// A row can carry both S8-39's foil mark and a deck-building choice:
// ParseText reads both, in either order, and Text writes them back.
func TestDeckChoiceMarkerBesideAFoilMark(t *testing.T) {
	spires := withText(basicLegal("Cryptic Spires", "Land"), spiresText)
	spires.OracleID = uuid.New()
	idx := choiceIndex(spires)
	for _, line := range []string{"1 Cryptic Spires *F* {choice: W, U}", "1 Cryptic Spires {choice: W, U} *F*"} {
		entries, err := ParseText(line + "\n")
		if err != nil {
			t.Fatal(err)
		}
		e := entries[0]
		if e.Name != "Cryptic Spires" || !e.Foil || !e.HasChoice || e.Choice != "W, U" {
			t.Fatalf("%q: entry %+v", line, e)
		}
		list, err := Resolve(idx, "", entries)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(list.Text(), "1 Cryptic Spires *F* {choice: W, U}\n") {
			t.Errorf("%q: Text() lost the foil mark or the choice:\n%s", line, list.Text())
		}
	}
}

func TestDeckChoiceRefusals(t *testing.T) {
	spires := withText(basicLegal("Cryptic Spires", "Land"), spiresText)
	shores := withText(basicLegal("Unknown Event Shores", "Land"), shoresText)
	bolt := basicLegal("Lightning Bolt", "Instant", "R")
	idx := choiceIndex(spires, shores, bolt)
	for _, tc := range []struct{ text, card string }{
		{"1 Cryptic Spires\n", "Cryptic Spires"},                         // missing
		{"1 Cryptic Spires {choice: W}\n", "Cryptic Spires"},             // one colour, not two
		{"1 Cryptic Spires {choice: W, W}\n", "Cryptic Spires"},          // the same colour twice
		{"1 Unknown Event Shores {choice: C}\n", "Unknown Event Shores"}, // colourless is not a colour
		{"1 Lightning Bolt {choice: R}\n", "Lightning Bolt"},             // asks for none
	} {
		entries, err := ParseText(tc.text)
		if err != nil {
			t.Fatal(err)
		}
		list, err := Resolve(idx, "", entries)
		if err != nil {
			t.Fatal(err)
		}
		vs := deckChoiceViolations(list)
		if len(vs) != 1 || vs[0].Code != CodeDeckChoice || vs[0].Card != tc.card {
			t.Errorf("%q: violations %+v", tc.text, vs)
		}
		for _, gc := range list.ToGameCards() {
			if len(gc.DeckChoices) != 0 {
				t.Errorf("%q: a refused choice reached the game: %v", tc.text, gc.DeckChoices)
			}
		}
	}
}

func TestRoverTakesItsCollegesIdentity(t *testing.T) {
	rover := withText(basicLegal("The Strixhaven-Lorwyn Rover", "Legendary Artifact Creature — Construct"), roverText)
	red := basicLegal("Red Card", "Instant", "R")
	green := basicLegal("Green Card", "Instant", "G")
	idx := choiceIndex(rover, red, green, basicLegal("Wastes", "Basic Land"))
	var b strings.Builder
	b.WriteString("Commander:\n1 The Strixhaven-Lorwyn Rover {choice: kithkin, lorehold}\nDeck:\n1 Red Card\n1 Green Card\n97 Wastes\n")
	entries, err := ParseText(b.String())
	if err != nil {
		t.Fatal(err)
	}
	list, err := Resolve(idx, "", entries)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.DeckChoiceOf(list.Commanders[0]); !slices.Equal(got, []string{"Lorehold", "Kithkin"}) {
		t.Fatalf("choice %v", got)
	}
	names := violationNames(Validate(list, game.FormatCommander))
	if !slices.Equal(names, []string{"Green Card"}) {
		t.Errorf("identity violations %v, want only the green card (Lorehold is R/W)", names)
	}
	if gc := list.ToGameCards()[0]; !slices.Equal(gc.ColorIdentity, []string{"W", "R"}) {
		t.Errorf("seated identity %v", gc.ColorIdentity)
	}
}

func TestHistorianYearJudgesEachPrinting(t *testing.T) {
	hist := withText(basicLegal("The Generational Historian", "Legendary Creature — Human Druid", "W", "U", "B", "R", "G"), histText)
	hist.ReleasedAt = "1997-04-01"
	list := s814Deck(hist)
	for i := range list.Mainboard {
		list.Mainboard[i].ReleasedAt = "1997-10-13"
	}
	old := basicLegal("Old Card", "Instant", "U")
	old.ReleasedAt = "1998-01-01"
	list.Mainboard[0] = old
	list.Choices = map[string][]string{deckChoiceKey(hist): {"1997"}}
	vs := choiceRestrictionViolations(list)
	if len(vs) != 1 || vs[0].Card != "Old Card" {
		t.Errorf("violations %+v, want the 1998 card only", vs)
	}
	// A missing year is refused, and nothing is judged by year.
	list.Choices = nil
	if vs := deckChoiceViolations(list); len(vs) != 1 || vs[0].Card != "The Generational Historian" {
		t.Errorf("missing year: %+v", vs)
	}
	if vs := choiceRestrictionViolations(list); len(vs) != 0 {
		t.Errorf("no year, yet judged: %+v", vs)
	}
}

func TestMysteryBoosterDeckByPrinting(t *testing.T) {
	mb := withText(basicLegal("The Mystery Booster", "Legendary Artifact Creature — Booster"), mysteryText)
	mb.OracleID = uuid.MustParse(theMysteryBoosterOracleID)
	mbCard := basicLegal("Booster Bolt", "Instant", "R")
	mbCard.SetName = "Mystery Booster 2"
	playtest := basicLegal("Playtest Thing", "Creature — Thing", "G")
	playtest.PromoTypes = []string{"playtest"}
	plain := basicLegal("Plain Card", "Instant")
	plain.SetName = "Alpha"
	list := s814Deck(mb, mbCard, playtest, plain)
	vs := choiceRestrictionViolations(list)
	if len(vs) != 1 || vs[0].Card != "Plain Card" {
		t.Errorf("violations %+v, want only the card from no Mystery Booster set", vs)
	}
	if names := violationNames(Validate(list, game.FormatCommander)); len(names) != 0 {
		t.Errorf("colour identity violations %v: the admitted cards are of any identity", names)
	}
	// As a companion: the same rule, read as its condition.
	// The commander is one of the deck's cards, so it is held to the rule
	// too: a playtest commander passes.
	plainCmd := basicLegal("Playtest Commander", "Legendary Creature — Human", "R", "G")
	plainCmd.PromoTypes = []string{"playtest"}
	list = s814Deck(plainCmd, mbCard, playtest, plain)
	list.Companion = &mb
	var met []string
	if ve, ok := Validate(list, game.FormatCommander).(*ValidationError); ok {
		for _, v := range ve.Violations {
			if v.Code == CodeCompanionConditionNotMet {
				met = append(met, v.Card)
			}
		}
	}
	if !slices.Equal(met, []string{"Plain Card"}) {
		t.Errorf("companion condition offenders %v, want the plain card", met)
	}
}

// The Historian chooses a year only as the commander: in the 99 it needs
// none, and a choice written there is refused.
func TestHistorianChoosesOnlyAsCommander(t *testing.T) {
	hist := withText(basicLegal("The Generational Historian", "Legendary Creature — Human Druid", "G"), histText)
	hist.OracleID = uuid.New()
	list := s814Deck(basicLegal("Some Commander", "Legendary Creature — Elf", "G"), hist)
	if vs := deckChoiceViolations(list); len(vs) != 0 {
		t.Errorf("a Historian in the 99 with no year: %+v", vs)
	}
	list.Choices = map[string][]string{deckChoiceKey(hist): {"1997"}}
	if vs := deckChoiceViolations(list); len(vs) != 1 || vs[0].Code != CodeDeckChoice {
		t.Errorf("a Historian in the 99 with a year: %+v", vs)
	}
}

const architectText = "If The Wondrous Architect is your commander, your deck may have any number of cards named Urza's Mine, Urza's Power Plant, and Urza's Tower. For each one that isn't in your deck, you may choose a basic land card to become that card before the game begins. (For example, each Mountain in your deck is an Urza's Mine and each Forest is an Urza's Tower.)"

// The Wondrous Architect: any number of Urza lands, and a basic land card
// chosen for a missing one is seated as it.
func TestWondrousArchitectTurnsBasicsIntoUrzaLands(t *testing.T) {
	arch := withText(basicLegal("The Wondrous Architect", "Legendary Artifact Creature — Construct"), architectText)
	mine := basicLegal("Urza's Mine", "Land — Urza's Mine")
	tower := basicLegal("Urza's Tower", "Land — Urza's Tower")
	plant := basicLegal("Urza's Power Plant", "Land — Urza's Power-Plant")
	idx := choiceIndex(arch, mine, tower, plant, basicLegal("Mountain", "Basic Land — Mountain"), basicLegal("Forest", "Basic Land — Forest"), basicLegal("Wastes", "Basic Land"))
	text := "Commander:\n1 The Wondrous Architect {choice: Mountain=urza's mine, Forest=Urza's Tower}\nDeck:\n10 Urza's Power Plant\n20 Mountain\n20 Forest\n49 Wastes\n"
	entries, err := ParseText(text)
	if err != nil {
		t.Fatal(err)
	}
	list, err := Resolve(idx, "", entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(list, game.FormatCommander); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	count := map[string]int{}
	for _, gc := range list.ToGameCards() {
		count[gc.Name]++
	}
	if count["Urza's Mine"] != 20 || count["Urza's Tower"] != 20 || count["Urza's Power Plant"] != 10 || count["Mountain"] != 0 || count["Forest"] != 0 || count["Wastes"] != 49 {
		t.Errorf("seated %v", count)
	}
	if !strings.Contains(list.Text(), "{choice: Mountain=Urza's Mine, Forest=Urza's Tower}") {
		t.Errorf("Text() lost the choice:\n%s", list.Text())
	}

	// A basic may not become an Urza land the deck already holds, and a
	// nonbasic may not become one at all.
	for _, bad := range []string{
		"Commander:\n1 The Wondrous Architect {choice: Mountain=Urza's Power Plant}\nDeck:\n10 Urza's Power Plant\n89 Mountain\n",
		"Commander:\n1 The Wondrous Architect {choice: Urza's Tower=Urza's Mine}\nDeck:\n99 Wastes\n",
		"Commander:\n1 The Wondrous Architect {choice: Mountain=Sol Ring}\nDeck:\n99 Mountain\n",
	} {
		entries, _ := ParseText(bad)
		list, err := Resolve(idx, "", entries)
		if err != nil {
			t.Fatal(err)
		}
		if vs := deckChoiceViolations(list); len(vs) != 1 || vs[0].Code != CodeDeckChoice {
			t.Errorf("%q: violations %+v", bad, vs)
		}
	}
	// "you may": no choice is legal, and the basics stay basics.
	entries, _ = ParseText("Commander:\n1 The Wondrous Architect\nDeck:\n99 Mountain\n")
	list, _ = Resolve(idx, "", entries)
	if vs := deckChoiceViolations(list); len(vs) != 0 {
		t.Errorf("no choice: %+v", vs)
	}
}

const awokenText = "During deck construction, name a Nephilim card originally printed in Guildpact. Awoken Nephilim has that card's color identity and is a copy of that card in all zones except it's also Legendary."

// Awoken Nephilim is seated as the Nephilim it names, Legendary, with that
// card's colour identity for the deck checker.
func TestAwokenNephilimIsACopyOfTheNamedNephilim(t *testing.T) {
	awoken := withText(basicLegal("Awoken Nephilim", "Legendary Creature — Nephilim"), awokenText)
	glint := basicLegal("Glint-Eye Nephilim", "Creature — Nephilim", "U", "B", "R")
	glint.OracleID = uuid.New()
	glint.Power, glint.Toughness, glint.ManaCost = "2", "2", "{U}{B}{R}"
	idx := choiceIndex(awoken, glint, basicLegal("Wastes", "Basic Land"), basicLegal("Blue Card", "Instant", "U"))
	entries, err := ParseText("Commander:\n1 Awoken Nephilim {choice: glint-eye nephilim}\nDeck:\n1 Blue Card\n98 Wastes\n")
	if err != nil {
		t.Fatal(err)
	}
	list, err := Resolve(idx, "", entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(list, game.FormatCommander); err != nil {
		t.Fatalf("Validate (a blue card under a Grixis identity): %v", err)
	}
	cmd := list.ToGameCards()[0]
	if cmd.Name != "Glint-Eye Nephilim" || cmd.OracleID != glint.OracleID.String() || !cmd.IsCommander ||
		!strings.HasPrefix(cmd.TypeLine, "Legendary Creature") || cmd.Power != 2 || cmd.ManaCost != "{U}{B}{R}" {
		t.Errorf("seated %+v", cmd)
	}
	if cmd.ScryfallID != list.Commanders[0].ID.String() {
		t.Error("the seated copy lost Awoken Nephilim's own picture")
	}
	// A card that is no Guildpact Nephilim is refused; so is no choice.
	for _, bad := range []string{"1 Awoken Nephilim {choice: Wastes}\n", "1 Awoken Nephilim\n"} {
		entries, _ := ParseText(bad)
		list, _ := Resolve(idx, "", entries)
		if vs := deckChoiceViolations(list); len(vs) != 1 {
			t.Errorf("%q: %+v", bad, vs)
		}
	}
}
