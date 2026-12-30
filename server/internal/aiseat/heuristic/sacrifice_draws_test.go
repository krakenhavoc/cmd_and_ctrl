package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_draws_test.go is Config.SacrificeDrawsReadLibrary (#10253):
// the draws the bot's own Korvold takes for each permanent a move
// sacrifices are counted against its library.

func sacrificeDrawsBlind() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.SacrificeDrawsReadLibrary = false })
}

// korvold is Korvold, Fae-Cursed King with its draw row as declared.
func korvold(id string) protocol.CardView {
	k := creature(id, 0, "Korvold, Fae-Cursed King", 9, 9, keywords("flying"))
	k.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Korvold — sacrifice another permanent"},
		{Kind: "triggered", Label: "Korvold — +1/+1 counter and draw a card",
			Purpose: &protocol.PurposeView{Fires: "you_sacrifice", Draws: 1}},
	}
	return k
}

// Seed 17911306 seq 2129 in small: Ziatora's end-step "sacrifice another
// creature?" at a library of 1, with Korvold out. A yes draws the last card.
func TestZiatoraKeepsItsGoblinWhenKorvoldWouldDrawTheLastCard(t *testing.T) {
	prompt := func(lib int) (protocol.GameView, protocol.CardView, protocol.CardView) {
		zia := creature(cardID(1), 0, "Ziatora, the Incinerator", 6, 6,
			withSacrificePayoff("Ziatora, the Incinerator — sacrifice another creature", protocol.SacrificePayoffView{DamageAtPower: true, Tokens: 3}))
		goblin := creature(cardID(2), 0, "Goblin", 1, 1, tokenOpt)
		v := newView([]protocol.PlayerView{newSeat(0, withLife(19), withLibraryCount(lib)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(zia, goblin, korvold(cardID(3)), creature(cardID(4), 1, "Grizzly Bears", 2, 2)),
			withTurn(11, 0, "end"))
		return v, zia, goblin
	}
	v, zia, goblin := prompt(1)
	in := sacrificePrompt(t, v, zia, goblin)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q at a library of 1: Korvold's draw empties it", got)
	}
	if got := chose(t, in, decide(t, sacrificeDrawsBlind(), in)); got != "choose Goblin" {
		t.Errorf("with SacrificeDrawsReadLibrary off the heuristic chose %q; the test no longer shows the difference", got)
	}
	v, zia, goblin = prompt(30)
	deep := sacrificePrompt(t, v, zia, goblin)
	if got := chose(t, deep, decide(t, heuristic.New(), deep)); got != "choose Goblin" {
		t.Errorf("the heuristic chose %q at a library of 30, want the Goblin for Ziatora's payoff", got)
	}
}

// Seed 17911306 seq 2136 in small: removal with casualty 1 at a library of
// 0, Korvold out. The casualty's sacrifice draws from the empty library, so
// the plain cast is the one taken.
func TestCasualtyIsNotPaidWhenKorvoldDrawsFromAnEmptyLibrary(t *testing.T) {
	id := cardID(1)
	beast, titania := cardID(11), cardID(12)
	table := func(lib int) protocol.GameView {
		card := casualtyRemoval(id, []string{cardID(5), beast, titania}, []string{cardID(5)})
		board := append(manaLands(3, 0, 100), creature(cardID(5), 0, "Llanowar Elves", 1, 1), korvold(cardID(6)),
			creature(beast, 1, "Questing Beast", 4, 4), creature(titania, 1, "Titania, Protector of Argoth", 5, 3))
		return newView([]protocol.PlayerView{
			newSeat(0, withHand(card), withLife(19), withLibraryCount(lib)), newSeat(1), newSeat(2), newSeat(3),
		}, withBattlefield(board...), withTurn(11, 0, "precombat_main"))
	}
	in := input(0, table(0), passMove(0),
		removalCast(t, id, "plain", beast, ""),
		removalCast(t, id, "casualty", beast, cardID(5)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "casualty" {
		t.Errorf("the heuristic paid casualty at a library of 0: Korvold's draw loses the game")
	}
	if c := rankValue(t, heuristic.New(), in, "casualty"); c > -1000 {
		t.Errorf("the casualty cast at a library of 0 is priced %.2f, want it refused", c)
	}
	if c, p := rankValue(t, sacrificeDrawsBlind(), in, "casualty"), rankValue(t, sacrificeDrawsBlind(), in, "plain"); c <= p {
		t.Errorf("with SacrificeDrawsReadLibrary off the casualty cast is %.2f, plain %.2f; the test no longer shows the difference", c, p)
	}
	deep := input(0, table(30), passMove(0),
		removalCast(t, id, "plain", beast, ""),
		removalCast(t, id, "casualty", beast, cardID(5)))
	if a, b := chose(t, deep, decide(t, heuristic.New(), deep)), chose(t, deep, decide(t, sacrificeDrawsBlind(), deep)); a != b {
		t.Errorf("a 30-card library changed the pick: %q, off %q", a, b)
	}
}

// Without a you_sacrifice row, an empty library changes nothing: the
// casualty draws nothing.
func TestCasualtyWithoutKorvoldIgnoresTheLibrary(t *testing.T) {
	id := cardID(1)
	beast, titania := cardID(11), cardID(12)
	card := casualtyRemoval(id, []string{cardID(5), beast, titania}, []string{cardID(5)})
	board := append(manaLands(3, 0, 100), creature(cardID(5), 0, "Llanowar Elves", 1, 1),
		creature(beast, 1, "Questing Beast", 4, 4), creature(titania, 1, "Titania, Protector of Argoth", 5, 3))
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(card), withLife(19), withLibraryCount(0)), newSeat(1), newSeat(2), newSeat(3),
	}, withBattlefield(board...), withTurn(11, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		removalCast(t, id, "plain", beast, ""),
		removalCast(t, id, "casualty", beast, cardID(5)))
	if a, b := rankValue(t, heuristic.New(), in, "casualty"), rankValue(t, sacrificeDrawsBlind(), in, "casualty"); a != b {
		t.Errorf("with no Korvold the casualty cast is priced %.2f, off %.2f", a, b)
	}
}

func TestSacrificeDrawsReadLibraryDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().SacrificeDrawsReadLibrary {
		t.Error("DefaultConfig has SacrificeDrawsReadLibrary off")
	}
	if heuristic.BaselineConfig().SacrificeDrawsReadLibrary {
		t.Error("BaselineConfig has SacrificeDrawsReadLibrary on")
	}
}
