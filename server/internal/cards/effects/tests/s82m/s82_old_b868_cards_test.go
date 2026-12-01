package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b868_cards_test.go — Legends, damage (S82 OLD batch 868, #5639).
// Every test plays the real catalog entry through the engine.

const (
	oldB868IchneumonDruid = "6aba2a04-0117-429e-a5df-6ba4645129d8"
	oldB868BlazingEffigy  = "7879b37c-5e2a-4945-9378-47744b715a6c"
	oldB868DAvenantArcher = "81bc4a5e-812f-4809-b6df-271c3c22f4fc"
	oldB868Axelrod        = "c640350b-16a5-4227-87fa-8b24fdb367c7"
	oldB868CosmicHorror   = "d73df13d-942a-4104-ac9d-de7c100c086f"
	oldB868TimeElemental  = "d89075a3-4413-4796-a055-eef51fddb7f3"
	oldB868StormSeeker    = "e694bf97-9deb-44f1-9d26-264b57596346"
	oldB868Typhoon        = "ef295a34-0325-49dd-87a6-546dde395082"
)

func TestS82OldB868EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB868IchneumonDruid: "Ichneumon Druid", oldB868BlazingEffigy: "Blazing Effigy",
		oldB868DAvenantArcher: "D'Avenant Archer", oldB868Axelrod: "Axelrod Gunnarson",
		oldB868CosmicHorror: "Cosmic Horror", oldB868TimeElemental: "Time Elemental",
		oldB868StormSeeker: "Storm Seeker", oldB868Typhoon: "Typhoon",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestS82OldB868StormSeekerDealsDamageEqualToTheirHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.D2dSetHand(opp, 6)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Storm Seeker", "Instant", oldB868StormSeeker, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-6 {
		t.Errorf("life %d → %d, want 6 damage for their six cards", life, opp.Life)
	}
}

func TestS82OldB868TyphoonHitsEachOpponentForTheirOwnIslands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, a, b, c := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	effectstest.PushLandFor(g, a.ID, "Island", "Basic Land — Island")
	effectstest.PushLandFor(g, a.ID, "Island", "Basic Land — Island")
	effectstest.PushLandFor(g, a.ID, "Forest", "Basic Land — Forest")
	effectstest.PushLandFor(g, b.ID, "Dryad Arbor Isle", "Land — Forest Island")
	effectstest.PushLandFor(g, c.ID, "Swamp", "Basic Land — Swamp")
	lives := map[uuid.UUID]int{me.ID: me.Life, a.ID: a.Life, b.ID: b.Life, c.ID: c.Life}
	effectstest.CastCatalogSpell(t, g, "Typhoon", "Sorcery", oldB868Typhoon, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, tc := range []struct {
		name string
		p    *game.Player
		want int
	}{{"caster", me, 0}, {"two Islands", a, 2}, {"a Forest Island", b, 1}, {"no Islands", c, 0}} {
		if got := lives[tc.p.ID] - tc.p.Life; got != tc.want {
			t.Errorf("%s: took %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestS82OldB868DAvenantArcherPingsOnlyAnAttackingOrBlockingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	archer := effectstest.B12Push(g, opp.ID, "D'Avenant Archer", "Creature — Human Soldier Archer", oldB868DAvenantArcher, 1, 2)
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 4)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 2, 4)
	if err := g.ActivateCatalogAbility(opp.ID, archer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(atk)}); err == nil {
		t.Fatal("pinged a creature before any attack")
	}
	effectstest.DeclareAttack(t, g, opp.ID, atk)
	if err := g.ActivateCatalogAbility(opp.ID, archer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(idle)}); err == nil {
		t.Fatal("pinged a creature that is not attacking or blocking")
	}
	effectstest.B16Activate(t, g, opp.ID, archer, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(atk)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, atk); got != 1 {
		t.Errorf("the attacker took %d, want 1", got)
	}
	if !effectstest.IsTapped(g, archer) {
		t.Error("the Archer did not tap")
	}
}

func TestS82OldB868IchneumonDruidPunishesEveryInstantButTheFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Ichneumon Druid", "Creature — Human Druid", oldB868IchneumonDruid, false)
	life := me.Life
	cast := func(typeLine string) {
		effectstest.CastCatalogSpell(t, g, "Test "+typeLine, typeLine, "", nil)
		effectstest.PassPriorityAroundTable(t, g)
	}
	cast("Instant")
	if me.Life != life {
		t.Fatalf("the first instant dealt damage: %d → %d", life, me.Life)
	}
	cast("Sorcery")
	if me.Life != life {
		t.Fatalf("a sorcery dealt damage: %d → %d", life, me.Life)
	}
	cast("Instant")
	if me.Life != life-4 {
		t.Errorf("the second instant: life %d → %d, want 4 damage", life, me.Life)
	}
	cast("Instant")
	if me.Life != life-8 {
		t.Errorf("the third instant: life %d → %d, want 8 damage in all", life, me.Life)
	}
}

func TestS82OldB868IchneumonDruidIgnoresItsControllersInstants(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Ichneumon Druid", "Creature — Human Druid", oldB868IchneumonDruid, false)
	life := me.Life
	for i := 0; i < 3; i++ {
		effectstest.CastCatalogSpell(t, g, "Test Instant", "Instant", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if me.Life != life {
		t.Errorf("its own controller's instants dealt damage: %d → %d", life, me.Life)
	}
}

func TestS82OldB868AxelrodGainsAndPingsWhenACreatureItDamagedDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	axel := effectstest.B12Push(g, me.ID, "Axelrod Gunnarson", "Legendary Creature — Giant", oldB868Axelrod, 5, 5)
	effectstest.AssertKeywords(t, g, axel, "trample")
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.Cmdr2B08Damage(g, axel, victim, 1)
	effectstest.B27Kill(g, bystander)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	life, oppLife := me.Life, other.Life
	if open := effectstest.LatestPickTarget(g, me.ID); open != nil {
		t.Fatal("an undamaged creature dying asked for a target")
	}
	effectstest.B27Kill(g, victim)
	g.RunStateChecksForTest()
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, other.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("my life %d → %d, want +1", life, me.Life)
	}
	if other.Life != oppLife-1 {
		t.Errorf("the target's life %d → %d, want -1", oppLife, other.Life)
	}
}

func TestS82OldB868AxelrodOnlyCountsCreaturesItDamagedThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	axel := effectstest.B12Push(g, me.ID, "Axelrod Gunnarson", "Legendary Creature — Giant", oldB868Axelrod, 5, 5)
	other := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	effectstest.Cmdr2B08Damage(g, other, axel, 1)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.Cmdr2B08Damage(g, other, victim, 1)
	life := me.Life
	effectstest.B27Kill(g, victim)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life || effectstest.LatestPickTarget(g, me.ID) != nil {
		t.Errorf("a creature damaged by another source triggered Axelrod (life %d → %d)", life, me.Life)
	}
}

func TestS82OldB868TimeElementalSacrificesItselfAndHurtsYouAtEndOfCombat(t *testing.T) {
	t.Run("attacks", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		te := effectstest.B12Push(g, me.ID, "Time Elemental", "Creature — Elemental", oldB868TimeElemental, 0, 2)
		life := me.Life
		effectstest.DeclareAttack(t, g, opp.ID, te)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(te) || me.Life != life {
			t.Fatalf("it acted before end of combat (on battlefield %v, life %d → %d)", g.Battlefield.Contains(te), life, me.Life)
		}
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(te) {
			t.Error("the Elemental survived end of combat")
		}
		if me.Life != life-5 {
			t.Errorf("life %d → %d, want 5 damage to its controller", life, me.Life)
		}
	})
	t.Run("blocks", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		te := effectstest.B12Push(g, opp.ID, "Time Elemental", "Creature — Elemental", oldB868TimeElemental, 0, 2)
		atk := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 1, 1)
		effectstest.DeclareAttack(t, g, opp.ID, atk)
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		if err := g.DeclareBlocker(te, atk); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
		effectstest.LockInBlocks(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		life, mine := opp.Life, me.Life
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(te) {
			t.Error("the Elemental survived end of combat after blocking")
		}
		if opp.Life != life-5 || me.Life != mine {
			t.Errorf("lives: blocker's controller %d → %d (want -5), attacker's %d → %d (want 0)", life, opp.Life, mine, me.Life)
		}
	})
	t.Run("idle", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		te := effectstest.B12Push(g, me.ID, "Time Elemental", "Creature — Elemental", oldB868TimeElemental, 0, 2)
		life := me.Life
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(te) || me.Life != life {
			t.Errorf("an idle Elemental acted (on battlefield %v, life %d → %d)", g.Battlefield.Contains(te), life, me.Life)
		}
	})
}

func TestS82OldB868TimeElementalBouncesAPermanentThatIsNotEnchanted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	te := effectstest.B12Push(g, me.ID, "Time Elemental", "Creature — Elemental", oldB868TimeElemental, 0, 2)
	plain := effectstest.B12Creature(g, opp.ID, "Plain", "Creature — Bear", 2, 2)
	enchanted := effectstest.B12Creature(g, opp.ID, "Enchanted", "Creature — Bear", 2, 2)
	aura := effectstest.PushCatalogPermanent(g, opp.ID, "Test Aura", "Enchantment — Aura", "", false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == aura {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: enchanted}
			}
		}
	})
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, te, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(enchanted)}); err == nil {
		t.Fatal("bounced an enchanted permanent")
	}
	effectstest.B16Activate(t, g, me.ID, te, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(plain)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(plain) {
		t.Error("the unenchanted permanent stayed on the battlefield")
	}
	if !effectstest.HandHasID(opp, plain) {
		t.Error("the permanent did not go to its owner's hand")
	}
	if !effectstest.IsTapped(g, te) {
		t.Error("the Elemental did not tap")
	}
}

func TestS82OldB868CosmicHorrorIsDestroyedUnlessYouPayAndDealsSevenToYou(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		horror := effectstest.B12Push(g, me.ID, "Cosmic Horror", "Creature — Horror", oldB868CosmicHorror, 7, 7)
		effectstest.AssertKeywords(t, g, horror, "first strike")
		life := me.Life
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		if pay {
			effectstest.B06AddMana(me, "B", "B", "B", "B", "B", "B")
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatal("no pay prompt for the upkeep trigger")
		}
		prompt := effectstest.AnswerPayUnless(t, g, me.ID, pay)
		if prompt.PayCost != "{3}{B}{B}{B}" {
			t.Errorf("the payment is %q, want {3}{B}{B}{B}", prompt.PayCost)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(horror); got != pay {
			t.Errorf("paid %v: the Horror on the battlefield = %v", pay, got)
		}
		want := life
		if !pay {
			want = life - 7
		}
		if me.Life != want {
			t.Errorf("paid %v: life %d → %d, want %d", pay, life, me.Life, want)
		}
	}
}

func TestS82OldB868CosmicHorrorDealsNoDamageIfItWasNotDestroyed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	horror := effectstest.B12Push(g, me.ID, "Cosmic Horror", "Creature — Horror", oldB868CosmicHorror, 7, 7)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == horror {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "indestructible")
			}
		}
	})
	life := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(horror) {
		t.Fatal("an indestructible Horror was destroyed")
	}
	if me.Life != life {
		t.Errorf("life %d → %d: damage was dealt though it was not destroyed", life, me.Life)
	}
}

func TestS82OldB868BlazingEffigyAddsDamageFromOtherEffigies(t *testing.T) {
	for _, tc := range []struct {
		name      string
		srcName   string
		srcOracle string
		want      int
	}{
		{"another Blazing Effigy", "Blazing Effigy", oldB868BlazingEffigy, 5},
		{"a differently named source", "Pyroclasm Imp", "", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effigy := effectstest.B12Push(g, me.ID, "Blazing Effigy", "Creature — Elemental", oldB868BlazingEffigy, 0, 4)
			src := effectstest.B12Push(g, opp.ID, tc.srcName, "Creature — Elemental", tc.srcOracle, 0, 6)
			finisher := effectstest.B12Creature(g, opp.ID, "Finisher", "Creature — Ogre", 1, 6)
			ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 9)
			effectstest.Cmdr2B08Damage(g, src, effigy, 2)
			effectstest.Cmdr2B08Damage(g, finisher, effigy, 2)
			if g.Battlefield.Contains(effigy) {
				t.Fatal("the Effigy survived four damage")
			}
			effectstest.AnswerPickTarget(t, g, ogre)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.DamageMarkedOn(g, ogre); got != tc.want {
				t.Errorf("the target took %d, want %d", got, tc.want)
			}
		})
	}
}

func TestS82OldB868BlazingEffigyDoesNotCountItsOwnDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effigy := effectstest.B12Push(g, me.ID, "Blazing Effigy", "Creature — Elemental", oldB868BlazingEffigy, 0, 3)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 9)
	effectstest.B27Kill(g, effigy)
	g.RunStateChecksForTest()
	effectstest.AnswerPickTarget(t, g, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, ogre); got != 3 {
		t.Errorf("the target took %d, want 3", got)
	}
}
