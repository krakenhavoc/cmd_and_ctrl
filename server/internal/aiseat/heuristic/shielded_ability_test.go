package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shielded_ability_test.go is data200's #10433 (shielded_ability.go): a
// creature the bot's own Mother of Runes ability on the stack protects is
// not "dying anyway". In Oathbreaker seed 20042007 (turn 6) the bot
// answered Chandra's −3 at its Cathar Commando with Mother of Runes, then
// sacrificed the Commando on top of it (+0.95).

const motherLabel = "{T}: Target creature you control gains protection from the color of your choice until end of turn."

// ownMother is the bot's Mother of Runes and its activation on the stack,
// aimed at target.
func ownMother(controller int, id, target string) (protocol.CardView, protocol.StackItemView) {
	m := creature(id, controller, "Mother of Runes", 1, 1)
	m.Tapped = true
	m.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: motherLabel,
		Purpose: &protocol.PurposeView{
			Answers: &[]string{"protect"},
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, Pump: &protocol.PumpView{Keywords: []string{"protection"}}}},
		},
	}}
	return m, protocol.StackItemView{
		ID: "item-" + id, Kind: "activated", Controller: seatID(controller).String(),
		SourceCardID: id, Label: motherLabel,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
}

// motherView: an opponent's Path to Exile (white unless colours says
// otherwise) at the bot's Butcher of Malakir, with the bot's Mother of
// Runes ability at the Butcher above it or under it.
func motherView(above bool, colours ...string) protocol.GameView {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	path, pathItem := exileSpell(1, cardID(9), "Path to Exile", cardID(2))
	path.Colors = colours
	mother, motherItem := ownMother(0, cardID(3), cardID(2))
	items := []protocol.StackItemView{pathItem, motherItem}
	if !above {
		items = []protocol.StackItemView{motherItem, pathItem}
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, butcher, mother), withStack(path), withStackItems(items...),
		withTurn(11, 1, "precombat_main"))
}

func motherChoice(t *testing.T, cfg heuristic.Config, v protocol.GameView) string {
	t.Helper()
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// With Mother's protection above a white Path, the Path will be countered
// for its illegal target: the Butcher is not thrown to the Seer. With
// PriceShieldSaves off it was, as in the game.
func TestOwnMotherOfRunesKeepsTheCreatureFromDyingAnyway(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceShieldSaves = false
	if got := motherChoice(t, off, motherView(true, "W")); got != "Sacrifice Butcher" {
		t.Fatalf("with PriceShieldSaves off chose %q: the test shows nothing", got)
	}
	if got := motherChoice(t, heuristic.DefaultConfig(), motherView(true, "W")); got != "Pass priority" {
		t.Errorf("chose %q, want a pass: its own Mother of Runes protects the Butcher from the white Path", got)
	}
}

// Mother under the Path resolves after it, and protection from a colour
// can't stop a colourless threat: both still sacrifice in response.
func TestMotherOfRunesUnderTheThreatOrAtAColourlessOneStillSacrifices(t *testing.T) {
	if got := motherChoice(t, heuristic.DefaultConfig(), motherView(false, "W")); got != "Sacrifice Butcher" {
		t.Errorf("Mother under the Path: chose %q, want the sacrifice", got)
	}
	if got := motherChoice(t, heuristic.DefaultConfig(), motherView(true)); got != "Sacrifice Butcher" {
		t.Errorf("a colourless Path: chose %q, want the sacrifice", got)
	}
}

// Once Mother has resolved the Butcher has protection from white, and the
// white Path still on the stack will be countered for its illegal target
// (seed 20042007, seq 1143, after Mother's red). Protection from black
// stops nothing of a white Path.
func TestAProtectedCreatureUnderATargetedThreatIsNotSacrificed(t *testing.T) {
	for _, c := range []struct {
		colour, want string
	}{{"W", "Pass priority"}, {"B", "Sacrifice Butcher"}} {
		seer := viscera(cardID(1), 0)
		butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
		butcher.Protection = []protocol.ProtectionView{{Kind: "color", Value: c.colour}}
		path, pathItem := exileSpell(1, cardID(9), "Path to Exile", cardID(2))
		path.Colors = []string{"W"}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(seer, butcher), withStack(path), withStackItems(pathItem),
			withTurn(11, 1, "precombat_main"))
		if got := motherChoice(t, heuristic.DefaultConfig(), v); got != c.want {
			t.Errorf("protection from %s under a white Path: chose %q, want %q", c.colour, got, c.want)
		}
	}
}
