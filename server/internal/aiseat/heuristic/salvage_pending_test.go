package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_pending_test.go is #10085's Config.SalvageReadsOwnSalvage
// (salvage_pending.go): a second salvage at a permanent the bot's own
// salvage on the stack already answers only costs a card.

// pendingSalvageTable is seed 16101016 (data161), turn 6, the bot's
// (simic-ramp's) own end step: esper-control (seat 2) casts Murder at the
// bot's Acidic Slime, and the bot answers with Pongify at its own Slime
// (#7206's salvage). With ownSalvage the Pongify is on the stack above the
// Murder; the bot still holds Rapid Hybridization with mana up.
func pendingSalvageTable(t *testing.T, ownSalvage bool) aiseat.Input {
	t.Helper()
	slime := creature(cardID(40), 0, "Acidic Slime", 2, 2, keywords("deathtouch"))
	slime.ManaCost = "{3}{G}{G}"
	murder := spell(cardID(30), 2, "Murder", "{1}{B}{B}")
	murder.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	cards := []protocol.CardView{murder}
	items := []protocol.StackItemView{{ID: murder.InstanceID, Kind: "spell", Controller: murder.Controller, SourceCardID: murder.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: slime.InstanceID}}}}
	if ownSalvage {
		ape := pongify(cardID(31))
		cards = append(cards, ape)
		items = append(items, protocol.StackItemView{ID: ape.InstanceID, Kind: "spell", Controller: ape.Controller, SourceCardID: ape.InstanceID,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: slime.InstanceID}}})
	}
	hybrid := pongify(cardID(2))
	hybrid.Name, hybrid.ManaCost = "Rapid Hybridization", "{U}"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(32), withHand(hybrid)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(slime, land(cardID(50), 0), land(cardID(51), 0), creature(cardID(60), 1, "Goblin Rabblemaster", 2, 2)),
		withTurn(6, 0, "end"),
		withStack(cards...), withStackItems(items...),
	)
	return input(0, v, passMove(0), castMove(t, 0, hybrid.InstanceID, "Rapid Hybridization Acidic Slime", cardTarget(slime.InstanceID)))
}

// The bot's Pongify already turns the doomed Slime into an Ape. Rapid
// Hybridization above it would destroy the Slime first and fizzle the
// Pongify: one 3/3 either way, one card fewer. The pass keeps it.
func TestSecondSalvageWaitsForTheBotsOwnSalvage(t *testing.T) {
	in := pendingSalvageTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("own Pongify on the stack: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.SalvageReadsOwnSalvage = false })
	if got := chose(t, in, decide(t, off, in)); got != "Rapid Hybridization Acidic Slime" {
		t.Errorf("with SalvageReadsOwnSalvage off it chose %q, want the second salvage, the miss", got)
	}
}

// With only the Murder on the stack, #7206's salvage still goes.
func TestFirstSalvageStillAnswersTheRemoval(t *testing.T) {
	in := pendingSalvageTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Rapid Hybridization Acidic Slime" {
		t.Errorf("Murder at Acidic Slime: the heuristic chose %q, want the salvage", got)
	}
}

// alexiosDoomTable is seed 16105023, turn 6 (data161): the bot holds an
// opponent's 7/7 Alexios, which passes on at the next upkeep, and has cast
// Path to Exile at it (#6924). With path the Path is on the stack; the bot
// still holds Swords to Plowshares.
func alexiosDoomTable(t *testing.T, path bool) aiseat.Input {
	t.Helper()
	alexios := creature(cardID(1), 0, "Alexios, Deimos of Kosmos", 7, 7, keywords("trample"))
	alexios.Owner = seatID(2).String()
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	answers := []string{"remove"}
	swords := spell(cardID(20), 0, "Swords to Plowshares", "{W}")
	swords.TypeLine = "Instant"
	swords.Purpose = &protocol.PurposeView{Answers: &answers}
	opts := []viewOpt{withBattlefield(append([]protocol.CardView{alexios}, manaLands(3, 0, 100)...)...), withTurn(6, 0, "precombat_main")}
	if path {
		p := spell(cardID(21), 0, "Path to Exile", "{W}")
		p.TypeLine = "Instant"
		p.Purpose = &protocol.PurposeView{Answers: &answers}
		opts = append(opts, withStack(p), withStackItems(protocol.StackItemView{ID: p.InstanceID, Kind: "spell", Controller: p.Controller,
			SourceCardID: p.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: alexios.InstanceID}}}))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30), withHand(swords)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		opts...,
	)
	return input(0, v, passMove(0), castMove(t, 0, swords.InstanceID, "Swords on Alexios", cardTarget(alexios.InstanceID)))
}

// The bot's Path already exiles the Alexios it would lose at the next
// upkeep; Swords above it only spends a card.
func TestSecondRemovalWaitsForTheBotsOwnAtItsAlexios(t *testing.T) {
	in := alexiosDoomTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("own Path at Alexios on the stack: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.DoomReadsOwnPasser = false })
	if got := chose(t, in, decide(t, off, in)); got != "Swords on Alexios" {
		t.Errorf("with DoomReadsOwnPasser off it chose %q, want Swords at Alexios, the miss", got)
	}
}

// With nothing on the stack, #6924's removal of the Alexios still goes.
func TestFirstRemovalStillTakesTheAlexios(t *testing.T) {
	in := alexiosDoomTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Swords on Alexios" {
		t.Errorf("Alexios passing on: the heuristic chose %q, want Swords at it", got)
	}
}
