package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// combined_view_test.go — S8-18: a combined creature on the wire is marked
// combined, and its merged_from lists each card as itself.

func TestACombinedCreatureShowsItsCardsAsThemselves(t *testing.T) {
	g, me, opp := attachTable(t)
	angel, elf := uuid.New(), uuid.New()
	known := map[uuid.UUID]bool{me.ID: true, opp.ID: true}
	combined := "Serra Angel" + game.CombinedNameSeparator + "Elvish Visionary"
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{
			InstanceID: angel, Name: combined, ScryfallID: "angel", Combined: true,
			TypeLine: "Creature — Angel Elf Shaman", Power: 5, Toughness: 5,
			Owner: opp.ID, Controller: me.ID, KnownBy: known,
			PrintedSelf: &game.PrintedValues{Name: "Serra Angel", ScryfallID: "angel", TypeLine: "Creature — Angel", ManaCost: "{3}{W}{W}", Power: 4, Toughness: 4},
			MergedFrom: []game.Card{
				{InstanceID: angel, Name: combined, ScryfallID: "angel", Combined: true, TypeLine: "Creature — Angel Elf Shaman", Power: 5, Toughness: 5, Owner: opp.ID},
				{InstanceID: elf, Name: "Elvish Visionary", ScryfallID: "elf", TypeLine: "Creature — Elf Shaman", ManaCost: "{1}{G}", Power: 1, Toughness: 1, Owner: me.ID},
			},
		})
	})
	for _, viewer := range allViewers(g) {
		c := fieldCardView(t, g, viewer, angel)
		if !c.Combined {
			t.Errorf("viewer %q: not marked combined", viewer)
		}
		if len(c.MergedFrom) != 2 || c.MergedFrom[0].Name != "Serra Angel" || c.MergedFrom[0].Power != 4 || c.MergedFrom[1].Name != "Elvish Visionary" {
			t.Errorf("viewer %q: merged_from %+v, want each card as itself", viewer, c.MergedFrom)
		}
	}
}
