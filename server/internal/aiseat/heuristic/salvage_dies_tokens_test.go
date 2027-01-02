package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_dies_tokens_test.go is #10452 (salvage_doom_return.go): an exile
// salvage of the bot's own doomed creature forfeits the tokens its own
// death would have made.

// idolSalvageTable is data204's seed 20400502, round 11, seq 689: seat 1
// casts a removal at the bot's attacking Ancient Stone Idol, a 12/12 whose
// death makes a 6/12 Construct, and the bot (seat 0) holds Unexplained
// Absence (an exile that cloaks a face-down 2/2 for its pick) or Pongify.
// exile says whether the dooming spell exiles (Anguished Unmaking) or
// destroys (Swift End).
func idolSalvageTable(t *testing.T, exile bool, salvage protocol.CardView) aiseat.Input {
	t.Helper()
	idol := creature(cardID(40), 0, "Ancient Stone Idol", 12, 12, keywords("trample"))
	idol.ManaCost = "{10}"
	idol.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a 6/12 Construct", Dies: true,
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 6, CreatureTokenToughness: 12,
			CreatureTokenKeywords: "trample", Fires: "self_dies"}}}
	name, purpose := "Swift End", &protocol.PurposeView{Answers: &[]string{"remove"}}
	if exile {
		name, purpose = "Anguished Unmaking", &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	}
	doom := spell(cardID(30), 1, name, "{1}{B}{B}")
	doom.Purpose = purpose
	item := protocol.StackItemView{ID: doom.InstanceID, Kind: "spell", Controller: doom.Controller, SourceCardID: doom.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: idol.InstanceID}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(20), withHand(salvage)), newSeat(1, withLife(14), withHandCount(4))},
		withBattlefield(idol, land(cardID(50), 0), land(cardID(51), 0), land(cardID(52), 0), land(cardID(53), 0),
			creature(cardID(60), 1, "Bloodtracker", 4, 4, keywords("flying"))),
		withTurn(11, 0, "declare_attackers"),
		withStack(doom), withStackItems(item),
	)
	return input(0, v, passMove(0), castMove(t, 0, salvage.InstanceID, "Salvage Idol", cardTarget(idol.InstanceID)))
}

// idolAbsence is an exile whose pick's controller cloaks a face-down 2/2.
func idolAbsence(id string) protocol.CardView {
	c := spell(id, 0, "Unexplained Absence", "{3}{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true, Targets: &[]protocol.TargetPurposeView{{
		Slot: 0, Returns: &protocol.TargetReturnView{FaceDown: 1},
	}}}
	return c
}

// Swift End kills the Idol, which leaves a 6/12. Exiling it first leaves a
// 2/2 for a card: the pass keeps Unexplained Absence.
func TestExileSalvageKeepsTheDoomedCreaturesDeathTokens(t *testing.T) {
	in := idolSalvageTable(t, false, idolAbsence(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("Swift End at the Idol: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.SalvageNetsDoomReturn = false })
	if got := chose(t, in, decide(t, off, in)); got != "Salvage Idol" {
		t.Errorf("with SalvageNetsDoomReturn off it chose %q, want the salvage, the miss", got)
	}
}

// Anguished Unmaking exiles the Idol and gives nothing back, so no
// Construct comes: the salvage still goes, as #7206 prices it.
func TestExileSalvageStillGoesUnderAnExileDoom(t *testing.T) {
	in := idolSalvageTable(t, true, idolAbsence(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Salvage Idol" {
		t.Errorf("Anguished Unmaking at the Idol: the heuristic chose %q, want the salvage", got)
	}
}

// Pongify destroys the Idol too, so the Construct comes either way and only
// the Ape is new: the salvage still goes.
func TestDestroySalvageStillGoesUnderADestroyDoom(t *testing.T) {
	in := idolSalvageTable(t, false, pongify(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Salvage Idol" {
		t.Errorf("Pongify under Swift End: the heuristic chose %q, want the salvage", got)
	}
}
