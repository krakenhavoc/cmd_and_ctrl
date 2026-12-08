package testsst

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// standard_procedure_test.go — Standard Procedure (S82 GAP10 seam S10-16,
// owner answer Q27, #6479).

const (
	stdProcOracle = "1d22a744-ce18-4612-8de7-1d914d9ba679"
	stdProcBolt   = "4457ed35-7c10-48c8-9776-456485fdf070"
)

// stdProcPool holds Lightning Bolt (legal in Standard), a Standard-legal
// four-mana sorcery and a one-mana instant legal only in Vintage.
type stdProcPool struct{}

func (stdProcPool) cards() []game.Card {
	return []game.Card{
		{OracleID: stdProcBolt, Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}"},
		{OracleID: "std-proc-big", Name: "Big Sorcery", TypeLine: "Sorcery", ManaCost: "{3}{R}"},
		{OracleID: "std-proc-old", Name: "Old Instant", TypeLine: "Instant", ManaCost: "{U}"},
	}
}

func (p stdProcPool) CatalogCardFacts() []game.CatalogCardFacts {
	var out []game.CatalogCardFacts
	for _, c := range p.cards() {
		f := game.FactsOfCatalogCard(c)
		f.Legal = []string{"vintage"}
		if c.OracleID != "std-proc-old" {
			f.Legal = append(f.Legal, "standard")
		}
		out = append(out, f)
	}
	return out
}

func (p stdProcPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards() {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestStandardProcedureIsRegisteredFullWithItsReading(t *testing.T) {
	spec, ok := effects.Lookup(stdProcOracle)
	if !ok || spec.Name != "Standard Procedure" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 1 || !spec.CaveatIsReading {
		t.Fatalf("spec = %+v, %v; want Full with the one Q27 reading caveat", spec, ok)
	}
}

// stdProcBecomeBolt activates the ability from hand and answers "Lightning
// Bolt", checking the closed list on the way.
func stdProcBecomeBolt(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = stdProcPool{}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	effectstest.AdvanceToMain(t, g)
	card := effectstest.HandCardForTest(me, "Standard Procedure", "Instant", stdProcOracle)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the ability was activated without {1}")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate from hand: %v", err)
	}
	for i := 0; i < 8 && effectstest.LatestChoiceOfKind(g, game.PendingChoiceCardName) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	prompt := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCardName)
	if prompt == nil {
		t.Fatal("no card-name prompt")
	}
	if !slices.Equal(prompt.NameVocabulary, []string{"Lightning Bolt"}) {
		t.Fatalf("vocabulary %v, want only the Standard-legal instant or sorcery with mana value 3 or less", prompt.NameVocabulary)
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Lightning Bolt"); err != nil {
		t.Fatalf("choose Lightning Bolt: %v", err)
	}
	return g, me, opp, card
}

func stdProcHandName(g *game.Game, p *game.Player, id uuid.UUID) string {
	name := ""
	g.ReadSnapshot(func() {
		for _, c := range p.Hand.Cards {
			if c.InstanceID == id {
				name = c.Name
			}
		}
	})
	return name
}

func TestStandardProcedureIsCastAsTheChosenCard(t *testing.T) {
	g, me, opp, card := stdProcBecomeBolt(t)
	if n := stdProcHandName(g, me, card); n != "Lightning Bolt" {
		t.Fatalf("the card in hand is %q, want Lightning Bolt", n)
	}
	// Passing priority does not undo it: it is that card until end of turn.
	effectstest.PassPriorityAroundTable(t, g)
	if n := stdProcHandName(g, me, card); n != "Lightning Bolt" {
		t.Fatalf("after a pass the card is %q, want still Lightning Bolt", n)
	}
	// Cast as Lightning Bolt: its cost {R} and its target.
	life := opp.Life
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Fatal("cast without {R}")
	}
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast as Lightning Bolt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-3)
	}
	var graveName string
	g.ReadSnapshot(func() {
		for _, c := range me.Graveyard.Cards {
			if c.InstanceID == card {
				graveName = c.Name
			}
		}
	})
	if graveName != "Standard Procedure" {
		t.Errorf("in the graveyard it is %q, want Standard Procedure again (it left the stack)", graveName)
	}
}

func TestStandardProcedureIsItselfAgainAtEndOfTurn(t *testing.T) {
	g, me, _, card := stdProcBecomeBolt(t)
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOfSeat(t, g, (seat+1)%len(g.Seats))
	if n := stdProcHandName(g, me, card); n != "Standard Procedure" {
		t.Errorf("next turn the card is %q, want Standard Procedure", n)
	}
}
