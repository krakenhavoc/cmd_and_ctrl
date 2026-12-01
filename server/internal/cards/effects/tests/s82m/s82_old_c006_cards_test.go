package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	c006Oblation   = "860e744d-899c-43c7-84bb-d52c69d2f45a"
	c006Plume      = "665e52f1-901b-49a1-bfbd-ee38bdee8983"
	c006Dragons    = "c4df259a-cdd4-420a-8e3d-7b69da5c9f6f"
	c006Channeler  = "8badfd34-9b63-4ada-8012-b8cddaf5b492"
	c006DawnCharm  = "a8f5cfa7-4956-4182-8e44-acf3493239f0"
	c006Demise     = "e02e7239-304b-4755-b913-bb65bc693e86"
	c006Bowmaster  = "135e6545-4ec5-4136-9019-3fda92052b7a"
	c006Scourge    = "57308fc8-8915-4211-a5fd-9363caea9ab9"
	c006Cinder     = "01805d0d-3a72-4d26-9475-3e68c278b7fe"
	c006MirrodinCo = "ea53adbe-3f9a-4847-87c7-723ac2789918"
)

func TestC006CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		c006Oblation: "Oblation", c006Plume: "Paradise Plume", c006Dragons: "Day of the Dragons",
		c006Channeler: "Wirewood Channeler", c006DawnCharm: "Dawn Charm", c006Demise: "Ghastly Demise",
		c006Bowmaster: "Lys Alana Bowmaster", c006Scourge: "Scourge of Fleets", c006Cinder: "Cinder Elemental",
		c006MirrodinCo: "Mirrodin's Core",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s (%s) is not registered", name, oracle)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestC006OblationShufflesThePermanentInAndItsOwnerDrawsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	for i := 0; i < 5; i++ {
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Land", Owner: opp.ID, Controller: opp.ID})
	}
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Oblation", "Instant", c006Oblation, effectstest.CardTarget(land)); err == nil {
		t.Fatal("Oblation targeted a land")
	}
	hand := opp.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Oblation", "Instant", c006Oblation, effectstest.CardTarget(rock))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the permanent stayed on the battlefield")
	}
	if opp.Hand.Size() != hand+2 {
		t.Errorf("the owner's hand is %d, want %d", opp.Hand.Size(), hand+2)
	}
	if opp.Hand.Contains(rock) {
		t.Error("the permanent went to the hand instead of the library")
	}
}

func TestC006ParadisePlumeMakesTheChosenColourAndGainsLifeOnAnyPlayersSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	plume := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: plume, Name: "Paradise Plume", TypeLine: "Artifact", OracleID: c006Plume, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { effectstest.FillPool(me, 4) })
	if err := g.CastSpell(me.ID, plume, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	if err := g.ActivateManaAbility(me.ID, plume, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if pool := effectstest.PoolColours(me); pool["R"] != 1 || len(pool) != 1 {
		t.Errorf("pool %v, want one {R}", pool)
	}
	// Any player's spell of the chosen colour, not only its controller's.
	life := me.Life
	on := effectstest.DstHand(opp, "Red Spell", "Instant", "{R}", "R")
	g.WithWriteLock(func() { effectstest.FillPoolColored(opp, "R", 1) })
	if err := g.CastSpell(opp.ID, on, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the red spell: %v", err)
	}
	effectstest.B06AnswerAllTriggerPrompts(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d, want %d", me.Life, life+1)
	}
}

func TestC006WirewoodChannelerAddsOneColourPerElfOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ch := effectstest.B12Push(g, me.ID, "Wirewood Channeler", "Creature — Elf Druid", c006Channeler, 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateManaAbility(me.ID, ch, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil || pick.ManaAmounts["G"] != 2 {
		t.Fatalf("pick = %+v, want amounts of two (the Channeler and their Elf)", pick)
	}
}

func TestC006LysAlanaBowmasterShootsAFlierWhenYouCastAnElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "Lys Alana Bowmaster", "Creature — Elf Archer", c006Bowmaster, 2, 2)
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 2, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	ground := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	nonElf := effectstest.DstHand(me, "Not An Elf", "Creature — Bear", "", "G")
	if err := g.CastSpell(me.ID, nonElf, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast a non-Elf: %v", err)
	}
	if effectstest.OwedMays(g, me.ID) != 0 || effectstest.TriggerOnStackFrom(g, "Lys Alana Bowmaster") {
		t.Error("a non-Elf spell triggered the Bowmaster")
	}
	effectstest.PassPriorityAroundTable(t, g)
	elf := effectstest.DstHand(me, "An Elf", "Creature — Elf Warrior", "", "G")
	if err := g.CastSpell(me.ID, elf, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast an Elf: %v", err)
	}
	effectstest.PickTriggerTarget(t, g, me.ID, flier)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, flier) {
		t.Error("the flier survived 2 damage")
	}
	if !effects.OnBattlefield(g, ground) {
		t.Error("the ground creature was hurt")
	}
}

func TestC006CinderElementalDealsXThenIsGone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cinder := effectstest.B12Push(g, me.ID, "Cinder Elemental", "Creature — Elemental", c006Cinder, 2, 2)
	effectstest.FloatMana(t, g, me, "{R}{R}{R}{R}")
	before := opp.Life
	effectstest.P7Activate(t, g, me, cinder, 0, game.ActivateAbilityParams{XValue: 3, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, cinder) {
		t.Error("the Elemental was not sacrificed")
	}
	if opp.Life != before-3 {
		t.Errorf("life %d, want %d", opp.Life, before-3)
	}
}

func TestC006MirrodinsCoreStoresAndSpendsACharge(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	core := effectstest.B12Push(g, me.ID, "Mirrodin's Core", "Land", c006MirrodinCo, 0, 0)
	if err := g.ActivateManaAbility(me.ID, core, 1, game.ManaAbilityParams{}); err == nil {
		t.Fatal("made mana of any colour with no charge counter")
	}
	effectstest.P7Activate(t, g, me, core, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountersOn(g, core, game.CounterCharge) != 1 {
		t.Fatal("no charge counter was added")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, core).Tapped = false })
	if err := g.ActivateManaAbility(me.ID, core, 1, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("spend the charge: %v", err)
	}
	if effectstest.CountersOn(g, core, game.CounterCharge) != 0 {
		t.Error("the counter was not removed")
	}
	if pick := effectstest.PendingOfKind(g, game.PendingChoiceMana); pick == nil {
		t.Error("no colour pick for the one mana of any colour")
	}
}

func TestC006GhastlyDemiseDestroysOnlyWithEnoughCardsInYourGraveyard(t *testing.T) {
	for _, tc := range []struct {
		toughness, graveyard int
		dies                 bool
	}{{2, 2, true}, {3, 2, false}, {1, 4, true}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		for i := 0; i < tc.graveyard; i++ {
			me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spent", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		}
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 1, tc.toughness)
		effectstest.CastCatalogSpell(t, g, "Ghastly Demise", "Instant", c006Demise, effectstest.CardTarget(victim))
		effectstest.PassPriorityAroundTable(t, g)
		if effects.OnBattlefield(g, victim) == tc.dies {
			t.Errorf("toughness %d with %d cards: on battlefield = %v, want %v", tc.toughness, tc.graveyard, !tc.dies, tc.dies)
		}
	}
}

func TestC006GhastlyDemiseCannotTargetABlackCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	black := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Zombie", TypeLine: "Creature — Zombie",
		Power: 1, Toughness: 1, Colors: []string{"B"}, Owner: opp.ID, Controller: opp.ID})
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Ghastly Demise", "Instant", c006Demise, effectstest.CardTarget(black)); err == nil {
		t.Fatal("targeted a black creature")
	}
}

func TestC006ScourgeOfFleetsBouncesOpponentsCreaturesUpToTheIslandCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 0; i < 2; i++ {
		effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	}
	effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 5, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 1, 3)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 1, 1)
	effectstest.EnterFromHand(t, g, me.ID, "Scourge of Fleets", "Creature — Kraken", c006Scourge)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, small) || !opp.Hand.Contains(small) {
		t.Error("the toughness 2 creature did not return with two Islands")
	}
	if !effects.OnBattlefield(g, big) {
		t.Error("the toughness 3 creature returned")
	}
	if !effects.OnBattlefield(g, mine) {
		t.Error("my own creature returned")
	}
}

func TestC006DawnCharmPreventsCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	defender := effectstest.PushBear(g, me.ID, "Defender", 2)
	attacker := effectstest.PushBear(g, opp.ID, "Attacker", 2)
	effectstest.CastModal(t, g, "Dawn Charm", "Instant", c006DawnCharm, []int{0}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.MarkCombatDamage(attacker, defender, 2); err != nil {
		t.Fatalf("MarkCombatDamage: %v", err)
	}
	if got := effectstest.DamageMarkedOn(g, defender); got != 0 {
		t.Errorf("combat damage marked = %d, want 0", got)
	}
	if err := g.MarkDamage(defender, 1); err != nil {
		t.Fatalf("MarkDamage: %v", err)
	}
	if got := effectstest.DamageMarkedOn(g, defender); got != 1 {
		t.Errorf("non-combat damage marked = %d, want 1", got)
	}
}

func TestC006DawnCharmRegeneratesTheTargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastModal(t, g, "Dawn Charm", "Instant", c006DawnCharm, []int{1}, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if g.RegenerationShieldsOn(bear) <= 0 {
		t.Error("no regeneration shield")
	}
}

func TestC006DawnCharmCountersOnlyASpellThatTargetsYou(t *testing.T) {
	setup := func(t *testing.T, targetsMe bool) (*game.Game, *game.Player, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.ToMain(t, g)
		aim := opp.ID
		if targetsMe {
			aim = me.ID
		}
		strike := effectstest.G2CastFrom(t, g, opp, "Lightning Strike", "Instant", "",
			game.CastSpellParams{Targets: []game.TargetRef{effectstest.PlayerTarget(aim)}})
		return g, me, strike
	}
	t.Run("refuses a spell that does not target you", func(t *testing.T) {
		g, _, strike := setup(t, false)
		if _, err := effectstest.CastModalErr(t, g, "Dawn Charm", "Instant", c006DawnCharm, []int{2}, effectstest.CardRefs(strike)); err == nil {
			t.Fatal("Dawn Charm targeted a spell that does not target its caster")
		}
	})
	t.Run("counters one that does", func(t *testing.T) {
		g, _, strike := setup(t, true)
		effectstest.CastModal(t, g, "Dawn Charm", "Instant", c006DawnCharm, []int{2}, effectstest.CardRefs(strike))
		effectstest.PassPriorityAroundTable(t, g)
		if g.Stack.Contains(strike) {
			t.Error("the spell was not countered")
		}
	})
}

func TestC006DayOfTheDragonsExilesYourCreaturesForThatManyDragonsThenGivesThemBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	enchantment := effectstest.EnterFromHand(t, g, me.ID, "Day of the Dragons", "Enchantment", c006Dragons)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if effects.OnBattlefield(g, id) {
			t.Error("a creature of mine was not exiled")
		}
	}
	if !effects.OnBattlefield(g, theirs) {
		t.Error("an opponent's creature was exiled")
	}
	dragons := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsCreature() && c.HasSubtype("Dragon") {
			dragons++
		}
	}
	if dragons != 2 {
		t.Fatalf("%d Dragons, want 2", dragons)
	}
	effectstest.B25Destroy(g, enchantment)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsCreature() && c.HasSubtype("Dragon") {
			t.Error("a Dragon survived the enchantment leaving")
		}
	}
	// A card that returns from exile is a new object (CR 400.7): look for it by name.
	back := map[string]bool{}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsCreature() {
			back[c.Name] = true
		}
	}
	if !back["A"] || !back["B"] || len(back) != 2 {
		t.Errorf("creatures of mine on the battlefield: %v, want exactly A and B back", back)
	}
	_, _ = a, b
}
