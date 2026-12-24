package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_graveyard_kill_test.go is #6767's Config.AnswerGraveyardKill:
// judged-b172030a-1662-s1's rule on a small board.

// konradUnderABog: the bot, on `life`, has its own Bojuka Bog trigger on
// the stack at seat 1's graveyard, which holds the given cards. Seat 1 has
// Syr Konrad and a bigger Baloth. The bot holds one instant.
func konradUnderABog(t *testing.T, life int, kill protocol.CardView, yard ...protocol.CardView) aiseat.Input {
	t.Helper()
	konrad := konradOthers(cardID(1))
	konrad.Controller, konrad.Owner = seatID(1).String(), seatID(1).String()
	konrad.AbilityRows[0].Purpose.GraveyardLeavePayoff = &protocol.GraveyardLeavePayoffView{CreatureCards: true, DamageEachOpponent: 1}
	baloth := creature(cardID(2), 1, "Baloth", 8, 8)
	bog := namedLand(cardID(3), "Bojuka Bog", "Land", tapsFor("{B}"))
	bog.Tapped = true
	bog.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile target player's graveyard",
		Purpose: &protocol.PurposeView{ExilesTargetGraveyard: true}}}
	item := protocol.StackItemView{ID: "bog", Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: bog.InstanceID, Label: "Bojuka Bog — exile target player's graveyard",
		Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(1).String()}}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(kill)),
		newSeat(1, func(s *protocol.PlayerView) { s.Graveyard.Cards = yard }), newSeat(2)},
		withBattlefield(append(manaLands(4, 0, 100), konrad, baloth, bog)...), withStackItems(item), withTurn(10, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "at the Baloth", cardTarget(baloth.InstanceID)),
		castMove(t, 0, kill.InstanceID, "at Konrad", cardTarget(konrad.InstanceID)))
}

func utterEnd() protocol.CardView {
	c := spell(cardID(20), 0, "Utter End", "{2}{W}{B}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	return c
}

func bloodghast(id int) protocol.CardView {
	return creature(cardID(id), 1, "Bloodghast", 2, 1, withCost("{B}{B}"))
}

func TestTheSourceThatKillsTheBotOffTheStackIsRemovedNow(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.AnswerGraveyardKill = false
	for _, kill := range []protocol.CardView{utterEnd(), myMortify(cardID(20))} {
		in := konradUnderABog(t, 1, kill, bloodghast(30))
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "at Konrad" {
			t.Fatalf("%s: with the switch off it is already aimed at Konrad: the test shows nothing", kill.Name)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "at Konrad" {
			t.Errorf("%s: chose %q; the Bog's exile kills the bot, want Konrad removed in response", kill.Name, got)
		}
	}
}

// Nothing dies of it: the bot has life to spare, the graveyard holds no
// creature card, or the payoff counts a batch once. The hold is as it was.
func TestAGraveyardExileTheBotSurvivesChangesNothing(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.AnswerGraveyardKill = false
	batch := konradUnderABog(t, 2, utterEnd(), bloodghast(30), bloodghast(31))
	for i := range batch.View.Battlefield.Cards {
		if c := &batch.View.Battlefield.Cards[i]; c.InstanceID == cardID(1) {
			c.AbilityRows[0].Purpose.GraveyardLeavePayoff.OncePerBatch = true
		}
	}
	otherYard := konradUnderABog(t, 1, utterEnd(), bloodghast(30))
	otherYard.View.StackItems[0].Targets[0].ID = seatID(2).String()
	for name, in := range map[string]aiseat.Input{
		"two life":                    konradUnderABog(t, 2, utterEnd(), bloodghast(30)),
		"no creature card":            konradUnderABog(t, 1, utterEnd(), spell(cardID(30), 1, "Demonic Tutor", "{1}{B}")),
		"two creature cards, a batch": batch,
		"another seat's graveyard":    otherYard,
	} {
		on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
		if on != off || on == "at Konrad" {
			t.Errorf("%s: chose %q with the switch, %q without; want the same, and not Konrad", name, on, off)
		}
	}
	// Two creature cards at 2 life are two triggers, and lethal.
	in := konradUnderABog(t, 2, utterEnd(), bloodghast(30), bloodghast(31))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "at Konrad" {
		t.Errorf("two creature cards at 2 life: chose %q, want Konrad", got)
	}
}
