package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// blighted_nightmare_test.go — S9-12: "Blight X, Return this enchantment
// to its owner's hand: Return target creature card with mana value X or
// less from your graveyard to the battlefield. X can't be greater than
// the greatest toughness among creatures you control. Activate only as a
// sorcery."

const blightedNightmareOracle = "00f06814-0419-4956-8003-c6a0b58ee330"

type nightmareTable struct {
	g            *game.Game
	me           *game.Player
	nightmare    uuid.UUID
	giant, small uuid.UUID // a 3/3 and a 1/1 on the battlefield
	two, four    uuid.UUID // creature cards in the graveyard, MV 2 and 4
}

func nightmareSetup(t *testing.T) nightmareTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	w := nightmareTable{g: g, me: me}
	w.giant = effectstest.PushVanillaCreature(g, me.ID, "Giant", 3, 3)
	w.small = effectstest.PushVanillaCreature(g, me.ID, "Squire", 1, 1)
	w.two = uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: w.two, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	w.four = uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: w.four, Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{3}{R}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	w.nightmare = uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: w.nightmare, Name: "Blighted Nightmare", TypeLine: "Enchantment", ManaCost: "{2}{B}",
		OracleID: blightedNightmareOracle, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	return w
}

func (w nightmareTable) activate(x int, blight []uuid.UUID, target uuid.UUID) error {
	return w.g.ActivateCatalogAbility(w.me.ID, w.nightmare, 0, game.ActivateAbilityParams{
		Strict: true, XValue: x, BlightIDs: blight, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}},
	})
}

func TestBlightedNightmareBlightsXAndReturnsACreatureCardOfManaValueX(t *testing.T) {
	w := nightmareSetup(t)
	if err := w.activate(2, []uuid.UUID{w.giant}, w.two); err != nil {
		t.Fatalf("Blight 2 returning the two-drop: %v", err)
	}
	if !w.me.Hand.Contains(w.nightmare) {
		t.Error("the enchantment should have returned to its owner's hand as part of the cost")
	}
	if c, ok := w.g.LookupCardForEffect(w.giant); !ok || c.Counters[game.CounterMinusOne] != 2 {
		t.Errorf("the Giant should carry two -1/-1 counters, got %v", c.Counters)
	}
	effectstest.PassPriorityAroundTable(t, w.g)
	if !w.g.Battlefield.Contains(w.two) {
		t.Error("the mana value 2 creature card should be on the battlefield")
	}
}

func TestBlightedNightmareRefusesAnXAboveTheGreatestToughness(t *testing.T) {
	w := nightmareSetup(t)
	// The greatest toughness is 3, so X = 4 (for the Ogre) is refused.
	if err := w.activate(4, []uuid.UUID{w.giant}, w.four); err == nil {
		t.Fatal("X = 4 was accepted with a greatest toughness of 3")
	}
	if !w.g.Battlefield.Contains(w.nightmare) {
		t.Fatal("a refused activation returned the enchantment")
	}
}

func TestBlightedNightmareRefusesATargetAboveX(t *testing.T) {
	w := nightmareSetup(t)
	if err := w.activate(3, []uuid.UUID{w.giant}, w.four); err == nil {
		t.Fatal("a mana value 4 card was accepted as the target of X = 3")
	}
	if err := w.activate(2, nil, w.two); err == nil {
		t.Fatal("Blight 2 that named no creature was accepted")
	}
}

func TestBlightedNightmaresEntryGrowsTheCreatureCardsInYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{B}")
	id, err := effectstest.AvB13Cast(t, g, game.Card{Name: "Blighted Nightmare", TypeLine: "Enchantment", ManaCost: "{2}{B}", OracleID: blightedNightmareOracle},
		game.CastSpellParams{Strict: true})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g) // the spell
	effectstest.PassPriorityAroundTable(t, g) // the entry trigger
	if !g.Battlefield.Contains(id) {
		t.Fatal("the enchantment did not enter")
	}
	for _, c := range me.Graveyard.Cards {
		if c.InstanceID == bear {
			if p, tough := c.PerpetualPTDelta(); p != 1 || tough != 1 {
				t.Errorf("the Bear's perpetual change = %+d/%+d, want +1/+1", p, tough)
			}
			return
		}
	}
	t.Fatal("the Bear left the graveyard")
}
