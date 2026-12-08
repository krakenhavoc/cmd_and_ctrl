package deck

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP10 seam S10-11 (#6479): the tokens a card can create, from
// Scryfall's all_parts, and The Waffle Restaurant's deck rule.

const waffleText = "The Waffle Restaurant can be your commander. If it is, your deck can contain any basic land cards and cards of any color identity that can create Food tokens.\n{T}: Add {C}.\n{3}, {T}: Target opponent gains control of any number of Foods you control. You draw that many cards and create that many Treasure tokens."

// waffleCommander is the record as Scryfall ships it: all five colours in
// its colour identity though it prints no coloured mana symbol.
func waffleCommander() cards.Card {
	return withText(basicLegal("The Waffle Restaurant", "Legendary Land", "W", "U", "B", "R", "G"), waffleText)
}

func TestWaffleRestaurantDeckRule(t *testing.T) {
	waffle := waffleCommander()
	goose := withText(basicLegal("Green Goose", "Creature — Bird", "G"), "Flying\nWhen this creature enters, create a Food token.")
	linked := basicLegal("Linked Hobbit", "Legendary Creature — Halfling", "G", "W")
	linked.OracleText = "If one or more tokens would be created under your control, those tokens plus an additional Food token are created instead."
	linked.TokenParts = []cards.RelatedCard{{ID: uuid.New(), Component: "token", Name: "Food"}}
	ok := []cards.Card{
		goose, linked,
		basicLegal("Forest", "Basic Land — Forest", "G"),
		basicLegal("Plains", "Basic Land — Plains", "W"),
		basicLegal("Sol Gadget", "Artifact"),
	}
	if err := Validate(s814Deck(waffle, ok...), game.FormatCommander); err != nil {
		t.Fatalf("Food makers, basics and a colourless card under The Waffle Restaurant: %v", err)
	}
	bad := append(slices.Clone(ok),
		basicLegal("Red Bear", "Creature — Bear", "R"),
		withText(basicLegal("Treasure Maker", "Sorcery", "R"), "Create a Treasure token."),
		basicLegal("Taiga", "Land — Mountain Forest", "R", "G"),
	)
	names := violationNames(Validate(s814Deck(waffle, bad...), game.FormatCommander))
	if !slices.Equal(names, []string{"Red Bear", "Treasure Maker", "Taiga"}) {
		t.Errorf("violations %v, want the bear, the Treasure maker and the nonbasic land", names)
	}
}

// In the game its colour identity is the colourless one CR 903.4 gives it.
func TestWaffleRestaurantGameCardIsColourlessIdentity(t *testing.T) {
	if got := toGameCard(waffleCommander(), true).ColorIdentity; len(got) != 0 {
		t.Errorf("colour identity %v, want none", got)
	}
	// Any other commander keeps its record's identity.
	other := basicLegal("Other", "Legendary Creature — Bear", "G")
	if got := toGameCard(other, true).ColorIdentity; !slices.Equal(got, []string{"G"}) {
		t.Errorf("another commander's identity %v, want [G]", got)
	}
}

func TestCanCreateFoodTokens(t *testing.T) {
	for _, tc := range []struct {
		text  string
		parts []string
		want  bool
	}{
		{"When this creature enters, create a Food token.", nil, true},
		{"Create two Food tokens.", nil, true},
		{"Whenever you sacrifice a Food, draw a card.", nil, false},
		{"Create a Treasure token.", nil, false},
		{"Those tokens plus an additional Food token are created instead.", []string{"Food"}, true},
		{"Create a Clue token.", []string{"Clue"}, false},
	} {
		c := cards.Card{Name: "X", OracleText: tc.text}
		for _, p := range tc.parts {
			c.TokenParts = append(c.TokenParts, cards.RelatedCard{ID: uuid.New(), Component: "token", Name: p})
		}
		if got := CanCreateFoodTokens(c); got != tc.want {
			t.Errorf("%q parts %v: %v, want %v", tc.text, tc.parts, got, tc.want)
		}
		if got := OracleFactsOfCard(c, -1).CreatesFood; got != tc.want {
			t.Errorf("%q parts %v: CreatesFood %v, want %v", tc.text, tc.parts, got, tc.want)
		}
	}
}

// The index keeps all_parts' tokens per oracle ID, joined over printings;
// the collection resolves them to printed tokens, a copy marked.
func TestTokenPartsResolveToPrintedTokens(t *testing.T) {
	idx := cards.NewIndex()
	soldier := cards.Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Soldier", Layout: "token", TypeLine: "Token Creature — Soldier",
		Power: "1", Toughness: "1", Colors: []string{"W"}, Lang: "en"}
	embalmed := cards.Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Raise the Banner", Layout: "token", TypeLine: "Token Creature — Zombie Human",
		Power: "2", Toughness: "2", Lang: "en"}
	idx.Put(soldier)
	idx.Put(embalmed)
	maker := cards.Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Raise the Banner", TypeLine: "Creature — Human", Layout: "normal",
		OracleText: "When this creature enters, create a 1/1 white Soldier creature token.\nEmbalm {3}", Lang: "en",
		AllParts: []cards.RelatedCard{
			{ID: soldier.ID, Component: "token", Name: "Soldier"},
			{ID: embalmed.ID, Component: "token", Name: "Raise the Banner"},
			{ID: uuid.New(), Component: "combo_piece", Name: "Raise the Banner"},
		}}
	idx.Put(maker)
	got, ok := idx.Get(maker.ID)
	if !ok || len(got.AllParts) != 0 || len(got.TokenParts) != 2 {
		t.Fatalf("index record: all parts %v, token parts %v", got.AllParts, got.TokenParts)
	}
	col := NewCollection(idx)
	f, ok := col.OracleFacts(maker.OracleID.String(), -1)
	if !ok || len(f.Tokens) != 2 {
		t.Fatalf("facts tokens %+v", f.Tokens)
	}
	if f.Tokens[0].Name != "Soldier" || f.Tokens[0].IsCopyToken() || f.Tokens[0].Power != "1" {
		t.Errorf("first token %+v, want the 1/1 Soldier, no copy", f.Tokens[0])
	}
	if !f.Tokens[1].IsCopyToken() {
		t.Errorf("the token named for the card is a copy: %+v", f.Tokens[1])
	}
	pf, ok := col.TokenPrintingFacts(soldier.ID.String())
	if !ok || pf.CapitalLetters != 0 {
		t.Errorf("the Soldier printing's facts: %v %+v", ok, pf)
	}
}

// A double-faced token printing whose faces do not transform is two printed
// tokens (a pair of Roles); one that transforms is one token, read by its
// front (the Incubator).
func TestPrintedTokensOfDoubleFacedPrintings(t *testing.T) {
	roles := cards.Card{ID: uuid.New(), Name: "Wicked // Cursed", Layout: "double_faced_token", CardFaces: []cards.CardFace{
		{Name: "Wicked", TypeLine: "Token Enchantment — Aura Role", OracleText: "Enchant creature\nEnchanted creature gets +1/+1."},
		{Name: "Cursed", TypeLine: "Token Enchantment — Aura Role", OracleText: "Enchant creature\nEnchanted creature has base power and toughness 1/1."},
	}}
	if got := printedTokensOf(roles); len(got) != 2 || got[0].Name != "Wicked" || got[1].Name != "Cursed" || got[0].Transforms {
		t.Errorf("roles read as %+v", got)
	}
	incubator := cards.Card{ID: uuid.New(), Name: "Incubator // Phyrexian", Layout: "double_faced_token", CardFaces: []cards.CardFace{
		{Name: "Incubator", TypeLine: "Token Artifact — Incubator", OracleText: "{2}: Transform this artifact."},
		{Name: "Phyrexian", TypeLine: "Token Artifact Creature — Phyrexian", Power: "0", Toughness: "0"},
	}}
	if got := printedTokensOf(incubator); len(got) != 1 || got[0].Name != "Incubator" || !got[0].Transforms {
		t.Errorf("incubator read as %+v", got)
	}
}
