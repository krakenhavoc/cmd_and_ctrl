package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f034_test.go — gap7 batch f034 (#6479): conjure cards.

const (
	f034Supplier   = "68e97db4-42ff-4972-9286-0ecc28d9e9de"
	f034Sludge     = "6c95edf1-4afe-4573-909b-b6154e66b985"
	f034Squadron   = "82841366-dd4d-4c35-a6cd-35c7ba1b4461"
	f034Thopterist = "a178d2de-3f1b-4e98-b657-003dff6a9171"
	f034Furgul     = "bf9355a8-6700-4e9a-bb32-593ca7036dd4"
	f034Polarizer  = "8418af3b-61fe-43c1-8aae-1107224b6bde"
	f034Falcon     = "da42a37f-a930-4139-8dc2-2516308b1cad"
	f034Pilot      = "1d5f2d48-621f-4104-90b6-41bf31606265"
	f034Kami       = "ce2e564d-8b5f-48a0-ae71-777c066de244"
	f034Saboteur   = "4426edf7-5fbb-41a2-83b9-80bf9f04651b"
)

func f034Conjured(z *game.Zone, name string) int {
	n := 0
	if z == nil {
		return 0
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			n++
		}
	}
	return n
}

func f034OnBattlefield(g *game.Game, controller uuid.UUID, name string, conjured bool) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name && c.Controller == controller && (!conjured || c.Conjured) {
			out = append(out, c)
		}
	}
	return out
}

func TestF034CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f034Supplier: "Expedition Supplier", f034Sludge: "Predatory Sludge", f034Squadron: "Suntail Squadron",
		f034Thopterist: "Emporium Thopterist", f034Furgul: "Furgul, Quag Nurturer", f034Polarizer: "Izzet Polarizer",
		f034Falcon: "Spotlight Falcon", f034Pilot: "Dragonfly Pilot", f034Kami: "Kami of Bamboo Groves",
		f034Saboteur: "Swarm Saboteur",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec)
		}
	}
}

func TestF034ExpeditionSupplierTriggersOnceAWeekAndOnlyForHumansAndWarriors(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Expedition Supplier", "Creature — Human Warrior", f034Supplier)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f034OnBattlefield(g, me.ID, "Utility Knife", true)); n != 1 {
		t.Fatalf("its own entry conjured %d Utility Knives, want 1", n)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Another Human", "Creature — Human Wizard", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f034OnBattlefield(g, me.ID, "Utility Knife", true)); n != 1 {
		t.Errorf("a second entry the same turn made %d Knives, want still 1", n)
	}
}

func TestF034ExpeditionSupplierIgnoresOtherTypes(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Expedition Supplier", "Creature — Human Warrior", f034Supplier, false)
	effectstest.EnterFromHand(t, g, me.ID, "A Bird", "Creature — Bird", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f034OnBattlefield(g, me.ID, "Utility Knife", true)); n != 0 {
		t.Fatalf("a Bird conjured %d Knives, want 0", n)
	}
	effectstest.EnterFromHand(t, g, me.ID, "A Warrior", "Creature — Orc Warrior", "")
	effectstest.EnterFromHand(t, g, me.ID, "A Human", "Creature — Human", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f034OnBattlefield(g, me.ID, "Utility Knife", true)); n < 1 {
		t.Errorf("a Warrior and a Human entering conjured %d Knives, want at least 1", n)
	}
}

func TestF034PredatorySludgeWatchesTheChosenPermanent(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	chosen := effectstest.PushVanillaCreature(g, opp.ID, "Chosen Bear", 2, 2)
	other := effectstest.PushVanillaCreature(g, opp.ID, "Other Bear", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Predatory Sludge", "Creature — Ooze", f034Sludge)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if c == nil {
		t.Fatal("no choice prompt as it entered")
	}
	if c.ChooseMin != 1 {
		t.Errorf("the choice's floor is %d, want 1: it is not optional", c.ChooseMin)
	}
	if effectstest.HasID(c.ChooseCards, me.ID) {
		t.Error("offered something it should not")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, chosen)
	effectstest.KillCreature(t, g, opp.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if f034Conjured(me.Hand, "Predatory Sludge") != 0 {
		t.Fatal("an unchosen permanent dying conjured a Sludge")
	}
	effectstest.KillCreature(t, g, opp.ID, chosen)
	effectstest.PassPriorityAroundTable(t, g)
	if f034Conjured(me.Hand, "Predatory Sludge") != 1 {
		t.Errorf("%d conjured Sludges after the chosen permanent died, want 1", f034Conjured(me.Hand, "Predatory Sludge"))
	}
}

func TestF034PredatorySludgeIgnoresAnExiledChosenPermanent(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	chosen := effectstest.PushVanillaCreature(g, opp.ID, "Chosen Bear", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Predatory Sludge", "Creature — Ooze", f034Sludge)
	effectstest.AnswerChooseCards(t, g, me.ID, chosen)
	effectstest.ExileCreature(t, g, chosen)
	effectstest.PassPriorityAroundTable(t, g)
	if f034Conjured(me.Hand, "Predatory Sludge") != 0 {
		t.Error("an exile is not a graveyard, yet a Sludge was conjured")
	}
}

func TestF034SuntailSquadronRepeatsUntilSevenCardsInHand(t *testing.T) {
	for start, want := range map[int]int{2: 5, 6: 1, 7: 1, 9: 1} {
		g, me, _ := effectstest.EoTable(t)
		for i := 0; i < start; i++ {
			me.Hand.PushTop(game.NewCard("Filler", me.ID))
		}
		effectstest.CastCatalogSpell(t, g, "Suntail Squadron", "Instant", f034Squadron, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if got := f034Conjured(me.Hand, "Suntail Hawk"); got != want {
			t.Errorf("hand of %d: %d Suntail Hawks conjured, want %d", start, got, want)
		}
	}
}

func TestF034EmporiumThopteristPumpsThoptersAndConjuresAnOrnithopter(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Emporium Thopterist", "Creature — Vedalken Artificer", f034Thopterist, false)
	thopter := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Thopter", TypeLine: "Artifact Creature — Thopter", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Thopter", TypeLine: "Artifact Creature — Thopter", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	if got := effectstest.EffectivePower(t, g, thopter); got != 3 {
		t.Errorf("my Thopter has power %d, want 3", got)
	}
	if got := effectstest.EffectivePower(t, g, theirs); got != 1 {
		t.Errorf("their Thopter has power %d, want 1", got)
	}
	if got := effectstest.EffectivePower(t, g, bear); got != 2 {
		t.Errorf("a Bear has power %d, want 2", got)
	}
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	if f034Conjured(me.Hand, "Ornithopter") != 1 {
		t.Errorf("%d conjured Ornithopters, want 1", f034Conjured(me.Hand, "Ornithopter"))
	}
}

func TestF034FurgulConjuresALeechThenGrowsIt(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Furgul, Quag Nurturer", "Legendary Creature — Elf Shaman", f034Furgul, false)
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	leeches := f034OnBattlefield(g, me.ID, "Slimy Dualleech", true)
	if len(leeches) != 1 {
		t.Fatalf("%d conjured Dualleeches, want 1", len(leeches))
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	for i := 0; i < 600 && !(g.Turn.Step == game.StepEnd && g.Turn.ActiveSeat == seat); i++ {
		// The Dualleech's own beginning-of-combat trigger wants a target.
		effectstest.AnswerPickTargetIfOpen(t, g, leeches[0].InstanceID)
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f034OnBattlefield(g, me.ID, "Slimy Dualleech", true)); n != 1 {
		t.Errorf("%d Dualleeches after the second end step, want still 1", n)
	}
	if got := effectstest.CountersOn(g, leeches[0].InstanceID, game.CounterPlusOne); got != 1 {
		t.Errorf("the Leech has %d +1/+1 counters, want 1", got)
	}
}

func TestF034FurgulSacrificeAddsGreenEqualToPower(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	furgul := effectstest.PushCatalogPermanent(g, me.ID, "Furgul, Quag Nurturer", "Legendary Creature — Elf Shaman", f034Furgul, false)
	big := effectstest.PushVanillaCreature(g, me.ID, "Big Bear", 4, 4)
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	effectstest.ActivateManaFor(t, g, me.ID, furgul, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{big}})
	if g.Battlefield.Contains(big) {
		t.Error("the creature was not sacrificed")
	}
	if got := me.ManaPool.CountColor("G"); got != 4 {
		t.Errorf("%d green mana, want 4", got)
	}
}

func TestF034IzzetPolarizerConjuresTheChosenCard(t *testing.T) {
	for idx, want := range []string{"Ionize", "Electrolyze"} {
		g, me, _ := effectstest.EoTable(t)
		id := effectstest.PushCatalogPermanent(g, me.ID, "Izzet Polarizer", "Creature — Lizard Wizard", f034Polarizer, false)
		effectstest.KillCreature(t, g, me.ID, id)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, me.ID)
		if c == nil {
			t.Fatalf("no option prompt: %+v", g.PendingChoices)
		}
		if err := g.ResolveOptionPick(c.ID, me.ID, idx); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		other := []string{"Ionize", "Electrolyze"}[1-idx]
		if f034Conjured(me.Hand, want) != 1 || f034Conjured(me.Hand, other) != 0 {
			t.Errorf("chose %s: %d of it and %d of the other conjured, want 1 and 0", want, f034Conjured(me.Hand, want), f034Conjured(me.Hand, other))
		}
	}
}

func TestF034SpotlightFalconConjuresItselfOnlyWithEvidence(t *testing.T) {
	for _, collected := range []bool{false, true} {
		g, me, _ := effectstest.EoTable(t)
		params := game.CastSpellParams{}
		if collected {
			params = game.CastSpellParams{OptionalCosts: []int{0}, ExileIDs: effectstest.MkmCEEvidence(me, "{3}", "{2}")}
		}
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Spotlight Falcon", TypeLine: "Artifact Creature — Bird", OracleID: f034Falcon, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Fatalf("collected=%v: cast: %v", collected, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		want := 0
		if collected {
			want = 1
		}
		if got := f034Conjured(me.Hand, "Spotlight Falcon"); got != want {
			t.Errorf("collected=%v: %d conjured Falcons, want %d", collected, got, want)
		}
	}
}

func TestF034DragonflyPilotConjuresASuitAndCrewsAsThoughTwoGreater(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := effectstest.EnterFromHand(t, g, me.ID, "Dragonfly Pilot", "Creature — Fox Pilot", f034Pilot)
	effectstest.PassPriorityAroundTable(t, g)
	if f034Conjured(me.Hand, "Dragonfly Suit") != 1 {
		t.Errorf("%d conjured Dragonfly Suits, want 1", f034Conjured(me.Hand, "Dragonfly Suit"))
	}
	power := effectstest.EffectivePower(t, g, id)
	if got := effectstest.CountedPowerOf(t, g, id, game.CostPowerCrew); got != power+2 {
		t.Errorf("counts %d for crew, want its power %d plus 2", got, power)
	}
}

func TestF034KamiOfBambooGroves(t *testing.T) {
	t.Run("enter puts a land from hand tapped", func(t *testing.T) {
		g, me, _ := effectstest.EoTable(t)
		land := effectstest.EoHand(me, "Hand Forest", "Basic Land — Forest")
		effectstest.EnterFromHand(t, g, me.ID, "Kami of Bamboo Groves", "Enchantment Creature — Spirit", f034Kami)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerChooseCards(t, g, me.ID, land)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(land) {
			t.Fatal("the land did not enter")
		}
		if !effectstest.IsTapped(g, land) {
			t.Error("the land entered untapped")
		}
	})
	t.Run("channel conjures two Forests", func(t *testing.T) {
		g, me, _ := effectstest.EoTable(t)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Kami of Bamboo Groves", TypeLine: "Enchantment Creature — Spirit", OracleID: f034Kami, Owner: me.ID, Controller: me.ID})
		for _, c := range []string{"G", "G", "G"} {
			me.ManaPool.AddMana(game.ManaToken{Color: c})
		}
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("channel: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if me.Hand.Contains(id) || !me.Graveyard.Contains(id) {
			t.Error("the Kami was not discarded as the cost")
		}
		if got := f034Conjured(me.Hand, "Forest"); got != 2 {
			t.Errorf("%d conjured Forests, want 2", got)
		}
	})
}

func TestF034SwarmSaboteurConjuresAVirusBeetleOnCombatDamage(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Swarm Saboteur", "Creature — Human Ninja", f034Saboteur, false)
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if f034Conjured(me.Hand, "Virus Beetle") != 1 {
		t.Errorf("%d conjured Virus Beetles, want 1", f034Conjured(me.Hand, "Virus Beetle"))
	}
}
