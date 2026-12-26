package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8402: Abdel Adrian's enters pick is priced, so a body a Soldier beats is
// exiled, and its Background and an Oblivion Ring never are.

// abdelLabel is the answer's label: the names it exiles.
func abdelLabel(cs ...protocol.CardView) string {
	if len(cs) == 0 {
		return "exile nothing"
	}
	l := "exile"
	for _, c := range cs {
		l += " " + c.Name
	}
	return l
}

func abdelPick(t *testing.T, offered []protocol.CardView, answers [][]protocol.CardView) (string, string, string) {
	t.Helper()
	abdel := creature(cardID(80), 0, "Abdel Adrian, Gorion's Ward", 4, 4)
	ch := protocol.PendingChoiceView{ID: cardID(90), Chooser: seatID(0).String(), Kind: "choose_cards", Source: abdel.InstanceID,
		Reason:    "Abdel Adrian — exile any number of other nonland permanents you control until he leaves the battlefield",
		Options:   offered,
		ChooseMin: 0, ChooseMax: len(offered)}
	var moves []legal.Move
	for _, a := range answers {
		ids := []string{}
		for _, c := range a {
			ids = append(ids, c.InstanceID)
		}
		moves = append(moves, choiceMove(t, 0, ch.ID, abdelLabel(a...), map[string]any{"card_ids": ids}))
	}
	bf := append([]protocol.CardView{abdel, land(cardID(2), 0), land(cardID(3), 0)}, offered...)
	in := optionInput(ch, moves, withBattlefield(bf...))
	d := decide(t, heuristic.New(), in)
	off := withConfig(func(c *heuristic.Config) { c.PriceExileForSoldiers = false })
	return chose(t, in, d), d.Reason, chose(t, in, decide(t, off, in))
}

func TestAbdelExilesWhatASoldierBeats(t *testing.T) {
	plant := creature(cardID(10), 0, "Plant", 0, 1)
	plant.TypeLine, plant.IsToken, plant.ManaCost = "Token Creature — Plant", true, ""
	bear := creature(cardID(11), 0, "Grizzly Bears", 2, 2)
	leader := enchantment(cardID(12), 0, "Inspiring Leader", "{2}{W}")
	leader.TypeLine = "Legendary Enchantment — Background"
	ring := enchantment(cardID(13), 0, "Oblivion Ring", "{2}{W}")
	offered := []protocol.CardView{plant, bear, leader, ring}
	answers := [][]protocol.CardView{{}, {leader}, {ring}, {bear}, {plant}, {plant, bear}, {plant, leader}, {plant, ring}, {plant, bear, leader, ring}}
	got, why, off := abdelPick(t, offered, answers)
	if got != "exile Plant" {
		t.Errorf("chose %q (%s), want the 0/1 Plant for a 1/1 Soldier and nothing else", got, why)
	}
	if off != "exile nothing" {
		t.Errorf("with the switch off it chose %q, want the first answer", off)
	}
}

func TestAbdelKeepsABoardThatBeatsASoldier(t *testing.T) {
	bear := creature(cardID(11), 0, "Grizzly Bears", 2, 2)
	ogre := creature(cardID(14), 0, "Gray Ogre", 2, 2)
	ring := enchantment(cardID(13), 0, "Oblivion Ring", "{2}{W}")
	offered := []protocol.CardView{ring, bear, ogre}
	answers := [][]protocol.CardView{{ring}, {}, {bear}, {ogre}, {bear, ogre}, {ring, bear, ogre}}
	got, why, _ := abdelPick(t, offered, answers)
	if got != "exile nothing" {
		t.Errorf("chose %q (%s), want nothing: each creature beats a 1/1 and the Ring holds its exile", got, why)
	}
}
