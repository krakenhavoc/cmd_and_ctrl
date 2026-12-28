package testsm

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marchesa's Surprise Party — a Secret Mission conspiracy (Mystery Booster 2
// playtest), played from its real catalog entry through the engine: the
// secret pregame choice, the end-step window, the reveal that turns it face
// down, and the reward.

const marchesaOracle = "d6541327-14ad-4617-ae75-7dfac12a9939"

// marchesaTable starts a four-seat game with Marchesa's Surprise Party in
// seat 0's sideboard. The deal waits for the secret choice.
func marchesaTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 30)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if i == 0 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Marchesa's Surprise Party", TypeLine: "Conspiracy",
				OracleID: marchesaOracle, IsSideboard: true})
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, g.Seats[0]
}

func marchesaParty(t *testing.T, g *game.Game, p *game.Player) game.Card {
	t.Helper()
	for _, c := range g.ConspiraciesOf(p.ID) {
		if c.OracleID == marchesaOracle {
			return c
		}
	}
	t.Fatal("Marchesa's Surprise Party is not in the command zone")
	return game.Card{}
}

// marchesaChoose answers the secret pregame pick with option `index`, keeps
// every hand and goes to seat 0's first main phase.
func marchesaChoose(t *testing.T, g *game.Game, me *game.Player, index int) {
	t.Helper()
	if me.Hand.Size() != 0 {
		t.Fatal("a hand was dealt before the secret mission was chosen")
	}
	var pick *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceOptionPick && c.Chooser == me.ID {
			pick = c
		}
	}
	if pick == nil || len(pick.PickOptions) != 3 {
		t.Fatalf("the secret mission pick: %+v", pick)
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, index); err != nil {
		t.Fatalf("choose: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if g.Seats[g.Turn.ActiveSeat].ID != me.ID {
		t.Fatalf("seat %d is active, want seat 0", g.Turn.ActiveSeat)
	}
}

func marchesaCastBears(t *testing.T, g *game.Game, me *game.Player, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		id := effectstest.HandSpell(me, "Grizzly Bears", "Creature — Bear", "{1}{G}")
		effectstest.FillPoolColored(me, "G", 2)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}

// marchesaEndStep goes to seat 0's end step and resolves the trigger, and
// returns the reveal prompt it asked, or nil.
func marchesaEndStep(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == me.ID {
			return c
		}
	}
	return nil
}

func TestMarchesasSurprisePartyIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(marchesaOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec %+v", spec)
	}
}

// "Before the game, secretly choose one of the following." The deal waits,
// the answer is kept on the card, face up, and nothing announces it.
func TestMarchesasSurprisePartySecretChoiceBeforeTheDeal(t *testing.T) {
	g, me := marchesaTable(t)
	events := len(g.Events)
	marchesaChoose(t, g, me, 2)
	party := marchesaParty(t, g, me)
	if party.FaceDown || party.SecretChoice != "There are nine or more cards in your graveyard." || party.SecretChoiceBy != me.ID {
		t.Fatalf("party face down %v, choice %q by %v", party.FaceDown, party.SecretChoice, party.SecretChoiceBy)
	}
	for _, ev := range g.Events[events:] {
		if ev.Label != "" && ev.CardID == party.InstanceID {
			t.Fatalf("an event names the secret choice: %+v", ev)
		}
	}
}

// "You've cast three or more spells this turn." Met: reveal, turn face down,
// draw a card — once.
func TestMarchesasSurprisePartyThreeSpellsRevealsAndDraws(t *testing.T) {
	g, me := marchesaTable(t)
	marchesaChoose(t, g, me, 0)
	marchesaCastBears(t, g, me, 3)
	hand := me.Hand.Size()
	prompt := marchesaEndStep(t, g, me)
	if prompt == nil {
		t.Fatal("no reveal prompt with three spells cast")
	}
	if err := g.ResolveConfirm(prompt.ID, me.ID, true); err != nil {
		t.Fatalf("reveal: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Fatalf("hand %d, want %d (the reward)", got, hand+1)
	}
	party := marchesaParty(t, g, me)
	if !party.FaceDown || party.IsKnownTo(g.Seats[1].ID) {
		t.Fatalf("the party is not face down and hidden: face down %v", party.FaceDown)
	}
	revealed := false
	for _, ev := range g.Events {
		if ev.Kind == game.EventRevealCards && ev.CardID == party.InstanceID {
			revealed = true
		}
	}
	if !revealed {
		t.Fatal("the choice was not revealed")
	}
	// Face down it has no abilities: hidden agenda's reveal never turns it
	// back up, and it does nothing more.
	if err := g.PerformSpecialAction(me.ID, party.InstanceID, game.SpecialActionRevealAgenda, game.SpecialActionParams{}); err == nil {
		t.Fatal("the completed mission was turned face up again")
	}
	if _, ok := g.SecretMissionOf(me.ID, party.InstanceID); ok {
		t.Fatal("the completed mission can be completed again")
	}
}

// Two spells is not three: nothing is asked and nothing is drawn.
func TestMarchesasSurprisePartyUnmetConditionAsksNothing(t *testing.T) {
	g, me := marchesaTable(t)
	marchesaChoose(t, g, me, 0)
	marchesaCastBears(t, g, me, 2)
	hand := me.Hand.Size()
	if prompt := marchesaEndStep(t, g, me); prompt != nil {
		t.Fatalf("a reveal was offered with two spells: %q", prompt.Reason)
	}
	if me.Hand.Size() != hand || marchesaParty(t, g, me).FaceDown {
		t.Fatal("the unmet mission did something")
	}
}

// "you may": declining keeps the card face up and the choice secret.
func TestMarchesasSurprisePartyDeclineKeepsItFaceUp(t *testing.T) {
	g, me := marchesaTable(t)
	marchesaChoose(t, g, me, 0)
	marchesaCastBears(t, g, me, 3)
	hand := me.Hand.Size()
	prompt := marchesaEndStep(t, g, me)
	if prompt == nil {
		t.Fatal("no reveal prompt")
	}
	if err := g.ResolveConfirm(prompt.ID, me.ID, false); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand || marchesaParty(t, g, me).FaceDown {
		t.Fatal("declining revealed or drew")
	}
}

// "An opponent lost 6 or more life this turn." One opponent must have lost
// six: 3 and 3 from two opponents is not it, 6 from one is.
func TestMarchesasSurprisePartyAnOpponentLostSix(t *testing.T) {
	g, me := marchesaTable(t)
	marchesaChoose(t, g, me, 1)
	g.WithWriteLock(func() {
		_ = g.ChangePlayerLifeForEffect(uuid.Nil, g.Seats[1].ID, -3)
		_ = g.ChangePlayerLifeForEffect(uuid.Nil, g.Seats[2].ID, -3)
	})
	if prompt := marchesaEndStep(t, g, me); prompt != nil {
		t.Fatal("a reveal was offered with no single opponent at six")
	}
	// The next turn of seat 0, with one opponent losing six.
	for g.Seats[g.Turn.ActiveSeat].ID == me.ID {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	for g.Seats[g.Turn.ActiveSeat].ID != me.ID || g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, g.Seats[3].ID, -6) })
	hand := me.Hand.Size()
	prompt := marchesaEndStep(t, g, me)
	if prompt == nil {
		t.Fatal("no reveal prompt with an opponent at six lost")
	}
	if err := g.ResolveConfirm(prompt.ID, me.ID, true); err != nil {
		t.Fatalf("reveal: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 || !marchesaParty(t, g, me).FaceDown {
		t.Fatal("the met mission did not reveal and draw")
	}
}

// "There are nine or more cards in your graveyard." Eight is not nine.
func TestMarchesasSurprisePartyNineInGraveyard(t *testing.T) {
	g, me := marchesaTable(t)
	marchesaChoose(t, g, me, 2)
	for i := 0; i < 8; i++ {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	}
	if prompt := marchesaEndStep(t, g, me); prompt != nil {
		t.Fatal("a reveal was offered with eight cards in the graveyard")
	}
	// The ninth card arrives before seat 0's next end step.
	for g.Seats[g.Turn.ActiveSeat].ID == me.ID {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	for g.Seats[g.Turn.ActiveSeat].ID != me.ID || g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	if prompt := marchesaEndStep(t, g, me); prompt == nil {
		t.Fatal("no reveal prompt with nine cards in the graveyard")
	}
}

// An opponent's end step is not yours.
func TestMarchesasSurprisePartyOnlyYourEndStep(t *testing.T) {
	g, me := marchesaTable(t)
	marchesaChoose(t, g, me, 2)
	for i := 0; i < 9; i++ {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	}
	for g.Seats[g.Turn.ActiveSeat].ID == me.ID {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceConfirm {
				if err := g.ResolveConfirm(c.ID, c.Chooser, false); err != nil {
					t.Fatalf("decline: %v", err)
				}
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == me.ID {
			t.Fatal("a reveal was offered in an opponent's end step")
		}
	}
}

// The opponent who lost six counts after leaving the game (#9752, CR 800.4i).
func TestMarchesasSurprisePartyCountsAnOpponentWhoLeft(t *testing.T) {
	for _, concedes := range []bool{false, true} {
		g, me := marchesaTable(t)
		marchesaChoose(t, g, me, 1)
		departAfterLosing(t, g, g.Seats[1], 6, concedes)
		if marchesaEndStep(t, g, me) == nil {
			t.Errorf("no reveal prompt with a departed opponent at six lost (concedes %v)", concedes)
		}
	}
}
