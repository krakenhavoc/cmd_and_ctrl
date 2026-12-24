package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_flip_test.go is #7585's Config.FaceDownKeepsFlip.

const (
	survivalistUp   = "Cast Ainok Survivalist"
	survivalistDown = "Cast Ainok Survivalist (Megamorph — cast face down {3})"
)

// survivalistTable is judged-3ded498a-440-s2 cut down: three open lands,
// an empty board, Ainok Survivalist castable for {1}{G} or face down for
// {3}, and an opponent's Mind Stone. targets is what the server lists for
// its turned-face-up trigger.
func survivalistTable(t *testing.T, targets ...string) aiseat.Input {
	t.Helper()
	dog := creature(cardID(1), 0, "Ainok Survivalist", 2, 1)
	dog.ManaCost = "{1}{G}"
	dog.AlternativeCosts = []protocol.AlternativeCostView{{
		Key: "megamorph", Label: "Megamorph — cast face down {3}", ManaCost: "{3}", TurnedUpTargets: targets,
	}}
	stone := protocol.CardView{InstanceID: cardID(20), Name: "Mind Stone", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Artifact", ManaCost: "{2}", KnownByYou: true}
	own := protocol.CardView{InstanceID: cardID(21), Name: "Relic", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{1}", KnownByYou: true}
	up := castMove(t, 0, dog.InstanceID, survivalistUp)
	up.Cost = &legal.MoveCost{Mana: "{1}{G}"}
	down := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: survivalistDown,
		Source: uuid.MustParse(dog.InstanceID), Cost: &legal.MoveCost{Mana: "{3}"},
		Params: mustJSON(t, map[string]any{"instance_id": dog.InstanceID, "from_zone": "hand", "alternative_cost": "megamorph"}),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(dog)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{stone, own}, manaLands(3, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"))
	return input(0, v, passMove(0), up, down)
}

func TestFaceDownCastKeepsTheFlipTrigger(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.FaceDownKeepsFlip = false
	off := heuristic.NewWithConfig(cfg)
	for _, tc := range []struct {
		name    string
		targets []string
		want    string
	}{
		{"an opponent's Mind Stone to destroy", []string{cardID(20)}, survivalistDown},
		{"nothing to destroy", nil, survivalistUp},
		{"a list that names the bot's own permanent", []string{cardID(20), cardID(21)}, survivalistUp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := survivalistTable(t, tc.targets...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, off, in)); got != survivalistUp {
				t.Errorf("with the switch off chose %q, want %q: the test shows nothing", got, survivalistUp)
			}
		})
	}
}

func TestFaceDownKeepsFlipIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().FaceDownKeepsFlip || !heuristic.DefaultConfig().FaceDownKeepsFlip {
		t.Error("FaceDownKeepsFlip must be on in DefaultConfig and off in BaselineConfig")
	}
}
