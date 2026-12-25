package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// copy_entry_filter_8183_test.go pins #8183, CR 614.12: once the copy is
// chosen (CR 616.1c, #8182), the other entry replacements read the
// permanent as the copy it will be, not the card on the stack.

func metamorphCopyOfSolRing(t *testing.T, enchantment, oracle string) game.Card {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushPermanentForTest(g, opp.ID, enchantment, oracle, "Enchantment")
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Sol Ring", TypeLine: "Artifact", OracleID: "oracle-sol-ring",
		Owner: active.ID, Controller: active.ID,
	})
	id := effectstest.CastCatalogSpell(t, g, "Phyrexian Metamorph",
		"Artifact Creature — Phyrexian Shapeshifter", effectstest.OracleMetamorph, nil)
	resolveCopyFirst(t, g, rock)
	got := effectstest.CopyBattlefieldCard(t, g, id)
	if got.Name != "Sol Ring" {
		t.Fatalf("name = %q, want the copy to have landed", got.Name)
	}
	return got
}

// TestMetamorphCopyingAnArtifactIgnoresAuthority: as a copy of Sol Ring the
// Metamorph is no creature, so "creatures your opponents control enter
// tapped" doesn't apply. On develop it entered tapped in either order.
func TestMetamorphCopyingAnArtifactIgnoresAuthority(t *testing.T) {
	if got := metamorphCopyOfSolRing(t, "Authority of the Consuls", effectstest.AuthorityOfTheConsulsOracle); got.Tapped {
		t.Error("the Sol Ring copy entered tapped: Authority read the artifact creature on the stack")
	}
}

// TestMetamorphCopyingAnArtifactStillEntersTappedUnderKismet is the guard:
// Kismet taps artifacts too.
func TestMetamorphCopyingAnArtifactStillEntersTappedUnderKismet(t *testing.T) {
	if got := metamorphCopyOfSolRing(t, "Kismet", effectstest.KismetOracle); !got.Tapped {
		t.Error("the Sol Ring copy entered untapped under Kismet")
	}
}
