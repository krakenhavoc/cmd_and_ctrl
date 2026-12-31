package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shielded_sacrifice_test.go: a creature the bot's own shield on the
// stack already saves is not "dying anyway" (data196, Emperor seed
// 61962001, seq 1172). The bot cast Heroic Intervention over Path to
// Exile at the Grumgully it controlled, then sacrificed that Grumgully
// to Deadly Dispute on top of its own shield, at +1.70, as if the exile
// would still take it.

// ownShield is the bot's Heroic Intervention on the stack: no target,
// hexproof and indestructible for its controller's permanents.
func ownShield(controller int, spellID string, answers ...string) (protocol.CardView, protocol.StackItemView) {
	c := spell(spellID, controller, "Heroic Intervention", "{1}{G}")
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	return c, protocol.StackItemView{
		ID: "item-" + spellID, Kind: "spell", Controller: seatID(controller).String(),
		SourceCardID: spellID,
	}
}

func shieldedSacrificeView(shieldAbove bool, answers ...string) protocol.GameView {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	path, pathItem := exileSpell(1, cardID(9), "Path to Exile", cardID(2))
	shield, shieldItem := ownShield(0, cardID(8), answers...)
	items := []protocol.StackItemView{pathItem, shieldItem}
	if !shieldAbove {
		items = []protocol.StackItemView{shieldItem, pathItem}
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, butcher), withStack(path, shield), withStackItems(items...),
		withTurn(11, 1, "precombat_main"))
}

// With the bot's own hexproof shield above the exile, the exile will be
// countered on resolution: the Butcher is not lost, so it is not thrown
// to the Seer.
func TestAShieldedCreatureIsNotSacrificedAsDyingAnyway(t *testing.T) {
	v := shieldedSacrificeView(true, "protect", "survive")
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want a pass: its own Heroic Intervention saves the Butcher", got)
	}
}

// A shield under the exile resolves after it, so the exile still takes
// the creature and the sacrifice in response stands (#6850).
func TestAShieldUnderTheExileStillSacrifices(t *testing.T) {
	v := shieldedSacrificeView(false, "protect", "survive")
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Butcher" {
		t.Errorf("the heuristic chose %q, want the sacrifice: the exile resolves first", got)
	}
}

// Indestructible alone does not stop an exile, so a survive-only shield
// above it leaves the sacrifice in response as it was.
func TestASurviveShieldDoesNotStopAnExile(t *testing.T) {
	v := shieldedSacrificeView(true, "survive")
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Butcher" {
		t.Errorf("the heuristic chose %q, want the sacrifice: indestructible doesn't stop Path", got)
	}
}

// Once the shield has resolved the Butcher has hexproof, and the Path
// still on the stack will be countered for its illegal target: the bot
// doesn't sacrifice it then either (seed 61962001, s1178).
func TestAHexproofCreatureUnderATargetedExileIsNotSacrificed(t *testing.T) {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	butcher.Abilities = append(butcher.Abilities, "Hexproof", "Indestructible")
	path, pathItem := exileSpell(1, cardID(9), "Path to Exile", cardID(2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, butcher), withStack(path), withStackItems(pathItem),
		withTurn(11, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want a pass: the Path can't target the hexproof Butcher", got)
	}
}

// "Hexproof from" a colour stops only some sources, so the Butcher under
// the Path is sacrificed in response as before.
func TestHexproofFromAColourStillSacrifices(t *testing.T) {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	butcher.Abilities = append(butcher.Abilities, "Hexproof from black")
	path, pathItem := exileSpell(1, cardID(9), "Path to Exile", cardID(2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, butcher), withStack(path), withStackItems(pathItem),
		withTurn(11, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Butcher" {
		t.Errorf("the heuristic chose %q, want the sacrifice: hexproof from black doesn't stop a white Path", got)
	}
}
