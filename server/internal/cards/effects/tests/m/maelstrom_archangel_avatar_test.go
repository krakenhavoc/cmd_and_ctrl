package testsm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// maelstrom_archangel_avatar_test.go — S82 GAP10 batch j001 (#6479).

const (
	maelstromOracle = "92350bb2-0ea2-43cf-bb74-08f2f8e28c13"

	maelstromPoolBear    = "00000000-0000-4000-8000-0000000000b1"
	maelstromPoolInstant = "00000000-0000-4000-8000-0000000000c1"
	maelstromPoolOther   = "00000000-0000-4000-8000-0000000000d1"
)

type maelstromPool struct{ cards []game.Card }

func (p maelstromPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p maelstromPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

// maelstromSetup installs a pool of three cards: a {1}{G} creature, a
// {2}{R} instant and a {5} artifact, and gives seat 0 the vanguard.
func maelstromSetup(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = maelstromPool{cards: []game.Card{
		{OracleID: maelstromPoolBear, Name: "Pool Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2},
		{OracleID: maelstromPoolInstant, Name: "Pool Instant", TypeLine: "Instant", ManaCost: "{2}{R}"},
		{OracleID: maelstromPoolOther, Name: "Pool Relic", TypeLine: "Artifact", ManaCost: "{5}"},
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, maelstromOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp
}

func maelstromCreature(g *game.Game, controller uuid.UUID, name, cost string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Test", ManaCost: cost,
		Power: 2, Toughness: 2, Owner: controller, Controller: controller,
	})
}

func maelstromHit(g *game.Game, source, victim, controller uuid.UUID, combat bool) {
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Actor: controller, Source: source, Target: victim, Amount: 2, Combat: combat})
	})
	g.RunStateChecksForTest()
}

func maelstromToEndOfCombat(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
}

func maelstromTokens(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name && c.IsToken() {
			n++
		}
	}
	return n
}

// One {1}{G} creature hit a player: one copy of a {1}{G} card, the {3} is
// paid, it is a permanent card, and the token copy is made.
func TestMaelstromArchangelAvatarMakesATokenCopyOfAPermanentCard(t *testing.T) {
	g, me, opp := maelstromSetup(t)
	elf := maelstromCreature(g, me.ID, "Elf", "{1}{G}")
	maelstromHit(g, elf, opp.ID, me.ID, true)
	maelstromToEndOfCombat(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("no token question: %+v", pick)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if n := maelstromTokens(g, "Pool Bear"); n != 1 {
		t.Fatalf("%d Pool Bear tokens, want 1", n)
	}
}

// Two creatures with different costs: two copies, the controller chooses
// the instant, and its copy is cast for free.
func TestMaelstromArchangelAvatarChoosesAnInstantCopyAndCastsItFree(t *testing.T) {
	g, me, opp := maelstromSetup(t)
	elf := maelstromCreature(g, me.ID, "Elf", "{1}{G}")
	ogre := maelstromCreature(g, me.ID, "Ogre", "{2}{R}")
	maelstromHit(g, elf, opp.ID, me.ID, true)
	maelstromHit(g, ogre, opp.ID, me.ID, true)
	maelstromToEndOfCombat(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("no choice of the two copies: %+v", pick)
	}
	labels := []string{pick.PickOptions[0].Label, pick.PickOptions[1].Label}
	idx := slices.Index(labels, "Pool Instant")
	if idx < 0 || !slices.Contains(labels, "Pool Bear") {
		t.Fatalf("copies offered %v, want Pool Bear and Pool Instant", labels)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, idx)
	if effectstest.ResolutionCastOfferFor(g, me.ID) == nil {
		t.Fatal("no free cast of the instant copy was offered")
	}
	var copyID uuid.UUID
	for _, c := range me.SideboardCards() {
		if c.CardCopy && c.Name == "Pool Instant" {
			copyID = c.InstanceID
		}
	}
	if copyID == uuid.Nil {
		t.Fatal("no copy of Pool Instant outside the game")
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, copyID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("casting the copy for free: %v", err)
	}
	if !slices.ContainsFunc(g.Events, func(ev game.Event) bool { return ev.Kind == game.EventCast && ev.CardID == copyID }) {
		t.Fatal("the copy was never cast")
	}
	if n := maelstromTokens(g, "Pool Bear"); n != 0 {
		t.Fatalf("%d Pool Bear tokens, want none", n)
	}
}

// Declining the {3} does nothing.
func TestMaelstromArchangelAvatarDeclinedPaysAndDoesNothing(t *testing.T) {
	g, me, opp := maelstromSetup(t)
	elf := maelstromCreature(g, me.ID, "Elf", "{1}{G}")
	maelstromHit(g, elf, opp.ID, me.ID, true)
	maelstromToEndOfCombat(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a choice was asked after declining to pay")
	}
	if n := maelstromTokens(g, "Pool Bear"); n != 0 {
		t.Fatalf("%d tokens after declining", n)
	}
}

// Only combat damage to a player by a creature you controlled counts:
// noncombat damage, damage to a creature and an opponent's creature's
// combat damage copy nothing, so nothing is asked.
func TestMaelstromArchangelAvatarCountsOnlyYourCreaturesCombatDamageToPlayers(t *testing.T) {
	g, me, opp := maelstromSetup(t)
	elf := maelstromCreature(g, me.ID, "Elf", "{1}{G}")
	wall := maelstromCreature(g, opp.ID, "Wall", "{5}")
	theirs := maelstromCreature(g, opp.ID, "Theirs", "{1}{G}")
	maelstromHit(g, elf, opp.ID, me.ID, false)
	maelstromHit(g, elf, wall, me.ID, true)
	maelstromHit(g, theirs, me.ID, opp.ID, true)
	maelstromToEndOfCombat(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("asked to pay {3} with no qualifying combat damage")
	}
}
