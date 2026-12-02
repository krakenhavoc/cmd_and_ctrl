package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	dralnuOracle        = "35ab189a-adc8-48d6-82d2-53eb56a4d5e4"
	nefariousLichOracle = "d79e8ec4-b44b-4598-991c-7781dab55868"
)

func TestDamageInsteadCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{dralnuOracle: "Dralnu, Lich Lord", nefariousLichOracle: "Nefarious Lich"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

// damageInsteadLands gives `owner` n lands.
func damageInsteadLands(g *game.Game, owner uuid.UUID, n int) []uuid.UUID {
	var out []uuid.UUID
	for i := 0; i < n; i++ {
		out = append(out, effectstest.PushTestPermanent(g, owner, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"}))
	}
	return out
}

// answerSacrifices answers one sacrifice prompt per id, in order.
func answerSacrifices(t *testing.T, g *game.Game, chooser uuid.UUID, ids ...uuid.UUID) {
	t.Helper()
	for _, id := range ids {
		if effectstest.SacrificeChoiceFor(g, chooser) == nil {
			t.Fatalf("no sacrifice prompt for %s", id)
		}
		effectstest.AnswerSacrifice(t, g, chooser, id)
	}
}

// Damage to Dralnu is never dealt: its controller sacrifices that many
// permanents of their choice instead.
func TestDralnuSacrificesThatManyPermanentsInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dralnu := effectstest.PushCatalogPermanent(g, me.ID, "Dralnu, Lich Lord", "Legendary Creature — Zombie Wizard", dralnuOracle, false)
	lands := damageInsteadLands(g, me.ID, 4)
	src := effectstest.Pr7Creature(g, opp.ID, "Src", 3, "R")
	effectstest.P2Ping(t, g, src, dralnu, 3)
	if got := effectstest.DamageMarkedOn(g, dralnu); got != 0 {
		t.Errorf("Dralnu has %d damage, want 0: the damage is replaced", got)
	}
	answerSacrifices(t, g, me.ID, lands[0], lands[1], lands[2])
	g.RunStateChecksForTest()
	for i, id := range lands {
		_, on := effectstest.BattlefieldCard(g, id)
		if on != (i == 3) {
			t.Errorf("land %d on the battlefield: %v", i, on)
		}
	}
	if _, ok := effectstest.BattlefieldCard(g, dralnu); !ok {
		t.Error("Dralnu left the battlefield")
	}
	if effectstest.SacrificeChoiceFor(g, me.ID) != nil {
		t.Error("a fourth sacrifice was asked for 3 damage")
	}
}

// With fewer permanents than the damage, its controller sacrifices all
// they have — Dralnu included.
func TestDralnuWithFewerPermanentsSacrificesAll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dralnu := effectstest.PushCatalogPermanent(g, me.ID, "Dralnu, Lich Lord", "Legendary Creature — Zombie Wizard", dralnuOracle, false)
	land := damageInsteadLands(g, me.ID, 1)[0]
	src := effectstest.Pr7Creature(g, opp.ID, "Src", 5, "R")
	effectstest.P2Ping(t, g, src, dralnu, 5)
	for i := 0; i < 4 && effectstest.SacrificeChoiceFor(g, me.ID) != nil; i++ {
		pick := land
		if _, on := effectstest.BattlefieldCard(g, land); !on {
			pick = dralnu
		}
		effectstest.AnswerSacrifice(t, g, me.ID, pick)
	}
	g.RunStateChecksForTest()
	if _, on := effectstest.BattlefieldCard(g, land); on {
		t.Error("the land survived")
	}
	if _, on := effectstest.BattlefieldCard(g, dralnu); on {
		t.Error("Dralnu survived with nothing else to sacrifice")
	}
}

// {T}: an instant or sorcery card in your graveyard gains flashback.
func TestDralnuGrantsFlashback(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dralnu := effectstest.PushCatalogPermanent(g, me.ID, "Dralnu, Lich Lord", "Legendary Creature — Zombie Wizard", dralnuOracle, false)
	spell := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: spell, Name: "Old Sorcery", TypeLine: "Sorcery", ManaCost: "{1}{R}", Owner: me.ID, Controller: me.ID})
	creature := effectstest.PushGraveyardCardForTest(me, "Old Creature")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, dralnu, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: creature}}}); err == nil {
		t.Fatal("targeted a creature card")
	}
	if err := g.ActivateCatalogAbility(me.ID, dralnu, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	perm := effectstest.GrantedPermissionOn(g, me.ID, spell, game.ZoneGraveyard)
	if !perm.Granted() || perm.AltCostKey != "flashback" || perm.Cost != "" {
		t.Errorf("the sorcery was granted %+v, want flashback for its mana cost", perm)
	}
}

// Damage to you is never dealt: you exile that many cards from your
// graveyard instead, choosing which.
func TestNefariousLichExilesInsteadOfDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Nefarious Lich", "Enchantment", nefariousLichOracle, false)
	var gy []uuid.UUID
	for _, n := range []string{"One", "Two", "Three"} {
		gy = append(gy, effectstest.PushGraveyardCardForTest(me, n))
	}
	src := effectstest.Pr7Creature(g, opp.ID, "Src", 2, "R")
	life := me.Life
	effectstest.Pr7Hit(t, g, src, me.ID, 2)
	if me.Life != life {
		t.Errorf("life %d, want %d: the damage is replaced", me.Life, life)
	}
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if pick == nil || pick.ChooseMin != 2 {
		t.Fatalf("want a choose-two prompt, got %+v", pick)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{gy[0], gy[2]}); err != nil {
		t.Fatal(err)
	}
	if me.Graveyard.Size() != 1 || !me.Graveyard.Contains(gy[1]) {
		t.Errorf("graveyard holds %d cards, want only Two", me.Graveyard.Size())
	}
	if me.Eliminated {
		t.Error("lost the game with enough cards to exile")
	}
}

// With fewer cards in the graveyard than the damage, you lose.
func TestNefariousLichLosesWhenItCannotExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Nefarious Lich", "Enchantment", nefariousLichOracle, false)
	effectstest.PushGraveyardCardForTest(me, "One")
	src := effectstest.Pr7Creature(g, opp.ID, "Src", 3, "R")
	life := me.Life
	effectstest.Pr7Hit(t, g, src, me.ID, 3)
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("did not lose the game with one card for 3 damage")
	}
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
}

// Life gain becomes draws, and the enchantment leaving loses the game.
func TestNefariousLichDrawsInsteadOfGainingAndLosesWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lich := effectstest.PushCatalogPermanent(g, me.ID, "Nefarious Lich", "Enchantment", nefariousLichOracle, false)
	effectstest.StockLibraryFor(g, me, 5)
	life, hand := me.Life, effectstest.HandSize(me)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(lich, me.ID, 3) })
	if me.Life != life || effectstest.HandSize(me) != hand+3 {
		t.Errorf("life %d hand %d, want %d and %d", me.Life, effectstest.HandSize(me), life, hand+3)
	}
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(lich) })
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Eliminated {
		t.Error("did not lose the game when the enchantment left")
	}
}
