package testsp

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s9_17_test.go — Clash Me Outside (GAP9 seam S9-17, batch h029,
// #6479): "clash with each opponent", one clash among every player.

var s917ClashMeOutside = effectstest.PlaneFixture{Oracle: "f4867db9-53d1-4daf-af0a-f9d056069266", Name: "Clash Me Outside", TypeLine: "Plane — Clashablanca"}

func TestS917ClashMeOutsideIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s917ClashMeOutside)
}

// s917Top puts a card with the given mana cost on top of p's library.
func s917Top(p *game.Player, name, typeLine, cost string) uuid.UUID {
	c := game.NewCard(name, p.ID)
	c.TypeLine, c.ManaCost = typeLine, cost
	if strings.Contains(typeLine, "Creature") {
		c.Power, c.Toughness = 2, 2
	}
	p.Library.PushTop(c)
	return c.InstanceID
}

// s917Settle resolves the top of the stack and answers every clash
// question as it comes, putting the card on the bottom for the players in
// `bottom`. It returns the players asked, in the order they were asked.
func s917Settle(t *testing.T, g *game.Game, bottom map[uuid.UUID]bool) []uuid.UUID {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	var asked []uuid.UUID
	for i := 0; ; i++ {
		if i > 8 {
			t.Fatal("the clash never finished")
		}
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && strings.HasPrefix(c.Reason, "Clash") {
				if open != nil {
					t.Fatalf("two clash questions are open at once: %q and %q", open.Reason, c.Reason)
				}
				open = c
			}
		}
		if open == nil {
			return asked
		}
		asked = append(asked, open.Chooser)
		index := 0
		if bottom[open.Chooser] {
			index = 1
		}
		if err := g.ResolveOptionPick(open.ID, open.Chooser, index); err != nil {
			t.Fatalf("decide: %v", err)
		}
	}
}

func s917ClashEvents(g *game.Game) (clashed map[uuid.UUID]int, won []uuid.UUID) {
	clashed = map[uuid.UUID]int{}
	for _, ev := range g.Events {
		switch ev.Kind {
		case game.EventClashed:
			clashed[ev.Actor]++
		case game.EventClashWon:
			won = append(won, ev.Actor)
		}
	}
	return clashed, won
}

func TestS917ClashMeOutsidePlaneswalkClashesEveryoneOnceAndTheWinnerGetsTheOmenpath(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s917ClashMeOutside)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var opps []*game.Player
	for i := 1; i < len(g.Seats); i++ {
		opps = append(opps, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)])
	}
	s917Top(me, "Mine", "Creature — Bear", "{1}{G}")
	s917Top(opps[0], "Low", "Creature — Bear", "{G}")
	high := s917Top(opps[1], "High", "Creature — Giant", "{4}{R}")
	s917Top(opps[2], "Mid", "Creature — Bear", "{2}{G}")
	planeswalkToPlane(t, g, s917ClashMeOutside.Oracle)
	asked := s917Settle(t, g, map[uuid.UUID]bool{opps[1].ID: true})

	// CR 701.30c: every clasher decides, in APNAP order.
	want := []uuid.UUID{me.ID, opps[0].ID, opps[1].ID, opps[2].ID}
	if len(asked) != 4 {
		t.Fatalf("%d players were asked, want 4", len(asked))
	}
	for i := range want {
		if asked[i] != want[i] {
			t.Errorf("question %d went to %v, want %v (APNAP order)", i, asked[i], want[i])
		}
	}
	clashed, won := s917ClashEvents(g)
	for _, p := range g.Seats {
		if clashed[p.ID] != 1 {
			t.Errorf("seat %s clashed %d times, want once", p.Name, clashed[p.ID])
		}
	}
	if len(won) != 1 || won[0] != opps[1].ID {
		t.Fatalf("clash won by %v, want only the {4}{R} card's owner", won)
	}
	// The winner's choice moved the card to the bottom.
	if n := opps[1].Library.Size(); n == 0 || opps[1].Library.Cards[0].InstanceID != high {
		t.Error("the winner's card did not go to the bottom of their library")
	}
	if got := s702Tokens(g, opps[1].ID, "Omenpath"); len(got) != 1 {
		t.Fatalf("the winner has %d Omenpaths, want 1", len(got))
	}
	for _, p := range []*game.Player{me, opps[0], opps[2]} {
		if got := s702Tokens(g, p.ID, "Omenpath"); len(got) != 0 {
			t.Errorf("seat %s, who lost, has %d Omenpaths", p.Name, len(got))
		}
	}
	omen := s702Tokens(g, opps[1].ID, "Omenpath")[0]
	if !omen.IsEnchantment() || omen.IsCreature() || len(omen.Colors) != 0 {
		t.Errorf("the Omenpath is %q, colours %v", omen.TypeLine, omen.Colors)
	}
}

func TestS917ClashMeOutsideATieForTheHighestHasNoWinner(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s917ClashMeOutside)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s917Top(me, "Five", "Creature — Giant", "{4}{R}")
	s917Top(opp, "Also Five", "Creature — Giant", "{3}{G}{G}")
	for i := 2; i < len(g.Seats); i++ {
		s917Top(g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)], "Small", "Creature — Bear", "{G}")
	}
	planeswalkToPlane(t, g, s917ClashMeOutside.Oracle)
	s917Settle(t, g, nil)
	if _, won := s917ClashEvents(g); len(won) != 0 {
		t.Fatalf("clash won by %v with two cards tied for the highest", won)
	}
	for _, p := range g.Seats {
		if got := s702Tokens(g, p.ID, "Omenpath"); len(got) != 0 {
			t.Errorf("seat %s has %d Omenpaths after a clash nobody won", p.Name, len(got))
		}
	}
}

func TestS917ClashMeOutsideOmenpathMakesChaosEnsueOrPlaneswalks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s917ClashMeOutside)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.ClashMeOutsideOmenpathToken(), 2) })
	omens := s702Tokens(g, me.ID, "Omenpath")
	if len(omens) != 2 {
		t.Fatalf("%d Omenpaths, want 2", len(omens))
	}
	up, _ := effectstest.FaceUpPlane(g, s917ClashMeOutside.Oracle)
	// Chaos ensues: the plane's chaos ability triggers.
	if err := g.ActivateCatalogAbility(me.ID, omens[0].InstanceID, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}}); err != nil {
		t.Fatalf("activate the Omenpath's chaos mode: %v", err)
	}
	if g.Battlefield.Contains(omens[0].InstanceID) {
		t.Error("the Omenpath was not sacrificed")
	}
	if n := effectstest.ItemsFromPlane(g, up.InstanceID); n != 0 {
		t.Fatalf("%d abilities from the plane before the Omenpath resolved", n)
	}
	// The Omenpath's ability resolves, chaos ensues, and the plane's chaos
	// ability resolves in turn: one clash.
	s917Settle(t, g, nil)
	if n := effectstest.ItemsFromPlane(g, up.InstanceID); n != 0 {
		s917Settle(t, g, nil)
	}
	if clashed, _ := s917ClashEvents(g); clashed[me.ID] != 1 {
		t.Fatalf("the planar controller clashed %d times after chaos ensued, want 1", clashed[me.ID])
	}
	effectstest.AdvanceToMain(t, g)
	// Planeswalk: the planar controller leaves Clash Me Outside.
	if err := g.ActivateCatalogAbility(me.ID, omens[1].InstanceID, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0}}); err != nil {
		t.Fatalf("activate the Omenpath's planeswalk mode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.FaceUpPlane(g, s917ClashMeOutside.Oracle); ok {
		t.Error("the planeswalk mode did not planeswalk away from Clash Me Outside")
	}
}

func TestS917ClashMeOutsideChaosWinnerMayCastTheRevealedCardFromTheBottom(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s917ClashMeOutside)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := 1; i < len(g.Seats); i++ {
		s917Top(g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)], "Small", "Creature — Bear", "{G}")
	}
	big := s917Top(me, "Big", "Creature — Giant", "{4}{R}")
	rollChaos(t, g, me.ID)
	s917Settle(t, g, map[uuid.UUID]bool{me.ID: true})
	if len(s702Tokens(g, me.ID, "Omenpath")) != 0 {
		t.Error("the chaos clash made an Omenpath")
	}
	offer := effectstest.KeywordCastPromptFor(g, me.ID)
	if offer == nil {
		t.Fatal("the winner was not offered the revealed card")
	}
	if got := effectstest.KeywordCastCard(offer); got != big {
		t.Fatalf("the offer is for %v, want the revealed card", got)
	}
	for i := 1; i < len(g.Seats); i++ {
		if effectstest.KeywordCastPromptFor(g, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)].ID) != nil {
			t.Error("a player who lost the clash was offered a cast")
		}
	}
	effectstest.AnswerKeywordCast(t, g, offer, true)
	if !g.Stack.Contains(big) {
		t.Fatal("the revealed card is not on the stack after casting it")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(big) {
		t.Error("the free creature spell did not resolve")
	}
}

func TestS917ClashMeOutsideChaosDeclinedCardStaysWhereTheClashLeftIt(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s917ClashMeOutside)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 2; i < len(g.Seats); i++ {
		s917Top(g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)], "Small", "Creature — Bear", "{G}")
	}
	s917Top(me, "Mine", "Creature — Bear", "{1}{G}")
	big := s917Top(opp, "Big", "Creature — Giant", "{4}{R}")
	rollChaos(t, g, me.ID)
	s917Settle(t, g, nil)
	offer := effectstest.KeywordCastPromptFor(g, opp.ID)
	if offer == nil {
		t.Fatal("the opponent who won was not offered the revealed card")
	}
	if effectstest.KeywordCastPromptFor(g, me.ID) != nil {
		t.Error("the planar controller, who lost, was offered a cast")
	}
	effectstest.AnswerKeywordCast(t, g, offer, false)
	if n := opp.Library.Size(); n == 0 || opp.Library.Cards[n-1].InstanceID != big {
		t.Error("the declined card left the top of its owner's library")
	}
}
