package testsru

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_j012_postman_test.go — S82 GAP10 batch j012 (seam S10-11): The
// Traveling Postman draws catalog cards until one creates a token other
// than a copy that the catalog makes, and creates a token of a type it can.

const j012Postman = "56df525a-f93c-40f7-b915-327b7d3dfca2"

const (
	j012RoleMaker = "00000000-0000-4000-8000-0000000a0001"
	j012TwoMaker  = "00000000-0000-4000-8000-0000000a0002"
	j012CopyMaker = "00000000-0000-4000-8000-0000000a0003"
	j012NoMaker   = "00000000-0000-4000-8000-0000000a0004"
	j012Treasurer = "00000000-0000-4000-8000-0000000a0005"
)

var (
	j012Food    = game.PrintedToken{ScryfallID: "f00d", Name: "Food", TypeLine: "Token Artifact — Food", Text: "{2}, {T}, Sacrifice this token: You gain 3 life."}
	j012Soldier = game.PrintedToken{ScryfallID: "5017", Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: "1", Toughness: "1", Colors: []string{"W"}}
	j012Role    = game.PrintedToken{ScryfallID: "a0e1", Name: "Wicked", TypeLine: "Token Enchantment — Aura Role", Text: "Enchant creature\nEnchanted creature gets +1/+1.\nWhen this Aura is put into a graveyard from the battlefield, each opponent loses 1 life."}
	j012Copy    = game.PrintedToken{ScryfallID: "c0b7", Name: "Copy", TypeLine: "Token Card", Copy: true}
	j012Treas   = game.PrintedToken{ScryfallID: "7eac", Name: "Treasure", TypeLine: "Token Artifact — Treasure", Text: "{T}, Sacrifice this token: Add one mana of any color."}
)

// j012Facts is an oracle-facts source whose cards create the given tokens.
type j012Facts map[string][]game.PrintedToken

func (f j012Facts) OracleFacts(id string, _ int) (game.OracleFacts, bool) {
	toks, ok := f[id]
	return game.OracleFacts{Tokens: toks}, ok
}
func (f j012Facts) PrintedCounterKinds() []string         { return nil }
func (f j012Facts) NonlandCardName(string) (string, bool) { return "", false }

// j012Pool is a catalog pool whose facts carry each card's tokens.
type j012Pool struct {
	cards []game.Card
	facts j012Facts
}

func (p j012Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		f := game.FactsOfCatalogCard(c)
		f.Tokens = p.facts[c.OracleID]
		out = append(out, f)
	}
	return out
}

func (p j012Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func j012Install(t *testing.T, facts j012Facts, names map[string]string) {
	t.Helper()
	var cards []game.Card
	for id, name := range names {
		cards = append(cards, game.Card{OracleID: id, Name: name, TypeLine: "Sorcery", ManaCost: "{1}"})
	}
	prevPool, prevFacts := game.CatalogCardPool, game.OracleTextFacts
	game.CatalogCardPool, game.OracleTextFacts = j012Pool{cards: cards, facts: facts}, facts
	t.Cleanup(func() { game.CatalogCardPool, game.OracleTextFacts = prevPool, prevFacts })
}

func j012PostmanHits(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	postman := effectstest.SeedPermanentWithOracle(g, me.ID, "The Traveling Postman", "Legendary Creature — Human Artist", j012Postman)
	effectstest.DealCombatDamageToPlayer(g, postman, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me
}

func j012Named(g *game.Game, controller uuid.UUID, name string) int {
	return effectstest.NamedOnBattlefield(g, name, controller)
}

func TestJ012PostmanIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(j012Postman)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v, completeness %v, caveats %v", ok, spec.Completeness, spec.Caveats)
	}
}

// Every card but one is passed over: one makes only an Aura Role (no type
// the catalog makes from it), one only a copy, one no token. The card found
// makes a Food and a 1/1 white Soldier; the choice is offered by name.
func TestJ012PostmanFindsATokenMakerAndOffersItsTypes(t *testing.T) {
	facts := j012Facts{
		j012RoleMaker: {j012Role},
		j012TwoMaker:  {j012Food, j012Soldier},
		j012CopyMaker: {j012Copy},
		j012NoMaker:   nil,
	}
	j012Install(t, facts, map[string]string{j012RoleMaker: "Role Maker", j012TwoMaker: "Two Maker", j012CopyMaker: "Copy Maker", j012NoMaker: "No Maker"})
	for _, pick := range []int{0, 1} {
		g, me := j012PostmanHits(t)
		effectstest.PassPriorityUntilChoice(t, g)
		c := effectstest.LatestOptionPickFor(g, me.ID)
		if c == nil {
			t.Fatal("no choice of token type")
		}
		if !strings.Contains(c.Reason, "Two Maker") || len(c.PickOptions) != 2 ||
			c.PickOptions[0].Label != "Create a Food token" || c.PickOptions[1].Label != "Create a 1/1 white Soldier creature token" {
			t.Fatalf("prompt %q, options %+v", c.Reason, c.PickOptions)
		}
		effectstest.AnswerOptionPick(t, g, me.ID, pick)
		effectstest.PassPriorityAroundTable(t, g)
		food, soldier := j012Named(g, me.ID, "Food"), j012Named(g, me.ID, "Soldier")
		if (pick == 0 && (food != 1 || soldier != 0)) || (pick == 1 && (food != 0 || soldier != 1)) {
			t.Errorf("pick %d: %d Food, %d Soldier", pick, food, soldier)
		}
	}
}

// One type: created without asking, with its printed abilities (a Treasure
// the catalog's own template makes).
func TestJ012PostmanCreatesTheOnlyTypeWithoutAsking(t *testing.T) {
	j012Install(t, j012Facts{j012Treasurer: {j012Treas, j012Copy}}, map[string]string{j012Treasurer: "Treasure Maker"})
	g, me := j012PostmanHits(t)
	if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
		t.Fatalf("asked %q with one type", c.Reason)
	}
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// No card in the catalog makes a token the catalog can make: nothing.
func TestJ012PostmanFindingNothingCreatesNothing(t *testing.T) {
	j012Install(t, j012Facts{j012RoleMaker: {j012Role}, j012CopyMaker: {j012Copy}}, map[string]string{j012RoleMaker: "Role Maker", j012CopyMaker: "Copy Maker"})
	g, me := j012PostmanHits(t)
	if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
		t.Fatalf("asked %q", c.Reason)
	}
	if j012Named(g, me.ID, "Wicked") != 0 {
		t.Error("a Role was made")
	}
}

// The printed-token matcher: a printed token is the catalog's template when
// it has the template's characteristics and text; a vanilla one no template
// has is built from its printed characteristics.
func TestJ012MatchPrintedToken(t *testing.T) {
	if m := effects.MatchPrintedToken(j012Food); len(m) == 0 || m[0].ID != game.TokenKey("food") {
		t.Errorf("Food matched %+v, want the food template first", m)
	}
	if m := effects.MatchPrintedToken(j012Soldier); len(m) == 0 || !strings.HasPrefix(m[0].ID, "table:") {
		t.Errorf("Soldier matched %+v, want a table row", m)
	}
	odd := game.PrintedToken{ScryfallID: "0dd", Name: "Odd Beast", TypeLine: "Token Creature — Beast", Power: "*", Toughness: "*", Colors: []string{"G"}, Text: "Trample"}
	m := effects.MatchPrintedToken(odd)
	if len(m) != 1 || m[0].ID != "printed:0dd" || m[0].Card.Power != 0 || len(m[0].Card.Keywords) != 1 || m[0].Card.Keywords[0] != "trample" {
		t.Errorf("vanilla */* Beast matched %+v, want one printed 0/0 trample token", m)
	}
	if m := effects.MatchPrintedToken(j012Role); len(m) != 0 {
		t.Errorf("an Aura Role matched %+v, want none", m)
	}
	withText := game.PrintedToken{ScryfallID: "abc", Name: "Odd Beast", TypeLine: "Token Creature — Beast", Power: "2", Toughness: "2", Text: "When this token dies, draw a card."}
	if m := effects.MatchPrintedToken(withText); len(m) != 0 {
		t.Errorf("a token with an ability no template has matched %+v", m)
	}
}
