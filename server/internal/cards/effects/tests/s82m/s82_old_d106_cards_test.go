package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Champions of Kamigawa, S82 OLD gap batch d106 (#5603): each test plays the
// real cast, activation, trigger or combat on a catalog table.

const (
	d106AkkiAvalanchers = "5a98decb-30ba-4c34-a88a-424b7f4e03bc"
	d106AkkiCoalflinger = "96de29a1-3178-4c8b-a67b-ab0262442cb6"
	d106AkkiRockspeaker = "01cd52f9-7fac-4396-bec7-d06bf683e011"
	d106AkkiUnderminer  = "8358f65a-7572-430d-b4f0-4fba7a372bd9"
	d106AshenSkinZubera = "af9dc302-0345-402f-8e6b-e9706da14bca"
	d106AuraOfDominion  = "d2f0a918-4435-4d43-811d-2da659086ef5"
	d106BattleMadRonin  = "39a7c52d-0b89-47c1-a376-5004c94c2e0f"
	d106BenBen          = "e5b7d0c5-f478-43ef-98fd-7792122ab8f5"
	d106BlindWithAnger  = "97913c3c-eec0-4510-921a-d70c022f7961"
	d106BloodSpeaker    = "2659c0ea-9ae0-4be3-b9f7-5a38230815ad"
)

func TestD106CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d106AkkiAvalanchers: "Akki Avalanchers", d106AkkiCoalflinger: "Akki Coalflinger",
		d106AkkiRockspeaker: "Akki Rockspeaker", d106AkkiUnderminer: "Akki Underminer",
		d106AshenSkinZubera: "Ashen-Skin Zubera", d106AuraOfDominion: "Aura of Dominion",
		d106BattleMadRonin: "Battle-Mad Ronin", d106BenBen: "Ben-Ben, Akki Hermit",
		d106BlindWithAnger: "Blind with Anger", d106BloodSpeaker: "Blood Speaker",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// d106Kill destroys a permanent and settles the stack.
func d106Kill(t *testing.T, g *game.Game, ids ...uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		for _, id := range ids {
			if err := g.DestroyPermanentForEffect(id); err != nil {
				t.Fatalf("destroy: %v", err)
			}
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD106AkkiAvalanchersSacrificesALandForPowerOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.PushCatalogPermanent(g, me.ID, "Akki Avalanchers", "Creature — Goblin Warrior", d106AkkiAvalanchers, false)
	a := effectstest.SeedLandOnBattlefield(g, me.ID, "Mountain", "Basic Land — Mountain")
	b := effectstest.SeedLandOnBattlefield(g, me.ID, "Mountain", "Basic Land — Mountain")
	before := effectstest.TmtB1Card(t, g, id).CurrentPower()
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{a}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.TmtB1Card(t, g, id).CurrentPower(); got != before+2 {
		t.Errorf("power %d, want %d", got, before+2)
	}
	if g.Battlefield.Contains(a) {
		t.Error("the land was not sacrificed")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{b}}); err == nil {
		t.Error("the second activation this turn was allowed")
	}
	if !g.Battlefield.Contains(b) {
		t.Error("a refused activation still sacrificed a land")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err == nil {
		t.Error("a nonland permanent was accepted as the sacrifice")
	}
}

func TestD106AkkiCoalflingerGivesAttackersFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	flinger := effectstest.PushCatalogPermanent(g, me.ID, "Akki Coalflinger", "Creature — Goblin Shaman", d106AkkiCoalflinger, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	idle := effectstest.PushVanillaCreature(g, me.ID, "Idle", 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, flinger, "first strike") {
		t.Error("Akki Coalflinger lacks first strike")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.FloatMana(t, g, me, "{R}")
	effectstest.B16Activate(t, g, me.ID, flinger, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "first strike") {
		t.Error("the attacker did not gain first strike")
	}
	if effectstest.HasEffectiveKeyword(t, g, idle, "first strike") {
		t.Error("a creature that is not attacking gained first strike")
	}
}

func TestD106AkkiRockspeakerAddsRedWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Akki Rockspeaker", "Creature — Goblin Shaman", d106AkkiRockspeaker, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.ManaPool.Total(); got != 1 {
		t.Errorf("%d red mana in the pool, want 1", got)
	}
}

func TestD106AkkiUnderminerMakesTheVictimSacrificeAPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Akki Underminer", "Creature — Goblin Rogue Shaman", d106AkkiUnderminer, false)
	keep := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	lose := effectstest.B12Permanent(g, opp.ID, "Bauble", "Artifact")
	effectstest.AttackWith(t, g, opp.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, opp.ID, lose)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(lose) || !g.Battlefield.Contains(keep) {
		t.Errorf("the victim's choice was not the one sacrificed (kept %v, lost %v still there %v)", keep, lose, g.Battlefield.Contains(lose))
	}
}

func TestD106AshenSkinZuberaDiscardsPerZuberaThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ashen := effectstest.B12Push(g, me.ID, "Ashen-Skin Zubera", "Creature — Zubera Spirit", d106AshenSkinZubera, 1, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other Zubera", "Creature — Zubera Spirit", 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 5; i++ {
		opp.Hand.PushTop(game.NewCard("Filler", opp.ID))
	}
	hand := opp.Hand.Size()
	d106Kill(t, g, bear) // not a Zubera: nothing counts it
	d106Kill(t, g, other)
	d106Kill(t, g, ashen)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := hand - opp.Hand.Size(); got != 2 {
		t.Errorf("the opponent discarded %d cards, want 2 (two Zubera died this turn)", got)
	}
}

func TestD106AuraOfDominionUntapsTheEnchantedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	helper := effectstest.B12Creature(g, me.ID, "Helper", "Creature — Bear", 2, 2)
	aura := effectstest.CastCatalogSpell(t, g, "Aura of Dominion", "Enchantment — Aura", d106AuraOfDominion, []game.TargetRef{effectstest.CardRef(host)})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("the Aura did not enter")
	}
	effectstest.TapForTest(t, g, host)
	effectstest.FloatMana(t, g, me, "{C}")
	effectstest.B16Activate(t, g, me.ID, aura, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{helper}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TmtB1Card(t, g, host).Tapped {
		t.Error("the enchanted creature stayed tapped")
	}
	if !effectstest.TmtB1Card(t, g, helper).Tapped {
		t.Error("the cost did not tap the other creature")
	}
	effectstest.TapForTest(t, g, host)
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{helper}}); err == nil {
		t.Error("an already tapped creature paid the cost")
	}
}

func TestD106BattleMadRoninHasBushidoAndMustAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ronin := effectstest.B12Push(g, me.ID, "Battle-Mad Ronin", "Creature — Human Samurai", d106BattleMadRonin, 1, 1)
	wall := effectstest.PushVanillaCreature(g, opp.ID, "Wall", 0, 6)
	var requirements int
	g.ReadSnapshot(func() {
		if card := effectstest.FindBattlefieldCardForTest(g, ronin); card != nil {
			requirements = len(card.Effective().AttackRequirements)
		}
	})
	if requirements != 1 {
		t.Errorf("%d attack requirements, want 1 (attacks each combat if able)", requirements)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(ronin, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, ronin); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInCombatDeclaration(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.TmtB1Card(t, g, ronin); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("blocked Ronin is %d/%d, want 3/3 (bushido 2)", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestD106BenBenDamagesAnAttackerForUntappedMountains(t *testing.T) {
	for _, tc := range []struct {
		name      string
		toughness int
		dies      bool
	}{{"two untapped Mountains kill a 2/2", 2, true}, {"a 2/3 survives two damage", 3, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
			benBen := effectstest.PushCatalogPermanent(g, me.ID, "Ben-Ben, Akki Hermit", "Legendary Creature — Goblin Shaman", d106BenBen, false)
			effectstest.SeedLandOnBattlefield(g, me.ID, "Mountain", "Basic Land — Mountain")
			effectstest.SeedLandOnBattlefield(g, me.ID, "Mountain", "Basic Land — Mountain")
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID, Tapped: true,
			})
			effectstest.SeedLandOnBattlefield(g, me.ID, "Forest", "Basic Land — Forest")
			attacker := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 2, tc.toughness)
			effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			idle := effectstest.PushVanillaCreature(g, opp.ID, "Idle", 2, 2)
			if err := g.ActivateCatalogAbility(me.ID, benBen, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.CardRef(idle)}}); err == nil {
				t.Error("a creature that is not attacking was targeted")
			}
			effectstest.B16Activate(t, g, me.ID, benBen, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.CardRef(attacker)}})
			effectstest.PassPriorityAroundTable(t, g)
			if died := !g.Battlefield.Contains(attacker); died != tc.dies {
				t.Errorf("attacker died = %v, want %v (two untapped Mountains, one tapped, one Forest)", died, tc.dies)
			}
		})
	}
}

func TestD106BlindWithAngerStealsANonlegendaryCreatureUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Giant", TypeLine: "Creature — Giant", Power: 4, Toughness: 4,
		Owner: opp.ID, Controller: opp.ID, Tapped: true,
	})
	legend := effectstest.B12Creature(g, opp.ID, "Legend", "Legendary Creature — Giant", 4, 4)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Blind with Anger", "Instant — Arcane", d106BlindWithAnger, []game.TargetRef{effectstest.CardRef(legend)}); err == nil {
		t.Error("a legendary creature was accepted as the target")
	}
	effectstest.CastCatalogSpell(t, g, "Blind with Anger", "Instant — Arcane", d106BlindWithAnger, []game.TargetRef{effectstest.CardRef(victim)})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.TmtB1Card(t, g, victim)
	if c.Controller != me.ID || c.Tapped || !effectstest.HasEffectiveKeyword(t, g, victim, "haste") {
		t.Errorf("controller %v (want me), tapped %v, haste %v", c.Controller, c.Tapped, effectstest.HasEffectiveKeyword(t, g, victim, "haste"))
	}
	effectstest.EndTurn(t, g)
	if effectstest.TmtB1Card(t, g, victim).Controller != opp.ID {
		t.Error("control did not return at end of turn")
	}
}

func TestD106BloodSpeakerTradesItselfForADemonAndComesBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	speaker := effectstest.B12Push(g, next.ID, "Blood Speaker", "Creature — Ogre Shaman", d106BloodSpeaker, 3, 2)
	next.Library.Cards = nil
	demon := effectstest.TopOfLibrary(next, "Pit Fiend", "Creature — Demon", "{4}{B}{B}")
	effectstest.TopOfLibrary(next, "Filler", "Sorcery", "{1}")
	active := effectstest.ToNextUpkeep(t, g)
	if active.ID != next.ID {
		t.Fatalf("the next upkeep is %v's, want %v's", active.ID, next.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, next.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, next.ID, demon)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(speaker) || !next.Graveyard.Contains(speaker) {
		t.Fatal("Blood Speaker was not sacrificed")
	}
	if !next.Hand.Contains(demon) {
		t.Fatal("the Demon card was not put into hand")
	}
	// A Demon entering under its owner's control returns the card.
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Another Demon", "Creature — Demon", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !next.Hand.Contains(speaker) {
		t.Error("a Demon entering did not return Blood Speaker from the graveyard")
	}
}
