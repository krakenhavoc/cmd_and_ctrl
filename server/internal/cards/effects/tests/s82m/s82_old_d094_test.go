package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d094_test.go — S82 OLD gap batch d094 (#5596, Time Spiral): each
// card played from its real catalog entry.

const (
	oldD094Kestrel    = "4771f50c-0844-4d3a-90ea-406d65ebccfa"
	oldD094Curse      = "cafede0d-aa14-4266-b619-321ac756262d"
	oldD094Healer     = "91770dc7-3de3-458f-a240-6540455fe05f"
	oldD094Thallid    = "3a2a6904-219a-4d16-b11a-1e0e2826814e"
	oldD094Dementia   = "d09b57c5-255b-41a5-959b-90d0fdc9752c"
	oldD094Detainment = "b46526af-6b88-42c4-b317-4b499f151ff0"
	oldD094Whelk      = "8ce7f05c-6352-49e8-95b3-8ab87106b75e"
	oldD094Stalker    = "6e67551b-1f6e-4ef4-9baf-520607b8cb61"
)

func TestOldD094EveryCardIsRegisteredFull(t *testing.T) {
	for name, id := range map[string]string{
		"Cloudchaser Kestrel": oldD094Kestrel, "Curse of the Cabal": oldD094Curse,
		"D'Avenant Healer": oldD094Healer, "Deathspore Thallid": oldD094Thallid,
		"Dementia Sliver": oldD094Dementia, "Detainment Spell": oldD094Detainment,
		"Draining Whelk": oldD094Whelk, "Dream Stalker": oldD094Stalker,
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD094PrintedKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, typeLine, oracle string
		keywords               []string
	}{
		{"Cloudchaser Kestrel", "Creature — Bird", oldD094Kestrel, []string{"flying"}},
		{"Draining Whelk", "Creature — Illusion", oldD094Whelk, []string{"flash", "flying"}},
	} {
		id := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
		for _, kw := range tc.keywords {
			if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				t.Errorf("%s does not have %q", tc.name, kw)
			}
		}
	}
}

func TestOldD094KestrelDestroysAnEnchantmentWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ench := effectstest.PushCatalogPermanent(g, opp.ID, "Their Aura", "Enchantment", "", false)
	rock := effectstest.PushCatalogPermanent(g, opp.ID, "Their Rock", "Artifact", "", false)
	kestrel := effectstest.CastHoldCreature(t, g, "Cloudchaser Kestrel", "Creature — Bird", oldD094Kestrel, 2, 2)
	effectstest.B04WaitForPick(t, g, me.ID)
	if p := effectstest.LatestPickTarget(g, me.ID); effectstest.HasID(p.PickTargetCards, rock) {
		t.Fatal("an artifact is a legal target")
	}
	effectstest.PickCard(t, g, me.ID, ench)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ench) {
		t.Error("the enchantment survived the enters trigger")
	}
	if !g.Battlefield.Contains(rock) || !g.Battlefield.Contains(kestrel) {
		t.Error("the artifact was destroyed or the Kestrel did not enter")
	}
}

func TestOldD094KestrelMakesATargetPermanentWhite(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	kestrel := effectstest.PushCatalogPermanent(g, me.ID, "Cloudchaser Kestrel", "Creature — Bird", oldD094Kestrel, false)
	red := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Red Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"R", "G"}})
	effectstest.ApaMana(me, "W")
	effectstest.ApaActivate(t, g, me, kestrel, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(red)})
	var colors []string
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == red {
				colors = g.Battlefield.Cards[i].Effective().Colors
			}
		}
	})
	if len(colors) != 1 || colors[0] != "W" {
		t.Errorf("colors = %v, want only white", colors)
	}
}

func TestOldD094HealerPingsAnAttackerOrBlockerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	healer := effectstest.B12Push(g, opp.ID, "D'Avenant Healer", "Creature — Human Cleric Archer", oldD094Healer, 1, 2)
	attacker := effectstest.B12Creature(g, me.ID, "My Elf", "Creature — Elf", 1, 1)
	idle := effectstest.B12Creature(g, me.ID, "My Idler", "Creature — Elf", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, healer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(idle)}); err == nil {
		t.Error("a creature that is neither attacking nor blocking was targeted")
	}
	effectstest.B16Activate(t, g, opp.ID, healer, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(attacker)})
	if g.Battlefield.Contains(attacker) {
		t.Error("the attacking 1/1 survived")
	}
}

func TestOldD094HealerPreventsTheNextDamageToATarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	healer := effectstest.PushCatalogPermanent(g, me.ID, "D'Avenant Healer", "Creature — Human Cleric Archer", oldD094Healer, false)
	effectstest.ApaActivate(t, g, me, healer, 1, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}})
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(opp.ID, me.ID, 3); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if me.Life != life-2 {
		t.Errorf("life %d -> %d, want 1 of the 3 damage prevented", life, me.Life)
	}
}

func TestOldD094DeathsporeThallidSacrificesASaprolingForMinusOneMinusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	thallid := effectstest.PushCatalogPermanent(g, me.ID, "Deathspore Thallid", "Creature — Zombie Fungus", oldD094Thallid, false)
	sap := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Saproling", TypeLine: "Creature — Saproling", Power: 1, Toughness: 1})
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 3, 3)
	// Ability 0 is the Saproling row, so index 1 is the sacrifice.
	effectstest.P7Activate(t, g, me, thallid, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear), SacrificeIDs: []uuid.UUID{sap}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(sap) {
		t.Error("the Saproling was not sacrificed")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 2 || tough != 2 {
		t.Errorf("the target is %d/%d, want 2/2", p, tough)
	}
}

func TestOldD094DementiaSliverDiscardsOnAMatchOnly(t *testing.T) {
	for _, match := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		opp.Hand.Cards = nil
		card := effectstest.PushCatalogHandCard(opp, "Lone Card", "Sorcery", "")
		sliver := effectstest.B12Push(g, me.ID, "Dementia Sliver", "Creature — Sliver", oldD094Dementia, 3, 3)
		effectstest.AdvanceToMain(t, g)
		idx, ref := effectstest.GrantedActivatedIndex(t, g, sliver)
		if idx < 0 {
			t.Fatal("Dementia Sliver has no granted ability")
		}
		effectstest.B16Activate(t, g, me.ID, sliver, idx, game.ActivateAbilityParams{Ref: ref, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
		effectstest.PassPriorityAroundTable(t, g)
		var prompt *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == me.ID {
				prompt = c
			}
		}
		if prompt == nil {
			t.Fatal("no card name prompt")
		}
		name := "Other Card"
		if match {
			name = "Lone Card"
		}
		if err := g.ResolveCardNameChoice(prompt.ID, me.ID, name); err != nil {
			t.Fatalf("name: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if discarded := opp.Graveyard.Contains(card); discarded != match {
			t.Errorf("match=%v: discarded = %v", match, discarded)
		}
	}
}

func TestOldD094DementiaSliverGrantsEverySliverTheAbilityOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Dementia Sliver", "Creature — Sliver", oldD094Dementia, 3, 3)
	theirs := effectstest.B12Push(g, opp.ID, "Their Sliver", "Creature — Sliver", "", 1, 1)
	effectstest.AdvanceToMain(t, g)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, theirs)
	if idx < 0 {
		t.Fatal("an opposing Sliver has no granted ability")
	}
	if err := g.ActivateCatalogAbility(opp.ID, theirs, idx, game.ActivateAbilityParams{Strict: true, Ref: ref, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}}); err == nil {
		t.Error("the ability was activated on another player's turn")
	}
}

func TestOldD094DetainmentSpellStopsActivationsAndMoves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	healer := effectstest.B12Push(g, me.ID, "D'Avenant Healer", "Creature — Human Cleric Archer", oldD094Healer, 1, 2)
	other := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.AuraCast(t, g, "Detainment Spell", oldD094Detainment, healer)
	effectstest.AdvanceToMain(t, g)
	effectstest.UntapForTest(g, healer)
	if err := g.ActivateCatalogAbility(me.ID, healer, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}}); err == nil {
		t.Error("the enchanted creature activated an ability")
	}
	effectstest.ApaMana(me, "W", "C")
	effectstest.ApaActivate(t, g, me, aura, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(other)})
	var host uuid.UUID
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == aura {
				host = g.Battlefield.Cards[i].AttachedTo.ID
			}
		}
	})
	if host != other {
		t.Errorf("the Aura is attached to %v, want the Bear", host)
	}
}

func TestOldD094DrainingWhelkCountersASpellAndGrowsByItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	victim := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: victim, Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{3}", Owner: me.ID, Controller: me.ID, Power: 2, Toughness: 2})
	})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, victim, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	whelk := effectstest.CastFromSeat(t, g, them, "Draining Whelk", "Creature — Illusion", oldD094Whelk, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetIfOpen(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.BattlefieldHas(g, whelk) {
		t.Fatal("Draining Whelk is not on the battlefield")
	}
	if effectstest.BattlefieldHas(g, victim) || !me.Graveyard.Contains(victim) {
		t.Error("the targeted spell was not countered into its owner's graveyard")
	}
	if got := effectstest.ApbCounters(g, whelk, game.CounterPlusOne); got != 3 {
		t.Errorf("the Whelk has %d +1/+1 counters, want 3", got)
	}
}

func TestOldD094DreamStalkerReturnsAPermanentYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	stalker := effectstest.CastHoldCreature(t, g, "Dream Stalker", "Creature — Illusion", oldD094Stalker, 1, 5)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if p == nil {
		t.Fatal("no return was asked")
	}
	if err := g.ResolveOwnPermanents(p.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	if !me.Hand.Contains(bear) || !g.Battlefield.Contains(stalker) {
		t.Error("the Bear did not return, or the Stalker is missing")
	}
}

func TestOldD094CurseOfTheCabalSuspendsForTwoTurns(t *testing.T) {
	effectstest.S40SuspendAction(t, oldD094Curse, 2, "{2}{B}{B}")
}

func TestOldD094CurseOfTheCabalMakesTheTargetSacrificeHalf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	var perms []uuid.UUID
	for i := 0; i < 5; i++ {
		perms = append(perms, effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact"))
	}
	owed := len(effects.PermanentsControlledByMatching(g, opp.ID, nil)) / 2
	if owed < 2 {
		t.Fatalf("owed = %d", owed)
	}
	effectstest.CastCatalogSpell(t, g, "Curse of the Cabal", "Sorcery", oldD094Curse, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, opp.ID, perms[:owed]...)
	effectstest.PassPriorityAroundTable(t, g)
	gone := 0
	for _, id := range perms {
		if !g.Battlefield.Contains(id) {
			gone++
		}
	}
	if gone != owed {
		t.Errorf("%d of the rocks were sacrificed, want %d", gone, owed)
	}
}

func TestOldD094CurseOfTheCabalUpkeepAsksThePlayerToSacrificeForCounters(t *testing.T) {
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		id := effectstest.HandCardForTest(me, "Curse of the Cabal", "Sorcery", oldD094Curse)
		effectstest.FloatMana(t, g, me, "{C}{C}{B}{B}")
		if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
			t.Fatalf("suspend: %v", err)
		}
		rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		prompt := effectstest.PendingOfKind(g, game.PendingChoicePayUnless)
		if prompt == nil {
			t.Fatal("no pay-unless prompt")
		}
		var picks []uuid.UUID
		if pay {
			picks = []uuid.UUID{rock}
		}
		if err := g.ResolvePayUnlessWithCards(prompt.ID, opp.ID, pay, picks); err != nil {
			t.Fatalf("ResolvePayUnlessWithCards: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		want := 2
		if pay {
			want = 4
		}
		if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != want {
			t.Errorf("pay=%v: %d time counters, want %d", pay, got, want)
		}
		if pay == g.Battlefield.Contains(rock) {
			t.Errorf("pay=%v: the rock is on the battlefield = %v", pay, g.Battlefield.Contains(rock))
		}
	}
}
