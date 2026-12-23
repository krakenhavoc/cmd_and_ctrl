package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_cast_body_test.go pins Config.DoomedCastBodies (#7461, #3615
// judged44): a creature the bot casts into its own Marauding Raptor's
// entering damage keeps no body.

func doomedCastBodiesOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.DoomedCastBodies = false
	return heuristic.NewWithConfig(off)
}

// raptorHand is judged-d1c33589-1332-s3's hand: Malcolm, Keen-Eyed
// Navigator (2/2 flier), Benthic Biomancer (1/1), Pitiless Plunderer
// (1/4) and Seafloor Oracle (2/3).
func raptorHand() []protocol.CardView {
	malcolm := creature(cardID(41), 0, "Malcolm, Keen-Eyed Navigator", 2, 2, keywords("flying"))
	malcolm.ManaCost = "{2}{U}"
	malcolm.TypeLine = "Legendary Creature — Bird Pirate"
	bio := creature(cardID(42), 0, "Benthic Biomancer", 1, 1)
	bio.ManaCost = "{U}"
	bio.TypeLine = "Creature — Merfolk Wizard Mutant"
	plunderer := creature(cardID(43), 0, "Pitiless Plunderer", 1, 4)
	plunderer.ManaCost = "{3}{B}"
	plunderer.TypeLine = "Creature — Human Pirate"
	oracle := creature(cardID(44), 0, "Seafloor Oracle", 2, 3)
	oracle.ManaCost = "{2}{U}{U}"
	oracle.TypeLine = "Creature — Merfolk Wizard"
	return []protocol.CardView{malcolm, bio, plunderer, oracle}
}

func raptorBoard(withRaptor bool, hand ...protocol.CardView) protocol.GameView {
	bf := []protocol.CardView{}
	for i := 0; i < 5; i++ {
		bf = append(bf, manaLand(cardID(60+i), 0, "Island", "Basic Land — Island", "{U}"))
	}
	if withRaptor {
		bf = append(bf, maraudingRaptor(cardID(2)))
	}
	bf = append(bf, creature(cardID(3), 1, "Their Bear", 2, 2))
	return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
}

func raptorMoves(t *testing.T, hand []protocol.CardView) []legal.Move {
	moves := []legal.Move{passMove(0)}
	for _, c := range hand {
		moves = append(moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
	}
	return moves
}

// judged-d1c33589-1332-s3: with its own Raptor out the bot cast Malcolm
// and Benthic Biomancer, which both died as they entered. Plunderer and
// Oracle survive the 2.
func TestNoCreatureIsCastIntoTheBotsOwnRaptor(t *testing.T) {
	hand := raptorHand()
	moves := raptorMoves(t, hand)
	in := input(0, raptorBoard(true, hand...), moves...)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got != "Cast Pitiless Plunderer" && got != "Cast Seafloor Oracle" && got != passMove(0).Label {
		t.Errorf("chose %q, want Plunderer, Oracle or pass: Malcolm and the Biomancer die to the Raptor", got)
	}
	pol, off := heuristic.New(), doomedCastBodiesOff()
	v := raptorBoard(true, hand...)
	for i, name := range []string{"Malcolm", "Benthic Biomancer"} {
		on, was := castValue(t, pol, v, moves, i+1), castValue(t, off, v, moves, i+1)
		if on >= was {
			t.Errorf("%s: %.2f with DoomedCastBodies, %.2f without: want lower, its body dies", name, on, was)
		}
		if pass := castValue(t, pol, v, moves, 0); on >= pass {
			t.Errorf("%s: %.2f, not below the pass at %.2f", name, on, pass)
		}
	}
	for i, name := range []string{"Pitiless Plunderer", "Seafloor Oracle"} {
		on, was := castValue(t, pol, v, moves, i+3), castValue(t, off, v, moves, i+3)
		if on != was {
			t.Errorf("%s survives the 2: %.2f with DoomedCastBodies, %.2f without", name, on, was)
		}
	}
	// Without the Raptor, Malcolm keeps its price.
	alone := raptorBoard(false, hand...)
	if on, was := castValue(t, pol, alone, moves, 1), castValue(t, off, alone, moves, 1); on != was {
		t.Errorf("without the Raptor Malcolm is %.2f, %.2f with the switch off", on, was)
	}
}

// Its enters effect keeps its price: a doomed 1/1 that draws a card is
// worth the draw more than one that does not.
func TestDoomedCastKeepsItsEntersEffect(t *testing.T) {
	plain := creature(cardID(41), 0, "Plain Merfolk", 1, 1)
	drawer := creature(cardID(42), 0, "Drawing Merfolk", 1, 1)
	drawer.Purpose = &protocol.PurposeView{Draws: 1}
	moves := raptorMoves(t, []protocol.CardView{plain, drawer})
	v := raptorBoard(true, plain, drawer)
	pol := heuristic.New()
	if d, p := castValue(t, pol, v, moves, 2), castValue(t, pol, v, moves, 1); d <= p {
		t.Errorf("the drawing 1/1 is %.2f, the plain one %.2f: the draw is kept", d, p)
	}
}

// An indestructible creature, or one with protection, does not die.
func TestDoomedCastSparesIndestructible(t *testing.T) {
	ind := creature(cardID(41), 0, "Sturdy Bear", 2, 2, keywords("indestructible"))
	moves := raptorMoves(t, []protocol.CardView{ind})
	v := raptorBoard(true, ind)
	if on, was := castValue(t, heuristic.New(), v, moves, 1), castValue(t, doomedCastBodiesOff(), v, moves, 1); on != was {
		t.Errorf("an indestructible 2/2 is %.2f, %.2f with the switch off", on, was)
	}
}
