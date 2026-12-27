package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_graveyard_exile_test.go pins Config.ModeGraveyardExileReadsYard
// (#8710, bot222): a modal "exile target player's graveyard" pick is
// priced by the graveyard it takes, not as damage at that player.

func titaniasCommand(id string) protocol.CardView {
	c := spell(id, 0, "Titania's Command", "{4}{G}{G}")
	c.TypeLine = "Sorcery"
	c.Modes = &protocol.ModeSpecView{Prompt: "Choose two", Min: 2, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Exile target player's graveyard. You gain 1 life for each card exiled this way.", TargetMode: "player",
			LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1}},
		{Label: "Search your library for up to two land cards, put them onto the battlefield tapped, then shuffle.",
			Purpose: &protocol.PurposeView{Lands: 2}},
		{Label: "Create two 2/2 green Bear creature tokens.", Purpose: &protocol.PurposeView{Tokens: 2}},
		{Label: "Put two +1/+1 counters on each creature you control."},
	}}
	return c
}

// #8710, seed 222200 (m3c-graveyard-overdrive, dsc-death-toll,
// esper-control, simic-ramp), turn 6: the table's leader holds two
// instants in its graveyard and a big board; another opponent holds six
// cards, two of them creature cards. The bot's own graveyard has four.
func TestModeGraveyardExileTakesTheBiggerGraveyard(t *testing.T) {
	id := cardID(20)
	leaderBoard := []protocol.CardView{
		creature(cardID(1), 1, "Sheoldred, the Apocalypse", 4, 5),
		creature(cardID(2), 1, "Baleful Strix", 1, 1),
	}
	small := withGraveyard(spell(cardID(30), 1, "Go for the Throat", "{1}{B}"), spell(cardID(31), 1, "Utter End", "{2}{W}{B}"))
	big := withGraveyard(
		spell(cardID(40), 2, "Night's Whisper", "{1}{B}"),
		spell(cardID(41), 2, "Commander's Sphere", "{3}"),
		creature(cardID(42), 2, "Grist, the Hunger Tide", 1, 1),
		spell(cardID(43), 2, "Kodama's Reach", "{2}{G}"),
		creature(cardID(44), 2, "Gnarlwood Dryad", 1, 1),
		spell(cardID(45), 2, "Swamp", ""),
	)
	mine := withGraveyard(
		spell(cardID(50), 0, "Kodama's Reach", "{2}{G}"),
		spell(cardID(51), 0, "Harrow", "{2}{G}"),
		creature(cardID(52), 0, "Uro, Titan of Nature's Wrath", 6, 6),
		spell(cardID(53), 0, "Forest", ""),
	)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(titaniasCommand(id)), mine), newSeat(1, small, withLife(40)), newSeat(2, big, withLife(30)), newSeat(3)},
		withBattlefield(append(leaderBoard, manaLands(6, 0, 100)...)...),
		withTurn(6, 0, "precombat_main"),
	)
	const atLeader, atBig, atMe = "Exile the leader's two instants", "Exile the six-card graveyard", "Exile my own graveyard"
	in := input(0, v, passMove(0),
		bulletCast(t, id, atLeader, []int{0, 3}, bulletPick("player", seatID(1).String(), 0)),
		bulletCast(t, id, atBig, []int{0, 3}, bulletPick("player", seatID(2).String(), 0)),
		bulletCast(t, id, atMe, []int{0, 3}, bulletPick("player", seatID(0).String(), 0)))
	on := heuristic.New()
	off := withConfig(func(c *heuristic.Config) { c.ModeGraveyardExileReadsYard = false })
	for _, l := range []string{atLeader, atBig, atMe} {
		t.Logf("%-34s on %+.2f off %+.2f", l, rankValue(t, on, in, l), rankValue(t, off, in, l))
	}
	if a, b := rankValue(t, on, in, atBig), rankValue(t, on, in, atLeader); !(a > b) {
		t.Errorf("%q priced %.2f, %q %.2f; the six-card graveyard should lead", atBig, a, atLeader, b)
	}
	if a, b := rankValue(t, on, in, atMe), rankValue(t, on, in, atBig); !(a < b) {
		t.Errorf("%q priced %.2f, above %q %.2f", atMe, a, atBig, b)
	}
	if got := chose(t, in, decide(t, on, in)); got != atBig {
		t.Errorf("chose %q; want %q", got, atBig)
	}
	if a, b := rankValue(t, off, in, atBig), rankValue(t, off, in, atLeader); !(a <= b) {
		t.Errorf("switch off: %q %.2f above %q %.2f; the test no longer shows the difference", atBig, a, atLeader, b)
	}
}

// Jund Charm's bullet exiles and gains nothing: with no graveyard
// anywhere but the bot's own, the bullet is worth less than nothing.
func TestModeGraveyardExileOfAnEmptyGraveyardIsWorthNothing(t *testing.T) {
	id := cardID(20)
	c := spell(id, 0, "Jund Charm", "{B}{R}{G}")
	c.TypeLine = "Instant"
	c.Modes = &protocol.ModeSpecView{Prompt: "Choose one", Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Exile target player's graveyard.", TargetMode: "player", LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1}},
		{Label: "Jund Charm deals 2 damage to each creature."},
		{Label: "Put two +1/+1 counters on target creature."},
	}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{creature(cardID(1), 1, "Sheoldred, the Apocalypse", 4, 5)}, manaLands(3, 0, 100)...)...),
		withTurn(6, 0, "precombat_main"),
	)
	const atLeader = "Exile an empty graveyard"
	in := input(0, v, passMove(0), bulletCast(t, id, atLeader, []int{0}, bulletPick("player", seatID(1).String(), 0)))
	on := heuristic.New()
	if got := chose(t, in, decide(t, on, in)); got != "Pass priority" {
		t.Errorf("chose %q (%.2f); an empty graveyard is not worth a card", got, rankValue(t, on, in, atLeader))
	}
}
