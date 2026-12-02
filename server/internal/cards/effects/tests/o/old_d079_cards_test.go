package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d079_cards_test.go — Fifth Dawn, gap batch d079 (#5604, S82).

const (
	d079Eyes      = "350b3c1c-b37e-4279-9b49-0fb93c5e7e33"
	d079Ferropede = "9ade7c7b-7d28-4d79-94b8-20c9c5b8369a"
	d079Fold      = "bc2f807b-555d-4a62-ab14-75fe62c64b97"
	d079Brawler   = "4abb4fb0-f674-44b5-962c-c66219fb0deb"
	d079Cannon    = "c939e74d-4206-4ad1-bdaa-84103db0ac41"
	d079Headdress = "bf689834-dcb7-4370-a986-bf542f88aba5"
	d079Helm      = "38a3c87f-006e-4fc2-8c67-77b5bbb0471f"
	d079Lantern   = "e4d9c9c9-90e4-4397-9a88-9457fc6854fa"
	d079Rigger    = "9364b5bc-3e78-4b9d-9993-0081bbe2eef6"
	d079Servitor  = "b6a50858-a013-4703-a9d7-5b69ef9bd9ae"
	d079Sword     = "35f63c60-b0a1-459d-bf51-a8549fb06930"
)

func TestD079AreFull(t *testing.T) {
	for _, id := range []string{d079Eyes, d079Ferropede, d079Fold, d079Brawler, d079Cannon, d079Headdress, d079Helm, d079Lantern, d079Rigger, d079Servitor} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s is not registered Full without caveats", id)
		}
	}
}

func TestD079EyesOfTheWatcherScriesOnlyWhenPaid(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		seat := g.Turn.ActiveSeat
		me := g.Seats[seat]
		effectstest.PushPermanentForTest(g, me.ID, "Eyes of the Watcher", d079Eyes, "Enchantment")
		effectstest.PushLibraryTyped(me, "A", "Sorcery")
		effectstest.PushLibraryTyped(me, "B", "Sorcery")
		effectstest.CastCatalogSpell(t, g, "Opt", "Instant", "", nil)
		for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, me.ID); i++ {
			effectstest.PassPriorityAroundTable(t, g)
		}
		if !effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatalf("pay=%v: no {1} offer", pay)
		}
		if pay {
			effectstest.FloatMana(t, g, me, "{C}")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		got := effectstest.ScryChoiceFor(g, me.ID) != nil
		if got != pay {
			t.Errorf("pay=%v: scry prompt = %v", pay, got)
		}
		if got {
			effectstest.AnswerScryKeepAll(t, g, me.ID)
		}
	}
	// A creature spell does not trigger it.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushPermanentForTest(g, me.ID, "Eyes of the Watcher", d079Eyes, "Enchantment")
	effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("a creature spell asked for {1}")
	}
}

func TestD079FerropedeRemovesACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pede := effectstest.PushCatalogPermanent(g, me.ID, "Ferropede", "Artifact Creature — Insect", d079Ferropede, false)
	target := effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Ticking", TypeLine: "Artifact", Counters: map[string]int{"charge": 2}})
	effectstest.AttackWith(t, g, opp.ID, pede)
	effectstest.AnswerTriggerTargets(t, g, me.ID, target)
	for i := 0; i < 12; i++ {
		if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, me.ID) != nil {
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	for i := 0; i < 12 && effectstest.CounterCount(g, target, "charge") == 2; i++ {
		if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePayAmount, me.ID); p != nil {
			if err := g.ResolvePayAmount(p.ID, me.ID, 1); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := effectstest.CounterCount(g, target, "charge"); got != 1 {
		t.Errorf("charge counters = %d, want 1", got)
	}
}

func TestD079FoldIntoAetherLetsTheSpellsControllerPutACreatureIn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1; g.Turn.PriorityHolder = 1 })
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{effectstest.PlayerTarget(me.ID)})
	g.WithWriteLock(func() { g.Turn.PriorityHolder = 0 })
	bear := effectstest.PushHandCardOfType(opp, "Hand Bear", "Creature — Bear")
	life := me.Life
	effectstest.CastFromSeat(t, g, me, "Fold into Aether", "Instant", d079Fold, effectstest.CardTarget(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	if g.StackItemForEffect(bolt) != nil {
		t.Fatal("the Bolt is still on the stack")
	}
	p := effectstest.LatestChooseCards(g, opp.ID)
	if p == nil {
		t.Fatal("the countered spell's controller was not offered a creature")
	}
	if err := g.ResolveChooseCards(p.ID, opp.ID, []uuid.UUID{bear}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, bear); c == nil || c.Controller != opp.ID {
		t.Errorf("the creature = %+v, want it on the battlefield under %s", c, opp.ID)
	}
	if me.Life != life {
		t.Errorf("the Bolt resolved: life %d -> %d", life, me.Life)
	}
}

func TestD079GoblinBrawlerCantBeEquipped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	brawler := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Brawler", "Creature — Goblin Warrior", d079Brawler, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	hh := effectstest.PushPermanentForTest(g, me.ID, "Healer's Headdress", d079Headdress, "Artifact — Equipment")
	effectstest.FillPool(me, 4)
	if err := g.ActivateCatalogAbility(me.ID, hh, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(brawler)}); err != nil {
		t.Fatalf("equip onto the Brawler: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, hh); c == nil || c.IsAttached() {
		t.Fatalf("the Headdress attached to the Brawler: %+v", c)
	}
	if err := g.ActivateCatalogAbility(me.ID, hh, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("equip onto the bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, hh); c == nil || c.AttachedTo.ID != bear {
		t.Fatalf("the Headdress did not equip a bear: %+v", c)
	}
	if got := effectstest.EffectivePower(t, g, brawler); got != 1 {
		t.Errorf("brawler power = %d", got)
	}
}

func TestD079GoblinCannonDamagesThenIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cannon := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Cannon", "Artifact", d079Cannon, false)
	effectstest.FillPool(me, 2)
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, cannon, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life = %d, want %d", opp.Life, life-1)
	}
	if effectstest.BattlefieldCardFor(g, cannon) != nil {
		t.Error("the cannon was not sacrificed")
	}
}

func TestD079HealersHeadressPumpsAndPrevents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	hh := effectstest.PushPermanentForTest(g, me.ID, "Healer's Headdress", d079Headdress, "Artifact — Equipment")
	effectstest.FillPool(me, 4)
	if err := g.ActivateCatalogAbility(me.ID, hh, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("attach for {W}{W}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, hh); c == nil || c.AttachedTo.ID != bear {
		t.Fatalf("the Headdress is not on the bear: %+v", c)
	}
	if got := effectstest.EffectivePower(t, g, bear); got != 2 {
		t.Errorf("power = %d, want 2", got)
	}
	if c := effectstest.BattlefieldCardFor(g, bear); c.Effective().Toughness != 4 {
		t.Errorf("toughness = %d, want 4", c.Effective().Toughness)
	}
}

func TestD079HelmOfKaldraAssemblesKaldra(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	helm := effectstest.PushPermanentForTest(g, me.ID, "Helm of Kaldra", d079Helm, "Legendary Artifact — Equipment")
	// Without the other two nothing is made.
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, helm, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountNamed(g, "Kaldra"); n != 0 {
		t.Fatalf("made %d Kaldra with only the Helm", n)
	}
	sword := effectstest.PushPermanentForTest(g, me.ID, "Sword of Kaldra", d079Sword, "Legendary Artifact — Equipment")
	shield := effectstest.PushPermanentForTest(g, me.ID, "Shield of Kaldra", "00000000-0000-4000-8000-0000000d0790", "Legendary Artifact — Equipment")
	if err := g.ActivateCatalogAbility(me.ID, helm, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.TokensNamed(g, "Kaldra")
	if len(toks) != 1 {
		t.Fatalf("made %d Kaldra tokens, want 1", len(toks))
	}
	k := toks[0]
	if k.Power != 4 || k.Toughness != 4 || !k.IsCreature() || !k.HasSubtype("Avatar") {
		t.Errorf("Kaldra = %+v", k)
	}
	for _, id := range []uuid.UUID{helm, sword, shield} {
		if c := effectstest.BattlefieldCardFor(g, id); c == nil || c.AttachedTo.ID != k.InstanceID {
			t.Errorf("equipment %s is not attached to Kaldra: %+v", id, c)
		}
	}
	for _, kw := range []string{"first strike", "trample", "haste"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, k.InstanceID, kw) {
			t.Errorf("Kaldra lacks %s from the Helm", kw)
		}
	}
}

func TestD079LanternOfInsightRevealsAndShuffles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lantern := effectstest.PushCatalogPermanent(g, me.ID, "Lantern of Insight", "Artifact", d079Lantern, false)
	spec, _ := effects.Lookup(d079Lantern)
	if spec.LibraryTopVisible != game.LibraryTopRevealedEachPlayer {
		t.Errorf("visibility = %v", spec.LibraryTopVisible)
	}
	if err := g.ActivateCatalogAbility(me.ID, lantern, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, lantern) != nil {
		t.Error("the Lantern was not sacrificed")
	}
}

func TestD079MoriokRiggerGrowsWhenAnArtifactDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	rigger := effectstest.PushCatalogPermanent(g, me.ID, "Moriok Rigger", "Creature — Human Rogue Rigger", d079Rigger, false)
	rock := effectstest.PushTypedCard(g, opp.ID, "Their Rock", "Artifact", "{1}")
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(rock); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, rigger, game.CounterPlusOne); n != 1 {
		t.Errorf("+1/+1 counters = %d, want 1", n)
	}
}

func TestD079MyrServitorReturnsEveryPlayersCopies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Myr Servitor", "Artifact Creature — Myr", d079Servitor, false)
	mine := effectstest.PushGraveyardTyped(me, "Myr Servitor", "Artifact Creature — Myr")
	theirs := effectstest.PushGraveyardTyped(opp, "Myr Servitor", "Artifact Creature — Myr")
	other := effectstest.PushGraveyardTyped(me, "Myr Other", "Artifact Creature — Myr")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, mine); c == nil || c.Controller != me.ID {
		t.Errorf("my Servitor = %+v", c)
	}
	if c := effectstest.BattlefieldCardFor(g, theirs); c == nil || c.Controller != opp.ID {
		t.Errorf("their Servitor = %+v", c)
	}
	if effectstest.BattlefieldCardFor(g, other) != nil {
		t.Error("a card with another name returned")
	}
}
