package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d054_test.go — Onslaught, gap batch d054 (#5610, S82): nine cards,
// each played through the engine from its real catalog entry.

const (
	d054VoidmageProdigy = "7e2cacae-2934-4ff5-81c6-dfce7a2820ef"
	d054WaveOfIndiff    = "932a47fa-9b78-4c7b-8df8-65e0309d663c"
	d054WeirdHarvest    = "76587fa5-29eb-480f-a865-480cd39b1da7"
	d054Whipcorder      = "4a4c187e-e10b-4fd2-b70b-6401bb0595c5"
	d054WirewoodElf     = "4aab6794-506f-413c-91e0-d886e0019dce"
	d054WirewoodHerald  = "7a838374-fc40-4fb6-9d38-a96f01e7038a"
	d054WirewoodPride   = "ff19f10c-777c-4688-b1ab-99e53afaf629"
	d054WirewoodSavage  = "45579312-499f-41de-b16e-a231d65a2053"
	d054WitheringHex    = "96e41850-04a9-47bf-98a7-4238b25b1824"
)

func TestD054EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d054VoidmageProdigy: "Voidmage Prodigy", d054WaveOfIndiff: "Wave of Indifference", d054WeirdHarvest: "Weird Harvest",
		d054Whipcorder: "Whipcorder", d054WirewoodElf: "Wirewood Elf", d054WirewoodHerald: "Wirewood Herald",
		d054WirewoodPride: "Wirewood Pride", d054WirewoodSavage: "Wirewood Savage", d054WitheringHex: "Withering Hex",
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

func TestD054MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Voidmage Prodigy", d054VoidmageProdigy, "{U}"},
		{"Whipcorder", d054Whipcorder, "{W}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil {
			t.Errorf("%s offers no morph cast", tc.name)
			continue
		}
		if ac.ManaCost != effects.MorphCastCost || ac.FaceDown.Kind != game.FaceDownMorphed || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s morph = %q %q up %q, want %s", tc.name, ac.ManaCost, ac.FaceDown.Kind, ac.FaceDown.FaceUpCost, tc.faceUp)
		}
	}
}

func TestD054WirewoodElfTapsForGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	elf := effectstest.PushCatalogPermanent(g, me.ID, "Wirewood Elf", "Creature — Elf Druid", d054WirewoodElf, false)
	if err := g.ActivateManaAbility(me.ID, elf, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if n := effectstest.PoolSize(g, me.ID); n != 1 {
		t.Errorf("pool = %d mana, want 1", n)
	}
	if !effectstest.B16Tapped(t, g, elf) {
		t.Error("the Elf did not tap")
	}
	if me.ManaPool.CountColor("G") != 1 {
		t.Error("the mana is not green")
	}
}

func TestD054WhipcorderTapsATargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, whip := effectstest.OdyB3Source(t, g, "Whipcorder", "Creature — Human Soldier Rebel", d054Whipcorder, "W")
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B16Activate(t, g, me.ID, whip, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.B16Tapped(t, g, bear) {
		t.Error("the target did not tap")
	}
	if !effectstest.B16Tapped(t, g, whip) {
		t.Error("Whipcorder did not tap for its cost")
	}
}

func TestD054VoidmageProdigyCountersASpellBySacrificingAWizard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	prodigy := effectstest.B12Push(g, me.ID, "Voidmage Prodigy", "Creature — Human Wizard", d054VoidmageProdigy, 2, 1)
	other := effectstest.B12Creature(g, me.ID, "Other Wizard", "Creature — Human Wizard", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	spell := effectstest.Batch01OpponentCasts(t, g, opp, "Cantrip", "", "", nil)
	effectstest.B06AddMana(me, "U", "U")
	target := []game.TargetRef{{Kind: game.TargetCard, ID: spell}}
	// A creature that is not a Wizard cannot pay the cost.
	if err := g.ActivateCatalogAbility(me.ID, prodigy, 0, game.ActivateAbilityParams{Strict: true, Targets: target, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("a Bear was sacrificed as a Wizard")
	}
	if err := g.ActivateCatalogAbility(me.ID, prodigy, 0, game.ActivateAbilityParams{Strict: true, Targets: target, SacrificeIDs: []uuid.UUID{other}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(other) || !me.Graveyard.Contains(other) {
		t.Error("the other Wizard was not sacrificed")
	}
	if !g.Battlefield.Contains(prodigy) {
		t.Error("the Prodigy left though another Wizard paid")
	}
	if !opp.Graveyard.Contains(spell) {
		t.Error("the spell was not countered")
	}
}

func TestD054VoidmageProdigyMayPayWithItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	prodigy := effectstest.B12Push(g, me.ID, "Voidmage Prodigy", "Creature — Human Wizard", d054VoidmageProdigy, 2, 1)
	spell := effectstest.Batch01OpponentCasts(t, g, opp, "Cantrip", "", "", nil)
	effectstest.B06AddMana(me, "U", "U")
	if err := g.ActivateCatalogAbility(me.ID, prodigy, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}}, SacrificeIDs: []uuid.UUID{prodigy}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(prodigy) || !opp.Graveyard.Contains(spell) {
		t.Error("the Prodigy did not sacrifice itself to counter the spell")
	}
}

func TestD054WaveOfIndifferenceStopsXCreaturesBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "Blocker A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Blocker B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, opp.ID, "Blocker C", "Creature — Bear", 2, 2)
	effectstest.Pr8CastX(t, g, "Wave of Indifference", "Sorcery", d054WaveOfIndiff, 2, []game.TargetRef{
		{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}})
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"A": a, "B": b} {
		if !effectstest.MidB03CantBlock(t, g, id) {
			t.Errorf("blocker %s can still block", name)
		}
	}
	if effectstest.MidB03CantBlock(t, g, c) {
		t.Error("the untargeted creature can't block")
	}
}

func TestD054WirewoodPrideCountsEveryElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "My Elf", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Wirewood Pride", "Instant", d054WirewoodPride, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("the Bear is %d/%d, want 4/4", p, tough)
	}
}

func TestD054WirewoodHeraldFetchesAnElfWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	herald := effectstest.B12Push(g, me.ID, "Wirewood Herald", "Creature — Elf", d054WirewoodHerald, 1, 1)
	elf := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Elf Card", TypeLine: "Creature — Elf Warrior", Owner: me.ID, Controller: me.ID})
	bear := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear Card", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(herald) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Bear Card") != uuid.Nil {
		t.Error("a non-Elf was offered")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, elf)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(elf) {
		t.Error("the Elf card is not in hand")
	}
	if me.Hand.Contains(bear) {
		t.Error("the Bear card reached the hand")
	}
}

func d054Enter(g *game.Game, owner *game.Player, name, typeLine string) {
	id := effectstest.PushGraveyardPermanent(owner, name, typeLine, "")
	g.WithWriteLock(func() { _, _ = g.ReturnToBattlefieldForEffect(id, owner.ID, false) })
}

func TestD054WirewoodSavageDrawsWhenAnyBeastEnters(t *testing.T) {
	for _, tc := range []struct {
		name  string
		owner int
	}{{"mine", 0}, {"an opponent's", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.B12Push(g, me.ID, "Wirewood Savage", "Creature — Elf", d054WirewoodSavage, 2, 2)
			hand := len(me.Hand.Cards)
			d054Enter(g, g.Seats[(g.Turn.ActiveSeat+tc.owner)%len(g.Seats)], "Beast", "Creature — Beast")
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
			if got := len(me.Hand.Cards); got != hand+1 {
				t.Errorf("hand %d → %d, want one card drawn", hand, got)
			}
		})
	}
}

func TestD054WirewoodSavageIgnoresANonBeast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Wirewood Savage", "Creature — Elf", d054WirewoodSavage, 2, 2)
	hand := len(me.Hand.Cards)
	d054Enter(g, me, "Bear", "Creature — Bear")
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != hand {
		t.Errorf("hand %d → %d, a Bear drew a card", hand, got)
	}
}

func TestD054WeirdHarvestLetsEveryPlayerFetchUpToXCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	picks := map[uuid.UUID][]uuid.UUID{}
	for _, p := range g.Seats {
		for i := 0; i < 3; i++ {
			picks[p.ID] = append(picks[p.ID], effectstest.PushLibraryCardForTest(p, game.Card{Name: "Library Bear", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID}))
		}
		effectstest.PushLibraryCardForTest(p, game.Card{Name: "Library Island", TypeLine: "Basic Land — Island", Owner: p.ID, Controller: p.ID})
	}
	effectstest.Pr8CastX(t, g, "Weird Harvest", "Sorcery", d054WeirdHarvest, 2, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		c := effectstest.SearchChoiceFor(g, p.ID)
		if c == nil {
			t.Fatalf("seat %d has no search prompt", i)
		}
		if i == 1 { // declines
			effectstest.AnswerSearchFailToFind(t, g, p.ID)
			continue
		}
		effectstest.AnswerSearchByID(t, g, p.ID, picks[p.ID][0], picks[p.ID][1])
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		n := 0
		for _, id := range picks[p.ID] {
			if p.Hand.Contains(id) {
				n++
			}
		}
		want := 2
		if i == 1 {
			want = 0
		}
		if n != want {
			t.Errorf("seat %d fetched %d creatures, want %d", i, n, want)
		}
	}
}

func TestD054WitheringHexShrinksByCountersFromAnyPlayersCycling(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 4, 4)
	hex := effectstest.AuraCast(t, g, "Withering Hex", d054WitheringHex, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountersOn(g, hex, "plague") != 0 {
		t.Fatal("the Hex entered with counters")
	}
	effectstest.SeedLibrary(me, "A", "B", "C", "D")
	for i := 0; i < 2; i++ {
		effectstest.CycleFromHand(t, g, "Aura Extraction", "Instant", "84100106-1f97-4859-aadd-a35796ee000f", "{C}{C}")
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountersOn(g, hex, "plague"); n != i+1 {
			t.Fatalf("after cycle %d: %d plague counters, want %d", i+1, n, i+1)
		}
	}
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 2 {
		t.Errorf("the Bear is %d/%d, want 2/2 with two counters", p, tough)
	}
}
