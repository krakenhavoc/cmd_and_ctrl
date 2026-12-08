package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_h002_test.go — S82 GAP9 batch h002 (#6479): The King of Grixis.

const gap9H002King = "0099011e-af71-41cf-9faa-f43d651a4b23"

func TestGap9H002CardsAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H002King, "The King of Grixis")
}

// gap9H002Pool is a small catalog card pool, installed as the server
// installs the real one.
type gap9H002Pool struct{ cards []game.Card }

func (p gap9H002Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p gap9H002Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func gap9H002Install(t *testing.T, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = gap9H002Pool{cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

// The pool: one Grixis creature card, and cards that are not exactly
// blue, black and red.
func gap9H002GrixisPool(t *testing.T) game.Card {
	t.Helper()
	grixis := game.Card{OracleID: "11111111-0000-4000-8000-000000000001", Name: "Grixis Brute", TypeLine: "Creature — Zombie",
		ManaCost: "{U}{B}{R}", Colors: []string{"U", "B", "R"}, Power: 4, Toughness: 4}
	gap9H002Install(t, grixis,
		game.Card{OracleID: "11111111-0000-4000-8000-000000000002", Name: "Dimir Thing", TypeLine: "Creature — Horror",
			ManaCost: "{U}{B}", Colors: []string{"U", "B"}, Power: 2, Toughness: 2},
		game.Card{OracleID: "11111111-0000-4000-8000-000000000003", Name: "Four Colour Thing", TypeLine: "Creature — Horror",
			ManaCost: "{U}{B}{R}{G}", Colors: []string{"U", "B", "R", "G"}, Power: 5, Toughness: 5})
	return grixis
}

func gap9H002Table(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	king := effectstest.B12Push(g, me.ID, "The King of Grixis", "Legendary Creature — Human Noble", gap9H002King, 7, 7)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wolf := effectstest.B12Creature(g, me.ID, "Wolf", "Creature — Wolf", 2, 2)
	return g, me, opp, king, bear, wolf
}

// "Attacking creatures you control have deathtouch": an attacker has it, a
// creature at home and an opponent's creature do not.
func TestGap9H002KingGivesAttackersDeathtouch(t *testing.T) {
	g, me, opp, king, bear, wolf := gap9H002Table(t)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	_ = me
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{king, bear} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	if !effectstest.HasEffectiveAbility(t, g, bear, "deathtouch") || !effectstest.HasEffectiveAbility(t, g, king, "deathtouch") {
		t.Error("an attacking creature I control lacks deathtouch")
	}
	if effectstest.HasEffectiveAbility(t, g, wolf, "deathtouch") || effectstest.HasEffectiveAbility(t, g, theirs, "deathtouch") {
		t.Error("a creature that is not attacking for me has deathtouch")
	}
}

// Two other creatures connect: the controller sacrifices one of them (the
// King is not offered), then casts a Grixis spell from their hand free; a
// card that is not exactly blue, black and red is not offered, and casting
// means no random copy.
func TestGap9H002KingSacrificesOneThenCastsAGrixisSpellFromHand(t *testing.T) {
	gap9H002GrixisPool(t)
	g, me, opp, king, bear, wolf := gap9H002Table(t)
	grixis := effectstest.HandCardFull(me, "Hand Grixis", "Sorcery", "{U}{B}{R}", "", nil)
	dimir := effectstest.HandCardFull(me, "Hand Dimir", "Sorcery", "{U}{B}", "", nil)
	effectstest.DealCombatDamageToPlayer(g, king, opp.ID, 7)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.DealCombatDamageToPlayer(g, wolf, opp.ID, 2)
	p := effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
	if len(p.ChooseCards) != 2 || p.ChooseMin != 1 || p.ChooseMax != 1 {
		t.Fatalf("offered %v in [%d,%d], want the two other creatures that connected, exactly one", p.ChooseCards, p.ChooseMin, p.ChooseMax)
	}
	for _, id := range p.ChooseCards {
		if id == king {
			t.Fatal("the King itself is offered for the sacrifice")
		}
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{wolf}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if g.Battlefield.Contains(wolf) || !g.Battlefield.Contains(bear) {
		t.Fatal("the Wolf was not the one sacrificed")
	}
	c := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordHandCast, grixis)
	for _, id := range c.DiscardOptions {
		if id == dimir {
			t.Fatal("a two-colour card was offered as a Grixis spell")
		}
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, grixis, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Grixis spell free: %v", err)
	}
	effectstest.CastInsideTheResolution(t, g, grixis)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Error("a random copy was offered though a Grixis spell was cast")
	}
}

// Declining the hand cast (or having no Grixis card in hand) makes a copy of
// a random Grixis catalog card, the only one in the pool, and offers its
// free cast; cast, it resolves onto the battlefield.
func TestGap9H002KingCopiesARandomGrixisCardWhenNothingIsCast(t *testing.T) {
	for _, decline := range []bool{true, false} {
		brute := gap9H002GrixisPool(t)
		g, me, opp, _, bear, _ := gap9H002Table(t)
		if decline {
			effectstest.HandCardFull(me, "Hand Grixis", "Sorcery", "{U}{B}{R}", "", nil)
		}
		effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
		p := effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
		if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{bear}); err != nil {
			t.Fatalf("ResolveChooseCards: %v", err)
		}
		if g.Battlefield.Contains(bear) {
			t.Fatal("the Bear was not sacrificed")
		}
		if decline {
			effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordHandCast)
			effectstest.DeclineResolutionCast(t, g, me.ID)
		}
		offer := effectstest.ResolutionCastOfferFor(g, me.ID)
		if offer == nil || len(offer.DiscardOptions) != 1 {
			t.Fatalf("decline=%v: want one copy offered, got %+v", decline, offer)
		}
		cp := offer.DiscardOptions[0]
		if err := effectstest.CastThroughResolutionCast(t, g, me.ID, cp, game.CastSpellParams{}); err != nil {
			t.Fatalf("decline=%v: cast the copy free: %v", decline, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.BattlefieldCountNamed(g, me.ID, brute.Name) != 1 {
			t.Errorf("decline=%v: the copied Grixis creature did not resolve", decline)
		}
	}
}
