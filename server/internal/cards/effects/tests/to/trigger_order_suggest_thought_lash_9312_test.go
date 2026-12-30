package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_thought_lash_9312_test.go — #9312: Thought Lash's
// cumulative upkeep and Phyrexian Arena's draw in one upkeep. The prompt
// gave no suggestion, so the batch kept the order it triggered in:
// Thought Lash first. Declined, its "that player exiles all cards from
// their library" went on the stack above Arena's draw, and the draw from
// the empty library lost the game (CR 704.5b). The draw is now suggested
// first, and the player who declines stays in the game.

const (
	t9312LashOracle  = "81fe7c5e-503e-488c-b06c-1615ed38e5a3"
	t9312ArenaOracle = "ee579a32-a048-4335-b966-231ba731cdea"
)

func useThoughtLashAndArenaText(t *testing.T) {
	t.Helper()
	texts := map[string]oracletext.Card{
		t9312LashOracle: {Name: "Thought Lash", Faces: []oracletext.Face{{Name: "Thought Lash",
			Text: "Cumulative upkeep—Exile the top card of your library. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\n" +
				"When a player doesn't pay this enchantment's cumulative upkeep, that player exiles all cards from their library.\n" +
				"Exile the top card of your library: Prevent the next 1 damage that would be dealt to you this turn."}}},
		t9312ArenaOracle: {Name: "Phyrexian Arena", Faces: []oracletext.Face{{Name: "Phyrexian Arena",
			Text: "At the beginning of your upkeep, you draw a card and you lose 1 life."}}},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		return c, ok
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

// t9312Upkeep puts Thought Lash and Phyrexian Arena under a seat, in
// the order given, and walks to its upkeep's order prompt. It returns the
// prompt, the suggestion's labels and ids (resolution order), and why.
func t9312Upkeep(t *testing.T, arenaFirst bool) (*game.Game, *game.Player, *game.PendingChoice, []string, []uuid.UUID, string) {
	t.Helper()
	useThoughtLashAndArenaText(t)
	g := effectstest.NewCatalogGame(t)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[seat]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	push := []func(){
		func() {
			effectstest.PushCatalogPermanent(g, me.ID, "Thought Lash", "Enchantment", t9312LashOracle, false)
		},
		func() {
			effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", t9312ArenaOracle, false)
		},
	}
	if arenaFirst {
		push[0], push[1] = push[1], push[0]
	}
	for _, f := range push {
		f()
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	ch := effectstest.TriggerOrderPromptFor(g, me.ID)
	if ch == nil {
		t.Fatal("Thought Lash beside Phyrexian Arena did not ask for an order")
	}
	v := protocol.ViewOfGame(g)
	labels := map[string]string{}
	for _, it := range v.PendingTriggers {
		labels[it.ID] = it.Label
	}
	for _, c := range v.PendingChoices {
		if c.ID != ch.ID.String() {
			continue
		}
		var names []string
		var ids []uuid.UUID
		for _, id := range c.TriggerOrderSuggested {
			names = append(names, labels[id])
			ids = append(ids, uuid.MustParse(id))
		}
		return g, me, ch, names, ids, c.TriggerOrderSuggestedWhy
	}
	t.Fatal("the order prompt is not in the view")
	return nil, nil, nil, nil, nil, ""
}

// t9312Decline answers the prompt with order, declines Thought Lash's
// upkeep and passes until the stack is empty.
func t9312Decline(t *testing.T, g *game.Game, me *game.Player, ch *game.PendingChoice, order []uuid.UUID) {
	t.Helper()
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 32 && (!effectstest.StackFullyEmpty(g) || effectstest.HasPayUnlessFor(g, me.ID)) && !me.Eliminated; i++ {
		if effectstest.HasPayUnlessFor(g, me.ID) {
			effectstest.AnswerPayUnless(t, g, me.ID, false)
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
}

// From either harvest order the draw is suggested first, and the player
// who accepts it and declines Thought Lash's upkeep stays in the game.
func TestPhyrexianArenasDrawIsSuggestedBeforeThoughtLashsUpkeep(t *testing.T) {
	reordered := false
	for _, arenaFirst := range []bool{false, true} {
		g, me, ch, names, ids, why := t9312Upkeep(t, arenaFirst)
		if len(names) != 2 || !strings.HasPrefix(names[0], "Phyrexian Arena") {
			t.Fatalf("arena pushed first %v: suggested %q, want Phyrexian Arena's draw first", arenaFirst, names)
		}
		if why != "" {
			reordered = true
			if !strings.Contains(why, "a draw before a cumulative upkeep whose decline empties the library") {
				t.Errorf("arena pushed first %v: why %q does not name the rule", arenaFirst, why)
			}
		}
		hand := me.Hand.Size()
		t9312Decline(t, g, me, ch, ids)
		if me.Eliminated {
			t.Fatalf("arena pushed first %v: the player who drew first and declined Thought Lash's upkeep left the game", arenaFirst)
		}
		if me.Hand.Size() != hand+1 || me.Library.Size() != 0 {
			t.Errorf("arena pushed first %v: hand %d → %d, library %d: want the card drawn and the library exiled", arenaFirst, hand, me.Hand.Size(), me.Library.Size())
		}
	}
	if !reordered {
		t.Error("neither harvest order put Thought Lash first: the test does not reach the rule")
	}
}

// Thought Lash resolving first, declined, is the order that loses: the
// reason for the rule.
func TestThoughtLashFirstAndDeclinedDecksThePlayer(t *testing.T) {
	g, me, ch, _, ids, _ := t9312Upkeep(t, false)
	t9312Decline(t, g, me, ch, []uuid.UUID{ids[1], ids[0]})
	if !me.Eliminated {
		t.Errorf("Thought Lash first and declined: the player is still in the game (library %d)", me.Library.Size())
	}
}
