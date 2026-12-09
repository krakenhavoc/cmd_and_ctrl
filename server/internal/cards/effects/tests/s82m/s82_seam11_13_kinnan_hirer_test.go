package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_13_kinnan_hirer_test.go — The Kinnan Hirer (S82 GAP11 seam
// S11-13, batch k017, #6479), played through its real catalog row.

const (
	hirerOracle  = "82b968a3-8ee5-46cb-93d4-e0ee1a9c6494"
	kinnanOracle = "8d11aa49-d4cd-48b1-aa0f-8548fa733416"
)

func TestKinnanHirerIsFullWithItsQ30Reading(t *testing.T) {
	spec, ok := effects.Lookup(hirerOracle)
	if !ok || spec.Name != "The Kinnan Hirer" || spec.Completeness != effects.CompletenessFull {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
	if len(spec.Caveats) != 1 || !spec.CaveatIsReading {
		t.Errorf("caveats %v (reading %v), want one owner reading", spec.Caveats, spec.CaveatIsReading)
	}
	if len(spec.ManaAbilities) != 1 || len(spec.Activated) != 1 || len(spec.Triggered) != 1 {
		t.Errorf("rows: %d mana, %d activated, %d triggered; want 1 each", len(spec.ManaAbilities), len(spec.Activated), len(spec.Triggered))
	}
}

// kinnanTokens lists the Kinnan tokens `p` controls.
func kinnanTokens(g *game.Game, p uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.Name == "Kinnan, Bonder Prodigy" && c.IsToken() {
			out = append(out, c)
		}
	}
	return out
}

// Entering makes a Kinnan, Bonder Prodigy token that is not legendary and
// has Kinnan's abilities (its oracle ID is Kinnan's).
func TestKinnanHirerEntersAndMakesANonlegendaryKinnan(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.CastCatalogSpell(t, g, "The Kinnan Hirer", "Legendary Creature — Bird Druid", hirerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	toks := kinnanTokens(g, me.ID)
	if len(toks) != 1 {
		t.Fatalf("%d Kinnan tokens, want 1", len(toks))
	}
	k := effectstest.LayeredCard(t, g, toks[0].InstanceID)
	if k.OracleID != kinnanOracle || k.HasSupertype("Legendary") || !k.IsCreature() || k.Power != 2 || k.Toughness != 2 {
		t.Errorf("token = %q %q %d/%d, want a nonlegendary 2/2 Kinnan", k.TypeLine, k.OracleID, k.Power, k.Toughness)
	}
	if acts := game.ActivatedAbilitiesForCard(k); len(acts) != 1 || acts[0].Cost.Mana != "{5}{G}{U}" {
		t.Errorf("the token's activated rows = %+v, want Kinnan's {5}{G}{U}", acts)
	}
}

// The {5}{G}{U} ability activates each Kinnan's {5}{G}{U} ability, paying it
// again (Q30): with mana for only one more, one Kinnan's ability goes on the
// stack under the Hirer's controller and the other is not activated.
func TestKinnanHirerActivatesEachKinnanPayingAgain(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	hirer := effectstest.B12Push(g, me.ID, "The Kinnan Hirer", "Legendary Creature — Bird Druid", hirerOracle, 2, 2)
	k1 := effectstest.B12Push(g, me.ID, "Kinnan, Bonder Prodigy", "Creature — Human Druid", kinnanOracle, 2, 2)
	k2 := effectstest.B12Push(g, me.ID, "Kinnan, Bonder Prodigy", "Creature — Human Druid", kinnanOracle, 2, 2)
	theirs := effectstest.B12Push(g, opp.ID, "Kinnan, Bonder Prodigy", "Creature — Human Druid", kinnanOracle, 2, 2)
	effectstest.ApaMana(me, "G", "U", "C", "C", "C", "C", "C", "G", "U", "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, hirer, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the Hirer: %v", err)
	}
	var hirerItem uuid.UUID
	for id := range g.StackMeta {
		hirerItem = id
	}
	for i := 0; i < 8 && g.StackMeta[hirerItem] != nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if g.StackMeta[hirerItem] != nil {
		t.Fatal("the Hirer's ability never resolved")
	}
	activated := map[uuid.UUID]int{}
	for _, it := range g.StackMeta {
		if it.Kind == game.StackItemActivated && it.Controller == me.ID {
			activated[it.SourceCardID]++
		}
	}
	if activated[k1]+activated[k2] != 1 || activated[theirs] != 0 {
		t.Errorf("Kinnan activations on the stack = %v, want exactly one of mine", activated)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("the pool has %d mana left, want the second {5}{G}{U} spent", me.ManaPool.Total())
	}
	// The activation that could not be paid cost nothing: the Hirer's own
	// {T} mana ability was not spent on it.
	if h := effectstest.FindBattlefieldCardForTest(g, hirer); h == nil || h.Tapped {
		t.Error("an unpaid activation tapped the Hirer")
	}
}
