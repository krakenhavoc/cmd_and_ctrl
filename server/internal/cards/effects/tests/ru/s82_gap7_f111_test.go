package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f111_test.go — GAP7 batch f111 (#6479): seek cards of Streets of
// New Capenna, Outlaws of Thunder Junction, Strixhaven and Karlov Manor.

const (
	f111Obelisk   = "40bf6454-04a8-427c-b791-6d9afbdc43bc"
	f111Extract   = "c1c3edf0-81a4-4d25-9bb1-7b8a078e6398"
	f111Defiance  = "606f3a9f-148a-4cd5-b364-376857d4e195"
	f111Gardener  = "5049be68-d196-4b39-97c5-9b4208c2a1fa"
	f111Revels    = "9b39247c-7b4b-482a-ab52-b45270658eda"
	f111Fortunes  = "467bb850-d9c1-40d7-8a2a-40b62f8fde34"
	f111Diviner   = "959f3a28-72fc-450f-8874-0f0c15020ad7"
	f111Studies   = "1d84cdfc-7d7a-44e6-868e-2c3e73d2dc8f"
	f111Polymorph = "7c5df0e0-6836-4513-838d-4b5250985d1d"
	f111Spade     = "52a55694-c32f-448f-991b-40986e78edcd"
)

func TestF111EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f111Obelisk: "Runecarved Obelisk", f111Extract: "Silent Extraction", f111Defiance: "Solitary Defiance",
		f111Gardener: "Back-Alley Gardener", f111Revels: "Cabaretti Revels", f111Fortunes: "Choice of Fortunes",
		f111Diviner: "Diviner of Fates", f111Studies: "Interdisciplinary Studies",
		f111Polymorph: "Obscura Polymorphist", f111Spade: "Archaeomancer's Spade",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f111Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f111Hand(me *game.Player, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if me.Hand.Contains(id) {
			n++
		}
	}
	return n
}

func TestF111RunecarvedObeliskAddsManaAndSeeksTheHighestAtMostX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ob := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Runecarved Obelisk", OracleID: f111Obelisk, TypeLine: "Artifact", ManaCost: "{4}"})
	if err := g.ActivateManaAbility(me.ID, ob, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if n := effectstest.FindBattlefieldCardForTest(g, ob).Counters[game.CounterCharge]; n != 2 {
		t.Fatalf("%d charge counters, want 2", n)
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, ob).Tapped = false })
	me.ManaPool.EmptyPool()
	ids := effectstest.GsSetLibrary(me, f111Card("Five", "Artifact", "{5}"), f111Card("One", "Artifact", "{1}"), f111Card("Two", "Artifact", "{2}"), f111Card("Zero", "Land", ""))
	effectstest.ApaActivate(t, g, me, ob, 0, game.ActivateAbilityParams{})
	if !me.Hand.Contains(ids[2]) || f111Hand(me, ids) != 1 {
		t.Error("X is 2: the seek should take only the mana value 2 card")
	}
}

func TestF111SilentExtractionSeeksWithThresholdOnly(t *testing.T) {
	for _, full := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		spell := effectstest.CastFromHandForTest(t, g, me, "Three Bear", "Creature — Bear", "{1}{G}{G}", "", game.CastSpellParams{})
		if full {
			for i := 0; i < 7; i++ {
				effectstest.PushGraveyardCardForTest(me, "Filler")
			}
		}
		ids := effectstest.GsSetLibrary(me, f111Card("Wrong", "Creature — Bear", "{1}"), f111Card("Right", "Creature — Bear", "{1}{G}{G}"), f111Card("Spell", "Instant", "{1}{G}{G}"))
		effectstest.B06AddMana(me, "G", "U")
		effectstest.CastFromHandForTest(t, g, me, "Silent Extraction", "Instant", "{G}{U}", f111Extract, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(spell)})
		effectstest.PassPriorityAroundTable(t, g)
		if pc := effectstest.PendingOfKind(g, game.PendingChoicePayUnless); pc != nil {
			if err := g.ResolvePayUnless(pc.ID, pc.Chooser, false); err != nil {
				t.Fatalf("decline to pay: %v", err)
			}
		} else {
			t.Fatal("no pay-unless prompt")
		}
		effectstest.PassPriorityAroundTable(t, g)
		got := me.Hand.Contains(ids[1])
		if got != full || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) {
			t.Errorf("threshold %v: sought the matching creature = %v", full, got)
		}
	}
}

func TestF111SolitaryDefianceGrantsVigilanceToTheOnlyCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Solitary Defiance", OracleID: f111Defiance, TypeLine: "Enchantment"})
	a := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("A", "", 2, 2))
	if !effectstest.EffectiveAbilitiesContain(t, g, a, "vigilance") {
		t.Error("the lone creature lacks vigilance")
	}
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("B", "", 2, 2))
	if effectstest.EffectiveAbilitiesContain(t, g, a, "vigilance") {
		t.Error("vigilance stayed with two creatures")
	}
}

func TestF111BackAlleyGardenerSeeksATappedLandOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Back-Alley Gardener", OracleID: f111Gardener, TypeLine: "Creature — Elf Druid", Power: 3, Toughness: 4})
	ids := effectstest.GsSetLibrary(me, f111Card("Spell", "Instant", "{U}"), f111Card("Forest A", "Basic Land — Forest", ""), f111Card("Forest B", "Basic Land — Forest", ""))
	castBear := func(name string) {
		effectstest.B06AddMana(me, "G", "G")
		effectstest.CastFromHandForTest(t, g, me, name, "Creature — Bear", "{G}{G}", "", game.CastSpellParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
	}
	castBear("Bear")
	lands := 0
	for _, id := range ids[1:] {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil && c.Tapped {
			lands++
		}
	}
	if lands != 1 {
		t.Fatalf("%d tapped sought lands, want 1", lands)
	}
	castBear("Bear 2")
	if len(me.Library.Cards) != 2 {
		t.Errorf("library %d, want 2: the ability triggers only once each turn", len(me.Library.Cards))
	}
}

func TestF111CabarettiRevelsPutsALesserCreatureOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Cabaretti Revels", OracleID: f111Revels, TypeLine: "Enchantment"})
	ids := effectstest.GsSetLibrary(me, f111Card("Big", "Creature — Bear", "{4}{G}"), f111Card("Small", "Creature — Bear", "{1}{G}"), f111Card("Spell", "Instant", "{G}"))
	effectstest.B06AddMana(me, "G", "G", "G")
	effectstest.CastFromHandForTest(t, g, me, "Three Bear", "Creature — Bear", "{1}{G}{G}", "", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, ids[1]) == nil || effectstest.FindBattlefieldCardForTest(g, ids[0]) != nil {
		t.Error("only the lesser creature should enter")
	}
}

func TestF111ChoiceOfFortunesMayShuffleThemAndSeekTwoMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	var lib []game.Card
	for i := 0; i < 8; i++ {
		lib = append(lib, f111Card("Card", "Artifact", "{1}"))
	}
	ids := effectstest.GsSetLibrary(me, lib...)
	me.Hand.Cards = nil
	effectstest.B06AddMana(me, "U", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Choice of Fortunes", "Sorcery", "{2}{U}", f111Fortunes, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.ConfirmChoiceFor(g, me.ID)
	if p == nil {
		t.Fatal("no shuffle question")
	}
	if me.Hand.Size() != 2 {
		t.Fatalf("hand %d, want the 2 sought cards", me.Hand.Size())
	}
	if err := g.ResolveConfirm(p.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 || len(me.Library.Cards) != 6 {
		t.Errorf("hand %d library %d, want 2 and 6 (shuffled two back, sought two more)", me.Hand.Size(), len(me.Library.Cards))
	}
	_ = ids
}

func TestF111ChoiceOfFortunesDeclineKeepsTheTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.GsSetLibrary(me, f111Card("A", "Artifact", "{1}"), f111Card("B", "Artifact", "{1}"), f111Card("C", "Artifact", "{1}"))
	me.Hand.Cards = nil
	effectstest.B06AddMana(me, "U", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Choice of Fortunes", "Sorcery", "{2}{U}", f111Fortunes, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.ConfirmChoiceFor(g, me.ID)
	if p == nil {
		t.Fatal("no shuffle question")
	}
	if err := g.ResolveConfirm(p.ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 || len(me.Library.Cards) != 1 {
		t.Errorf("hand %d library %d, want 2 and 1", me.Hand.Size(), len(me.Library.Cards))
	}
}

func TestF111InterdisciplinaryStudiesSeeksAMulticoloredCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mono := game.Card{Name: "Mono", TypeLine: "Instant", ManaCost: "{U}", Colors: []string{"U"}}
	multi := game.Card{Name: "Multi", TypeLine: "Instant", ManaCost: "{U}{B}", Colors: []string{"U", "B"}}
	ids := effectstest.GsSetLibrary(me, mono, multi)
	effectstest.B06AddMana(me, "U", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Interdisciplinary Studies", "Instant", "{2}{U}", f111Studies, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the seek did not take the multicolored card")
	}
}

func TestF111ObscuraPolymorphistExilesAndItsControllerSeeks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Victim", "", 2, 2))
	ids := effectstest.GsSetLibrary(opp, f111Card("Spell", "Instant", "{U}"), f111Card("Bear", "Creature — Bear", "{1}{G}"))
	effectstest.B06AddMana(me, "W", "U", "C")
	effectstest.CastFromHandForTest(t, g, me, "Obscura Polymorphist", "Creature — Octopus Wizard", "{1}{W}{U}", f111Polymorph, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B17PickCards(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, victim) != nil {
		t.Error("the creature was not exiled")
	}
	if !opp.Hand.Contains(ids[1]) {
		t.Error("its controller did not seek a creature card")
	}
}

func TestF111ArchaeomancersSpadeSeeksTwoFlashbackCardsToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	fb := func(n string) game.Card {
		return game.Card{Name: n, TypeLine: "Instant", ManaCost: "{R}", FlashbackText: game.PrintedYes}
	}
	ids := effectstest.GsSetLibrary(me, fb("FB A"), f111Card("Plain", "Instant", "{R}"), fb("FB B"), fb("FB C"))
	effectstest.B06AddMana(me, "R", "W", "C")
	effectstest.CastFromHandForTest(t, g, me, "Archaeomancer's Spade", "Artifact", "{1}{R}{W}", f111Spade, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, id := range []uuid.UUID{ids[0], ids[2], ids[3]} {
		if effectstest.InGraveyard(me, id) {
			n++
		}
	}
	if n != 2 || effectstest.InGraveyard(me, ids[1]) || f111Hand(me, ids) != 0 {
		t.Errorf("%d flashback cards in the graveyard, want exactly 2 and none in hand", n)
	}
}

func TestF111DivinerOfFatesSeeksASharedTypeAfterADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Diviner of Fates", OracleID: f111Diviner, TypeLine: "Creature — Octopus Wizard", Power: 2, Toughness: 3})
	ids := effectstest.GsSetLibrary(me, f111Card("Creature", "Creature — Bear", "{1}"), f111Card("Spell", "Instant", "{U}"))
	d := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: d, Name: "Discard me", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.DiscardCardsKeyedForEffect(me.ID, []uuid.UUID{d}, uuid.Nil, game.KeyedTail{}) })
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the seek should take the instant (shares a type), not the creature")
	}
}
