package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_lone_attacker_8693_test.go — #8693's Rafiq row: "Whenever a
// creature you control attacks alone, it gains double strike until end of
// turn" (AlaB1LoneAttackerGains) declares TheAttackerGainsUntilEOT's step
// with its keywords, so a grant of combat-only ones is read as #8089's
// keyword grants are: beside exalted's pump of the same attacker it no
// longer asks.

// t8693LoneAttack has a Grizzly Bears attack alone beside board, in the
// default mode or, for "offered" and "reversed", always asking and
// answering in that order. It reports whether it asked, the game left and
// the game.
func t8693LoneAttack(t *testing.T, board []string, mode string) (bool, string, *game.Game) {
	t.Helper()
	g, me, opp := t8683Game(t)
	t8683Push(g, me, board...)
	bear := t8683Push(g, me, "Grizzly Bears")[0]
	if mode != "" {
		if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	asked := k8089Settle(t, g, bear, mode == "reversed")
	return asked, k8089Final(g), g
}

// Rafiq's double strike beside its own exalted, and beside a second
// exalted: no prompt, the same game in both orders, and the lone attacker
// gets each +1/+1 and double strike.
func TestLoneAttackerDoubleStrikeBesideExaltedDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		board []string
		power int
	}{
		{[]string{"Rafiq of the Many"}, 2},
		{[]string{"Rafiq of the Many", "Sigiled Behemoth"}, 3},
	} {
		t.Run(tc.board[len(tc.board)-1], func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) {
				asked, final, g := t8693LoneAttack(t, tc.board, mode)
				for _, c := range g.Battlefield.Cards {
					if c.Name != "Grizzly Bears" {
						continue
					}
					if !effectstest.HasKeywordOf(g, c.InstanceID, "double strike") {
						t.Errorf("%s: the lone attacker has no double strike", mode)
					}
					if got := effectstest.CurrentPower(t, g, c.InstanceID); got != tc.power {
						t.Errorf("%s: power %d, want %d", mode, got, tc.power)
					}
				}
				return asked, final
			})
		})
	}
}

// Lifelink is not a combat-only keyword (combat damage isn't all it reads),
// so Battlegrace Angel's grant beside its exalted still ties on the
// attacker, as it did.
func TestLoneAttackerLifelinkBesideExaltedStillAsks(t *testing.T) {
	g, me, opp := t8683Game(t)
	t8683Push(g, me, "Battlegrace Angel")
	bear := t8683Push(g, me, "Grizzly Bears")[0]
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	ch := t8616Settle(t, g)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	if want := "These triggers both change Grizzly Bears."; ch.TriggerOrderWhy != want {
		t.Errorf("why = %q, want %q", ch.TriggerOrderWhy, want)
	}
}
