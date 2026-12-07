package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g062_cards_test.go — S82 GAP8 batch g062 (#6479), seam S8-34.

const (
	g062UndercityPlunder = "6c41f596-dde3-43d3-aca9-2ad0543d60cc"
	g062AgentOfRaffine   = "0fc93bc8-b3d4-4161-b6a8-385fac1525b4"
	g062Spellthief       = "2858b91a-f1c4-4730-86d5-334b7dab4978"
	g062SoulServitude    = "b8949341-7a8e-402c-a05e-cf26c270cf36"
	g062Vona             = "e78062d2-5e06-40d0-b44e-cb6a7994cc41"
	g062Juggle           = "0ff41fce-fbd4-4892-81b2-62f9c4bc5724"
	g062Gutmorn          = "9163a809-bab8-4807-9be8-eff836988228"
	g062BindToSecrecy    = "d93fef14-c821-4a65-9e84-f268f777737f"
)

func TestG062CardsAreRegisteredFull(t *testing.T) {
	g06xRegisteredFull(t, map[string]string{
		g062UndercityPlunder: "Undercity Plunder",
		g062AgentOfRaffine:   "Agent of Raffine",
		g062Spellthief:       "Futurist Spellthief",
		g062SoulServitude:    "Soul Servitude",
		g062Vona:             "Vona de Iedo, the Antifex",
		g062Juggle:           "Juggle the Performance",
		g062Gutmorn:          "Gutmorn, Pactbound Servant",
		g062BindToSecrecy:    "Bind to Secrecy",
	})
}

// --- Undercity Plunder -----------------------------------------------------

func g062CastPlunder(t *testing.T, g *game.Game, me, opp *game.Player) {
	t.Helper()
	g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	spell := g06xHand(me, game.Card{Name: "Undercity Plunder", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: g062UndercityPlunder})
	g06xCast(t, g, me, spell, "{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
	effectstest.AnswerDiscard(t, g, opp.ID, opp.Hand.Cards[0].InstanceID)
}

// They decline the additional discard: I get a prismatic duplicate of a
// card of their library.
func TestG062UndercityPlunderDeclinedConjures(t *testing.T) {
	g, me, opp := g06xTable(t)
	g062CastPlunder(t, g, me, opp)
	hand := opp.Hand.Size()
	effectstest.AnswerDiscard(t, g, opp.ID)
	g06xSettle(t, g)
	if opp.Hand.Size() != hand {
		t.Errorf("the opponent discarded on a declined second discard")
	}
	g06xOnePrismatic(t, me.Hand, "Opt")
}

// They discard the additional card: nothing is conjured.
func TestG062UndercityPlunderSecondDiscardStopsTheConjure(t *testing.T) {
	g, me, opp := g06xTable(t)
	g062CastPlunder(t, g, me, opp)
	effectstest.AnswerDiscard(t, g, opp.ID, opp.Hand.Cards[0].InstanceID)
	g06xSettle(t, g)
	if n := len(g06xConjured(me.Hand, "Opt")); n != 0 {
		t.Errorf("%d duplicates after a second discard, want 0", n)
	}
}

// --- Agent of Raffine ------------------------------------------------------

// I get a prismatic duplicate of their top card, and then that card is
// exiled face down.
func TestG062AgentOfRaffineDuplicatesThenExilesTheTopCard(t *testing.T) {
	g, me, opp := g06xTable(t)
	ids := g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"},
		game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	agent := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Agent of Raffine", TypeLine: "Creature — Human Rogue", OracleID: g062AgentOfRaffine, Power: 1, Toughness: 2})
	effectstest.Acrb1AddMana(t, g, me.ID, "{U}{U}")
	if err := g.ActivateCatalogAbility(me.ID, agent, 0, game.ActivateAbilityParams{Targets: effectstest.Pr6Player(opp.ID)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	g06xSettle(t, g)
	g06xOnePrismatic(t, me.Hand, "Opt")
	if opp.Library.Contains(ids[0]) || !g.Exile.Contains(ids[0]) {
		t.Fatal("the top card was not exiled")
	}
	for _, c := range g.Exile.Cards {
		if c.InstanceID == ids[0] && !c.FaceDown {
			t.Error("the exiled card is face up")
		}
	}
	if !opp.Library.Contains(ids[1]) {
		t.Error("more than the top card left the library")
	}
}

// --- Futurist Spellthief ---------------------------------------------------

// Flashed in over a spell, it conjures a prismatic duplicate of that spell's
// card; the spell itself still resolves.
func TestG062FuturistSpellthiefDuplicatesTargetSpell(t *testing.T) {
	g, me, _ := g06xTable(t)
	opt := g06xHand(me, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	effectstest.Acrb1AddMana(t, g, me.ID, "{U}")
	if err := g.CastSpell(me.ID, opt, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Opt: %v", err)
	}
	thief := g06xHand(me, game.Card{Name: "Futurist Spellthief", TypeLine: "Creature — Moonfolk Wizard", ManaCost: "{2}{U}", Power: 3, Toughness: 2, OracleID: g062Spellthief})
	g06xCast(t, g, me, thief, "{U}{U}{U}", game.CastSpellParams{})
	effectstest.PickCard(t, g, me.ID, opt)
	g06xSettle(t, g)
	g06xOnePrismatic(t, me.Hand, "Opt")
	if !me.Graveyard.Contains(opt) {
		t.Error("the targeted spell did not resolve")
	}
}

// --- Soul Servitude --------------------------------------------------------

// The opponent sacrifices; the reflexive trigger lets me discard; a discard
// conjures a prismatic duplicate of the sacrificed creature, a declined one
// does not.
func TestG062SoulServitudeDiscardToDuplicate(t *testing.T) {
	for _, discard := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
		spell := g06xHand(me, game.Card{Name: "Soul Servitude", TypeLine: "Instant", ManaCost: "{2}{B}", OracleID: g062SoulServitude})
		g06xCast(t, g, me, spell, "{B}{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
		effectstest.AnswerSacrifice(t, g, opp.ID, giant)
		g06xSettle(t, g)
		if g.Battlefield.Contains(giant) {
			t.Fatal("the creature was not sacrificed")
		}
		if discard {
			effectstest.AnswerDiscard(t, g, me.ID, me.Hand.Cards[0].InstanceID)
		} else {
			effectstest.AnswerDiscard(t, g, me.ID)
		}
		g06xSettle(t, g)
		n := len(g06xConjured(me.Hand, "Hill Giant"))
		if discard {
			g06xOnePrismatic(t, me.Hand, "Hill Giant")
		} else if n != 0 {
			t.Errorf("no discard: %d duplicates, want 0", n)
		}
	}
}

// --- Vona de Iedo, the Antifex ---------------------------------------------

// The permanent is destroyed; discarding then conjures a prismatic duplicate
// of it, declining does not.
func TestG062VonaDestroysThenMayDuplicate(t *testing.T) {
	for _, discard := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
		vona := g06xHand(me, game.Card{Name: "Vona de Iedo, the Antifex", TypeLine: "Legendary Creature — Vampire Cleric Knight", ManaCost: "{2}{W}{B}{B}", Power: 4, Toughness: 2, OracleID: g062Vona})
		g06xCast(t, g, me, vona, "{W}{B}{B}{B}{B}", game.CastSpellParams{})
		effectstest.PickCard(t, g, me.ID, giant)
		g06xSettle(t, g)
		if g.Battlefield.Contains(giant) {
			t.Fatal("the permanent was not destroyed")
		}
		if discard {
			effectstest.AnswerDiscard(t, g, me.ID, me.Hand.Cards[0].InstanceID)
		} else {
			effectstest.AnswerDiscard(t, g, me.ID)
		}
		g06xSettle(t, g)
		n := len(g06xConjured(me.Hand, "Hill Giant"))
		if discard {
			g06xOnePrismatic(t, me.Hand, "Hill Giant")
		} else if n != 0 {
			t.Errorf("no discard: %d duplicates, want 0", n)
		}
	}
}

// --- Juggle the Performance ------------------------------------------------

// Every hand is discarded; each player then holds seven prismatic duplicates
// of cards of the library of the player to their right (the previous seat
// in turn order), and the libraries are untouched.
func TestG062JuggleThePerformanceSwapsHandsRightward(t *testing.T) {
	g, me, _ := g06xTable(t)
	for i, p := range g.Seats {
		var lib []game.Card
		for k := 0; k < 8; k++ {
			lib = append(lib, game.Card{Name: "Seat " + string(rune('A'+i)) + " card", TypeLine: "Instant", ManaCost: "{U}"})
		}
		g06xLibrary(p, lib...)
	}
	old := make(map[int]int)
	for i, p := range g.Seats {
		old[i] = p.Hand.Size()
	}
	spell := g06xHand(me, game.Card{Name: "Juggle the Performance", TypeLine: "Sorcery", ManaCost: "{1}{B}{R}", OracleID: g062Juggle})
	g06xCast(t, g, me, spell, "{B}{B}{R}", game.CastSpellParams{})
	g06xSettle(t, g)
	n := len(g.Seats)
	for i, p := range g.Seats {
		dups := g06xConjured(p.Hand, "Seat "+string(rune('A'+(i+n-1)%n))+" card")
		if len(dups) != 7 || p.Hand.Size() != 7 {
			t.Errorf("seat %d: %d duplicates of the right-hand library, hand %d; want 7 and 7", i, len(dups), p.Hand.Size())
		}
		for _, d := range dups {
			if !game.HasPrismatic(&d) {
				t.Errorf("seat %d: a duplicate lacks prismatic", i)
			}
		}
		if p.Library.Size() != 8 {
			t.Errorf("seat %d: library %d, want 8", i, p.Library.Size())
		}
		if p.Graveyard.Size() < old[i] {
			t.Errorf("seat %d: graveyard %d, want at least %d (the discarded hand)", i, p.Graveyard.Size(), old[i])
		}
	}
}

// --- Gutmorn, Pactbound Servant --------------------------------------------

// g062Answer answers the open choose-cards prompt owed by `who` with ids.
func g062Answer(t *testing.T, g *game.Game, who uuid.UUID, ids ...uuid.UUID) {
	t.Helper()
	c := effectstest.LatestChooseCardsFor(g, who)
	if c == nil {
		t.Fatalf("no choose-cards prompt for %v: %+v", who, g.PendingChoices)
	}
	if err := g.ResolveChooseCards(c.ID, who, ids); err != nil {
		t.Fatalf("answer: %v", err)
	}
}

// Each player with a nonland card discards one they choose (a land is not
// offered); each discard on my turn has its discarder choose another
// player, who conjures a prismatic duplicate of it.
func TestG062GutmornDiscardsAndHandsOutDuplicates(t *testing.T) {
	g, me, opp := g06xTable(t)
	third := g.Seats[2]
	for _, p := range g.Seats {
		p.Hand.Cards = nil
	}
	opt := g06xHand(me, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	land := g06xHand(opp, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	giant := g06xHand(opp, game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}", Power: 3, Toughness: 3})
	gut := g06xHand(me, game.Card{Name: "Gutmorn, Pactbound Servant", TypeLine: "Legendary Creature — Demon", ManaCost: "{2}{B}", Power: 1, Toughness: 3, OracleID: g062Gutmorn})
	g06xCast(t, g, me, gut, "{B}{B}{B}", game.CastSpellParams{})
	g06xSettle(t, g)
	if c := effectstest.LatestChooseCardsFor(g, opp.ID); c == nil || effectstest.HasID(c.ChooseCards, land) {
		t.Fatalf("the opponent's prompt is missing or offers a land: %+v", c)
	}
	g062Answer(t, g, me.ID, opt)
	g062Answer(t, g, opp.ID, giant)
	g06xSettle(t, g)
	if !me.Graveyard.Contains(opt) || !opp.Graveyard.Contains(giant) || !opp.Hand.Contains(land) {
		t.Fatal("the nonland cards were not the ones discarded")
	}
	for i := 0; i < 4; i++ {
		if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
			g06xChoosePlayer(t, g, me.ID, opp.ID)
		} else if c := effectstest.LatestOptionPickFor(g, opp.ID); c != nil {
			for _, o := range c.PickOptions {
				if o.Player == opp.ID {
					t.Error("the discarding player is offered themself")
				}
			}
			g06xChoosePlayer(t, g, opp.ID, third.ID)
		}
		g06xSettle(t, g)
	}
	g06xOnePrismatic(t, opp.Hand, "Opt")
	g06xOnePrismatic(t, third.Hand, "Hill Giant")
}

// --- Bind to Secrecy -------------------------------------------------------

// The duplicate mode conjures a prismatic duplicate; with five mana values
// in my graveyard I also draft from the spellbook, and with four I do not.
func TestG062BindToSecrecyDuplicatesAndDraftsWithFiveManaValues(t *testing.T) {
	for _, five := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		theirs := effectstest.PushGraveyardPermanent(opp, "Hill Giant", "Creature — Giant", "{3}{R}")
		costs := []string{"{0}", "{1}", "{2}", "{3}"}
		if five {
			costs = append(costs, "{4}")
		}
		for _, c := range costs {
			effectstest.PushGraveyardPermanent(me, "Relic "+c, "Artifact", c)
		}
		spell := g06xHand(me, game.Card{Name: "Bind to Secrecy", TypeLine: "Instant", ManaCost: "{U}{B}", OracleID: g062BindToSecrecy})
		g06xCast(t, g, me, spell, "{U}{B}", game.CastSpellParams{Modes: []int{1}, Targets: []game.TargetRef{effectstest.P1g3ModeCard(theirs, 0)}})
		g06xSettle(t, g)
		g06xOnePrismatic(t, me.Hand, "Hill Giant")
		pick := effectstest.LatestOptionPickFor(g, me.ID)
		if !five {
			if pick != nil {
				t.Fatal("four mana values: a draft is offered")
			}
			continue
		}
		if pick == nil || len(pick.PickOptions) != 3 {
			t.Fatalf("five mana values: draft prompt %+v, want three cards", pick)
		}
		name := pick.PickOptions[0].Label
		if !slices.Contains(effects.Spellbook("Bind to Secrecy"), name) {
			t.Fatalf("offered %q, not a card of the spellbook", name)
		}
		effectstest.AnswerOptionPick(t, g, me.ID, 0)
		g06xSettle(t, g)
		if len(g06xConjured(me.Hand, name)) != 1 {
			t.Errorf("the drafted %s is not in my hand", name)
		}
	}
}
