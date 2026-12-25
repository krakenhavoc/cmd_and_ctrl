package testsg

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// graveyard_copy_legal_test.go — bot87: the legal-move list for a
// copy_target prompt offered only candidates on the battlefield, so Body
// Double's creature cards in a graveyard (#4797) were never a move. A bot
// seat, which picks from that list, could only decline, and its Body
// Double entered as a 0/0 and died (bot87 seed 8700004, turn 7: Birds of
// Paradise in an opponent's graveyard, "don't copy anything" the only move).

func TestGraveyardCopyBodyDoubleLegalMovesOfferTheGraveyardCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.GraveyardCreature(opp, "Hill Giant", "Giant", 3, 3)

	effectstest.CastGraveyardCopier(t, g, "Body Double", "Creature — Shapeshifter", bodyDoubleOracle, 0, 0)
	prompt := effectstest.WaitForCopyPrompt(t, g)

	var labels []string
	found := false
	for _, m := range legal.EnumerateFor(g, prompt.Chooser) {
		if m.Type != legal.TypeResolveChoice {
			continue
		}
		labels = append(labels, m.Label)
		if strings.HasSuffix(m.Label, ": copy Hill Giant") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the legal moves should offer copying the Hill Giant card in a graveyard, got %q", labels)
	}
}
