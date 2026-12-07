package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// drawn_together_test.go — S82 seam S8-35 (#6479): Drawn Together's
// as-enters artist and its anthem, through the engine.

const drawnTogetherOracle = "712590a9-71ac-4a82-b9de-b256bf42a3be"

func TestDrawnTogetherPumpsCreaturesWithArtByTheChosenArtist(t *testing.T) {
	effectstest.InstallArtists(t, "Rebecca Guay", "Mark Tedin")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.PushArtCreature(g, me.ID, "Guay Bear", "Rebecca Guay", 2, 2)
	theirs := effectstest.PushArtCreature(g, opp.ID, "Guay Elf", "Rebecca Guay & Mark Tedin", 1, 1)
	other := effectstest.PushArtCreature(g, me.ID, "Tedin Bear", "Mark Tedin", 2, 2)
	none := effectstest.PushArtCreature(g, me.ID, "Token", "", 2, 2)

	effectstest.CastCatalogSpell(t, g, "Drawn Together", "Enchantment", drawnTogetherOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Before the artist is chosen nobody gets the bonus.
	if p, _ := effectstest.EoeCDPT(t, g, mine); p != 2 {
		t.Fatalf("pumped before an artist was chosen: power %d", p)
	}
	effectstest.AnswerWord(t, g, me.ID, "rebecca guay")

	for _, tc := range []struct {
		label string
		id    [16]byte
		p, tg int
	}{
		{"mine", mine, 4, 4},
		{"an opponent's with a shared credit", theirs, 3, 3},
		{"another artist's", other, 2, 2},
		{"no printing", none, 2, 2},
	} {
		p, tg := effectstest.EoeCDPT(t, g, tc.id)
		if p != tc.p || tg != tc.tg {
			t.Errorf("%s: %d/%d, want %d/%d", tc.label, p, tg, tc.p, tc.tg)
		}
	}
}
