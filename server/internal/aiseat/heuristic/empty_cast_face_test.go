package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_cast_face_test.go is #8713: Config.RefuseUntargetedEmptyCast
// reads the purpose of the face being cast. Find // Finality's front
// half declares EmptyWhen "without_targets"; Finality, which has no
// target, does not, and a cast of it is priced as before. A face that
// declares it (Dust, an adventure) is refused with no target.

var withoutTargets = &protocol.PurposeView{EmptyWhen: "without_targets"}

// splitCard is a split card in seat 0's hand or graveyard, its front
// half's purpose on the card (as the view stamps it) and the other's on
// its face.
func splitCard(id, name string, front, back protocol.CardFaceView, frontPurpose *protocol.PurposeView) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: name, Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: front.TypeLine + " // " + back.TypeLine, ManaCost: front.ManaCost + " // " + back.ManaCost,
		Layout: "split", KnownByYou: true, Purpose: frontPurpose, Faces: []protocol.CardFaceView{front, back},
	}
}

func faceCast(t *testing.T, id, label, zone string, face int) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: label, Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": zone, "face": face}),
	}
}

func faceBoard(t *testing.T, hand, yard []protocol.CardView, moves ...legal.Move) aiseat.Input {
	t.Helper()
	me := newSeat(0, withHand(hand...), withGraveyard(yard...))
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(manaLands(10, 0, 90)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
}

func refusalOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.RefuseUntargetedEmptyCast = false
	return heuristic.NewWithConfig(cfg)
}

func TestTheOtherHalfIsNotReadAsTheFrontsEmptyCast(t *testing.T) {
	ff := splitCard(cardID(1), "Find // Finality",
		protocol.CardFaceView{Name: "Find", TypeLine: "Sorcery", ManaCost: "{B/G}{B/G}"},
		protocol.CardFaceView{Name: "Finality", TypeLine: "Sorcery", ManaCost: "{4}{B}{G}"}, withoutTargets)
	in := faceBoard(t, []protocol.CardView{ff}, nil,
		faceCast(t, cardID(1), "Cast Find", "hand", 0), faceCast(t, cardID(1), "Cast Finality", "hand", 1))
	if on, off := rankValue(t, heuristic.New(), in, "Cast Finality"), rankValue(t, refusalOff(), in, "Cast Finality"); on != off {
		t.Errorf("Finality, which has no target, is priced %.2f, %.2f with the refusal off: want the same", on, off)
	}
	if on, off := rankValue(t, heuristic.New(), in, "Cast Find"), rankValue(t, refusalOff(), in, "Cast Find"); on >= 0 || on >= off {
		t.Errorf("Find with no target is priced %.2f (%.2f off): want it below passing", on, off)
	}
}

func TestAFaceThatDeclaresItIsRefusedWithNoTarget(t *testing.T) {
	gd := splitCard(cardID(1), "Grind // Dust",
		protocol.CardFaceView{Name: "Grind", TypeLine: "Sorcery", ManaCost: "{1}{B}"},
		protocol.CardFaceView{Name: "Dust", TypeLine: "Sorcery", ManaCost: "{3}{W}", Purpose: withoutTargets}, withoutTargets)
	in := faceBoard(t, nil, []protocol.CardView{gd}, faceCast(t, cardID(1), "Cast Dust", "graveyard", 1))
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want the pass: Dust with no target does nothing", chose(t, in, d), d.Reason)
	}
	if d := decide(t, refusalOff(), in); d.Index != 1 {
		t.Errorf("with the refusal off chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
	// An adventurer: the creature is cast as before, its adventure with no
	// target is refused.
	bb := protocol.CardView{InstanceID: cardID(2), Name: "Bellowing Bruiser", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Creature — Ogre", ManaCost: "{4}{R}", Power: 5, Toughness: 4, Layout: "adventure", KnownByYou: true,
		Faces: []protocol.CardFaceView{{Name: "Bellowing Bruiser", TypeLine: "Creature — Ogre", ManaCost: "{4}{R}", Power: 5, Toughness: 4},
			{Name: "Beat a Path", TypeLine: "Instant — Adventure", ManaCost: "{2}{R}", Purpose: withoutTargets}}}
	in = faceBoard(t, []protocol.CardView{bb}, nil, faceCast(t, cardID(2), "Cast Beat a Path", "hand", 1), faceCast(t, cardID(2), "Cast Bellowing Bruiser", "hand", 0))
	if on := rankValue(t, heuristic.New(), in, "Cast Beat a Path"); on >= 0 {
		t.Errorf("Beat a Path with no target is priced %.2f: want it below passing", on)
	}
	if on, off := rankValue(t, heuristic.New(), in, "Cast Bellowing Bruiser"), rankValue(t, refusalOff(), in, "Cast Bellowing Bruiser"); on != off {
		t.Errorf("the creature face is priced %.2f, %.2f with the refusal off: want the same", on, off)
	}
}
