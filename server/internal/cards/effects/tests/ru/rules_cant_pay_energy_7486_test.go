package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rules_cant_pay_energy_7486_test.go — #7486: Aurora Shifter's "you may pay
// {E}{E}" asked of a player with one energy has one answer, so the room
// declines it for them (#6804's machinery) and logs why; with two it is
// still asked.
func TestAuroraShifterShortOfEnergyIsDeclinedForThePlayer(t *testing.T) {
	for _, have := range []int{1, 2} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		shifter := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Aurora Shifter", TypeLine: "Creature — Shapeshifter",
			OracleID: gapB45AuroraShifter, ManaCost: "{1}{U}", Power: 1, Toughness: 3})
		effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Colors: []string{"R"}, Power: 4, Toughness: 4})
		g.WithWriteLock(func() {
			_ = effects.GetEnergy{N: have}.Apply(effects.NewContext(g, &game.StackItem{Controller: me.ID}))
		})
		var prompt *game.PendingChoice
		for i := 0; i < 40 && g.Turn.Step != game.StepDeclareAttackers && prompt == nil; i++ {
			if _, err := g.AdvanceStep(); err != nil {
				if prompt = effectstest.EnergyPrompt(g, me.ID); prompt == nil {
					t.Fatalf("AdvanceStep: %v", err)
				}
			}
		}
		if prompt == nil {
			t.Fatalf("%d {E}: Aurora Shifter's payment was never asked", have)
		}
		n := effectstest.AutoAnswerAll(t, g)
		if have == 2 {
			if n != 0 || effectstest.EnergyPrompt(g, me.ID) == nil {
				t.Errorf("2 {E}: answered %d, want the player asked", n)
			}
			continue
		}
		if n != 1 || effectstest.EnergyPrompt(g, me.ID) != nil {
			t.Fatalf("1 {E}: answered %d, want the payment declined for the player", n)
		}
		logged := false
		for _, ev := range g.Events {
			logged = logged || ev.Kind == game.EventAutoAnswer && ev.Call == game.AutoAnswerCallCantPay &&
				ev.Actor == me.ID && ev.Label == "{E}{E}" && ev.AnswerKey == ""
		}
		if !logged {
			t.Error("1 {E}: no cant_pay answer for {E}{E} in the log")
		}
		if got := me.Counters["energy"]; got != 1 {
			t.Errorf("1 {E}: energy %d, want 1 (nothing paid)", got)
		}
		if c := effectstest.LayeredCard(t, g, shifter); c.Name != "Aurora Shifter" {
			t.Errorf("1 {E}: the Shifter is %q, want it unchanged", c.Name)
		}
	}
}
