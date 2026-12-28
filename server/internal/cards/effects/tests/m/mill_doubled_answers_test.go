package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 701.17d: when a replacement makes a player mill more than the card asked
// for, "the milled card" is each of them: the values add up, and an action is
// done to each.

// doubledMill is a game with `card` under the active player and a Bruvac that
// doubles `victim`'s mills. top is their library from the top down.
func doubledMill(t *testing.T, card, typeLine string, theirs bool, top ...game.Card) (g *game.Game, me, victim *game.Player, src uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(me.Seat+1)%len(g.Seats)]
	victim, doubler := me, other
	if theirs {
		victim, doubler = other, me
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushMillReplacement(g, doubler.ID, "Bruvac the Grandiloquent", "Legendary Creature — Human Advisor", effectstest.BruvacOracle)
	if card != "" {
		src = effectstest.PushCatalogPermanent(g, me.ID, card, typeLine, effectstest.OracleNamed(t, card), false)
	}
	for i := len(top) - 1; i >= 0; i-- {
		c := top[i]
		c.InstanceID, c.Owner, c.Controller = uuid.New(), victim.ID, victim.ID
		victim.Library.PushTop(c)
	}
	return g, me, victim, src
}

func TestMindshriekerAddsUpADoubledMill(t *testing.T) {
	g, me, opp, bird := doubledMill(t, "Mindshrieker", "Creature — Spirit Bird", true,
		game.Card{Name: "Three", TypeLine: "Sorcery", ManaCost: "{2}{R}"}, game.Card{Name: "Four", TypeLine: "Sorcery", ManaCost: "{3}{R}"})
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, bird, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, bird); p != 8 {
		t.Errorf("Mindshrieker has power %d, want 8 (1, plus 3 and 4)", p)
	}
}

func TestInfernalGenesisAddsUpADoubledMill(t *testing.T) {
	g, me, opp, _ := doubledMill(t, "Infernal Genesis", "Enchantment", true,
		game.Card{Name: "One", TypeLine: "Sorcery", ManaCost: "{R}"}, game.Card{Name: "Two", TypeLine: "Sorcery", ManaCost: "{1}{R}"})
	_ = me
	effectstest.BeginUpkeep(t, g, opp.ID)
	if n := effectstest.B43TokensNamed(g, opp.ID, "Minion"); n != 3 {
		t.Errorf("%d Minions, want 3 (1 and 2)", n)
	}
}

// Any two of the four cards will do, and the pair here is the second and the
// last. After the repeat no two are alike, and it stops.
var doubledPairThenNone = []game.Card{
	{Name: "Red", TypeLine: "Instant", Colors: []string{"R"}},
	{Name: "Blue", TypeLine: "Sorcery", Colors: []string{"U"}},
	{Name: "Rock", TypeLine: "Artifact"},
	{Name: "Blue Bear", TypeLine: "Creature — Bear", Colors: []string{"U"}},
	{Name: "Red Two", TypeLine: "Instant", Colors: []string{"R"}},
	{Name: "Blue Two", TypeLine: "Instant", Colors: []string{"U"}},
	{Name: "Black", TypeLine: "Instant", Colors: []string{"B"}},
	{Name: "Green", TypeLine: "Instant", Colors: []string{"G"}},
}

func TestGrindstoneRepeatsForAnyTwoOfADoubledMill(t *testing.T) {
	g, me, opp, stone := doubledMill(t, "Grindstone", "Artifact", true, doubledPairThenNone...)
	effectstest.B06AddMana(me, "C", "C", "C")
	before := opp.Library.Size()
	if err := g.ActivateCatalogAbility(me.ID, stone, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := before - opp.Library.Size(); n != 8 {
		t.Errorf("milled %d, want 8 (four, a repeat, and a stop)", n)
	}
}

func TestSphinxsTutelageRepeatsForAnyTwoOfADoubledMill(t *testing.T) {
	g, me, opp, _ := doubledMill(t, "Sphinx's Tutelage", "Enchantment", true, doubledPairThenNone...)
	before := opp.Library.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.B16PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := before - opp.Library.Size(); n != 8 {
		t.Errorf("milled %d, want 8 (four, a repeat, and a stop)", n)
	}
}

func TestTheTaleOfTamiyoRepeatsForAnyTwoOfADoubledMill(t *testing.T) {
	g, me, _, _ := doubledMill(t, "", "", false,
		game.Card{Name: "Land", TypeLine: "Land"}, game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
		game.Card{Name: "Rite", TypeLine: "Sorcery"}, game.Card{Name: "Ox", TypeLine: "Creature — Ox"},
		game.Card{Name: "Drawn", TypeLine: "Instant"},
		game.Card{Name: "Land Two", TypeLine: "Land"}, game.Card{Name: "Bear Two", TypeLine: "Creature — Bear"},
		game.Card{Name: "Rite Two", TypeLine: "Sorcery"}, game.Card{Name: "Ring", TypeLine: "Artifact"})
	gy, hand := me.Graveyard.Size(), me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "The Tale of Tamiyo", "Legendary Enchantment — Saga", effectstest.OracleNamed(t, "The Tale of Tamiyo"), nil)
	effectstest.PassPriorityAroundTable(t, g)
	if m, d := me.Graveyard.Size()-gy, me.Hand.Size()-hand; m != 8 || d != 1 {
		t.Errorf("milled %d and drew %d, want 8 and 1", m, d)
	}
}

func TestSivrissReturnsEachCardOfADoubledMill(t *testing.T) {
	var top []game.Card
	for range 6 {
		top = append(top, game.Card{Name: "Milled", TypeLine: "Sorcery"})
	}
	g, me, _, sivriss := doubledMill(t, "Sivriss, Nightmare Speaker", "Legendary Creature — Human Warlock", false, top...)
	fodder := effectstest.B12Push(g, me.ID, "Fodder", "Artifact", "", 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, sivriss, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	count := func(z *game.Zone) (n int) {
		for _, c := range z.Cards {
			if c.Name == "Milled" {
				n++
			}
		}
		return n
	}
	if n := count(me.Graveyard); n != 6 {
		t.Fatalf("milled %d, want 6 (two for each of three opponents)", n)
	}
	for i, opp := range []int{1, 2, 3} {
		p := g.Seats[(me.Seat+opp)%len(g.Seats)]
		effectstest.AnswerPayUnless(t, g, p.ID, i == 0)
	}
	if h, gy := count(me.Hand), count(me.Graveyard); h != 4 || gy != 2 {
		t.Errorf("one opponent paid: %d in hand and %d in the graveyard, want 4 and 2", h, gy)
	}
}
