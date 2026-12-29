package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap104_artifact_ability_test.go — #9960: under Tezzeret, Betrayer
// of Flesh ("The first activated ability of an artifact you activate each
// turn costs {2} less to activate"), an auto-paid ability of an artifact
// took the discount, and the artifact mana ability the auto-tapper
// activated to pay it took it too.
//
// The announced ability comes first (CR 602.2b, priced by CR 601.2f); the
// mana abilities activated while its cost is paid (CR 601.2g) come after
// it, so none of them is the turn's first. Jayemdae Tome's "{4}, {T}: Draw
// a card" costs {2}, and a Dimir Signet that pays it costs its full {1}.

const tap104JayemdaeTome = "39ee576a-0803-4063-9c84-f2b537e4d44c"

// tap104Board is Tezzeret (or not), Jayemdae Tome, a Dimir Signet and
// `islands` Islands. It returns the Tome.
func tap104Board(t *testing.T, tezzeret bool, islands int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	if tezzeret {
		effectstest.PushWalkerForTest(g, me.ID, "Tezzeret, Betrayer of Flesh", effectstest.TezzeretBetrayOracle, 4)
	}
	tome := effectstest.PushCatalogPermanent(g, me.ID, "Jayemdae Tome", "Artifact", tap104JayemdaeTome, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Dimir Signet", "Artifact", tap103DimirSignet, false)
	for range islands {
		effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	}
	return g, me, tome
}

// tap104Probe asks the move list whether the Tome's ability is offered,
// dispatches every offered activation on a clone, and makes the strict
// auto-tapped activation on the game itself. It fails unless the three
// agree, and returns the answer.
func tap104Probe(t *testing.T, g *game.Game, me *game.Player, tome uuid.UUID, what string) bool {
	t.Helper()
	offered := 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Source != tome || m.Type != legal.TypeActivateAbility {
			continue
		}
		offered++
		if err := actions.Dispatch(g.Clone(), actions.Action{Type: actions.Type(m.Type), Player: me.ID, Caller: me.ID, Params: m.Params}); err != nil {
			t.Errorf("%s: an offered activation was refused: %v (params %s)", what, err, m.Params)
		}
	}
	err := g.ActivateCatalogAbility(me.ID, tome, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true})
	if (offered > 0) != (err == nil) {
		t.Fatalf("%s: the move list offers the Tome %d times, the activation says %v", what, offered, err)
	}
	return err == nil
}

func tap104Tapped(g *game.Game) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Tapped {
			n++
		}
	}
	return n
}

// The issue's board: the Signet alone can't fund its own {1}, so the
// Tome's {2} is out of reach, and nothing is tapped.
func TestAutoTapTezzeretArtifactAbilityPaysFullForItsSignet(t *testing.T) {
	g, me, tome := tap104Board(t, true, 0)
	if tap104Probe(t, g, me, tome, "Tezzeret, Tome and a Signet") {
		t.Fatal("the Tome's {2} was paid by one Signet: the Signet's {1} took the discount too")
	}
	if n := tap104Tapped(g); n != 0 {
		t.Errorf("%d permanents tapped by a refused activation, want 0", n)
	}
	if n := g.ArtifactActivationsThisTurn(me.ID); n != 0 {
		t.Errorf("artifact activations this turn = %d, want 0", n)
	}
}

// With an Island beside it the Island funds the Signet's {1} and the
// Signet's {U}{B} pays the Tome's {2}.
func TestAutoTapTezzeretArtifactAbilityIslandFundsTheSignet(t *testing.T) {
	g, me, tome := tap104Board(t, true, 1)
	if !tap104Probe(t, g, me, tome, "Tezzeret, Tome, Signet and an Island") {
		t.Fatal("the Tome's {2} is payable: the Island funds the Signet")
	}
	if n := g.ArtifactActivationsThisTurn(me.ID); n != 2 {
		t.Errorf("artifact activations this turn = %d, want 2 (the Tome and the Signet)", n)
	}
	if p := g.PlayerByID(me.ID); len(p.ManaPool) != 0 {
		t.Errorf("pool after = %v, want empty: the Signet's two mana pay the {2}", p.ManaPool)
	}
}

// Guard: without Tezzeret the Tome costs {4}; an Island and a Signet make
// two mana, three Islands and a Signet make four.
func TestAutoTapNoTezzeretTomeCostsFour(t *testing.T) {
	g, me, tome := tap104Board(t, false, 1)
	if tap104Probe(t, g, me, tome, "no Tezzeret, one Island") {
		t.Fatal("four mana from an Island and a Signet")
	}
	g, me, tome = tap104Board(t, false, 3)
	if !tap104Probe(t, g, me, tome, "no Tezzeret, three Islands") {
		t.Fatal("{4} from three Islands and a Signet")
	}
}

// Clicked by hand, the Signet is the turn's first artifact activation and
// takes the discount; the Tome then costs {4} (#9960: unchanged).
func TestAutoTapTezzeretSignetByHandThenTome(t *testing.T) {
	g, me, tome := tap104Board(t, true, 2)
	var signet uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Dimir Signet" {
			signet = c.InstanceID
		}
	}
	if err := g.ActivateManaAbility(me.ID, signet, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("the Signet by hand, free under Tezzeret: %v", err)
	}
	if !tap104Probe(t, g, me, tome, "the Signet first, by hand") {
		t.Fatal("{4} from the Signet's {U}{B} and two Islands")
	}
}

// Two Signets and an Island: neither Signet is discounted, so one Signet
// funded by the Island pays the Tome's {2}.
func TestAutoTapTezzeretTomeWithTwoSignets(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushWalkerForTest(g, me.ID, "Tezzeret, Betrayer of Flesh", effectstest.TezzeretBetrayOracle, 4)
	effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	tome := effectstest.PushCatalogPermanent(g, me.ID, "Jayemdae Tome", "Artifact", tap104JayemdaeTome, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Dimir Signet", "Artifact", tap103DimirSignet, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Dimir Signet", "Artifact", tap103DimirSignet, false)
	if !tap104Probe(t, g, me, tome, "two Signets and an Island") {
		t.Fatal("the Tome's {2} is payable from the Island and one Signet")
	}
	if n := g.ArtifactActivationsThisTurn(me.ID); n != 2 {
		t.Errorf("artifact activations this turn = %d, want 2", n)
	}
}
