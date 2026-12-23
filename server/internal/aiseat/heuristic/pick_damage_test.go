package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pick_damage_test.go is #7449's Config.PricePickDamage: a pick whose
// prompt says how much damage it takes (Foray of Orcs).

// The judged windows' shape: 2 damage kills the 3/2 and only marks the
// 5/3 flier.
func TestAPicksDeclaredDamageKillsWhatItCan(t *testing.T) {
	phoenix := creature(cardID(1), 1, "Aurora Phoenix", 5, 3, keywords("flying"))
	xorn := creature(cardID(2), 1, "Xorn", 3, 2)
	view := func(damage int) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(phoenix, xorn), withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "foray", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature an opponent controls",
				Source: cardID(50), PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Damage: damage},
			}))
	}
	pick := func(damage int, pol *heuristic.Policy) string {
		in := input(0, view(damage),
			choiceMove(t, 0, "foray", "Phoenix", map[string]any{"target": cardTarget(phoenix.InstanceID)}),
			choiceMove(t, 0, "foray", "Xorn", map[string]any{"target": cardTarget(xorn.InstanceID)}))
		return chose(t, in, decide(t, pol, in))
	}
	cfg := heuristic.DefaultConfig()
	cfg.PricePickDamage = false
	off := heuristic.NewWithConfig(cfg)
	if got := pick(2, heuristic.New()); got != "Xorn" {
		t.Errorf("2 damage went at %q, want the Xorn it kills", got)
	}
	if got := pick(2, off); got != "Phoenix" {
		t.Errorf("with PricePickDamage off 2 damage went at %q; the test no longer shows the difference", got)
	}
	// 3 damage kills either, so the better creature goes.
	if got := pick(3, heuristic.New()); got != "Phoenix" {
		t.Errorf("3 damage went at %q, want the Phoenix it kills", got)
	}
	// A prompt that declares nothing is priced as before.
	if got := pick(0, heuristic.New()); got != "Phoenix" {
		t.Errorf("an undeclared pick went at %q, want the Phoenix as before", got)
	}
}
