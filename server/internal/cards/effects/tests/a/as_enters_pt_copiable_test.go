package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.2: the copiable values are the printed ones "as modified ... by 'as ...
// enters' ... abilities that set power and toughness (and may also set
// additional characteristics)". A permanent already on the battlefield that
// becomes a copy of a 3/3 Primal Clay is a 3/3.

func copyA6CastClay(t *testing.T, g *game.Game, me *game.Player, pick int) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, pick)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// Control: the Mirror as a copy of a printed 3/3 is a 3/3, and the Clay is 3/3.
func TestCopyA6MirrorOfAPrintedThreeThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	mirror := effectstest.DcSeed(g, me.ID, "Mirage Mirror", "Artifact", effectstest.OracleMirageMirror, 0, 0)
	giant := effectstest.SeedCopyableCreature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	clay := copyA6CastClay(t, g, me, 0)
	if p, tt := effectstest.PtOf(t, g, clay); p != 3 || tt != 3 {
		t.Fatalf("the Clay is %d/%d, want 3/3", p, tt)
	}
	effectstest.MirageMirrorCopies(t, g, me, mirror, giant)
	if p, tt := effectstest.PtOf(t, g, mirror); p != 3 || tt != 3 {
		t.Errorf("the Mirror as Hill Giant is %d/%d, want 3/3", p, tt)
	}
}

func TestCopyA6MirrorOfAThreeThreePrimalClayIsAThreeThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	mirror := effectstest.DcSeed(g, me.ID, "Mirage Mirror", "Artifact", effectstest.OracleMirageMirror, 0, 0)
	clay := copyA6CastClay(t, g, me, 0)
	effectstest.MirageMirrorCopies(t, g, me, mirror, clay)
	if !g.Battlefield.Contains(mirror) {
		t.Fatal("the Mirror became a 0/0 Primal Clay and died, want a 3/3 Primal Clay")
	}
	if p, tt := effectstest.PtOf(t, g, mirror); p != 3 || tt != 3 {
		t.Errorf("the Mirror as a 3/3 Primal Clay is %d/%d, want 3/3", p, tt)
	}
}
