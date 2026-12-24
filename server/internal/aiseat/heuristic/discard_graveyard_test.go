package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_graveyard_test.go is Config.DiscardSeesGraveyard
// (discard_graveyard.go, #7242), from #3615's judged24 windows
// judged-50945cb6-1177-s1 (connive: Deep Analysis's flashback) and
// judged-719f0c8c-1807-s2 (Anguished Unmaking at 1 life).

func deepAnalysis(id string) protocol.CardView {
	c := spell(id, 0, "Deep Analysis", "{3}{U}")
	c.Purpose = &protocol.PurposeView{Draws: 2}
	c.FlashbackCost, c.FlashbackLife = "{1}{U}", 3
	return c
}

func anguishedUnmaking(id string) protocol.CardView {
	c := spell(id, 0, "Anguished Unmaking", "{1}{W}{B}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, DamagesController: 3}
	return c
}

// ownDiscard is seat 0 discarding one card of `hand` at `life`, with
// `lands` lands that tap for any colour on its battlefield: one answer
// per hand card, labelled "discard <name>".
func ownDiscard(t *testing.T, life, lands int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-discard"
	bf := manaLands(lands, 0, 100)
	for i := range bf {
		bf[i].Name = "Command Tower"
		bf[i].TypeLine = "Land"
		bf[i].ManaAbilities[0].Produced = "{W|U|B|R|G}"
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), withLife(life)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "discard_from_hand", Chooser: seatID(0).String(),
			FromPlayer: seatID(0).String(), Reason: "Discard a card", Options: hand,
			ChooseMin: 1, ChooseMax: 1, Count: 1,
		}))
	in := input(0, v)
	for i := range hand {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "discard "+hand[i].Name,
			map[string]any{"card_ids": []string{hand[i].InstanceID}}))
	}
	return in
}

// Connive at 30 life: Deep Analysis is cast again from the graveyard,
// so it is the cheaper discard than Lightning Strike.
func TestDiscardPitchesTheFlashbackCard(t *testing.T) {
	in := ownDiscard(t, 30, 6, strike(cardID(1)), deepAnalysis(cardID(2)))
	off := heuristic.DefaultConfig()
	off.DiscardSeesGraveyard = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Lightning Strike" {
		t.Fatalf("DiscardSeesGraveyard off chose %q, want the old answer (the Strike): the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Deep Analysis" {
		t.Errorf("chose %q, want Deep Analysis, whose flashback draws two from the graveyard", got)
	}
}

// At 3 life the flashback's 3 life can't be paid: no credit.
func TestDiscardKeepsAFlashbackItCannotPay(t *testing.T) {
	in := ownDiscard(t, 3, 6, strike(cardID(1)), deepAnalysis(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Lightning Strike" {
		t.Errorf("chose %q, want the Strike: Deep Analysis's flashback costs all the bot's life", got)
	}
}

// At 1 life Anguished Unmaking's "You lose 3 life" would kill the bot:
// it is the dead card, not the Mountain the Dragon in hand still wants.
func TestDiscardPitchesTheSpellThatWouldKillItsCaster(t *testing.T) {
	dragon := creature(cardID(3), 0, "Thundermaw Hellkite", 5, 5, withCost("{3}{R}{R}"), keywords("flying", "haste"))
	in := ownDiscard(t, 1, 5, land(cardID(1), 0), anguishedUnmaking(cardID(2)), dragon)
	off := heuristic.DefaultConfig()
	off.DiscardSeesGraveyard = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "discard Anguished Unmaking" {
		t.Fatalf("DiscardSeesGraveyard off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Anguished Unmaking" {
		t.Errorf("chose %q, want Anguished Unmaking, which the bot can't survive casting", got)
	}
}

// At 20 life the same spell is a live answer and the land goes.
func TestDiscardKeepsTheLifeLossSpellAtAHealthyTotal(t *testing.T) {
	in := ownDiscard(t, 20, 8, land(cardID(1), 0), anguishedUnmaking(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "discard Anguished Unmaking" {
		t.Errorf("chose %q at 20 life, want the answer kept", got)
	}
}

// flashbackFlatPrice is today's heuristic with every flashback credited
// the same share of its card (Config.DiscardSeesCheapFlashback off, #6768).
func flashbackFlatPrice() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DiscardSeesCheapFlashback = false
	return heuristic.NewWithConfig(c)
}

// #6768 (judged-403ae8ad-1380-s2): Deep Analysis's flashback draws the
// same two cards for two mana less than the hand cast, so it goes before
// a one-mana answer.
func TestDiscardPitchesTheCheaperFlashbackBeforeRemoval(t *testing.T) {
	in := ownDiscard(t, 35, 7, hybridization(cardID(1)), deepAnalysis(cardID(2)))
	if got := chose(t, in, decide(t, flashbackFlatPrice(), in)); got != "discard Rapid Hybridization" {
		t.Fatalf("DiscardSeesCheapFlashback off chose %q, want the old answer: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Deep Analysis" {
		t.Errorf("chose %q, want Deep Analysis, whose flashback is cheaper than its cast", got)
	}
}

// At 4 life the flashback's 3 life is dear: the answer goes, as before.
func TestDiscardKeepsAFlashbackWhoseLifeIsDear(t *testing.T) {
	in := ownDiscard(t, 4, 7, hybridization(cardID(1)), deepAnalysis(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Rapid Hybridization" {
		t.Errorf("chose %q at 4 life, want Deep Analysis kept", got)
	}
}

// A flashback dearer than the hand cast saves nothing: Faithless Looting
// ({R}, flashback {2}{R}) keeps what it kept.
func TestDiscardPricesADearerFlashbackAsBefore(t *testing.T) {
	looting := spell(cardID(1), 0, "Faithless Looting", "{R}")
	looting.FlashbackCost = "{2}{R}"
	in := ownDiscard(t, 30, 7, looting, hybridization(cardID(2)))
	price := func(p *heuristic.Policy) float64 {
		return p.DiscardPrice(in)(legal.TargetCandidate{ID: uuid.MustParse(looting.InstanceID)})
	}
	if off, on := price(flashbackFlatPrice()), price(heuristic.New()); off != on {
		t.Errorf("Faithless Looting keeps %.2f, %.2f with the switch off; want no change", on, off)
	}
}

func TestDiscardSeesCheapFlashbackIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().DiscardSeesCheapFlashback || !heuristic.DefaultConfig().DiscardSeesCheapFlashback {
		t.Error("DiscardSeesCheapFlashback: want on in DefaultConfig and off in BaselineConfig")
	}
}
