package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_tax_lethal_commander_internal_test.go pins #10322's half in
// attack_tax_held.go: an instant answer kept for a commander in the
// command zone whose next hit kills the bot is charged at LethalBonus
// when an attack tax would strand it. It is #8101's position (Yuma's {2}
// strands Beast Within) with a 4-power commander waiting in the
// opponent's command zone.

func withWaitingCommander(t *testing.T, dealt int) (*Policy, *state, protocol.GameView) {
	t.Helper()
	in := loadStrengthPosition(t, attackTaxHeldPos)
	opp := -1
	for i := range in.View.Seats {
		if in.View.Seats[i].ID != in.Seat.String() {
			opp = i
		}
	}
	if opp < 0 {
		t.Fatal("no opponent seat")
	}
	s := &in.View.Seats[opp]
	cmdr := protocol.CardView{InstanceID: "c0000000-0000-0000-0000-000000010322", Name: "Aurelia", Owner: s.ID, Controller: s.ID,
		TypeLine: "Legendary Creature — Angel", Power: 4, Toughness: 4, IsCommander: true, KnownByYou: true, ManaCost: "{3}{R}{W}",
		Abilities: []string{"flying", "haste"}}
	s.Command = protocol.ZoneView{Kind: "command", Owner: s.ID, Count: 1, Cards: []protocol.CardView{cmdr}}
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].CommanderDamage = map[string]int{cmdr.InstanceID: dealt}
		}
	}
	p := NewWithConfig(DefaultConfig())
	return p, p.newState(in), in.View
}

func TestAnAttackTaxChargesTheAnswerKeptForALethalCommander(t *testing.T) {
	in := loadStrengthPosition(t, attackTaxHeldPos)
	var yuma *int
	for i, m := range in.Moves {
		if strings.HasPrefix(m.Label, "Attack heuristic2 with Yuma") {
			yuma = &i
			break
		}
	}
	if yuma == nil {
		t.Fatal("no Yuma attack in the position")
	}
	m := in.Moves[*yuma]
	p, st, _ := withWaitingCommander(t, 17)
	if !st.lethalCommanderWaiting() {
		t.Fatal("the 4-power commander at 17 is not read as lethal")
	}
	k, name := p.attackTaxHeldCost(st, m)
	if want := DefaultConfig().LethalBonus * holdRemovalShare; k < want || name != "Beast Within" {
		t.Errorf("at 17: charged %.2f for %q; want at least %.2f for Beast Within", k, name, want)
	}
	p, st, _ = withWaitingCommander(t, 10)
	if k, _ := p.attackTaxHeldCost(st, m); k >= DefaultConfig().LethalBonus*holdRemovalShare {
		t.Errorf("at 10: charged %.2f; a commander two hits away adds nothing", k)
	}
	off := DefaultConfig()
	off.KeepAnswersForLethalCommander = false
	_, st, _ = withWaitingCommander(t, 17)
	q := NewWithConfig(off)
	if k, _ := q.attackTaxHeldCost(st, m); k >= DefaultConfig().LethalBonus*holdRemovalShare {
		t.Errorf("switch off at 17: charged %.2f", k)
	}
}
