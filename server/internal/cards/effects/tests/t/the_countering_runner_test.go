package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_countering_runner_test.go — S82 seam S10-20 (#6479).

const (
	runnerOracle       = "9761c2bc-1e18-4fe4-8ccc-7b2df9ae7046"
	runnerCounterspell = "cc187110-1148-4090-bbb8-e205694a39f5"
	runnerRemand       = "d71cd08e-3e84-41ff-b9db-9e343c0af6b4"
	runnerShock        = "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d"
)

// runnerTable puts The Countering Runner under seat 0, has seat 0 cast a
// Shock at seat 1's creature and seat 1 answer with a Shock at seat 0's
// creature, so seat 1's spell is on top of the stack and seat 0 holds
// priority.
func runnerTable(t *testing.T) (g *game.Game, me, opp *game.Player, theirs, mine string) {
	t.Helper()
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		runnerCounterspell: {Name: "Counterspell", Text: "Counter target spell."},
		runnerRemand:       {Name: "Remand", Text: "Return target spell to its owner's hand. Draw a card."},
		runnerShock:        {Name: "Shock", Text: "Shock deals 2 damage to any target."},
	})
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "The Countering Runner", "Legendary Creature — Merfolk Gamer", runnerOracle, false)
	myBear := effectstest.Pr7Creature(g, me.ID, "My Bear", 2)
	theirBear := effectstest.Pr7Creature(g, opp.ID, "Their Bear", 2)
	effectstest.AdvanceToMain(t, g)
	m := effectstest.RespondWith(t, g, me, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", OracleID: runnerShock},
		game.CastSpellParams{Targets: effectstest.CardTargets(theirBear)})
	o := effectstest.RespondWith(t, g, opp, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", OracleID: runnerShock},
		game.CastSpellParams{Targets: effectstest.CardTargets(myBear)})
	return g, me, opp, o.String(), m.String()
}

func TestTheCounteringRunnerDiscountsACounterspellAndPunishesTheCounteredPlayer(t *testing.T) {
	g, me, opp, theirs, _ := runnerTable(t)
	target := effectstest.CardTargets(uuidOf(t, theirs))
	hand := len(me.Hand.Cards)
	// {U}{U} less: Counterspell is free, cast strictly from an empty pool.
	effectstest.RespondWith(t, g, me, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: runnerCounterspell},
		game.CastSpellParams{Targets: target, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.PsychicDamage != 2 {
		t.Fatalf("opponent's psychic damage %d, want 2", opp.PsychicDamage)
	}
	if opp.Life != 40 {
		t.Errorf("psychic damage cost life: %d", opp.Life)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d (a card drawn)", got, hand+1)
	}
}

// A spell that targets a spell but counters nothing pays full price.
func TestTheCounteringRunnerDoesNotDiscountASpellThatCountersNothing(t *testing.T) {
	g, me, _, theirs, _ := runnerTable(t)
	card := game.Card{Name: "Remand", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: runnerRemand, Owner: me.ID, Controller: me.ID}
	card.InstanceID = uuidOf(t, "00000000-0000-4000-8000-0000000000aa")
	g.WithWriteLock(func() { me.Hand.PushTop(card) })
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Targets: effectstest.CardTargets(uuidOf(t, theirs)), Strict: true}); err == nil {
		t.Fatal("Remand was cast from an empty pool")
	}
}

// Countering your own spell is no opponent's spell.
func TestTheCounteringRunnerIgnoresYourOwnCounteredSpell(t *testing.T) {
	g, me, opp, _, mine := runnerTable(t)
	effectstest.RespondWith(t, g, me, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: runnerCounterspell},
		game.CastSpellParams{Targets: effectstest.CardTargets(uuidOf(t, mine)), Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range []*game.Player{me, opp} {
		if p.PsychicDamage != 0 {
			t.Errorf("%s was dealt %d psychic damage", p.Name, p.PsychicDamage)
		}
	}
}

// 20 psychic damage loses the game.
func TestPsychicDamageLosesTheGameAtTwenty(t *testing.T) {
	g, me, opp, theirs, _ := runnerTable(t)
	g.WithWriteLock(func() { opp.PsychicDamage = 18 })
	effectstest.RespondWith(t, g, me, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: runnerCounterspell},
		game.CastSpellParams{Targets: effectstest.CardTargets(uuidOf(t, theirs)), Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Eliminated || opp.LossCause != game.LossEffect {
		t.Fatalf("opponent eliminated %v (%q) at %d psychic damage", opp.Eliminated, opp.LossCause, opp.PsychicDamage)
	}
}

func uuidOf(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
