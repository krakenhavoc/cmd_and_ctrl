package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tempest_efreet_test.go — Tempest Efreet (Legends, S82 #5639): a life
// pay-unless asked of the target opponent, then a random reveal from their
// hand and an exchange of ownership between that card and the Efreet (ADR
// 0229's 2026-11-30 amendment; CR 119.4, CR 701.20a, CR 701.12a, CR 400.3).

const tempestEfreetOracle = "272016e1-df1e-4376-9851-af8b1ecba2f4"

func TestTempestEfreetIsRegisteredFull(t *testing.T) {
	def, ok := effects.Lookup(tempestEfreetOracle)
	if !ok {
		t.Fatal("Tempest Efreet is not registered")
	}
	if def.Name != "Tempest Efreet" || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
		t.Errorf("name %q, completeness %v, caveats %v", def.Name, def.Completeness, def.Caveats)
	}
}

type tempestEfreetTable struct {
	g       *game.Game
	me, opp *game.Player
	efreet  uuid.UUID
	card    uuid.UUID // the one card in the opponent's hand
}

func newTempestEfreetTable(t *testing.T, oppLife int, oppHand bool) tempestEfreetTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	efreet := effectstest.B12Push(g, me.ID, "Tempest Efreet", "Creature — Efreet", tempestEfreetOracle, 3, 3)
	for opp.Hand.Size() > 0 {
		opp.Hand.PopTop()
	}
	tb := tempestEfreetTable{g: g, me: me, opp: opp, efreet: efreet}
	if oppHand {
		tb.card = uuid.New()
		opp.Hand.PushTop(game.Card{InstanceID: tb.card, Name: "Their Treasure", TypeLine: "Sorcery", ManaCost: "{2}",
			Owner: opp.ID, Controller: opp.ID})
	}
	opp.Life = oppLife
	return tb
}

func (tb tempestEfreetTable) activate(t *testing.T) {
	t.Helper()
	if err := tb.g.ActivateCatalogAbility(tb.me.ID, tb.efreet, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: tb.opp.ID}}}); err != nil {
		t.Fatalf("activate Tempest Efreet: %v", err)
	}
	if !tb.me.Graveyard.Contains(tb.efreet) {
		t.Fatal("Tempest Efreet was not sacrificed as the cost")
	}
	effectstest.PassUntilChoice(t, tb.g, game.PendingChoicePayUnless)
	c := effectstest.PendingOfKind(tb.g, game.PendingChoicePayUnless)
	if c == nil || c.Chooser != tb.opp.ID {
		t.Fatalf("no payment prompt for the target opponent: %+v", c)
	}
}

func ownerIn(z *game.Zone, id uuid.UUID) (uuid.UUID, bool) {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return c.Owner, true
		}
	}
	return uuid.Nil, false
}

// Declined: the revealed card is mine, in my hand; the Efreet is theirs, in
// their graveyard. Permanently: a restore keeps both owners.
func TestTempestEfreetExchangesOwnershipWhenTheOpponentDeclines(t *testing.T) {
	tb := newTempestEfreetTable(t, 20, true)
	tb.activate(t)
	effectstest.AnswerPayUnless(t, tb.g, tb.opp.ID, false)
	effectstest.PassPriorityAroundTable(t, tb.g)
	if tb.opp.Life != 20 {
		t.Errorf("life %d, want 20", tb.opp.Life)
	}
	if owner, ok := ownerIn(tb.me.Hand, tb.card); !ok || owner != tb.me.ID {
		t.Errorf("revealed card in my hand %v with owner %v, want mine", ok, owner)
	}
	if tb.opp.Hand.Contains(tb.card) {
		t.Error("the revealed card is still in the opponent's hand")
	}
	if owner, ok := ownerIn(tb.opp.Graveyard, tb.efreet); !ok || owner != tb.opp.ID {
		t.Errorf("Tempest Efreet in their graveyard %v with owner %v, want theirs", ok, owner)
	}
	if tb.me.Graveyard.Contains(tb.efreet) {
		t.Error("Tempest Efreet is still in my graveyard")
	}
	revealed := false
	for _, ev := range tb.g.Events {
		if ev.Kind == game.EventRevealCards && ev.CardID == tb.card {
			revealed = true
		}
	}
	if !revealed {
		t.Error("the card was not revealed")
	}
}

// Paid: 10 life, and nothing else happens.
func TestTempestEfreetDoesNothingWhenTheOpponentPaysTenLife(t *testing.T) {
	tb := newTempestEfreetTable(t, 20, true)
	tb.activate(t)
	effectstest.AnswerPayUnless(t, tb.g, tb.opp.ID, true)
	effectstest.PassPriorityAroundTable(t, tb.g)
	if tb.opp.Life != 10 {
		t.Errorf("life %d, want 10", tb.opp.Life)
	}
	if owner, ok := ownerIn(tb.opp.Hand, tb.card); !ok || owner != tb.opp.ID {
		t.Error("the opponent lost their card after paying")
	}
	if owner, ok := ownerIn(tb.me.Graveyard, tb.efreet); !ok || owner != tb.me.ID {
		t.Error("Tempest Efreet left my graveyard after the opponent paid")
	}
}

// CR 119.4: a player with less than 10 life can't pay, and the exchange
// happens.
func TestTempestEfreetOpponentBelowTenLifeCantPay(t *testing.T) {
	tb := newTempestEfreetTable(t, 9, true)
	tb.activate(t)
	effectstest.AnswerPayUnless(t, tb.g, tb.opp.ID, true)
	effectstest.PassPriorityAroundTable(t, tb.g)
	if tb.opp.Life != 9 {
		t.Errorf("life %d, want 9", tb.opp.Life)
	}
	if !tb.me.Hand.Contains(tb.card) || !tb.opp.Graveyard.Contains(tb.efreet) {
		t.Error("the exchange did not happen for a player who could not pay")
	}
}

// An empty hand reveals nothing, and nothing is exchanged (CR 701.12a).
func TestTempestEfreetWithAnEmptyHandExchangesNothing(t *testing.T) {
	tb := newTempestEfreetTable(t, 20, false)
	tb.activate(t)
	effectstest.AnswerPayUnless(t, tb.g, tb.opp.ID, false)
	effectstest.PassPriorityAroundTable(t, tb.g)
	if owner, ok := ownerIn(tb.me.Graveyard, tb.efreet); !ok || owner != tb.me.ID {
		t.Error("Tempest Efreet changed owner with nothing to exchange")
	}
}

// Only an opponent can be the target.
func TestTempestEfreetCantTargetItsController(t *testing.T) {
	tb := newTempestEfreetTable(t, 20, true)
	if err := tb.g.ActivateCatalogAbility(tb.me.ID, tb.efreet, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: tb.me.ID}}}); err == nil {
		t.Error("Tempest Efreet targeted its controller")
	}
	if !tb.g.Battlefield.Contains(tb.efreet) {
		t.Error("the refused activation sacrificed the Efreet")
	}
}
