package testsru

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g061_cards_test.go — S82 GAP8 batch g061 (#6479), seam S8-34.

const (
	g061CloneCrafter = "78d5694e-14ec-4e6b-9519-13ba0ccb853b"
	g061VesuvanMist  = "994342ec-9e03-4b67-aa62-ef67d08b12ce"
	g061Slicer       = "e6ea1ff2-0cfc-46cb-845c-06faf98cd388"
	g061Duplicator   = "3a5b8972-7e50-42aa-a922-fa476260fafd"
	g061Tome         = "a8455d49-867d-4282-92d4-34c2bc7f69e4"
	g061Narrative    = "f8b624b2-2064-4be5-818e-7b40dd7eb994"
)

func TestG061CardsAreRegisteredFull(t *testing.T) {
	g06xRegisteredFull(t, map[string]string{
		g061CloneCrafter: "Clone Crafter",
		g061VesuvanMist:  "Vesuvan Mist",
		g061Slicer:       "Nantuko Slicer",
		g061Duplicator:   "Warzone Duplicator",
		g061Tome:         "Tome of the Infinite",
		g061Narrative:    "Change the Narrative",
	})
}

// --- Clone Crafter ---------------------------------------------------------

// The controller chooses the opponent; the duplicate is of a creature card
// of THAT library (the only creature there), has prismatic, and the library
// is untouched.
func TestG061CloneCrafterDuplicatesARandomCreatureOfTheChosenOpponent(t *testing.T) {
	g, me, opp := g06xTable(t)
	third := g.Seats[2]
	g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"},
		game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}", Power: 3, Toughness: 3},
		game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	g06xLibrary(third, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	crafter := g06xHand(me, game.Card{Name: "Clone Crafter", TypeLine: "Creature — Human Wizard", ManaCost: "{1}{U}", Power: 1, Toughness: 2, OracleID: g061CloneCrafter})
	g06xCast(t, g, me, crafter, "{U}{U}", game.CastSpellParams{})
	g06xSettle(t, g)
	g06xChoosePlayer(t, g, me.ID, opp.ID)
	g06xSettle(t, g)
	g06xOnePrismatic(t, me.Hand, "Hill Giant")
	if n := len(g06xConjured(me.Hand, "Grizzly Bears")); n != 0 {
		t.Errorf("a card of the other opponent's library was duplicated")
	}
	if opp.Library.Size() != 3 {
		t.Errorf("the opponent's library has %d cards, want 3 (a duplicate moves nothing)", opp.Library.Size())
	}
}

// A library with no creature card conjures nothing.
func TestG061CloneCrafterFindsNoCreature(t *testing.T) {
	g, me, opp := g06xTable(t)
	g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	crafter := g06xHand(me, game.Card{Name: "Clone Crafter", TypeLine: "Creature — Human Wizard", ManaCost: "{1}{U}", Power: 1, Toughness: 2, OracleID: g061CloneCrafter})
	before := me.Hand.Size()
	g06xCast(t, g, me, crafter, "{U}{U}", game.CastSpellParams{})
	g06xSettle(t, g)
	g06xChoosePlayer(t, g, me.ID, opp.ID)
	g06xSettle(t, g)
	if me.Hand.Size() != before-1 {
		t.Errorf("hand %d, want %d: nothing is conjured", me.Hand.Size(), before-1)
	}
}

// --- Vesuvan Mist ----------------------------------------------------------

// Kicked, it returns the permanent and conjures a prismatic duplicate of the
// returned card; unkicked, it only returns it.
func TestG061VesuvanMistKickedDuplicatesTheReturnedCard(t *testing.T) {
	for _, kicked := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
		mist := g06xHand(me, game.Card{Name: "Vesuvan Mist", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: g061VesuvanMist})
		params := game.CastSpellParams{Targets: effectstest.Pr7bTargets(giant)}
		mana := "{U}{U}"
		if kicked {
			params.OptionalCosts = []int{0}
			mana = "{U}{U}{B}{B}"
		}
		g06xCast(t, g, me, mist, mana, params)
		g06xSettle(t, g)
		if !opp.Hand.Contains(giant) {
			t.Fatalf("kicked %v: the creature was not returned to its owner's hand", kicked)
		}
		n := len(g06xConjured(me.Hand, "Hill Giant"))
		if kicked {
			g06xOnePrismatic(t, me.Hand, "Hill Giant")
		} else if n != 0 {
			t.Errorf("unkicked: %d duplicates, want 0", n)
		}
	}
}

// --- Nantuko Slicer --------------------------------------------------------

// Kicked: my card returns and the opponent's graveyard card is duplicated
// with prismatic. Unkicked: only the first target is chosen.
func TestG061NantukoSlicerKickedTakesASecondTarget(t *testing.T) {
	for _, kicked := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		mine := effectstest.PushGraveyardPermanent(me, "Opt", "Instant", "{U}")
		theirs := effectstest.PushGraveyardPermanent(opp, "Hill Giant", "Creature — Giant", "{3}{R}")
		slicer := g06xHand(me, game.Card{Name: "Nantuko Slicer", TypeLine: "Creature — Insect", ManaCost: "{2}{G}{G}", Power: 3, Toughness: 2, OracleID: g061Slicer})
		params := game.CastSpellParams{}
		mana := "{G}{G}{G}{G}"
		if kicked {
			params.OptionalCosts = []int{0}
			mana += "{B}"
		}
		g06xCast(t, g, me, slicer, mana, params)
		effectstest.PickCard(t, g, me.ID, mine)
		if kicked {
			effectstest.PickCard(t, g, me.ID, theirs)
		} else if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			t.Fatalf("unkicked: a second target is asked: %+v", p)
		}
		g06xSettle(t, g)
		if !me.Hand.Contains(mine) {
			t.Errorf("kicked %v: my card did not return to my hand", kicked)
		}
		if kicked {
			g06xOnePrismatic(t, me.Hand, "Hill Giant")
			if !opp.Graveyard.Contains(theirs) {
				t.Error("the opponent's card left their graveyard")
			}
		} else if n := len(g06xConjured(me.Hand, "Hill Giant")); n != 0 {
			t.Errorf("unkicked: %d duplicates, want 0", n)
		}
	}
}

// --- Warzone Duplicator ----------------------------------------------------

// A 6/6 returns a smaller creature and duplicates it with prismatic; a
// bigger one is not a legal target.
func TestG061WarzoneDuplicatorReturnsAndDuplicates(t *testing.T) {
	g, me, opp := g06xTable(t)
	giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
	huge := g06xCreature(g, opp.ID, "Colossal Dreadmaw", "{4}{G}{G}", 6, 6)
	dup := g06xHand(me, game.Card{Name: "Warzone Duplicator", TypeLine: "Artifact Creature — Construct", ManaCost: "{6}", Power: 6, Toughness: 6, OracleID: g061Duplicator})
	g06xCast(t, g, me, dup, "{C}{C}{C}{C}{C}{C}", game.CastSpellParams{})
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if effectstest.HasID(p.PickTargetCards, huge) {
		t.Error("a 6/6 is offered against a 6/6 Duplicator")
	}
	effectstest.PickCard(t, g, me.ID, giant)
	g06xSettle(t, g)
	if !opp.Hand.Contains(giant) {
		t.Fatal("the creature was not returned")
	}
	g06xOnePrismatic(t, me.Hand, "Hill Giant")
}

// A token is returned and duplicates nothing.
func TestG061WarzoneDuplicatorDoesNotDuplicateAToken(t *testing.T) {
	g, me, opp := g06xTable(t)
	tok := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1, TokenKey: "soldier-1-1-w"})
	dup := g06xHand(me, game.Card{Name: "Warzone Duplicator", TypeLine: "Artifact Creature — Construct", ManaCost: "{6}", Power: 6, Toughness: 6, OracleID: g061Duplicator})
	g06xCast(t, g, me, dup, "{C}{C}{C}{C}{C}{C}", game.CastSpellParams{})
	effectstest.PickCard(t, g, me.ID, tok)
	g06xSettle(t, g)
	if g.Battlefield.Contains(tok) {
		t.Fatal("the token was not returned")
	}
	if n := len(g06xConjured(me.Hand, "Soldier")); n != 0 {
		t.Errorf("%d duplicates of a token, want 0", n)
	}
}

// --- Tome of the Infinite --------------------------------------------------

// One card of the Tome's spellbook is conjured into my hand with prismatic.
func TestG061TomeOfTheInfiniteConjuresAPrismaticSpellbookCard(t *testing.T) {
	g, me, _ := g06xTable(t)
	tome := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Tome of the Infinite", TypeLine: "Legendary Artifact — Book", OracleID: g061Tome})
	before := me.Hand.Size()
	effectstest.Acrb1AddMana(t, g, me.ID, "{U}")
	if err := g.ActivateCatalogAbility(me.ID, tome, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	g06xSettle(t, g)
	if me.Hand.Size() != before+1 {
		t.Fatalf("hand %d, want %d", me.Hand.Size(), before+1)
	}
	got := me.Hand.Cards[len(me.Hand.Cards)-1]
	for _, c := range me.Hand.Cards {
		if c.Conjured {
			got = c
		}
	}
	if !got.Conjured || !slices.Contains(effects.Spellbook("Tome of the Infinite"), got.Name) {
		t.Fatalf("conjured %q (conjured %v), not a card of the spellbook", got.Name, got.Conjured)
	}
	if !game.HasPrismatic(&got) {
		t.Error("the conjured card does not have prismatic")
	}
}

// --- Change the Narrative --------------------------------------------------

// At my upkeep a random planeswalker card of the catalog is conjured into my
// hand with prismatic, and it costs {1} less: {1}{U}{U} pays its {2}{W}{U}.
func TestG061ChangeTheNarrativeConjuresAPrismaticPlaneswalker(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = f205Pool{cards: []game.Card{
		f205PoolCard("Creature Two", "Creature — Test", "{1}{G}"),
		{Name: "Pool Walker", TypeLine: "Legendary Planeswalker — Test", ManaCost: "{2}{W}{U}", OracleID: "pool-walker"},
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g, me, _ := g06xTable(t)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Change the Narrative", TypeLine: "Enchantment", OracleID: g061Narrative})
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	g06xSettle(t, g)
	walker := g06xOnePrismatic(t, me.Hand, "Pool Walker")
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.Acrb1AddMana(t, g, me.ID, "{B}{B}{B}")
	if err := g.CastSpell(me.ID, walker.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("three black mana for a prismatic {2}{W}{U} planeswalker at {1} less: %v", err)
	}
}
