package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// exact_total_modes_view_test.go — S9-12: "Choose any number of modes
// that total exactly 4" rides `modes.exact_total` beside the total in
// `modes.pawprints`, on the asking seat's copy and the public one.

func TestModeSpecViewCarriesAnExactModeTotal(t *testing.T) {
	const oracle = "test-view-exact-total"
	g := buildActiveGame(t)
	me := g.Seats[0]
	prev := game.CatalogModeSpec
	spec := &game.ModeSpec{
		Prompt: "Choose any number of modes that total exactly 4", Min: 1, Max: 4, Repeatable: true, Pawprints: 4, ExactTotal: true,
		Options: []game.ModeOption{{Label: "A.", Pawprints: 1}, {Label: "B.", Pawprints: 2}, {Label: "C.", Pawprints: 4}},
	}
	game.CatalogModeSpec = func(id string) *game.ModeSpec {
		if id != oracle {
			return nil
		}
		return spec
	}
	t.Cleanup(func() { game.CatalogModeSpec = prev })

	spell := game.NewCard("Exact Total Test", me.ID)
	spell.TypeLine = "Sorcery"
	spell.OracleID = oracle
	spell.KnownBy = map[uuid.UUID]bool{me.ID: true}
	me.Hand.PushTop(spell)

	m := handModes(t, g, me, 0, spell.InstanceID)
	if m == nil || !m.ExactTotal || m.Pawprints != 4 || m.Options[2].Pawprints != 4 {
		t.Fatalf("modes = %+v, want an exact total of 4", m)
	}
	if pub := publicModeSpec(m); !pub.ExactTotal {
		t.Error("the exact total is printed text and should survive on the public copy")
	}
}
