package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f033_test.go — gap7 batch f033 (#6479): conjure cards.

const (
	f033Wingbane   = "ab96c929-f855-40c2-b726-11c4a0ffb59e"
	f033Germinator = "23bd515d-e03e-40c7-90fd-1d12ff412986"
	f033Navigator  = "488aa31f-c8fa-4f28-9412-7d31578d4533"
	f033Soloist    = "6292a42e-c4a3-4670-afcf-20df1c7767e4"
	f033Kraken     = "95019c17-996a-49c3-b7a7-5a1323e97135"
	f033Primordium = "ba399fe7-3597-49e2-a291-6051e52d27aa"
	f033Clique     = "ed4a531f-8402-4ee6-810e-f79724cf7dd7"
	f033Breaker    = "17dac131-8bf0-4851-bc98-15948e37276f"
	f033Arguel     = "d6d236c5-b537-4428-b438-7a60a251297b"
)

func f033Conjured(z *game.Zone, name string) int {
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

func TestF033WingbaneVantasaurConjuresTheChosenSpell(t *testing.T) {
	for mode, want := range []string{"Savage Stomp", "Naturalize"} {
		g, me, _ := effectstest.EoTable(t)
		effectstest.CastAndResolveCreature(t, g, "Wingbane Vantasaur", "Creature — Dinosaur", f033Wingbane)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
		if c == nil {
			t.Fatalf("no mode prompt: %+v", g.PendingChoices)
		}
		if err := g.ResolveModePick(c.ID, me.ID, []int{mode}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		other := []string{"Savage Stomp", "Naturalize"}[1-mode]
		if f033Conjured(me.Hand, want) != 1 || f033Conjured(me.Hand, other) != 0 {
			t.Errorf("mode %d: %d %s and %d %s conjured, want 1 and 0", mode, f033Conjured(me.Hand, want), want, f033Conjured(me.Hand, other), other)
		}
	}
}

func TestF033SelflessGerminatorExhaustConjuresOnce(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Selfless Germinator", "Creature — Treefolk Druid", f033Germinator, false)
	me.ManaPool.AddMana(game.ManaToken{Color: "G"})
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
	if f033Conjured(me.Hand, "Seed of Hope") != 1 {
		t.Fatalf("hand has %d conjured Seed of Hope, want 1", f033Conjured(me.Hand, "Seed of Hope"))
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "G"})
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("a second exhaust activation was allowed")
	}
}

func TestF033LandloreNavigatorMapAndMagpie(t *testing.T) {
	t.Run("attack makes a Map", func(t *testing.T) {
		g, me, opp := effectstest.EoTable(t)
		id := effectstest.PushCatalogPermanent(g, me.ID, "Landlore Navigator", "Creature — Orc Pirate", f033Navigator, false)
		effectstest.DeclareAttack(t, g, opp.ID, id)
		effectstest.PassPriorityAroundTable(t, g)
		maps := 0
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Map" && c.Controller == me.ID {
				maps++
			}
		}
		if maps != 1 {
			t.Errorf("%d Map tokens, want 1", maps)
		}
	})
	enter := func(t *testing.T, n int) (*game.Game, *game.Player) {
		g, me, _ := effectstest.EoTable(t)
		effectstest.PushCatalogPermanent(g, me.ID, "Landlore Navigator", "Creature — Orc Pirate", f033Navigator, false)
		for i := 0; i < n; i++ {
			effectstest.EnterFromHand(t, g, me.ID, "Trinket", "Artifact", "")
		}
		effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		return g, me
	}
	count := func(g *game.Game, me *game.Player) int {
		n := 0
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Conjured && c.Name == "Thieving Magpie" && c.Owner == me.ID {
				n++
			}
		}
		return n
	}
	if g, me := enter(t, 2); count(g, me) != 1 {
		t.Errorf("two artifacts entered: %d conjured Magpies, want 1", count(g, me))
	}
	if g, me := enter(t, 1); count(g, me) != 0 {
		t.Errorf("one artifact entered: %d conjured Magpies, want 0", count(g, me))
	}
}

func TestF033SearingSoloistAddsOneToRedDamageAndConjuresAria(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Searing Soloist", "Creature — Orc Bard", f033Soloist)
	effectstest.PassPriorityAroundTable(t, g)
	aria := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Conjured && c.Name == "Aria of Flame" {
			aria++
		}
	}
	if aria != 1 {
		t.Fatalf("%d conjured Aria of Flame, want 1", aria)
	}
	red := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Red Guy", TypeLine: "Creature — Goblin", Colors: []string{"R"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	green := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Green Guy", TypeLine: "Creature — Elf", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	life := opp.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(red, opp.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	if opp.Life != life-3 {
		t.Errorf("red source: life %d, want %d", opp.Life, life-3)
	}
	life = opp.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(green, opp.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	if opp.Life != life-2 {
		t.Errorf("green source: life %d, want %d", opp.Life, life-2)
	}
	// An opponent's red source gets no bonus.
	oppRed := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Red", TypeLine: "Creature — Goblin", Colors: []string{"R"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	life = me.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(oppRed, me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	if me.Life != life-2 {
		t.Errorf("opponent's red source: life %d, want %d", me.Life, life-2)
	}
}

func TestF033ParadoxKraken(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Paradox Kraken", "Creature — Kraken", f033Kraken, false)
	effectstest.KillCreature(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if f033Conjured(me.Hand, "Kraken Hatchling") != 1 {
		t.Fatalf("%d conjured Kraken Hatchling in hand, want 1", f033Conjured(me.Hand, "Kraken Hatchling"))
	}
	if !me.Graveyard.Contains(id) {
		t.Fatal("the Kraken is not in the graveyard")
	}
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepPostcombatMain)
	// Library is bigger than the graveyard: refused.
	for me.Library.Size() < 5 {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "U"})
	me.ManaPool.AddMana(game.ManaToken{Color: "U"})
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("returned with fewer cards in the graveyard than the library")
	}
	for me.Graveyard.Size() <= me.Library.Size() {
		me.Graveyard.PushTop(game.NewCard("Old", me.ID))
	}
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
	if !g.Battlefield.Contains(id) {
		t.Error("the Kraken did not return to the battlefield")
	}
}

func TestF033PropagatorPrimordium(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := effectstest.EnterFromHand(t, g, me.ID, "Propagator Primordium", "Creature — Fungus", f033Primordium)
	effectstest.PassPriorityAroundTable(t, g)
	if f033Conjured(me.Graveyard, "Propagator Primordium") != 2 {
		t.Fatalf("%d conjured copies in the graveyard, want 2", f033Conjured(me.Graveyard, "Propagator Primordium"))
	}
	// Three spore counters, then return a Fungus.
	if err := g.AddCounter(id, "spore", 3); err != nil {
		t.Fatal(err)
	}
	var target uuid.UUID
	for _, c := range me.Graveyard.Cards {
		if c.Conjured {
			target = c.InstanceID
			break
		}
	}
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
	if !g.Battlefield.Contains(target) {
		t.Error("the Fungus card did not return")
	}
}

func TestF033BoisterousCliqueExilesAndConjuresForTheTarget(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	spell := effectstest.EoHand(opp, "Their Spell", "Sorcery")
	land := effectstest.EoHand(opp, "Their Land", "Basic Land — Forest")
	effectstest.CastAndResolveCreature(t, g, "Boisterous Clique", "Creature — Faerie Warlock", f033Clique)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.OpenVariant(t, g)
	if c.Chooser != me.ID {
		t.Fatalf("chooser %v, want the controller", c.Chooser)
	}
	if effectstest.HasID(c.DiscardOptions, land) || !effectstest.HasID(c.DiscardOptions, spell) {
		t.Errorf("the pick must offer the nonland card only: %v", c.DiscardOptions)
	}
	if err := g.ResolvePendingChoice(c.ID, me.ID, []uuid.UUID{spell}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(spell) {
		t.Error("the chosen card is still in their hand")
	}
	if f033Conjured(opp.Hand, "Mind Stone") != 1 || f033Conjured(me.Hand, "Mind Stone") != 0 {
		t.Errorf("Mind Stone conjured: target %d, controller %d; want 1 and 0", f033Conjured(opp.Hand, "Mind Stone"), f033Conjured(me.Hand, "Mind Stone"))
	}
}

func TestF033BoisterousCliqueDecliningConjuresNothing(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	spell := effectstest.EoHand(opp, "Their Spell", "Sorcery")
	effectstest.CastAndResolveCreature(t, g, "Boisterous Clique", "Creature — Faerie Warlock", f033Clique)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(c.ID, me.ID, nil); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(spell) || f033Conjured(opp.Hand, "Mind Stone") != 0 {
		t.Error("declining exiled a card or conjured a Mind Stone")
	}
}

func TestF033CalderaBreaker(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	for i := 0; i < 3; i++ {
		c := game.NewCard("Mountain", me.ID)
		c.TypeLine = "Basic Land — Mountain"
		me.Library.PushTop(c)
	}
	me.Library.PushTop(game.NewCard("Not a Mountain", me.ID))
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Victim", TypeLine: "Creature — Bear", Power: 2, Toughness: 3, Owner: opp.ID, Controller: opp.ID})
	libBefore := me.Library.Size()
	id := effectstest.EnterFromHand(t, g, me.ID, "Caldera Breaker", "Artifact Creature — Golem", f033Breaker)
	effectstest.PassPriorityAroundTable(t, g)
	// The reflexive trigger asks for its target as it goes on the stack.
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Library.Size() != libBefore-3 {
		t.Errorf("library %d, want %d: three Mountains exile", me.Library.Size(), libBefore-3)
	}
	if g.Battlefield.Contains(victim) {
		t.Error("three damage did not kill the 2/3")
	}
	effectstest.KillCreature(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	mountains := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == "Mountain" && c.Controller == me.ID {
			mountains++
		}
	}
	if mountains != 3 {
		t.Errorf("%d Mountains returned, want 3", mountains)
	}
	if got := f033Conjured(me.Library, "Volcanic Geyser"); got != 4 {
		t.Errorf("%d conjured Volcanic Geysers in the library, want 4", got)
	}
}

func TestF033CalderaBreakerWithNoMountainsAsksForNoTarget(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Victim", TypeLine: "Creature — Bear", Power: 2, Toughness: 3, Owner: opp.ID, Controller: opp.ID})
	effectstest.EnterFromHand(t, g, me.ID, "Caldera Breaker", "Artifact Creature — Golem", f033Breaker)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		t.Error("no card was exiled, yet a target was asked for")
	}
}

func TestF033CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f033Wingbane: "Wingbane Vantasaur", f033Germinator: "Selfless Germinator", f033Navigator: "Landlore Navigator",
		f033Soloist: "Searing Soloist", f033Kraken: "Paradox Kraken", f033Primordium: "Propagator Primordium",
		f033Clique: "Boisterous Clique", f033Breaker: "Caldera Breaker", f033Arguel: "High Marshal Arguel",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec)
		}
	}
}

func f033Named(g *game.Game, controller uuid.UUID, name string) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

func TestF033HighMarshalArguelConjuresABloodFastAndMayTransformIt(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g, me, _ := effectstest.EoTable(t)
		id := effectstest.PushCatalogPermanent(g, me.ID, "High Marshal Arguel", "Legendary Creature — Vampire Knight", f033Arguel, false)
		effectstest.KillCreature(t, g, me.ID, id)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		fast, temple := f033Named(g, me.ID, "Arguel's Blood Fast"), f033Named(g, me.ID, "Temple of Aclazotz")
		if yes && (len(fast) != 0 || len(temple) != 1 || !temple[0].Conjured) {
			t.Errorf("transformed: %d Blood Fast, %d Temple, want 0 and 1", len(fast), len(temple))
		}
		if !yes && (len(fast) != 1 || len(temple) != 0 || !fast[0].Conjured) {
			t.Errorf("declined: %d Blood Fast, %d Temple, want 1 and 0", len(fast), len(temple))
		}
	}
}

func TestF033HighMarshalArguelWithBothMakesTwoDemonsInstead(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Arguel's Blood Fast", "Legendary Enchantment", "be2a4bc4-8af6-48c5-9421-32d26272e71a", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Temple of Aclazotz", "Legendary Land", "", false)
	id := effectstest.PushCatalogPermanent(g, me.ID, "High Marshal Arguel", "Legendary Creature — Vampire Knight", f033Arguel, false)
	effectstest.KillCreature(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f033Named(g, me.ID, "Vampire Demon")); n != 2 {
		t.Errorf("%d Vampire Demon tokens, want 2", n)
	}
	for _, c := range f033Named(g, me.ID, "Arguel's Blood Fast") {
		if c.Conjured {
			t.Error("a Blood Fast was conjured as well")
		}
	}
}
