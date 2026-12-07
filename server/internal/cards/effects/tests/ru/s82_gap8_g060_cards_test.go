package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g060_cards_test.go — S82 GAP8 batch g060 (#6479), seam S8-34.

const (
	g060GraveChoice = "f24d0138-c3d9-48ba-9031-6249808b220b"
	g060Snowborn    = "a7315125-8453-46a5-8d65-e1e29ed72e85"
)

func TestG060CardsAreRegisteredFull(t *testing.T) {
	g06xRegisteredFull(t, map[string]string{
		g060GraveChoice: "Grave Choice",
		g060Snowborn:    "Snowborn Simulacra",
	})
}

// --- Grave Choice ----------------------------------------------------------

// The opponent sacrifices the creature THEY choose; a mana value 2 creature
// is duplicated into my hand with prismatic, and the duplicate is cast with
// mana of any type.
func TestG060GraveChoiceDuplicatesACheapCreatureWithPrismatic(t *testing.T) {
	g, me, opp := g06xTable(t)
	bear := g06xCreature(g, opp.ID, "Grizzly Bears", "{1}{G}", 2, 2)
	giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
	spell := g06xHand(me, game.Card{Name: "Grave Choice", TypeLine: "Instant", ManaCost: "{2}{B}", OracleID: g060GraveChoice})
	g06xCast(t, g, me, spell, "{B}{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
	if c := effectstest.SacrificeChoiceFor(g, opp.ID); c == nil || !effectstest.EdictOffers(effectstest.SacrificeOptions(c), giant) {
		t.Fatalf("the opponent is not asked to choose: %+v", g.PendingChoices)
	}
	effectstest.AnswerSacrifice(t, g, opp.ID, bear)
	g06xSettle(t, g)
	if g.Battlefield.Contains(bear) || !g.Battlefield.Contains(giant) {
		t.Fatal("the opponent's chosen creature was not the one sacrificed")
	}
	dup := g06xOnePrismatic(t, me.Hand, "Grizzly Bears")
	if dup.Owner != me.ID {
		t.Errorf("the duplicate is owned by %v, want me", dup.Owner)
	}
	// Prismatic: three black mana pays {1}{G}.
	effectstest.Acrb1AddMana(t, g, me.ID, "{B}{B}")
	if err := g.CastSpell(me.ID, dup.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("casting the prismatic duplicate with black mana: %v", err)
	}
}

// A creature with mana value 3 or more is sacrificed and not duplicated.
func TestG060GraveChoiceDoesNotDuplicateAnExpensiveCreature(t *testing.T) {
	g, me, opp := g06xTable(t)
	giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
	spell := g06xHand(me, game.Card{Name: "Grave Choice", TypeLine: "Instant", ManaCost: "{2}{B}", OracleID: g060GraveChoice})
	g06xCast(t, g, me, spell, "{B}{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
	effectstest.AnswerSacrifice(t, g, opp.ID, giant)
	g06xSettle(t, g)
	if g.Battlefield.Contains(giant) {
		t.Fatal("the creature was not sacrificed")
	}
	if n := len(g06xConjured(me.Hand, "Hill Giant")); n != 0 {
		t.Errorf("%d duplicates of a mana value 4 creature, want 0", n)
	}
}

// --- Snowborn Simulacra ----------------------------------------------------

// X targets are duplicated with prismatic; with X 5 or more one duplicate
// may be put onto the battlefield, and only a duplicate is offered.
func TestG060SnowbornSimulacraDuplicatesXAndMayPutOne(t *testing.T) {
	for _, x := range []int{2, 5} {
		g, me, opp := g06xTable(t)
		var targets []uuid.UUID
		for i := 0; i < x; i++ {
			targets = append(targets, g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3))
		}
		mine := g06xHand(me, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		spell := g06xHand(me, game.Card{Name: "Snowborn Simulacra", TypeLine: "Sorcery", ManaCost: "{X}{U}{U}", OracleID: g060Snowborn})
		mana := "{U}{U}"
		for i := 0; i < x; i++ {
			mana += "{C}"
		}
		g06xCast(t, g, me, spell, mana, game.CastSpellParams{XValue: x, Targets: effectstest.Pr7bTargets(targets...)})
		if x < 5 {
			g06xSettle(t, g)
			if c := effectstest.LatestChooseCardsFor(g, me.ID); c != nil {
				t.Fatalf("X %d: a put is offered", x)
			}
		}
		dups := g06xConjured(me.Hand, "Hill Giant")
		if len(dups) != x {
			t.Fatalf("X %d: %d duplicates, want %d", x, len(dups), x)
		}
		for _, d := range dups {
			if !game.HasPrismatic(&d) {
				t.Errorf("X %d: a duplicate lacks prismatic", x)
			}
		}
		if x < 5 {
			continue
		}
		c := effectstest.LatestChooseCardsFor(g, me.ID)
		if c == nil {
			t.Fatal("X 5: no put prompt")
		}
		if effectstest.HasID(c.ChooseCards, mine) {
			t.Error("a card that is not a duplicate is offered")
		}
		if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{dups[0].InstanceID}); err != nil {
			t.Fatalf("put: %v", err)
		}
		g06xSettle(t, g)
		if !g.Battlefield.Contains(dups[0].InstanceID) {
			t.Error("the chosen duplicate is not on the battlefield")
		}
	}
}
