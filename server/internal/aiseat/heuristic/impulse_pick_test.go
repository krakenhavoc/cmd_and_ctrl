package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// impulse_pick_test.go covers Config.ImpulsePickPlayable (#7294): the
// card a "you may play it this turn" pick exiles is lost unless it is
// played this turn. #3615's judged29 saw Florian, Voldaren Scion exile
// Demon of Fate's Design with two lands up over Sol Ring
// (judged-5ae88e3b-1762-s2) and The Lord of Pain with every source
// tapped over a land it could still play (judged-d088ae78-1632-s0).

const (
	impulsePickID     = "choice-florian"
	florianPickReason = "Florian, Voldaren Scion — exile one of those cards (you may play it this turn); the rest go on the bottom in a random order"
)

func impulsePick(t *testing.T, cfg heuristic.Config, step string, landsPlayed int, board []protocol.CardView, look ...protocol.CardView) string {
	t.Helper()
	seat := newSeat(0, withLibrary(look...))
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, landsPlayed
	v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...),
		withTurn(33, 0, step),
		withChoice(libraryChoice(impulsePickID, florianPickReason, 1, 1, look...)))
	var moves []legal.Move
	for _, c := range look {
		moves = append(moves, choiceMove(t, 0, impulsePickID, "choose "+c.Name, ids(c.InstanceID)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func impulsePickRaw() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.ImpulsePickPlayable = false
	return c
}

func TestImpulsePickSwitch(t *testing.T) {
	if heuristic.BaselineConfig().ImpulsePickPlayable || !heuristic.DefaultConfig().ImpulsePickPlayable {
		t.Error("want ImpulsePickPlayable on in DefaultConfig and off in BaselineConfig")
	}
}

// judged-5ae88e3b-1762-s2: two Swamps up and the land drop spent. Sol
// Ring is the one card the bot can play; the Demon and Toxic Deluge cost
// more than two, and the Swamp has no land drop.
func TestImpulsePickTakesTheCardItCanCast(t *testing.T) {
	demon := creature(cardID(2), 0, "Demon of Fate's Design", 6, 6, keywords("flying", "trample"))
	demon.ManaCost, demon.TypeLine = "{4}{B}{B}", "Enchantment Creature — Demon"
	look := []protocol.CardView{
		solRing(cardID(1), 0), demon, sorcery(cardID(3), 0, "Toxic Deluge", "{2}{B}", nil),
		manaLand(cardID(4), 0, "Swamp", "Basic Land — Swamp", "{B}"),
	}
	board := swamps(2, 100)
	if got := impulsePick(t, heuristic.DefaultConfig(), "postcombat_main", 1, board, look...); got != "choose Sol Ring" {
		t.Errorf("chose %q, want Sol Ring, the one card it can play this turn", got)
	}
	if got := impulsePick(t, impulsePickRaw(), "postcombat_main", 1, board, look...); got == "choose Sol Ring" {
		t.Errorf("with ImpulsePickPlayable off it chose %q too; the test no longer shows the difference", got)
	}
}

// judged-d088ae78-1632-s0: every source tapped and no land played. A
// land is the only card the bot can play.
func TestImpulsePickTakesALandWithEverythingTapped(t *testing.T) {
	lord := creature(cardID(1), 0, "The Lord of Pain", 5, 5)
	lord.ManaCost = "{2}{B}{R}{R}"
	look := []protocol.CardView{
		lord, sorcery(cardID(2), 0, "Blasphemous Act", "{8}{R}", nil),
		manaLand(cardID(3), 0, "Swamp", "Basic Land — Swamp", "{B}"),
	}
	var board []protocol.CardView
	for _, c := range swamps(5, 100) {
		c.Tapped = true
		board = append(board, c)
	}
	if got := impulsePick(t, heuristic.DefaultConfig(), "postcombat_main", 0, board, look...); got != "choose Swamp" {
		t.Errorf("chose %q, want the Swamp, the one card it can play this turn", got)
	}
	if got := impulsePick(t, impulsePickRaw(), "postcombat_main", 0, board, look...); got == "choose Swamp" {
		t.Errorf("with ImpulsePickPlayable off it chose %q too; the test no longer shows the difference", got)
	}
}

// With the mana to cast both, the better card is still taken: the rule
// only drops what cannot be played.
func TestImpulsePickKeepsTheBestPlayableCard(t *testing.T) {
	demon := creature(cardID(2), 0, "Demon of Fate's Design", 6, 6, keywords("flying", "trample"))
	demon.ManaCost, demon.TypeLine = "{4}{B}{B}", "Enchantment Creature — Demon"
	bear := creature(cardID(3), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{B}"
	look := []protocol.CardView{bear, demon}
	if got := impulsePick(t, heuristic.DefaultConfig(), "postcombat_main", 1, swamps(7, 100), look...); got != "choose Demon of Fate's Design" {
		t.Errorf("chose %q, want the Demon, castable with seven Swamps", got)
	}
}

// A sorcery-speed card outside the bot's own main phase cannot be played
// this turn; an instant can.
func TestImpulsePickOutsideTheMainPhaseTakesAnInstant(t *testing.T) {
	bear := creature(cardID(1), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{B}"
	look := []protocol.CardView{bear, spell(cardID(2), 0, "Fatal Push", "{B}")}
	if got := impulsePick(t, heuristic.DefaultConfig(), "end", 1, swamps(3, 100), look...); got != "choose Fatal Push" {
		t.Errorf("chose %q, want the instant in the end step", got)
	}
}
