package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_finality_dune_chanter_10123_test.go — #10123
// (trig179): Dune Chanter's "lands you control … are Deserts in addition
// to their other types" read as a card-type change, so the board was
// "open" and a finality permanent the batch doesn't touch (Nightmare
// Shepherd in trig166's replay) made the batch ask. Its statics give only
// a land type (CR 205.3i), so they declare SubtypesOnly: no card becomes a
// creature and no toughness changes, and CR 122.1h's replacement can't
// apply to that permanent.

var duneChanter10123 = [2]string{"Dune Chanter", "Creature — Plant Druid"}

func TestAFinalityCounterBesideDuneChanterDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	board := t10123Board(duneChanter10123)
	a, b := uroOrdersAgree(t, "Forest", forest, nil, board)
	if a != b {
		t.Fatalf("the order shows:\n%s\n%s", a, b)
	}
	asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, board)
	if asked != 0 {
		t.Errorf("Uro's pair beside Dune Chanter and a finality counter on another permanent asked %d times", asked)
	}
	if got != a {
		t.Errorf("the unasked game differs:\n%s\n%s", got, a)
	}
}

// The control: beside Dune Chanter, a static that lowers every creature's
// toughness still refuses.
func TestAFinalityCounterBesideDuneChanterAndAToughnessLowererStillAsks(t *testing.T) {
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	board := t10123Board(duneChanter10123, [2]string{"Night of Souls' Betrayal", "Legendary Enchantment"})
	if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, board); asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
}

// Both of Dune Chanter's Desert statics are declared. That they still make
// lands Deserts is cmdr2_s14_test's.
func TestDuneChanterDeclaresBothDesertStaticsSubtypesOnly(t *testing.T) {
	spec, ok := effects.Lookup(effectstest.OracleByName("Dune Chanter"))
	if !ok {
		t.Fatal("no Dune Chanter")
	}
	n := 0
	for _, st := range spec.Static {
		if st.Layer == game.Layer4Type {
			n++
			if !st.SubtypesOnly {
				t.Errorf("%q isn't declared SubtypesOnly", st.Label)
			}
		}
	}
	if n != 2 {
		t.Errorf("%d layer-4 statics, want 2", n)
	}
}
