package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// whos_that_praetor_test.go — #5465: "Choose one at random. Create a token
// that's a copy of the chosen card." over six named praetors (CR 707.13).

const oracleWhosThatPraetor = "fdbf4121-117f-4b08-b074-68e99da58913"

var whosThatPraetorOracles = map[string]string{
	"Elesh Norn, Mother of Machines": "5ade11c0-41dd-4b6a-9f5b-c5903a3a0d7f",
	"Jin-Gitaxias, Progress Tyrant":  "f5daadc1-98ff-480a-82bb-fe7bfaa7b60e",
	"Sheoldred, the Apocalypse":      "34f34409-326d-4994-a0ea-1a69aa278f03",
	"Urabrask, Heretic Praetor":      "3fe61a65-b1c0-4d15-b379-e4ce22c96941",
	"Vorinclex, Monstrous Raider":    "5a3fdf5a-bff8-4896-b288-3f43f9a72d9b",
	"Ebon Praetor":                   "0501af1f-c67c-4cb1-aced-4be426c83316",
}

// whosThatPraetorCast casts the sorcery for seat 0 and resolves it,
// returning the tokens it created.
func whosThatPraetorCast(t *testing.T) (*game.Game, []game.Card) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	before := len(g.Battlefield.Cards)
	effectstest.CastCatalogSpell(t, g, "Who's That Praetor?", "Sorcery", oracleWhosThatPraetor, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var tokens []game.Card
	for _, c := range g.Battlefield.Cards[before:] {
		if c.Controller == me.ID && c.IsToken() {
			tokens = append(tokens, c)
		}
	}
	return g, tokens
}

// TestWhosThatPraetorCreatesATokenCopyOfOneNamedPraetor — one token, a
// copy of one of the six printed cards (its name, type line, P/T and
// oracle ID, so the catalog runs its abilities), and over many games the
// pick is random, not always the same card.
func TestWhosThatPraetorCreatesATokenCopyOfOneNamedPraetor(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 40 && len(seen) < 3; i++ {
		_, tokens := whosThatPraetorCast(t)
		if len(tokens) != 1 {
			t.Fatalf("the sorcery created %d tokens, want 1", len(tokens))
		}
		tok := tokens[0]
		want, ok := whosThatPraetorOracles[tok.Name]
		if !ok {
			t.Fatalf("the token is %q, not one of the six praetors", tok.Name)
		}
		if want != "" && tok.OracleID != want {
			t.Fatalf("%s token has oracle %s, want %s", tok.Name, tok.OracleID, want)
		}
		tmpl, _ := game.ConjurableTemplate(tok.Name)
		if tok.OracleID != tmpl.OracleID || tok.Power != tmpl.Power || tok.Toughness != tmpl.Toughness || !tok.IsCreature() {
			t.Fatalf("%s token is %+v/%+v %q, not a copy of the printed card", tok.Name, tok.Power, tok.Toughness, tok.TypeLine)
		}
		seen[tok.Name] = true
	}
	if len(seen) < 2 {
		t.Fatalf("40 casts all chose %v; the choice is not random", seen)
	}
}

// TestWhosThatPraetorTokenRunsTheCopiedCardsAbilities — an Ebon Praetor
// copy is a 5/5 first strike, trample token that gets its own upkeep
// trigger: the token is the card, not a vanilla body with its name.
func TestWhosThatPraetorTokenRunsTheCopiedCardsAbilities(t *testing.T) {
	for i := 0; i < 200; i++ {
		g, tokens := whosThatPraetorCast(t)
		if len(tokens) != 1 || tokens[0].Name != "Ebon Praetor" {
			continue
		}
		id := tokens[0].InstanceID
		for _, kw := range []string{"first strike", "trample"} {
			if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				t.Fatalf("the Ebon Praetor token lacks %s", kw)
			}
		}
		return
	}
	t.Fatal("no cast in 200 chose Ebon Praetor")
}
