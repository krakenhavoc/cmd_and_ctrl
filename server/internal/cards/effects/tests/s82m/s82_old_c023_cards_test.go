package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c023_cards_test.go — S82 OLD gap batch c023 (#5606, #5607). Every
// test plays the real catalog entry through the engine.

const (
	oldC023Replica    = "0ba3b1e0-1790-4247-93ab-72a43e8fb580"
	oldC023Cloudchase = "48bda7dd-d023-41e8-8c28-e0cfda0d07ca"
	oldC023Flock      = "fcf0bb85-bca9-4f4c-b954-ca3bc5f91dd8"
	oldC023Pioneer    = "5f4138e9-5471-467f-a15e-89e9e7929f0c"
	oldC023Scrapper   = "81b2242b-40c9-475a-a198-28dd348235ec"
	oldC023Execute    = "24d2cbf6-6268-4da3-8413-6c76679576fe"
	oldC023Furnace    = "68715465-6cf9-4006-87e9-31f227fe9ed3"
	oldC023Zombie     = "6d329bd2-8825-4de9-b3de-749625085015"
	oldC023Disciple   = "230be0f8-03a4-4452-84c1-ea14cfe49737"
	oldC023Puppeteer  = "b6597ae6-ae32-4409-8ba9-1015b6ffe2d2"
)

func TestOldC023CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC023Replica: "Wizard Replica", oldC023Cloudchase: "Aven Cloudchaser", oldC023Flock: "Aven Flock",
		oldC023Pioneer: "Elvish Pioneer", oldC023Scrapper: "Elvish Scrapper", oldC023Execute: "Execute",
		oldC023Furnace: "Furnace of Rath", oldC023Zombie: "Gluttonous Zombie", oldC023Disciple: "Nantuko Disciple",
		oldC023Puppeteer: "Puppeteer",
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

func TestOldC023FurnaceOfRathDoublesDamageToCreaturesAndPlayers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Furnace of Rath", "Enchantment", oldC023Furnace, false)
	src := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	sturdy := effectstest.B12Creature(g, opp.ID, "Sturdy", "Creature — Bear", 2, 5)
	hardy := effectstest.B12Creature(g, opp.ID, "Hardy", "Creature — Bear", 2, 3)
	life := opp.Life
	effectstest.Damage(t, g, src, sturdy, 2)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(sturdy) {
		t.Error("4 damage destroyed a 2/5")
	}
	effectstest.Damage(t, g, src, hardy, 2)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(hardy) {
		t.Error("2 damage doubled to 4 did not destroy a 2/3")
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, opp.ID, 3) })
	if opp.Life != life-6 {
		t.Errorf("a player took %d from 3 damage, want 6", life-opp.Life)
	}
	// The damage of an opponent's source and damage to its own controller are doubled too.
	myLife := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(sturdy, me.ID, 2) })
	if myLife-me.Life != 4 {
		t.Errorf("the Furnace's controller took %d from 2 damage, want 4", myLife-me.Life)
	}
}

func TestOldC023TwoFurnacesQuadrupleDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Furnace of Rath", "Enchantment", oldC023Furnace, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Furnace of Rath", "Enchantment", oldC023Furnace, false)
	src := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	life := opp.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, opp.ID, 1) })
	if opp.Life != life-4 {
		t.Errorf("1 damage under two Furnaces dealt %d, want 4", life-opp.Life)
	}
}

func TestOldC023AvenCloudchaserDestroysATargetEnchantmentAndFlies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	ench := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Pacifism", TypeLine: "Enchantment — Aura"})
	art := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	bird := effectstest.B38CastCreature(t, g, "Aven Cloudchaser", "Creature — Bird Soldier", oldC023Cloudchase, 2, 2)
	effectstest.B04WaitForPick(t, g, me.ID)
	if err := g.ResolvePickTarget(effectstest.LatestPickTarget(g, me.ID).ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: art}); err == nil {
		t.Error("an artifact was accepted as the target enchantment")
	}
	effectstest.PickCard(t, g, me.ID, ench)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ench) {
		t.Error("the enchantment survived")
	}
	if !g.Battlefield.Contains(art) {
		t.Error("the artifact was destroyed")
	}
	effectstest.AssertKeywords(t, g, bird, "flying")
}

func TestOldC023WizardReplicaCountersASpellUnlessItsControllerPaysTwo(t *testing.T) {
	for _, pays := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		replica := effectstest.B12Push(g, me.ID, "Wizard Replica", "Artifact Creature — Wizard", oldC023Replica, 1, 3)
		spell := uuid.New()
		opp.Hand.PushTop(game.Card{InstanceID: spell, Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle,
			ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID})
		effectstest.AddPool(t, g, opp.ID, "{R}")
		if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		life := me.Life
		effectstest.RavB2MustActivate(t, g, me.ID, replica, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(spell)}, "U")
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(replica) {
			t.Fatal("the Replica was not sacrificed as a cost")
		}
		if !effectstest.HasPayUnlessFor(g, opp.ID) {
			t.Fatal("the spell's controller was not asked to pay {2}")
		}
		if pays {
			effectstest.B06AddMana(opp, "C", "C")
		}
		effectstest.AnswerPayUnless(t, g, opp.ID, pays)
		effectstest.PassPriorityAroundTable(t, g)
		if resolved := me.Life == life-3; resolved != pays {
			t.Errorf("paid %v: the Bolt resolved = %v (life %d → %d)", pays, resolved, life, me.Life)
		}
	}
}

func TestOldC023PuppeteerTapsOrUntapsATargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pup := effectstest.PushCatalogPermanent(g, me.ID, "Puppeteer", "Creature — Human Wizard", oldC023Puppeteer, false)
	target := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, pup, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(target)}, "U")
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no tap-or-untap prompt")
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 0); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, target); !tapped {
		t.Error("the creature was not tapped")
	}
}

func TestOldC023AvenFlockGrowsInToughnessForEachWhite(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	flock := effectstest.B12Push(g, me.ID, "Aven Flock", "Creature — Bird Soldier", oldC023Flock, 2, 3)
	effectstest.AssertKeywords(t, g, flock, "flying")
	effectstest.RavB2MustActivate(t, g, me.ID, flock, 0, game.ActivateAbilityParams{}, "W")
	effectstest.RavB2MustActivate(t, g, me.ID, flock, 0, game.ActivateAbilityParams{}, "W")
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, flock); p != 2 || th != 5 {
		t.Errorf("Aven Flock is %d/%d after two activations, want 2/5", p, th)
	}
}

func TestOldC023NantukoDiscipleGivesATargetCreatureTwoTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dis := effectstest.PushCatalogPermanent(g, me.ID, "Nantuko Disciple", "Creature — Insect Druid", oldC023Disciple, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, dis, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "G")
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, bear); p != 4 || th != 4 {
		t.Errorf("the target is %d/%d, want 4/4", p, th)
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, dis); !tapped {
		t.Error("the Disciple did not tap")
	}
}

func TestOldC023ExecuteDestroysAWhiteCreatureAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	effectstest.SeedLibrary(me, "A", "B")
	white := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Knight", TypeLine: "Creature — Human Knight",
		Colors: []string{"W"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	green := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Elf", TypeLine: "Creature — Elf",
		Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	if err := effectstest.CastCatalogSpellErr(t, g, "Execute", "Instant", oldC023Execute, effectstest.CardRefs(green)); err == nil {
		t.Fatal("a nonwhite creature was accepted as the target")
	}
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Execute", "Instant", oldC023Execute, effectstest.CardRefs(white))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(white) {
		t.Error("the white creature survived")
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand is %d, want %d (Execute draws a card)", me.Hand.Size(), hand+1)
	}
}

func TestOldC023GluttonousZombieHasFear(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	z := effectstest.B12Push(g, me.ID, "Gluttonous Zombie", "Creature — Zombie", oldC023Zombie, 3, 3)
	effectstest.AssertKeywords(t, g, z, "fear")
}

func TestOldC023ElvishScrapperSacrificesToDestroyAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	scrapper := effectstest.PushCatalogPermanent(g, me.ID, "Elvish Scrapper", "Creature — Elf", oldC023Scrapper, false)
	rock := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.RavB2Activate(t, g, me.ID, scrapper, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "G"); err == nil {
		t.Fatal("a nonartifact was accepted as the target")
	}
	g.WithWriteLock(func() { _ = g.UntapTargetForEffect(scrapper) })
	effectstest.RavB2MustActivate(t, g, me.ID, scrapper, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(rock)}, "G")
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(scrapper) {
		t.Error("the Scrapper was not sacrificed")
	}
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact survived")
	}
}

func TestOldC023ElvishPioneerMayPutABasicLandFromHandTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	forest := effectstest.PushCatalogHandCard(me, "Forest", "Basic Land — Forest", "")
	nonbasic := effectstest.PushCatalogHandCard(me, "Karakas", "Legendary Land", "")
	effectstest.B38CastCreature(t, g, "Elvish Pioneer", "Creature — Elf Druid", oldC023Pioneer, 1, 1)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestPutFromHandChoice(g, me.ID)
	if c == nil {
		t.Fatal("no put-from-hand prompt")
	}
	for _, id := range c.ChooseCards {
		if id == nonbasic {
			t.Error("a nonbasic land was offered")
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, forest)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(forest) {
		t.Fatal("the basic land did not enter")
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, forest); !tapped {
		t.Error("the land did not enter tapped")
	}
	if g.Battlefield.Contains(nonbasic) {
		t.Error("the nonbasic land entered")
	}
}
