package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// psychotic_episode_test.go — Psychotic Episode (#5596): the target
// reveals their hand and the top card of their library; the caster picks
// any of them, and that card goes to the bottom of its owner's library.

const psychoticEpisodeOracle = "0ac7bacd-944d-44f4-927b-28e8c0a4371d"

type psychoticTable struct {
	g       *game.Game
	me, opp *game.Player
	hand    []uuid.UUID // the opponent's hand
	top     uuid.UUID   // the opponent's library top
}

func newPsychoticTable(t *testing.T, handSize int) *psychoticTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	tt := &psychoticTable{g: g, me: g.Seats[seat], opp: g.Seats[(seat+1)%len(g.Seats)]}
	effectstest.AdvanceToMain(t, g)
	tt.opp.Hand.Cards = nil
	for i := 0; i < handSize; i++ {
		id := uuid.New()
		tt.opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Opp Hand Card", TypeLine: "Sorcery", Owner: tt.opp.ID, Controller: tt.opp.ID})
		tt.hand = append(tt.hand, id)
	}
	tt.top = uuid.New()
	tt.opp.Library.PushTop(game.Card{InstanceID: tt.top, Name: "Opp Top Card", TypeLine: "Instant", Owner: tt.opp.ID, Controller: tt.opp.ID})
	return tt
}

func (tt *psychoticTable) cast(t *testing.T) {
	t.Helper()
	id := uuid.New()
	tt.me.Hand.PushTop(game.Card{InstanceID: id, Name: "Psychotic Episode", TypeLine: "Sorcery", ManaCost: "{1}{B}{B}",
		OracleID: psychoticEpisodeOracle, Owner: tt.me.ID, Controller: tt.me.ID})
	if err := tt.g.CastSpell(tt.me.ID, id, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: tt.opp.ID}},
	}); err != nil {
		t.Fatalf("CastSpell Psychotic Episode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, tt.g)
}

func (tt *psychoticTable) offered(t *testing.T) []uuid.UUID {
	t.Helper()
	pick := effectstest.ChooseCardsChoiceFor(tt.g, tt.me.ID)
	if pick == nil {
		t.Fatal("the caster was not asked to choose a revealed card")
	}
	return pick.ChooseCards
}

func (tt *psychoticTable) bottom() uuid.UUID {
	return tt.opp.Library.Cards[0].InstanceID
}

func TestPsychoticEpisodeIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(psychoticEpisodeOracle)
	if !ok {
		t.Fatal("Psychotic Episode is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
	if r, tr := effectstest.MadnessAbilitiesFor(psychoticEpisodeOracle); r != 1 || tr != 1 {
		t.Errorf("madness halves = %d replacements, %d triggers; want 1 and 1", r, tr)
	}
}

// The hand and the top card are all offered, and every seat knows them.
func TestPsychoticEpisodeOffersTheHandAndTheTopCard(t *testing.T) {
	tt := newPsychoticTable(t, 2)
	tt.cast(t)
	got := tt.offered(t)
	want := map[uuid.UUID]bool{tt.hand[0]: true, tt.hand[1]: true, tt.top: true}
	if len(got) != len(want) {
		t.Fatalf("offered %d cards, want the two hand cards and the top card", len(got))
	}
	for _, id := range got {
		if !want[id] {
			t.Errorf("offered %s, which was not revealed", id)
		}
	}
	top, _ := tt.g.LookupCardForEffect(tt.top)
	for _, p := range tt.g.Seats {
		if !top.IsKnownTo(p.ID) {
			t.Errorf("seat %s does not know the revealed top card", p.ID)
		}
	}
}

func TestPsychoticEpisodePutsAHandCardOnTheBottom(t *testing.T) {
	tt := newPsychoticTable(t, 2)
	tt.cast(t)
	effectstest.AnswerChooseCards(t, tt.g, tt.me.ID, tt.hand[1])
	if tt.opp.Hand.Contains(tt.hand[1]) {
		t.Fatal("the chosen hand card is still in the hand")
	}
	if tt.bottom() != tt.hand[1] {
		t.Error("the chosen hand card is not on the bottom of the library")
	}
	if !tt.opp.Hand.Contains(tt.hand[0]) {
		t.Error("the other hand card left the hand")
	}
	if got := tt.opp.Library.Cards[tt.opp.Library.Size()-1].InstanceID; got != tt.top {
		t.Error("the top card moved although a hand card was chosen")
	}
}

// The top card itself may be chosen: it goes from the top to the bottom.
func TestPsychoticEpisodePutsTheTopCardOnTheBottom(t *testing.T) {
	tt := newPsychoticTable(t, 1)
	size := tt.opp.Library.Size()
	tt.cast(t)
	effectstest.AnswerChooseCards(t, tt.g, tt.me.ID, tt.top)
	if tt.bottom() != tt.top {
		t.Error("the chosen top card is not on the bottom of the library")
	}
	if got := tt.opp.Library.Cards[tt.opp.Library.Size()-1].InstanceID; got == tt.top {
		t.Error("the chosen top card is still on top")
	}
	if tt.opp.Library.Size() != size {
		t.Errorf("library holds %d cards, want %d", tt.opp.Library.Size(), size)
	}
	if !tt.opp.Hand.Contains(tt.hand[0]) {
		t.Error("the hand card left the hand")
	}
}

// With an empty hand the top card is still revealed and is the only choice.
func TestPsychoticEpisodeWithAnEmptyHandOffersTheTopCard(t *testing.T) {
	tt := newPsychoticTable(t, 0)
	tt.cast(t)
	if got := tt.offered(t); len(got) != 1 || got[0] != tt.top {
		t.Fatalf("offered %v, want only the top card", got)
	}
}

// The choice is the caster's; the target may not answer it.
func TestPsychoticEpisodeTheTargetCannotChoose(t *testing.T) {
	tt := newPsychoticTable(t, 1)
	tt.cast(t)
	pick := effectstest.ChooseCardsChoiceFor(tt.g, tt.me.ID)
	if pick == nil {
		t.Fatal("no prompt for the caster")
	}
	if err := tt.g.ResolveChooseCards(pick.ID, tt.opp.ID, []uuid.UUID{tt.top}); err == nil {
		t.Error("the targeted player answered the caster's choice")
	}
}
