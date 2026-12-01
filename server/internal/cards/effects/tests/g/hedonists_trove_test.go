package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hedonistsTroveOracle = "9d5f712a-d46c-4d7e-8fea-45fdadb458df"

func TestHedonistsTroveIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(hedonistsTroveOracle)
	if !ok || spec.Name != "Hedonist's Trove" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// hedonistsTroveTable casts the Trove for the active player, targets the
// next seat with its enters trigger and resolves it. It returns the game,
// the Trove and the cards that were in the opponent's graveyard.
func hedonistsTroveTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, map[string]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	other := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	cards := map[string]uuid.UUID{}
	g.WithWriteLock(func() {
		for _, c := range []game.Card{
			{Name: "Their Swamp", TypeLine: "Basic Land — Swamp"},
			{Name: "Their Forest", TypeLine: "Basic Land — Forest"},
			{Name: "Their Sorcery", TypeLine: "Sorcery", ManaCost: "{1}"},
			{Name: "Their Instant", TypeLine: "Instant", ManaCost: "{1}"},
		} {
			c.InstanceID = uuid.New()
			c.Owner, c.Controller = opp.ID, opp.ID
			opp.Graveyard.PushTop(c)
			cards[c.Name] = c.InstanceID
		}
		c := game.Card{InstanceID: uuid.New(), Name: "Elsewhere", TypeLine: "Sorcery", ManaCost: "{1}", Owner: other.ID, Controller: other.ID}
		other.Graveyard.PushTop(c)
		cards[c.Name] = c.InstanceID
	})
	trove := effectstest.RfdHandCard(me, "Hedonist's Trove", "Enchantment", "{5}{B}{B}", hedonistsTroveOracle, 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}{B}{B}")
	if err := g.CastSpell(me.ID, trove, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Hedonist's Trove: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, trove, cards
}

// The enters trigger exiles the target opponent's whole graveyard,
// linked to the Trove, and nobody else's. Lands among them may be played
// (each with a land play), and ONE spell each turn may be cast; a second
// spell is refused while a land play is not.
func TestHedonistsTroveOneSpellEachTurnAndLands(t *testing.T) {
	g, me, trove, cards := hedonistsTroveTable(t)
	for _, name := range []string{"Their Swamp", "Their Forest", "Their Sorcery", "Their Instant"} {
		if got := effectstest.CardInExile(t, g, cards[name]).ExiledWith.ID; got != trove {
			t.Fatalf("%s is linked to %s, want the Trove", name, got)
		}
	}
	if effectstest.E2Zone(g, cards["Elsewhere"]) != game.ZoneGraveyard {
		t.Fatal("another player's graveyard was exiled")
	}

	play := func(id uuid.UUID) error {
		return g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "exile", Strict: true})
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if !effectstest.EnumeratedFor(g, me.ID, cards["Their Sorcery"]) {
		t.Error("the bot is not offered an exiled spell")
	}
	if err := play(cards["Their Sorcery"]); err != nil {
		t.Fatalf("cast an exiled spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	// The spell spent the turn's use; a land does not need it.
	effectstest.FloatMana(t, g, me, "{C}")
	if err := play(cards["Their Instant"]); err == nil {
		t.Fatal("a second spell from among the exiled cards in one turn")
	}
	if effectstest.EnumeratedFor(g, me.ID, cards["Their Instant"]) {
		t.Error("the spent use is still offered")
	}
	if err := play(cards["Their Swamp"]); err != nil {
		t.Fatalf("play an exiled land after the turn's spell: %v", err)
	}
	// One land play a turn (CR 305.2).
	if err := play(cards["Their Forest"]); err == nil {
		t.Fatal("a second land in one turn")
	}
}

// Without the Trove the cards are no longer "exiled with this
// enchantment": nothing may be played.
func TestHedonistsTroveEndsWhenItLeaves(t *testing.T) {
	g, me, trove, cards := hedonistsTroveTable(t)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, trove); err != nil {
		t.Fatalf("move the Trove away: %v", err)
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, cards["Their Sorcery"], game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("a spell was cast from among the cards after the Trove left")
	}
	if err := g.CastSpell(me.ID, cards["Their Swamp"], game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("a land was played from among the cards after the Trove left")
	}
}
