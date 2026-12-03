package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f110_test.go — GAP7 batch f110 (#6479): seek cards of Neon
// Dynasty, Phyrexia: All Will Be One and Tarkir: Dragonstorm.

const (
	f110Artillery = "43e5050f-e94c-4df5-a4a7-19935724c63f"
	f110Jukai     = "59168b9e-0e33-48ce-bb97-f89242e19b67"
	f110Whelp     = "a6a5cc17-ceb5-4a65-addd-08d3692d3297"
	f110Extractor = "2e97e20a-502b-4e36-a3ae-bc0b77139651"
	f110Metatect  = "cc6b95d1-2a08-44d4-850c-e748fed413e8"
	f110Fetchling = "b613ab11-e173-4a68-8d0a-ac5f09a4db28"
	f110Harvester = "2ff37e61-52b2-4886-8dfe-db6b23d9b0be"
	f110Pod       = "d6cee604-1d2d-4975-b256-da462fc2777c"
	f110Operation = "246e1349-2036-4325-b22d-be8d93d72658"
)

func TestF110EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f110Artillery: "Artillery Enthusiast", f110Jukai: "Jukai Liberator", f110Whelp: "Blightwing Whelp",
		f110Extractor: "Glistening Extractor", f110Metatect: "Innovative Metatect", f110Fetchling: "Norn's Fetchling",
		f110Harvester: "Phyrexian Harvester", f110Pod: "Spawning Pod", f110Operation: "Cathartic Operation",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f110Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f110MV(n int) game.Card {
	return f110Card("Cost", "Artifact", "{"+string(rune('0'+n))+"}")
}

func f110Poison(g *game.Game, p *game.Player, n int) {
	g.WithWriteLock(func() {
		if p.Counters == nil {
			p.Counters = map[string]int{}
		}
		p.Counters[game.CounterPoison] = n
		p.Poison = n
	})
}

func f110Creature(g *game.Game, me *game.Player, name, oracle string, p, t int) uuid.UUID {
	return effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: name, OracleID: oracle, TypeLine: "Creature — Test", Power: p, Toughness: t})
}

func TestF110ArtilleryEnthusiastDiscardsToSeekTheSameManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f110MV(1), f110MV(3), f110MV(5))
	me.Hand.Cards = nil
	discard := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Three", TypeLine: "Sorcery", ManaCost: "{1}{R}{R}", Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "R")
	effectstest.CastFromHandForTest(t, g, me, "Artillery Enthusiast", "Creature — Goblin Artificer", "{R}", f110Artillery, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrPick(t, g, me.ID, discard)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) || me.Hand.Contains(discard) {
		t.Errorf("hand %d: the seek did not take the mana value 3 card after discarding", me.Hand.Size())
	}
}

func TestF110ArtilleryEnthusiastGivesModifiedCreaturesMenace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	f110Creature(g, me, "Artillery Enthusiast", f110Artillery, 1, 2)
	plain := f110Creature(g, me, "Plain", "", 2, 2)
	mod := f110Creature(g, me, "Modified", "", 2, 2)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, mod, game.CounterPlusOne, 1) })
	effectstest.ApaLive(g, mod)
	if effectstest.EffectiveAbilitiesContain(t, g, plain, "menace") || !effectstest.EffectiveAbilitiesContain(t, g, mod, "menace") {
		t.Error("menace should be on the modified creature only")
	}
}

func TestF110JukaiLiberatorSeeksAPermanentOfTheChosenKind(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	jl := f110Creature(g, me, "Jukai Liberator", f110Jukai, 3, 3)
	ids := effectstest.GsSetLibrary(me, f110Card("Spell", "Instant", "{U}"), f110Card("Forest", "Basic Land — Forest", ""), f110Card("Bear", "Creature — Bear", "{1}{G}"))
	effectstest.DealCombatDamageToPlayer(g, jl, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if pick == nil {
		t.Fatal("no land or nonland choice")
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("nonland: should take the creature, never the instant or the land")
	}
}

func TestF110BlightwingWhelpSeeksByThePlayersPoison(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	w := f110Creature(g, me, "Blightwing Whelp", f110Whelp, 2, 2)
	ids := effectstest.GsSetLibrary(me, f110MV(1), f110MV(2), f110MV(4))
	f110Poison(g, opp, 2)
	effectstest.DealCombatDamageToPlayer(g, w, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the seek did not take the card with mana value equal to the 2 poison counters")
	}
}

func TestF110GlisteningExtractorSeeksByOilThenRemovesOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ex := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Glistening Extractor", OracleID: f110Extractor, TypeLine: "Artifact"})
	f110SetCounter(g, ex, "oil", 2)
	ids := effectstest.GsSetLibrary(me, f110MV(1), f110MV(2), f110MV(3))
	seenOther := false
	for !(seenOther && g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat == 0) {
		if g.Turn.ActiveSeat != 0 {
			seenOther = true
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the seek did not take the mana value 2 card")
	}
	if n := effectstest.FindBattlefieldCardForTest(g, ex).Counters["oil"]; n != 1 {
		t.Errorf("%d oil counters, want 1", n)
	}
}

func TestF110InnovativeMetatectSeeksOnlyForArtifactCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	f110Creature(g, me, "Innovative Metatect", f110Metatect, 1, 3)
	art := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Robot", TypeLine: "Artifact Creature — Robot", Power: 1, Toughness: 1})
	bear := f110Creature(g, me, "Bear", "", 2, 2)
	ids := effectstest.GsSetLibrary(me, f110Card("Land", "Basic Land — Forest", ""), f110Card("Big", "Sorcery", "{3}{U}"), f110Card("Cheap", "Instant", "{1}"))
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[2]) {
		t.Fatal("a non-artifact creature's damage sought a card")
	}
	effectstest.DealCombatDamageToPlayer(g, art, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("the artifact creature's damage did not seek the cheap nonland card")
	}
}

func f110Named(p *game.Player, name string) int {
	n := 0
	for _, c := range p.Hand.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

func TestF110NornsFetchlingConjuresAPlainsWhenNotCorrupted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "W", "C")
	effectstest.CastFromHandForTest(t, g, me, "Norn's Fetchling", "Creature — Phyrexian Insect", "{1}{W}", f110Fetchling, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if f110Named(me, "Plains") != 1 {
		t.Errorf("%d Plains conjured, want 1", f110Named(me, "Plains"))
	}
}

func TestF110NornsFetchlingMaySeekInsteadWhenCorrupted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	f110Poison(g, opp, 3)
	ids := effectstest.GsSetLibrary(me, f110Card("Land", "Basic Land — Forest", ""), f110Card("Spell", "Sorcery", "{4}"))
	effectstest.B06AddMana(me, "W", "C")
	effectstest.CastFromHandForTest(t, g, me, "Norn's Fetchling", "Creature — Phyrexian Insect", "{1}{W}", f110Fetchling, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ConfirmChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no seek-instead question while corrupted")
	}
	if err := g.ResolveConfirm(pick.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || f110Named(me, "Plains") != 0 {
		t.Error("accepting should seek the nonland card and conjure no Plains")
	}
}

func TestF110PhyrexianHarvesterSeeksThatManyAndDiscardsThemAtEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	h := f110Creature(g, me, "Phyrexian Harvester", f110Harvester, 5, 5)
	ids := effectstest.GsSetLibrary(me, f110MV(1), f110MV(2), f110Card("Land", "Basic Land — Forest", ""), f110MV(3))
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: uuid.New(), Target: h, Amount: 2})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	got := 0
	for _, id := range ids {
		if me.Hand.Contains(id) {
			got++
		}
	}
	if got != 2 || me.Hand.Contains(ids[2]) {
		t.Fatalf("%d sought cards in hand, want 2 nonland", got)
	}
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range ids {
		if me.Hand.Contains(id) {
			t.Error("a sought card was still in hand after the end step")
		}
	}
}

func TestF110SpawningPodSacrificesForOneManaValueHigherPhyrexian(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	pod := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Spawning Pod", OracleID: f110Pod, TypeLine: "Artifact"})
	fodder := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Fodder", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	ids := effectstest.GsSetLibrary(me, f110Card("Two", "Creature — Bear", "{1}{G}"), f110Card("Three", "Creature — Bear", "{2}{G}"))
	effectstest.B06AddMana(me, "C")
	effectstest.ApaActivate(t, g, me, pod, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{fodder}})
	c := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if c == nil || c.Controller != me.ID {
		t.Fatal("the mana value 3 creature did not enter")
	}
	if !f110Has(effectstest.EffectiveSubtypes(t, g, ids[1]), "Phyrexian") {
		t.Error("the creature is not a Phyrexian")
	}
	if effectstest.FindBattlefieldCardForTest(g, ids[0]) != nil {
		t.Error("the mana value 2 creature entered")
	}
}

func TestF110CatharticOperationReturnsThenSeeksTwoNoncreatureNonland(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead A", "Creature — Bear")
	b := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead B", "Creature — Bear")
	ids := effectstest.GsSetLibrary(me, f110Card("Bear", "Creature — Bear", "{1}"), f110Card("Land", "Basic Land — Forest", ""),
		f110Card("Art", "Artifact", "{2}"), f110Card("Ench", "Enchantment", "{2}"), f110Card("Spell", "Instant", "{1}"))
	effectstest.B06AddMana(me, "U", "B", "C", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Cathartic Operation", "Instant", "{3}{U}{B}", f110Operation, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(a, b)})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the creature cards did not return")
	}
	n := 0
	for _, id := range ids[2:] {
		if me.Hand.Contains(id) {
			n++
		}
	}
	if n != 2 || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Errorf("%d noncreature nonland cards sought, want 2 and no creature or land", n)
	}
}

func f110Has(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func f110SetCounter(g *game.Game, id uuid.UUID, kind string, n int) {
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		if c.Counters == nil {
			c.Counters = map[string]int{}
		}
		c.Counters[kind] = n
	})
}
