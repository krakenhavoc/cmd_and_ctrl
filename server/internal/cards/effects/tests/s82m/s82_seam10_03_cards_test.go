package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP10 seam S10-03 (#6479): commanders III.

const (
	seam1003Jimothy = "80811b65-6476-49d0-8aea-37c4af3de537"
)

func TestSeam1003CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		seam1003Jimothy: "The Tale of Jimothy",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- The Tale of Jimothy ------------------------------------------------------

// seam1003Jimothys is every Jimothy token on the battlefield.
func seam1003Jimothys(g *game.Game) []game.Card {
	var out []game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Jimothy" && c.IsToken() {
				out = append(out, c)
			}
		}
	})
	return out
}

func seam1003TaleCard(owner uuid.UUID, commander bool) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "The Tale of Jimothy", TypeLine: "Enchantment — Saga",
		ManaCost: "{B}{G}", OracleID: seam1003Jimothy, Owner: owner, Controller: owner,
		IsCommander: commander,
	}
}

func TestSeam1003TaleCastAsYourCommanderMakesJimothyACommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tale := seam1003TaleCard(me.ID, true)
	me.Command.PushTop(tale)
	effectstest.ToMainForCost(t, g)
	if err := g.CastSpell(me.ID, tale.InstanceID, game.CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast The Tale of Jimothy from the command zone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	jim := jims[0]
	if !jim.IsCommander {
		t.Fatal("Jimothy is not a commander, though the Tale is its controller's commander")
	}
	if !jim.HasSupertype("Legendary") || jim.Power != 2 || jim.Toughness != 1 {
		t.Errorf("Jimothy = %q %d/%d, want a legendary 2/1", jim.TypeLine, jim.Power, jim.Toughness)
	}
	// Its combat damage is commander damage (CR 903.10a).
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == jim.InstanceID {
				g.Battlefield.Cards[i].SummonedThisTurn = false
				g.Battlefield.Cards[i].EnteredBattlefieldAt = 0
			}
		}
	})
	effectstest.AttackWith(t, g, opp.ID, jim.InstanceID)
	g.ReadSnapshot(func() {
		if got := opp.CommanderDamage[jim.InstanceID]; got != 2 {
			t.Errorf("commander damage from Jimothy = %d, want 2", got)
		}
	})
}

func TestSeam1003TaleThatIsNotACommanderMakesAnOrdinaryJimothy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tale := seam1003TaleCard(me.ID, false)
	me.Hand.PushTop(tale)
	effectstest.ToMainForCost(t, g)
	if err := g.CastSpell(me.ID, tale.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast The Tale of Jimothy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	if jims[0].IsCommander {
		t.Error("Jimothy is a commander, though the Tale is not one")
	}
}

// A Tale an opponent controls is not that player's commander, so the
// Jimothy they create is not one either.
func TestSeam1003StolenTaleMakesAnOrdinaryJimothy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tale := seam1003TaleCard(opp.ID, true)
	tale.Controller = me.ID
	g.Battlefield.PushTop(tale)
	g.WithWriteLock(func() {
		item := &game.StackItem{SourceCardID: tale.InstanceID, Controller: me.ID}
		spec, _ := effects.Lookup(seam1003Jimothy)
		if err := spec.Triggered[0].Effect(g, item); err != nil {
			t.Fatalf("chapter I: %v", err)
		}
	})
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	if jims[0].IsCommander {
		t.Error("the stolen Tale's Jimothy is a commander")
	}
}

// Jimothy grows once per card put into its controller's graveyard from
// their library, and not for another player's.
func TestSeam1003JimothyGrowsPerCardMilled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tale := seam1003TaleCard(me.ID, false)
	me.Hand.PushTop(tale)
	effectstest.ToMainForCost(t, g)
	if err := g.CastSpell(me.ID, tale.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	}
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 2); err != nil {
			t.Fatalf("mill: %v", err)
		}
		if err := g.MillNForEffect(opp.ID, 3); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == jims[0].InstanceID {
				if got := c.Counters[game.CounterPlusOne]; got != 2 {
					t.Errorf("+1/+1 counters on Jimothy = %d, want 2", got)
				}
			}
		}
	})
}
