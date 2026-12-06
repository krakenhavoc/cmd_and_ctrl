package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f201_test.go — GAP7 batch f201 (#6479).

const f201Denied = "4c39b74c-db93-4dba-8ce3-3683b8cfaac5"

func TestF201DeniedIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, f201Denied, "Denied!")
}

func f201AnswerName(t *testing.T, g *game.Game, chooser uuid.UUID, name string) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == chooser {
			if err := g.ResolveCardNameChoice(c.ID, chooser, name); err != nil {
				t.Fatalf("ResolveCardNameChoice: %v", err)
			}
			return
		}
	}
	t.Fatal("no card-name prompt is open")
}

func TestF201DeniedCountersTheSpellWhenItsControllersHandHoldsTheName(t *testing.T) {
	for _, tc := range []struct {
		name    string
		guess   string
		counter bool
	}{{"match", "Hidden Card", true}, {"match under another case", "hidden card", true}, {"miss", "Other Card", false}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		hidden := effectstest.PushCatalogHandCard(me, "Hidden Card", "Creature — Bear", "")
		spell := effectstest.CastCatalogSpell(t, g, "Test Bear", "Creature — Bear", "", nil)
		effectstest.CastCatalogSpell(t, g, "Denied!", "Instant", f201Denied, effectstest.CardRefs(spell))
		effectstest.PassPriorityAroundTable(t, g)
		f201AnswerName(t, g, me.ID, tc.guess)
		effectstest.PassPriorityAroundTable(t, g)
		inYard := false
		for _, c := range me.Graveyard.Cards {
			if c.InstanceID == spell {
				inYard = true
			}
		}
		if inYard != tc.counter {
			t.Errorf("%s: spell countered = %v, want %v", tc.name, inYard, tc.counter)
		}
		var known bool
		for _, c := range me.Hand.Cards {
			if c.InstanceID == hidden {
				known = c.KnownBy[g.Seats[(g.Turn.ActiveSeat+1)%4].ID]
			}
		}
		if !known {
			t.Errorf("%s: the hand was not revealed to the table", tc.name)
		}
	}
}
