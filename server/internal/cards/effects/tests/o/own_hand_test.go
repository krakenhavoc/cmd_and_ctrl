package testso

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// own_hand_test.go — "from your hand" and "from anywhere other than their
// hand" when the hand is another player's. Seat 1 controls Sen Triplets and
// casts out of seat 2's hand; every test also casts the same card from seat
// 1's own hand, the ordinary case.

func ownHandOracle(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("no card %q", name)
	return ""
}

// ownHandGame is seat 1's main phase with the Triplets resolved on seat 2.
func ownHandGame(t *testing.T) (g *game.Game, me, opp, third *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp, third = effectstest.SenTripletsResolve(t, g)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp, third
}

// ownHandCast has `me` cast (or play) c, a 4/3 if it is a creature, out of
// `hand`'s hand with `pool` colourless mana floating.
func ownHandCast(g *game.Game, me, hand *game.Player, c game.Card, pool int, params game.CastSpellParams) (uuid.UUID, error) {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), hand.ID, hand.ID
	c.Power, c.Toughness = 4, 3
	g.WithWriteLock(func() { hand.Hand.PushTop(c) })
	effectstest.FillPool(me, pool)
	params.FromZone, params.Strict = "hand", true
	return c.InstanceID, g.CastSpell(me.ID, c.InstanceID, params)
}

func ownHandLabel(theirs bool) string {
	if theirs {
		return "from an opponent's hand"
	}
	return "from their own hand"
}

func TestCastTriggersAskWhoseHandItWas(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine     string
		thirdPlayers       bool
		wantTheirs, wantMy int
	}{
		// "an opponent casts a spell from anywhere other than their hand"
		{"Ghostly Pilferer", "Creature — Spirit Rogue", true, 1, 0},
		// "a player casts a spell from their hand"
		{"Possibility Storm", "Enchantment", true, 0, 1},
		// "you cast a spell from anywhere other than your hand"
		{"Vega, the Watcher", "Legendary Creature — Bird Spirit", false, 1, 0},
		// "you cast a spell from your hand"
		{"Sunbird's Invocation", "Enchantment", false, 0, 1},
		{"Cryptic Pursuit", "Enchantment", false, 0, 1},
		{"Goliath Daydreamer", "Creature — Giant Wizard", false, 0, 1},
	} {
		for _, theirs := range []bool{true, false} {
			g, me, opp, third := ownHandGame(t)
			owner, hand, want := me, me, tc.wantMy
			if tc.thirdPlayers {
				owner = third
			}
			if theirs {
				hand, want = opp, tc.wantTheirs
			}
			src := effectstest.B12Push(g, owner.ID, tc.name, tc.typeLine, ownHandOracle(t, tc.name), 3, 3)
			if _, err := ownHandCast(g, me, hand, game.Card{Name: "Test Instant", TypeLine: "Instant", ManaCost: "{1}"}, 1, game.CastSpellParams{}); err != nil {
				t.Fatalf("%s: cast %s: %v", tc.name, ownHandLabel(theirs), err)
			}
			if got := effectstest.TriggersOnStackFrom(g, src); got != want {
				t.Errorf("%s: a spell cast %s: %d triggers, want %d", tc.name, ownHandLabel(theirs), got, want)
			}
		}
	}
}

// "Whenever you play a land or cast a spell from anywhere other than your
// hand": the land play carries the same question.
func TestLandPlayTriggerAsksWhoseHandItWas(t *testing.T) {
	for _, theirs := range []bool{true, false} {
		g, me, opp, _ := ownHandGame(t)
		src := effectstest.B12Push(g, me.ID, "Shadow of the Goblin", "Enchantment", ownHandOracle(t, "Shadow of the Goblin"), 0, 0)
		hand, want := me, 0
		if theirs {
			hand, want = opp, 1
		}
		if _, err := ownHandCast(g, me, hand, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, 0, game.CastSpellParams{}); err != nil {
			t.Fatalf("play a land %s: %v", ownHandLabel(theirs), err)
		}
		if got := effectstest.TriggersOnStackFrom(g, src); got != want {
			t.Errorf("a land played %s: %d triggers, want %d", ownHandLabel(theirs), got, want)
		}
	}
}

// Whether the cast is allowed, at that price: Drannith Magistrate and
// Experimental Frenzy restrict it, Savvy Trader reduces it, Omniscience
// offers it free.
func TestCastRulesAskWhoseHandItIs(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine       string
		thirdPlayers         bool
		pool                 int
		altCost              string
		theirsOK, myOK, cant bool
	}{
		{"Drannith Magistrate", "Creature — Human Wizard", true, 2, "", false, true, true},
		{"Experimental Frenzy", "Enchantment", false, 2, "", true, false, true},
		{"Savvy Trader", "Creature — Human Citizen", false, 1, "", true, false, false},
		{"Omniscience", "Enchantment", false, 0, effects.GrantedAltCostFree, false, true, false},
	} {
		for _, theirs := range []bool{true, false} {
			g, me, opp, third := ownHandGame(t)
			owner, hand, want := me, me, tc.myOK
			if tc.thirdPlayers {
				owner = third
			}
			if theirs {
				hand, want = opp, tc.theirsOK
			}
			effectstest.B12Push(g, owner.ID, tc.name, tc.typeLine, ownHandOracle(t, tc.name), 3, 3)
			_, err := ownHandCast(g, me, hand, game.Card{Name: "Test Instant", TypeLine: "Instant", ManaCost: "{2}"}, tc.pool,
				game.CastSpellParams{AlternativeCost: tc.altCost})
			if (err == nil) != want {
				t.Errorf("%s: a cast %s: err = %v, want allowed = %v", tc.name, ownHandLabel(theirs), err, want)
			}
			if err != nil && tc.cant && !errors.Is(err, game.ErrCantCast) {
				t.Errorf("%s: a cast %s: err = %v, want ErrCantCast", tc.name, ownHandLabel(theirs), err)
			}
		}
	}
}

// Dream Halls prints no hand, so its offer still reaches a spell in another
// player's.
func TestDreamHallsPaysForASpellInAnotherHand(t *testing.T) {
	g, me, opp, _ := ownHandGame(t)
	effectstest.B12Push(g, me.ID, "Dream Halls", "Enchantment", ownHandOracle(t, "Dream Halls"), 0, 0)
	blue := effectstest.HandCardOf(g, me, "Blue Card", "Instant", "{U}", "")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == blue {
				me.Hand.Cards[i].Colors = []string{"U"}
			}
		}
	})
	if _, err := ownHandCast(g, me, opp, game.Card{Name: "Blue Spell", TypeLine: "Instant", ManaCost: "{U}{U}", Colors: []string{"U"}}, 0,
		game.CastSpellParams{AlternativeCost: effects.GrantedAltCostDreamHalls, AltCostIDs: []uuid.UUID{blue}}); err != nil {
		t.Errorf("Dream Halls for a spell in an opponent's hand: %v", err)
	}
}

// Reaching every zone, the offer is still no permission to cast: a flashback
// card in a graveyard is castable for its flashback cost only (CR 702.34a).
func TestDreamHallsIsNoWayToCastFromTheGraveyard(t *testing.T) {
	g, me, _, _ := ownHandGame(t)
	effectstest.B12Push(g, me.ID, "Dream Halls", "Enchantment", ownHandOracle(t, "Dream Halls"), 0, 0)
	blue := effectstest.HandCardOf(g, me, "Blue Card", "Instant", "{U}", "")
	spell := uuid.New()
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == blue {
				me.Hand.Cards[i].Colors = []string{"U"}
			}
		}
		me.Graveyard.PushTop(game.Card{InstanceID: spell, Name: "Think Twice", TypeLine: "Instant", ManaCost: "{1}{U}",
			Colors: []string{"U"}, OracleID: ownHandOracle(t, "Think Twice"), Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "graveyard",
		AlternativeCost: effects.GrantedAltCostDreamHalls, AltCostIDs: []uuid.UUID{blue}}); err == nil {
		t.Error("Dream Halls cast Think Twice out of the graveyard without flashback")
	}
}

// What the permanent remembers of its cast: "if you cast it from your hand"
// (Coal Stoker), the counters it enters with (Patched Plaything), and "if it
// wasn't cast from your hand" (Chainer, Nightmare Adept).
func TestAnEnteringPermanentRemembersWhoseHandItWas(t *testing.T) {
	for _, theirs := range []bool{true, false} {
		label := ownHandLabel(theirs)

		g, me, opp, _ := ownHandGame(t)
		hand, red, counters := me, 3, 2
		if theirs {
			hand, red, counters = opp, 0, 0
		}
		if _, err := ownHandCast(g, me, hand, game.Card{Name: "Coal Stoker", TypeLine: "Creature — Elemental", ManaCost: "{1}",
			OracleID: ownHandOracle(t, "Coal Stoker")}, 1, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast Coal Stoker %s: %v", label, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.PoolCount(me, "R"); n != red {
			t.Errorf("Coal Stoker cast %s added %d red mana, want %d", label, n, red)
		}

		toy, err := ownHandCast(g, me, hand, game.Card{Name: "Patched Plaything", TypeLine: "Artifact Creature — Toy", ManaCost: "{1}",
			OracleID: ownHandOracle(t, "Patched Plaything")}, 1, game.CastSpellParams{})
		if err != nil {
			t.Fatalf("cast Patched Plaything %s: %v", label, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountersOn(g, toy, game.CounterMinusOne); n != counters {
			t.Errorf("Patched Plaything cast %s has %d -1/-1 counters, want %d", label, n, counters)
		}

		effectstest.B12Push(g, me.ID, "Chainer, Nightmare Adept", "Legendary Creature — Human Minion", ownHandOracle(t, "Chainer, Nightmare Adept"), 3, 2)
		bear, err := ownHandCast(g, me, hand, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}"}, 1, game.CastSpellParams{})
		if err != nil {
			t.Fatalf("cast the Bear %s: %v", label, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.HasKeywordOf(g, bear, "haste"); got != theirs {
			t.Errorf("with Chainer, a creature cast %s has haste = %v, want %v", label, got, theirs)
		}
	}
}

// "Put a +1/+1 counter on it if this spell was cast from anywhere other than
// your hand", read by the resolving spell itself (Otterball Antics).
func TestAResolvingSpellAsksWhoseHandItWas(t *testing.T) {
	for _, theirs := range []bool{true, false} {
		g, me, opp, _ := ownHandGame(t)
		hand, want := me, 0
		if theirs {
			hand, want = opp, 1
		}
		if _, err := ownHandCast(g, me, hand, game.Card{Name: "Otterball Antics", TypeLine: "Instant", ManaCost: "{1}",
			OracleID: ownHandOracle(t, "Otterball Antics")}, 1, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast Otterball Antics %s: %v", ownHandLabel(theirs), err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		otters := effectstest.TokensNamed(g, "Otter")
		if len(otters) != 1 {
			t.Fatalf("cast %s: %d Otters, want 1", ownHandLabel(theirs), len(otters))
		}
		if n := otters[0].Counters[game.CounterPlusOne]; n != want {
			t.Errorf("cast %s: the Otter has %d +1/+1 counters, want %d", ownHandLabel(theirs), n, want)
		}
	}
}

// The turn's tally: "if you haven't cast a spell from your hand this turn"
// (Prairie Dog).
func TestTheCastTallyAsksWhoseHandItWas(t *testing.T) {
	for _, theirs := range []bool{true, false} {
		g, me, opp, _ := ownHandGame(t)
		dog := effectstest.B12Push(g, me.ID, "Prairie Dog", "Creature — Squirrel", ownHandOracle(t, "Prairie Dog"), 2, 2)
		hand, want := me, 0
		if theirs {
			hand, want = opp, 1
		}
		if _, err := ownHandCast(g, me, hand, game.Card{Name: "Test Instant", TypeLine: "Instant", ManaCost: "{1}"}, 1, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", ownHandLabel(theirs), err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountersOn(g, dog, game.CounterPlusOne); n != want {
			t.Errorf("after a cast %s, Prairie Dog has %d +1/+1 counters, want %d", ownHandLabel(theirs), n, want)
		}
	}
}

// Transpose's Wizard asks for your own hand.
func TestTransposeCastFromAnOpponentsHandMakesNoWizard(t *testing.T) {
	for _, theirs := range []bool{true, false} {
		g, me, opp, _ := ownHandGame(t)
		hand, want := me, 1
		if theirs {
			hand, want = opp, 0
		}
		keep := effectstest.HandCard(me, "Keep", "Creature — Bear")
		if _, err := ownHandCast(g, me, hand, game.Card{Name: "Transpose", TypeLine: "Instant", OracleID: effectstest.OracleNamed(t, "Transpose")}, 3, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		// Any card of mine will do; the Transpose itself is on the stack.
		effectstest.AnswerDiscard(t, g, me.ID, keep)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.B43TokensNamed(g, me.ID, "Wizard"); n != want {
			t.Errorf("cast from %s: %d Wizards, want %d", ownHandLabel(theirs), n, want)
		}
	}
}

// Retrieve the Esper prints "from a graveyard", not "from anywhere else".
func TestRetrieveTheEsperCastFromExileGetsNoCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	card := game.Card{InstanceID: uuid.New(), Name: "Retrieve the Esper", TypeLine: "Sorcery",
		OracleID: effectstest.OracleNamed(t, "Retrieve the Esper"), Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() {
		g.Exile.PushTop(card)
		g.GrantCastPermissionOverCardForEffect(card.InstanceID, game.CastPermission{Player: me.ID, Label: "test"})
	})
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("cast from exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	made := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() {
			made = true
			if n := c.Counters[game.CounterPlusOne]; n != 0 {
				t.Errorf("the token has %d +1/+1 counters, want none", n)
			}
		}
	}
	if !made {
		t.Error("no token")
	}
}
