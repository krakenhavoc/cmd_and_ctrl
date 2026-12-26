package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap41_reducer_cast_test.go — tap41. A payment for a permanent
// spell that makes held cards cheaper (Foundry Inspector, an artifact that
// affinity counts) judged the held cards at today's costs only. With three
// Islands and Mind Stone, Foundry Inspector {3} was paid with the three
// Islands: Emry, Lurker of the Loch costs {1}{U} beside Mind Stone, so no
// payment kept it payable now, and the tie went to sparing the utility
// rock. Once the Inspector resolves Emry costs {U}, and only an Island
// pays it (seed 41414214, turn 10).

const (
	tap41FoundryInspectorOracle = "18f22960-87ec-43cd-82ea-ec5cabf49ad3"
	tap41EmryOracle             = "da3e7d3d-2ca0-40c3-9602-fca37c92f507"
)

func tap41InspectorBoard(t *testing.T) (g *game.Game, me *game.Player, islands []uuid.UUID, stone, inspector uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for range 3 {
		islands = append(islands, effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false))
	}
	stone = effectstest.PushCatalogPermanent(g, me.ID, "Mind Stone", "Artifact", effectstest.MindStoneOracle, false)
	inspector = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: inspector, Name: "Foundry Inspector", TypeLine: "Artifact Creature — Construct",
		OracleID: tap41FoundryInspectorOracle, ManaCost: "{3}", Power: 3, Toughness: 2, Owner: me.ID, Controller: me.ID})
	return g, me, islands, stone, inspector
}

func tap41PushEmry(me *game.Player) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Emry, Lurker of the Loch", TypeLine: "Legendary Creature — Merfolk Wizard",
		OracleID: tap41EmryOracle, ManaCost: "{2}{U}", Power: 1, Toughness: 2, Owner: me.ID, Controller: me.ID})
	return id
}

func tap41UntappedIslands(t *testing.T, g *game.Game, islands []uuid.UUID) int {
	t.Helper()
	n := 0
	for _, id := range islands {
		if c, ok := g.LookupCardForEffect(id); ok && !c.Tapped {
			n++
		}
	}
	return n
}

// The filed board: Mind Stone pays beside two Islands, and Emry is cast
// for {U} from the third once the Inspector is out.
func TestAutoTapKeepsTheIslandForACardTheReducerBeingCastBringsIntoReach(t *testing.T) {
	g, me, islands, stone, inspector := tap41InspectorBoard(t)
	emry := tap41PushEmry(me)
	tap41Cast(t, g, me, inspector, "Foundry Inspector")
	assertTapped(t, g, stone, true, "Mind Stone")
	if n := tap41UntappedIslands(t, g, islands); n != 1 {
		t.Fatalf("untapped Islands after Foundry Inspector = %d, want 1", n)
	}
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, emry, "Emry after Foundry Inspector")
}

// With nothing held, three Islands paying the {3} would leave nothing for
// Mind Stone's {1} draw, so keeping the rock back (#6690) keeps nothing.
// tap63 (#8507): Mind Stone pays, and an Island's {U} stays open.
func TestAutoTapReducerCastPaysWithMindStoneWhenNothingLeftFundsIt(t *testing.T) {
	g, me, islands, stone, inspector := tap41InspectorBoard(t)
	tap41Cast(t, g, me, inspector, "Foundry Inspector")
	assertTapped(t, g, stone, true, "Mind Stone")
	if n := tap41UntappedIslands(t, g, islands); n != 1 {
		t.Fatalf("untapped Islands after Foundry Inspector = %d, want 1", n)
	}
}
