package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// S7-22 (#6479, commander_variants.go): the commander-rule variants' game
// half.

const (
	promoterOracle = "00000000-0000-4000-8000-000000007220"
	ralAddOracle   = "00000000-0000-4000-8000-000000007221"
)

// variantTable seats two players with 20 fillers each; player 0 also gets
// `commanders` (each marked IsCommander, so it starts in the command
// zone). The catalog gives promoterOracle PromotesCommanderPartner and
// ralAddOracle a +1 loyalty addition limited to Ral planeswalkers.
func variantTable(t *testing.T, commanders ...Card) (*Game, *Player, *Player) {
	t.Helper()
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		switch key {
		case promoterOracle:
			return &CardDef{PromotesCommanderPartner: true}
		case ralAddOracle:
			return &CardDef{LoyaltyCostAdd: 1, LoyaltyCostAddSubtype: "Ral"}
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
	g := NewGame()
	for i := range 2 {
		deck := make([]Card, 20)
		for j := range deck {
			deck[j] = NewCard(fmt.Sprintf("filler %d", j), uuid.Nil)
		}
		if i == 0 {
			for _, c := range commanders {
				c.IsCommander = true
				deck = append(deck, c)
			}
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	return g, g.Seats[0], g.Seats[1]
}

func commanderIDs(g *Game, owner uuid.UUID) []uuid.UUID {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.OwnedCommandersForEffect(owner)
}

func TestLegendaryPartnerPromotesTheOtherCommanderAsTheGameBegins(t *testing.T) {
	sol := Card{InstanceID: uuid.New(), Name: "Sol", TypeLine: "Legendary Creature — Dragon Angel", OracleID: promoterOracle}
	bears := Card{InstanceID: uuid.New(), Name: "Bears", TypeLine: "Creature — Bear"}
	g, p, _ := variantTable(t, sol, bears)
	got, ok := g.findCardForTest(bears.InstanceID)
	if !ok || !got.IsCommander {
		t.Fatalf("bears not a commander: %+v", got)
	}
	if !got.HasSupertype("Legendary") {
		t.Fatalf("the other commander was not promoted to legendary: %+v %v", got.Perpetual, p.StartingDeckSet)
	}
	// The promotion is the card's: it survives a zone change.
	g.mu.Lock()
	c, err := p.Command.Remove(bears.InstanceID)
	if err == nil {
		p.Graveyard.PushTop(c)
	}
	g.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	got, _ = g.findCardForTest(bears.InstanceID)
	if !got.HasSupertype("Legendary") {
		t.Fatalf("the promotion did not follow the card to the graveyard")
	}
	// The promoter itself is untouched.
	s, _ := g.findCardForTest(sol.InstanceID)
	if len(s.Perpetual) != 0 {
		t.Fatalf("the promoter carries a record: %+v", s.Perpetual)
	}
}

func TestNoPromotionWithoutAPromoter(t *testing.T) {
	a := Card{InstanceID: uuid.New(), Name: "A", TypeLine: "Creature — Bear"}
	b := Card{InstanceID: uuid.New(), Name: "B", TypeLine: "Creature — Bear"}
	g, _, _ := variantTable(t, a, b)
	got, _ := g.findCardForTest(a.InstanceID)
	if got.HasSupertype("Legendary") || len(got.Perpetual) != 0 {
		t.Fatalf("a commander was promoted with no promoter")
	}
}

func TestMakeAndStopBeingCommander(t *testing.T) {
	cmd := Card{InstanceID: uuid.New(), Name: "Old", TypeLine: "Legendary Creature — Bear"}
	g, p, opp := variantTable(t, cmd)
	if ids := commanderIDs(g, p.ID); !slices.Equal(ids, []uuid.UUID{cmd.InstanceID}) {
		t.Fatalf("commanders %v", ids)
	}
	newID := p.Library.Cards[0].InstanceID
	oppCard := opp.Library.Cards[0].InstanceID
	g.mu.Lock()
	p.CommanderCasts[newID] = 3 // a stale count is cleared: the tax starts at {0}
	made := g.MakeCommanderForEffect(p.ID, newID)
	refused := g.MakeCommanderForEffect(p.ID, oppCard)
	stopped := g.StopBeingCommanderForEffect(p.ID, cmd.InstanceID)
	again := g.StopBeingCommanderForEffect(p.ID, cmd.InstanceID)
	casts, hasCasts := p.CommanderCasts[newID]
	g.mu.Unlock()
	if !made || refused || !stopped || again {
		t.Fatalf("made %v refused %v stopped %v again %v", made, refused, stopped, again)
	}
	if hasCasts || casts != 0 {
		t.Fatalf("new commander's tax count %d, want none", casts)
	}
	if ids := commanderIDs(g, p.ID); !slices.Equal(ids, []uuid.UUID{newID}) {
		t.Fatalf("commanders after the change %v, want only %v", ids, newID)
	}
	if ids := commanderIDs(g, opp.ID); len(ids) != 0 {
		t.Fatalf("the opponent's card became a commander: %v", ids)
	}
	// A token is never a commander.
	tok := Card{InstanceID: uuid.New(), Name: "Token", TypeLine: "Token Creature — Bear", Owner: p.ID, Controller: p.ID}
	g.mu.Lock()
	g.Battlefield.PushTop(tok)
	tokMade := g.MakeCommanderForEffect(p.ID, tok.InstanceID)
	revealed := g.CommandersAllRevealedForEffect(p.ID)
	nobody := g.CommandersAllRevealedForEffect(uuid.New())
	g.mu.Unlock()
	if tokMade {
		t.Fatalf("a token became a commander")
	}
	if !revealed || nobody {
		t.Fatalf("revealed %v for a seated player, %v for nobody", revealed, nobody)
	}
}

func TestLoyaltyCostAddLimitedToASubtype(t *testing.T) {
	g, p, _ := variantTable(t)
	tomik := Card{InstanceID: uuid.New(), Name: "Tomik", TypeLine: "Legendary Creature — Human Advisor", OracleID: ralAddOracle, Owner: p.ID, Controller: p.ID}
	ral := Card{InstanceID: uuid.New(), Name: "Ral", TypeLine: "Legendary Planeswalker — Ral", Owner: p.ID, Controller: p.ID}
	nissa := Card{InstanceID: uuid.New(), Name: "Nissa", TypeLine: "Legendary Planeswalker — Nissa", Owner: p.ID, Controller: p.ID}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Battlefield.PushTop(tomik)
	g.Battlefield.PushTop(ral)
	g.Battlefield.PushTop(nissa)
	minus := -1
	cost := AbilityCost{Loyalty: &minus}
	if got := g.LoyaltyAdjustedCostForEffect(p.ID, ral, cost); got.Loyalty == nil || *got.Loyalty != 0 {
		t.Fatalf("Ral's −1 under the addition = %v, want 0", got.Loyalty)
	}
	if got := g.LoyaltyAdjustedCostForEffect(p.ID, nissa, cost); got.Loyalty == nil || *got.Loyalty != -1 {
		t.Fatalf("Nissa's −1 changed to %v", *got.Loyalty)
	}
	if minus != -1 {
		t.Fatalf("the catalog's cost was written to")
	}
}
