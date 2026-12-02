package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morningtide gap batch d062 (S82 OLD, #5592).

const (
	oldD062Graybeard = "ea7d5ada-78ac-405b-887e-b262e4935bd3"
	oldD062Warren    = "d9c1c4d5-cc60-4762-9fc1-c768a1f61539"
	oldD062Weavers   = "7ab01e23-cbf5-458c-880c-50e061ece688"
	oldD062Patrol    = "41618227-a1c9-41e2-b567-7dfb493974c4"
	oldD062Wolfskull = "c29724c7-dc2e-4a66-8371-449fd012d429"
)

func TestOldD062CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD062Graybeard: "Wandering Graybeard", oldD062Warren: "Warren Weirding", oldD062Weavers: "Waterspout Weavers",
		oldD062Patrol: "Winnower Patrol", oldD062Wolfskull: "Wolf-Skull Shaman",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD062Kinship runs my upkeep with `top` seeded on my library and returns the
// reveal prompt, nil when the kinship look did not offer one.
func oldD062Kinship(t *testing.T, g *game.Game, me *game.Player, top, topType string) *game.PendingChoice {
	t.Helper()
	effectstest.SeedLibraryTop(me, top, topType, "{G}")
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	return effectstest.LatestChooseCardsFor(g, me.ID)
}

func oldD062Reveal(t *testing.T, g *game.Game, me *game.Player, p *game.PendingChoice) {
	t.Helper()
	if p == nil || len(p.ChooseCards) != 1 {
		t.Fatalf("no reveal offer: %+v", p)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{p.ChooseCards[0]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD062WolfSkullShamanMakesAWolfOnlyWhenTheTopCardSharesAType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Wolf-Skull Shaman", "Creature — Elf Shaman", oldD062Wolfskull, 2, 2)
	oldD062Reveal(t, g, me, oldD062Kinship(t, g, me, "Elf Scout", "Creature — Elf Scout"))
	if effectstest.FindBattlefieldByName(g, "Wolf") == uuid.Nil {
		t.Error("no Wolf token after revealing a card that shares a type")
	}
}

func TestOldD062KinshipOffersNothingForACardThatSharesNoType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Wolf-Skull Shaman", "Creature — Elf Shaman", oldD062Wolfskull, 2, 2)
	if p := oldD062Kinship(t, g, me, "Bear", "Creature — Bear"); p != nil {
		t.Errorf("offered a reveal for a card with no shared type: %+v", p)
	}
	if effectstest.FindBattlefieldByName(g, "Wolf") != uuid.Nil {
		t.Error("a Wolf appeared without a reveal")
	}
}

func TestOldD062KinshipCanBeDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Wolf-Skull Shaman", "Creature — Elf Shaman", oldD062Wolfskull, 2, 2)
	p := oldD062Kinship(t, g, me, "Elf Scout", "Creature — Elf Scout")
	if p == nil {
		t.Fatal("no offer")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldByName(g, "Wolf") != uuid.Nil {
		t.Error("a Wolf appeared though the card was not revealed")
	}
}

func TestOldD062WinnowerPatrolGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Winnower Patrol", "Creature — Elf Warrior", oldD062Patrol, 3, 2)
	oldD062Reveal(t, g, me, oldD062Kinship(t, g, me, "Warrior Elf", "Creature — Elf Warrior"))
	if c := effectstest.FindBattlefieldCardByID(g, id); c == nil || c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("Winnower Patrol: %+v, want one +1/+1 counter", c)
	}
}

func TestOldD062GraybeardGainsFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Wandering Graybeard", "Creature — Giant Wizard", oldD062Graybeard, 4, 4)
	life := me.Life
	oldD062Reveal(t, g, me, oldD062Kinship(t, g, me, "Wizard", "Creature — Human Wizard"))
	if me.Life != life+4 {
		t.Errorf("life %d, want %d", me.Life, life+4)
	}
}

func TestOldD062WeaversGrantFlyingToEveryCreatureYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Waterspout Weavers", "Creature — Merfolk Wizard", oldD062Weavers, 3, 3)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	theirs := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	oldD062Reveal(t, g, me, oldD062Kinship(t, g, me, "Merfolk", "Creature — Merfolk"))
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("the Bear did not gain flying")
	}
	if effectstest.HasEffectiveKeyword(t, g, theirs, "flying") {
		t.Error("an opponent's creature gained flying")
	}
}

func oldD062RunWarren(t *testing.T, victimType string, wantTokens bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Push(g, opp.ID, "Victim", victimType, "", 1, 1)
	id := oldB071Hand(me, game.Card{Name: "Warren Weirding", TypeLine: "Kindred Sorcery — Goblin", ManaCost: "{1}{B}", OracleID: oldD062Warren})
	effectstest.FloatMana(t, g, me, "{B}{B}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceSacrifice, opp.ID)
	if p == nil {
		t.Fatalf("the victim was not asked to sacrifice: %+v", g.PendingChoices)
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, victim); err != nil {
		t.Fatalf("sacrifice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	rogues := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == opp.ID && c.Name == "Goblin Rogue" {
			rogues++
			if !effectstest.HasEffectiveKeyword(t, g, c.InstanceID, "haste") {
				t.Error("a token lacks haste")
			}
		}
	}
	if wantTokens && rogues != 2 {
		t.Errorf("the victim has %d Goblin Rogue tokens, want 2", rogues)
	}
	if !wantTokens && rogues != 0 {
		t.Errorf("the victim has %d Goblin Rogue tokens, want none", rogues)
	}
	if g.Battlefield.Contains(victim) {
		t.Error("the sacrificed creature is still on the battlefield")
	}
}

func TestOldD062WarrenWeirdingMakesTwoHastyRoguesOnlyForASacrificedGoblin(t *testing.T) {
	oldD062RunWarren(t, "Creature — Goblin Scout", true)
	oldD062RunWarren(t, "Creature — Bear", false)
}
