package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f204_test.go — GAP7 batch f204 (#6479). The cards that draw from the
// catalog use f205's small pool (a creature and an artifact at each mana value
// 1–4).

const (
	f204Sidekick   = "447dda85-0807-4f09-a83e-c343bae92a5f"
	f204Ambassador = "061e7077-115b-4a37-b574-8fd4757d4bce"
	f204Sovereign  = "eb3fe794-b763-4121-b165-25e33f316ec6"
	f204Formula    = "ac3b05d5-80d9-420c-a456-af3fb938741a"
	f204Rootha     = "b057c80c-a0ef-4880-b82e-debc7309e124"
)

func TestF204CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f204Sidekick: "Golden Sidekick", f204Ambassador: "Ambassador of Evendo", f204Sovereign: "Cosmic Sovereign",
		f204Formula: "Diabolic Formula", f204Rootha: "Rootha, Ardent Artisan", f204Rootha + "#1": "Next Iteration",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f204Hand(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// --- Golden Sidekick --------------------------------------------------------

func TestF204GoldenSidekickPumpsARandomCreatureCardInHandByTheLifeGained(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	side := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Golden Sidekick", f204Sidekick, 1, 3))
	creature := f204Hand(g, me, "Hand Bear", "Creature — Bear", "{1}{G}")
	spell := f204Hand(g, me, "Hand Sorcery", "Sorcery", "{1}")
	effectstest.GainLifeNow(t, g, side, me, 3)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range me.Hand.Cards {
		switch c.InstanceID {
		case creature:
			if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModModifyPT || c.Perpetual[0].Mod.Power != 3 || c.Perpetual[0].Mod.Toughness != 3 {
				t.Errorf("the creature card's perpetual record is %+v, want +3/+3", c.Perpetual)
			}
		case spell:
			if len(c.Perpetual) != 0 {
				t.Errorf("the sorcery gained %+v", c.Perpetual)
			}
		}
	}
}

func TestF204GoldenSidekickWithNoCreatureInHandDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	side := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Golden Sidekick", f204Sidekick, 1, 3))
	spell := f204Hand(g, me, "Hand Sorcery", "Sorcery", "{1}")
	effectstest.GainLifeNow(t, g, side, me, 2)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range me.Hand.Cards {
		if c.InstanceID == spell && len(c.Perpetual) != 0 {
			t.Errorf("the sorcery gained %+v", c.Perpetual)
		}
	}
}

// --- Ambassador of Evendo ---------------------------------------------------

func TestF204AmbassadorGivesALibraryLandTheTapDrawAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Ambassador of Evendo", f204Ambassador, 1, 3))
	bear := effectstest.SeedLibraryTop(me, "Library Bear", "Creature — Bear", "{1}{G}")
	deep := effectstest.SeedLibraryTop(me, "Deep Card", "Sorcery", "{1}")
	_ = deep
	land := f204Land(me, "Library Forest")
	effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	var lib game.Card
	for _, c := range me.Library.Cards {
		if c.InstanceID == land {
			lib = c
		}
		if c.InstanceID == bear && len(c.Perpetual) != 0 {
			t.Errorf("a nonland card gained %+v", c.Perpetual)
		}
	}
	if len(lib.Perpetual) != 1 || lib.Perpetual[0].Mod.Kind != game.ModGrantAbilities {
		t.Fatalf("the library land's perpetual record is %+v, want one granted ability", lib.Perpetual)
	}
	// On the battlefield the granted trigger draws when the land is tapped.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, land); err != nil {
		t.Fatalf("move: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	hand := me.Hand.Size()
	effectstest.TapForMana(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d cards when the land became tapped, want 1", got)
	}
}

// --- Cosmic Sovereign -------------------------------------------------------

func TestF204CosmicSovereignConjuresACreatureOfItsPowerAtCombatAndExilesItAtTheEnd(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Cosmic Sovereign", f204Sovereign, 3, 4))
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	got := f205ConjuredOnBattlefield(g, me.ID)
	if len(got) != 1 || !got["Creature Three"] {
		t.Fatalf("conjured %v, want only Creature Three (the Sovereign's power is 3)", got)
	}
	var id uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Conjured && c.Name == "Creature Three" {
			id = c.InstanceID
		}
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "haste") {
		t.Error("the conjured creature has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if f204InZone(g, id, game.ZoneBattlefield) {
		t.Error("the conjured creature was not exiled at the beginning of the end step")
	}
	if !f204InZone(g, id, game.ZoneExile) {
		t.Error("the conjured creature is not in exile")
	}
}

// --- Rootha, Ardent Artisan // Next Iteration -------------------------------

func f204RoothaCard(owner uuid.UUID) game.Card {
	return effectstest.PreparationCard(owner, f204Rootha, nil,
		game.Face{Name: "Rootha, Ardent Artisan", TypeLine: "Legendary Creature — Orc Artificer", ManaCost: "{R}{G}", Colors: []string{"R", "G"}, Power: 2, Toughness: 3},
		game.Face{Name: "Next Iteration", TypeLine: "Sorcery", ManaCost: "{X}{R}", Colors: []string{"R"}})
}

func TestF204RoothaPreparesOnceEachTurnAndNextIterationConjuresAnArtifactOfManaValueXPlusOne(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	card := f204RoothaCard(me.ID)
	effectstest.CastFromHandAndResolve(t, g, me, card)
	a1 := effectstest.B12Push(g, me.ID, "Relic One", "Artifact", "", 0, 0)
	a2 := effectstest.B12Push(g, me.ID, "Relic Two", "Artifact", "", 0, 0)
	if g.IsPreparedForEffect(card.InstanceID) {
		t.Fatal("Rootha entered prepared")
	}
	if err := g.ActivateCatalogAbility(me.ID, card.InstanceID, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{a1}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f204InZone(g, a1, game.ZoneBattlefield) {
		t.Error("the artifact was not sacrificed")
	}
	if !g.IsPreparedForEffect(card.InstanceID) {
		t.Fatal("Rootha did not become prepared")
	}
	if err := g.ActivateCatalogAbility(me.ID, card.InstanceID, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{a2}}); err == nil {
		t.Error("the ability was activated twice in one turn")
	}
	cp, ok := effectstest.PrepareCopyOf(g, "Next Iteration")
	if !ok {
		t.Fatal("no copy of Next Iteration in exile")
	}
	effectstest.ApaMana(me, "R", "C", "C")
	if err := g.CastSpell(me.ID, cp.InstanceID, game.CastSpellParams{FromZone: string(game.ZoneExile), XValue: 2, Strict: true}); err != nil {
		t.Fatalf("cast Next Iteration: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := f205ConjuredOnBattlefield(g, me.ID)
	if len(got) != 1 || !got["Artifact Three"] {
		t.Errorf("conjured %v, want only Artifact Three (X plus 1)", got)
	}
}

// --- Diabolic Formula -------------------------------------------------------

func f204Graveyard(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func f204Exile(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
	t.Helper()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneExile}, id); err != nil {
		t.Fatalf("exile: %v", err)
	}
}

func TestF204DiabolicFormulaConjuresACreatureOfTheLeavingCardsManaValue(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Diabolic Formula", "Enchantment", f204Formula, 0, 0)
	spell := f204Graveyard(g, me, "Dead Instant", "Instant", "{2}{U}")
	creature := f204Graveyard(g, me, "Dead Bear", "Creature — Bear", "{4}")
	f204Exile(t, g, me, creature)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 0 {
		t.Fatalf("a creature card leaving conjured %v", got)
	}
	f204Exile(t, g, me, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 || !got["Creature Three"] {
		t.Errorf("conjured %v, want only Creature Three (the instant's mana value is 3)", got)
	}
}

func TestF204DiabolicFormulaIgnoresAnotherPlayersGraveyard(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Diabolic Formula", "Enchantment", f204Formula, 0, 0)
	spell := f204Graveyard(g, opp, "Their Instant", "Instant", "{2}")
	f204Exile(t, g, opp, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 0 {
		t.Errorf("another player's graveyard conjured %v", got)
	}
}

func f204Land(p *game.Player, name string) uuid.UUID {
	id := uuid.New()
	p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
	return id
}

func f204InZone(g *game.Game, id uuid.UUID, kind game.ZoneKind) bool {
	var ok bool
	g.ReadSnapshot(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			ok = z.Kind == kind
		}
	})
	return ok
}
