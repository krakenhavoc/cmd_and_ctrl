package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d088_test.go — Future Sight gap batch d088 (#5594): each test plays
// the real catalog entry through the real cast, activation and trigger paths.

const (
	d088Mask       = "e4c92768-00a1-450f-8fca-81b28b353bb6"
	d088Jhoira     = "ad3f4ec9-9905-421b-98ed-78bb6fc9b450"
	d088Judge      = "9d687287-7b3f-48c8-b5df-0d7550b9ad66"
	d088Korlash    = "09f99b5a-66cf-4178-ae64-29f2004fe899"
	d088Linessa    = "64337db7-a66b-42c5-89fd-c9dfc203c0dd"
	d088Mentor     = "bc7b6508-6522-4772-93b0-3985e7e75048"
	d088Auramancer = "9adf1568-248a-4a41-807e-2d7bc6f4f84d"
	d088LostHours  = "4a3f1110-919c-4fd0-8154-9c9441a7d770"
	d088Field      = "4f7fdae1-43a8-460a-8944-54c433ac83fa"
	d088Lymph      = "c3469de8-4bdb-42d4-9fc0-75fe31c3f6e5"
)

func TestD088CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d088Mask: "Imperial Mask", d088Jhoira: "Jhoira of the Ghitu", d088Judge: "Judge Unworthy",
		d088Korlash: "Korlash, Heir to Blackblade", d088Linessa: "Linessa, Zephyr Mage", d088Mentor: "Llanowar Mentor",
		d088Auramancer: "Lost Auramancers", d088LostHours: "Lost Hours", d088Field: "Lumithread Field", d088Lymph: "Lymph Sliver",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d088PT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	gp, gt := effectstest.EffectivePTOf(t, g, id)
	if gp != p || gt != tough {
		t.Errorf("P/T = %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

func d088SetCost(g *game.Game, p *game.Player, id uuid.UUID, cost string) {
	g.WithWriteLock(func() {
		for i := range p.Hand.Cards {
			if p.Hand.Cards[i].InstanceID == id {
				p.Hand.Cards[i].ManaCost = cost
			}
		}
	})
}

// --- Imperial Mask ---

func TestD088ImperialMaskGivesItsControllerHexproofAndEntersQuietlyWithoutTeammates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(opp, "W", 5)
	id := effectstest.HandCardForTest(opp, "Imperial Mask", "Enchantment", d088Mask)
	d088SetCost(g, opp, id, "{4}{W}")
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOfCard(g, id) != game.ZoneBattlefield {
		t.Fatalf("the Mask is in %q", effectstest.ZoneOfCard(g, id))
	}
	count := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Imperial Mask" {
				count++
			}
		}
	})
	if count != 1 {
		t.Errorf("%d Imperial Masks on the battlefield, want 1 (no teammates)", count)
	}
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 0 })
	effectstest.FillPoolColored(me, "R", 1)
	bolt := effectstest.HandCardForTest(me, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle)
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err == nil {
		t.Error("an opponent targeted the player with hexproof")
	}
}

// --- Jhoira of the Ghitu ---

func TestD088JhoiraExilesANonlandCardWithFourTimeCountersAndSuspend(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	jhoira := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Jhoira of the Ghitu", OracleID: d088Jhoira, TypeLine: "Legendary Creature — Human Wizard", Power: 2, Toughness: 2})
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	land := effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	bear := effectstest.RfdHandCard(me, "Bear", "Creature — Bear", "{1}{G}", "", 2, 2)
	if err := effectstest.RavB2Activate(t, g, me.ID, jhoira, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{land}}, "C", "C"); err == nil {
		t.Fatal("a land card was exiled to the cost")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, jhoira, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{bear}}, "C", "C")
	if got := effectstest.ZoneOfCard(g, bear); got != game.ZoneExile {
		t.Fatalf("the Bear is in %q, want exile", got)
	}
	if got := effectstest.CounterCountInExile(g, bear, game.CounterTime); got != 4 {
		t.Errorf("the exiled Bear has %d time counters, want 4", got)
	}
	c, _ := g.LookupCardForEffect(bear)
	if !game.CardHasSuspend(c) {
		t.Error("the exiled Bear did not gain suspend")
	}
}

// --- Judge Unworthy ---

func TestD088JudgeUnworthyDamagesByTheRevealedCardsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 5; i++ {
		effectstest.PushLibraryTopForTest(me, "Filler")
	}
	effectstest.PushLibraryCard(me, game.Card{Name: "Big", TypeLine: "Creature — Ox", ManaCost: "{3}{G}", Power: 4, Toughness: 4})
	ox := effectstest.B12Creature(g, opp.ID, "Ox", "Creature — Ox", 2, 6)
	attacker := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 6)
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.FillPoolColored(me, "W", 2)
	id := effectstest.HandCardForTest(me, "Judge Unworthy", "Instant", d088Judge)
	d088SetCost(g, me, id, "{1}{W}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(ox)}); err == nil {
		t.Fatal("a creature that is not attacking or blocking was a legal target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(attacker)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryKeepAll(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, attacker); got != 4 {
		t.Errorf("the attacker has %d damage, want 4 (the revealed card's mana value)", got)
	}
}

// --- Korlash, Heir to Blackblade ---

func TestD088KorlashCountsSwampsAndRegenerates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	k := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Korlash, Heir to Blackblade", OracleID: d088Korlash, TypeLine: "Legendary Creature — Zombie Warrior", Power: 0, Toughness: 0})
	for i := 0; i < 3; i++ {
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	}
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.ApaPush(g, g.Seats[1].ID, g.Seats[1].ID, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	d088PT(t, g, k, 3, 3)
	effectstest.RavB2MustActivate(t, g, me.ID, k, 0, game.ActivateAbilityParams{}, "C", "B")
}

func TestD088KorlashGrandeurFetchesTwoTappedSwamps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	k := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Korlash, Heir to Blackblade", OracleID: d088Korlash, TypeLine: "Legendary Creature — Zombie Warrior"})
	s1 := effectstest.PushLibraryCard(me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	s2 := effectstest.PushLibraryCard(me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	s3 := effectstest.PushLibraryCard(me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	other := effectstest.HandCardForTest(me, "Korlash, Heir to Blackblade", "Legendary Creature — Zombie Warrior", d088Korlash)
	effectstest.RavB2MustActivate(t, g, me.ID, k, 1, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{other}})
	effectstest.AnswerSearchByID(t, g, me.ID, s1, s2)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{s1, s2} {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok || !c.Tapped {
			t.Errorf("a fetched Swamp is not on the battlefield tapped: %+v %v", c, ok)
		}
	}
	if _, ok := effectstest.BattlefieldCard(g, s3); ok {
		t.Error("a third Swamp arrived")
	}
}

// --- Linessa, Zephyr Mage ---

func TestD088LinessaBouncesACreatureWithManaValueX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	l := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Linessa, Zephyr Mage", OracleID: d088Linessa, TypeLine: "Legendary Creature — Human Wizard", Power: 3, Toughness: 3})
	three := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Three", TypeLine: "Creature — Ox", ManaCost: "{2}{G}", Power: 3, Toughness: 3})
	two := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Two", TypeLine: "Creature — Ox", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	if err := effectstest.RavB2Activate(t, g, me.ID, l, 0, game.ActivateAbilityParams{XValue: 3, Targets: effectstest.CardRefs(two)}, "C", "C", "C", "U", "U"); err == nil {
		t.Fatal("a mana value 2 creature was a legal target for X = 3")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, l, 0, game.ActivateAbilityParams{XValue: 3, Targets: effectstest.CardRefs(three)}, "C", "C", "C", "U", "U")
	if effectstest.ZoneOfCard(g, three) != game.ZoneHand {
		t.Errorf("the target is in %q, want its owner's hand", effectstest.ZoneOfCard(g, three))
	}
}

func TestD088LinessaGrandeurReturnsACreatureAnArtifactAnEnchantmentAndALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	l := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Linessa, Zephyr Mage", OracleID: d088Linessa, TypeLine: "Legendary Creature — Human Wizard", Power: 3, Toughness: 3})
	// The opponent controls an artifact creature (which can answer the creature pick), a plain artifact,
	// an enchantment, two lands and a spare creature.
	creature := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Golem", TypeLine: "Artifact Creature — Golem", Power: 2, Toughness: 2})
	artifact := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	ench := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Ward", TypeLine: "Enchantment"})
	land := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	keptLand := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	other := effectstest.HandCardForTest(me, "Linessa, Zephyr Mage", "Legendary Creature — Human Wizard", d088Linessa)
	effectstest.RavB2MustActivate(t, g, me.ID, l, 1, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{other}, Targets: effectstest.PlayerRefs(opp.ID)})
	for _, pick := range []uuid.UUID{creature, artifact, ench, land} {
		p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, opp.ID)
		if p == nil {
			t.Fatalf("no pick prompt before choosing %v", pick)
		}
		effectstest.AnswerChooseCards(t, g, opp.ID, pick)
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, id := range []uuid.UUID{creature, artifact, ench, land} {
		if got := effectstest.ZoneOfCard(g, id); got != game.ZoneHand {
			t.Errorf("%v is in %q, want its owner's hand", id, got)
		}
	}
	if got := effectstest.ZoneOfCard(g, keptLand); got != game.ZoneBattlefield {
		t.Errorf("the other land is in %q, want the battlefield", got)
	}
}

// --- Llanowar Mentor ---

func TestD088LlanowarMentorMakesLlanowarElvesThatTapForG(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mentor := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Llanowar Mentor", OracleID: d088Mentor, TypeLine: "Creature — Elf Spellshaper", Power: 1, Toughness: 1})
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	fodder := effectstest.HandSpell(me, "Fodder", "Sorcery", "{1}")
	effectstest.RavB2MustActivate(t, g, me.ID, mentor, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{fodder}}, "G")
	var elf uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.IsToken() && c.Name == "Llanowar Elves" {
				elf = c.InstanceID
			}
		}
	})
	if elf == uuid.Nil {
		t.Fatal("no Llanowar Elves token")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, elf).SummonedThisTurn = false })
	before := effectstest.PoolSize(g, me.ID)
	if err := g.ActivateManaAbility(me.ID, elf, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the token for mana: %v", err)
	}
	if effectstest.PoolSize(g, me.ID)-before != 1 {
		t.Error("the Llanowar Elves token did not make one mana")
	}
}

// --- Lost Auramancers ---

func d088AuramancerTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "W", 4)
	id := effectstest.HandCardForTest(me, "Lost Auramancers", "Creature — Human Wizard", d088Auramancer)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost, me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = "{2}{W}{W}", 3, 3
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, game.CounterTime); got != 3 {
		t.Fatalf("the Auramancers have %d time counters, want 3", got)
	}
	return g, me, id
}

func TestD088LostAuramancersVanishingFetchesAnEnchantment(t *testing.T) {
	g, me, id := d088AuramancerTable(t)
	seat := g.Turn.ActiveSeat
	var ench uuid.UUID
	for i := 0; i < 3; i++ {
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		effectstest.AdvanceToUpkeepOf(t, g, seat)
		if i == 2 {
			ench = effectstest.PushLibraryCard(me, game.Card{Name: "Ward", TypeLine: "Enchantment"})
		}
		effectstest.AlaB1Settle(t, g)
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Auramancers survived vanishing")
	}
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceTriggerPrompt, me.ID); p != nil {
		if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
			t.Fatalf("ResolveTriggerPrompt: %v", err)
		}
	} else {
		effectstest.PassPriorityAroundTable(t, g)
		if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceTriggerPrompt, me.ID); p != nil {
			if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
		}
	}
	effectstest.AnswerSearchByID(t, g, me.ID, ench)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, ench); !ok {
		t.Error("the enchantment card was not put onto the battlefield")
	}
}

func TestD088LostAuramancersKilledWithCountersFetchesNothing(t *testing.T) {
	g, me, id := d088AuramancerTable(t)
	ench := effectstest.PushLibraryCard(me, game.Card{Name: "Ward", TypeLine: "Enchantment"})
	// Killed with its three counters still on it: the intervening "if" fails.
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(id); err != nil {
			t.Errorf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) != nil || effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceTriggerPrompt, me.ID) != nil {
		t.Error("the dies trigger fired for a creature that still had time counters")
	}
	if _, ok := effectstest.BattlefieldCard(g, ench); ok {
		t.Error("an enchantment arrived without the trigger")
	}
}

// --- Lost Hours ---

func TestD088LostHoursPutsTheChosenNonlandCardThirdFromTheTop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	land := effectstest.HandCardForTest(opp, "Forest", "Basic Land — Forest", "")
	spell := effectstest.HandSpell(opp, "Bolt", "Instant", "{R}")
	for i := 0; i < 3; i++ {
		effectstest.PushLibraryTopForTest(opp, "Filler")
	}
	effectstest.FillPoolColored(me, "B", 2)
	id := effectstest.HandCardForTest(me, "Lost Hours", "Sorcery", d088LostHours)
	d088SetCost(g, me, id, "{1}{B}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if len(pick.DiscardOptions) != 1 || pick.DiscardOptions[0] != spell {
		t.Fatalf("offered %v, want only the nonland card %v", pick.DiscardOptions, spell)
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{spell}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, spell); got != game.ZoneLibrary {
		t.Fatalf("the chosen card is in %q, want the library", got)
	}
	if got := effectstest.ZoneOfCard(g, land); got != game.ZoneHand {
		t.Errorf("the land is in %q, want the hand", got)
	}
	n := opp.Library.Size()
	if n < 3 || opp.Library.Cards[n-3].InstanceID != spell {
		t.Errorf("the card is not third from the top of the library")
	}
}

// --- Lumithread Field ---

func TestD088LumithreadFieldGivesYourCreaturesPlusZeroPlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Lumithread Field", OracleID: d088Field, TypeLine: "Enchantment"})
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ox", "Creature — Ox", 3, 3)
	d088PT(t, g, mine, 2, 3)
	d088PT(t, g, theirs, 3, 3)
}

func TestD088LumithreadFieldMorphsAsAFaceDownTwoByTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	id := effectstest.RfdHandCard(me, "Lumithread Field", "Enchantment", "{1}{W}", d088Field, 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok || !c.FaceDown {
		t.Fatal("the face-down Field is not on the battlefield")
	}
	d088PT(t, g, id, 2, 2)
	effectstest.FloatMana(t, g, me, "{C}{W}")
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if c, _ := effectstest.BattlefieldCard(g, id); c.FaceDown {
		t.Error("the Field is still face down")
	}
}

// --- Lymph Sliver ---

func TestD088LymphSliverGivesEverySliverAbsorbOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Lymph Sliver", OracleID: d088Lymph, TypeLine: "Creature — Sliver", Power: 3, Toughness: 3})
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Other Sliver", TypeLine: "Creature — Sliver", Power: 2, Toughness: 4})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 4)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(theirs))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, theirs); got != 2 {
		t.Errorf("the opposing Sliver took %d from a Bolt, want 2 (absorb 1)", got)
	}
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, bear); got != 3 {
		t.Errorf("the Bear took %d from a Bolt, want 3", got)
	}
}
