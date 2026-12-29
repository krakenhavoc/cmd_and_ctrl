package heuristic

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// minus_x_pick_internal_test.go pins Config.PriceMinusXPumps
// (minus_x_pick.go, #10157): a +X/-X pick the -X kills is in killedPicks,
// read through entryAtX as the crack-back relief (#10143) reads a row.

// chatterfangKills is the picks of Chatterfang's row at X that
// killedPicks names, on seed 2929302's board in small: Chatterfang and
// three Squirrels against Falkenrath Noble (2/2) and a 5/5.
func chatterfangKills(t *testing.T, cfg Config, x int, picks ...int) []string {
	t.Helper()
	me, opp := uuid.MustParse("00000000-0000-0000-0000-000000000000"), uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id := func(n int) string { return fmt.Sprintf("10000000-0000-0000-0000-%012d", n) }
	body := func(n int, ctl uuid.UUID, name string, p, tough int) protocol.CardView {
		return protocol.CardView{InstanceID: id(n), Name: name, Owner: ctl.String(), Controller: ctl.String(),
			TypeLine: "Creature — Test", Power: p, Toughness: tough, KnownByYou: true}
	}
	cf := body(1, me, "Chatterfang, Squirrel General", 3, 3)
	cf.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{B}, Sacrifice X Squirrels: Target creature gets +X/-X until end of turn.", ManaCost: "{B}",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{UntilEndOfTurn: "benefit", PumpPowerIsX: true, PumpToughnessIsMinusX: true}}},
	}}
	bf := []protocol.CardView{cf, body(2, me, "Squirrel", 1, 1), body(3, me, "Squirrel", 1, 1), body(4, me, "Squirrel", 1, 1),
		body(900, opp, "Falkenrath Noble", 2, 2), body(901, opp, "Craterhoof Behemoth", 5, 5)}
	seat := func(id uuid.UUID, i int) protocol.PlayerView {
		return protocol.PlayerView{ID: id.String(), Seat: i, Life: 20, MaxHandSize: 7,
			Library: protocol.ZoneView{Kind: "library", Count: 40}, Hand: protocol.ZoneView{Kind: "hand"},
			Graveyard: protocol.ZoneView{Kind: "graveyard"}, Command: protocol.ZoneView{Kind: "command"}}
	}
	view := protocol.GameView{ID: uuid.Nil.String(), State: "active",
		Seats:       []protocol.PlayerView{seat(me, 0), seat(opp, 1)},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Count: len(bf), Cards: bf},
		Stack:       protocol.ZoneView{Kind: "stack"}, Exile: protocol.ZoneView{Kind: "exile"},
		Turn: protocol.TurnView{Seq: 9, Number: 9, ActiveSeat: 0, PriorityHolder: 0, Step: "postcombat_main"}}
	p := NewWithConfig(cfg)
	st := p.newState(aiseat.Input{View: view, Seat: me})
	var targets []targetRef
	for _, n := range picks {
		targets = append(targets, targetRef{Kind: "card", ID: id(n)})
	}
	src := st.bf[cf.InstanceID]
	var names []string
	for _, k := range p.killedPicks(st, targets, func(t targetRef) *protocol.TargetPurposeView {
		return entryAtX(rowEntryFor(src, 0, t), x, true)
	}, src) {
		names = append(names, st.bf[k.ID].Name)
	}
	return names
}

// seed 2929302: X=3 at Falkenrath Noble kills it; X=1 doesn't, nor does
// X=3 kill the 5/5. Off, no pick is a kill.
func TestChatterfangMinusXIsAKill(t *testing.T) {
	cfg := DefaultConfig()
	if got := chatterfangKills(t, cfg, 3, 900); len(got) != 1 || got[0] != "Falkenrath Noble" {
		t.Errorf("X=3 at the Noble kills %v, want [Falkenrath Noble]", got)
	}
	if got := chatterfangKills(t, cfg, 1, 900); len(got) != 0 {
		t.Errorf("X=1 at the 2/2 Noble kills %v, want none", got)
	}
	if got := chatterfangKills(t, cfg, 3, 901); len(got) != 0 {
		t.Errorf("X=3 at a 5/5 kills %v, want none", got)
	}
	off := DefaultConfig()
	off.PriceMinusXPumps = false
	if got := chatterfangKills(t, off, 3, 900); len(got) != 0 {
		t.Errorf("switch off: X=3 at the Noble kills %v, want none as before", got)
	}
}
