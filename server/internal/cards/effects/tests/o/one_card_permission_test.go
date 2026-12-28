package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "You may cast A creature spell from your graveyard this turn" and "you
// may play A card from exile" are one spell or one card for each time the
// ability resolves, not every one there this turn.

const (
	oneCardTomb = "a75b02ba-b0c8-47e3-a05c-e9ba221a7578#1"
	oneCardLara = "ddfd9dca-c886-4e13-b467-990469c31a61"
	oneCardJar  = "5d451958-25f3-4e70-8be2-c832f60f39e9"
)

// oneCardTwice casts both cards from zone: the first is allowed, the
// second is not.
func oneCardTwice(t *testing.T, g *game.Game, me *game.Player, zone game.ZoneKind, first, second uuid.UUID) {
	t.Helper()
	params := game.CastSpellParams{FromZone: string(zone), Strict: true}
	if err := g.CastSpell(me.ID, first, params); err != nil {
		t.Fatalf("the one card the permission allows: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, second, params); err == nil {
		t.Error("a second card was played through a permission for one")
	}
}

func TestTombOfAclazotzCastsOneCreatureSpellPerActivation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	tomb := effectstest.PushCatalogPermanent(g, me.ID, "The Tomb of Aclazotz", "Legendary Land — Cave", oneCardTomb, false)
	var ids []uuid.UUID
	for _, n := range []string{"First Bear", "Second Bear"} {
		c := game.Card{InstanceID: uuid.New(), Name: n, TypeLine: "Creature — Bear", ManaCost: "{0}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
		me.Graveyard.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	if err := g.ActivateCatalogAbility(me.ID, tomb, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the Tomb: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oneCardTwice(t, g, me, game.ZoneGraveyard, ids[0], ids[1])
}

func TestLaraCroftPlaysOneDiscoveryCardPerAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	lara := effectstest.PushCatalogPermanent(g, me.ID, "Lara Croft, Tomb Raider", "Legendary Creature — Human Ranger", oneCardLara, false)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for _, n := range []string{"First Find", "Second Find"} {
			c := game.Card{InstanceID: uuid.New(), Name: n, TypeLine: "Instant", ManaCost: "{0}", Owner: opp.ID, Controller: opp.ID, Counters: map[string]int{"discovery": 1}}
			g.Exile.PushTop(c)
			ids = append(ids, c.InstanceID)
		}
	})
	effectstest.DeclareAttack(t, g, opp.ID, lara)
	effectstest.PassPriorityAroundTable(t, g)
	oneCardTwice(t, g, me, game.ZoneExile, ids[0], ids[1])
}

func TestSerpentsSoulJarCastsOneCreatureSpellPerActivation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	jar := effectstest.PushCatalogPermanent(g, me.ID, "Serpent's Soul-Jar", "Artifact", oneCardJar, false)
	var ids []uuid.UUID
	for _, n := range []string{"First Elf", "Second Elf"} {
		elf := effectstest.PushDiesCreatureForTest(g, me.ID, n, "", "Creature — Elf", 1, 1)
		effectstest.KillCreature(t, g, me.ID, elf)
		effectstest.PassPriorityAroundTable(t, g)
		ids = append(ids, elf)
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, jar, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the Soul-Jar: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oneCardTwice(t, g, me, game.ZoneExile, ids[0], ids[1])
}
