package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d033_test.go — gap batch d033 (S82 OLD, #5609, Legions). Every card is
// the real catalog entry played through the engine.

const (
	d033Throwback   = "edb2d86f-d2c6-4230-a37d-b01210a99a32"
	d033Raptor      = "4b875669-f5c4-4f52-95be-ac52b0e33ce1"
	d033Avenger     = "cb9e6860-591f-4758-aaa3-14efa0a775f5"
	d033Sorcerer    = "c3162232-b713-44be-b2af-29d801279ab2"
	d033Strider     = "48792146-e20c-4d93-83af-f746069fc6f1"
	d033Remains     = "0eafe734-19f2-492d-bfc2-d0c75ece45b2"
	d033Rogon       = "e9ed7322-53d4-419a-809f-78824aeaf99e"
	d033Assassin    = "faf9bb36-e537-42a8-b9ee-bf2c50b0e5bd"
	d033Clearcutter = "08a01139-1b1e-4a32-bb00-3a9660cce1ef"
	d033Dynamo      = "381fdb36-2467-421c-8b89-419d14955175"
)

func TestS82OldD033EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d033Throwback: "Feral Throwback", d033Raptor: "Frenetic Raptor", d033Avenger: "Gempalm Avenger",
		d033Sorcerer: "Gempalm Sorcerer", d033Strider: "Gempalm Strider", d033Remains: "Ghastly Remains",
		d033Rogon: "Glowering Rogon", d033Assassin: "Goblin Assassin", d033Clearcutter: "Goblin Clearcutter",
		d033Dynamo: "Goblin Dynamo",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

// amplified casts a catalog creature with `beasts` cards of its type in hand and
// reveals `reveal` of them.
func d033Amplified(t *testing.T, name, typeLine, cost, oracle, handType string, inHand, reveal int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	var cards []uuid.UUID
	for i := 0; i < inHand; i++ {
		cards = append(cards, effectstest.HandCard(me, "Hand Card", handType))
	}
	effectstest.HandCard(me, "Not Matching", "Creature — Bear")
	id := effectstest.CastWithCost(t, g, name, typeLine, cost, oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.EntryRevealChoiceFor(g, me.ID); c != nil {
		effectstest.AnswerEntryReveal(t, g, me.ID, cards[:reveal]...)
	} else if inHand > 0 {
		t.Fatal("no amplify reveal prompt")
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range cards {
		if !me.Hand.Contains(c) {
			t.Error("a revealed card left the hand")
		}
	}
	return g, id
}

func TestS82OldD033AmplifyPutsCountersForEachRevealedCard(t *testing.T) {
	for reveal, want := range map[int]int{0: 0, 1: 1, 2: 2} {
		g, id := d033Amplified(t, "Glowering Rogon", "Creature — Beast", "{5}{G}", d033Rogon, "Creature — Beast", 2, reveal)
		if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != want {
			t.Errorf("Rogon revealing %d Beasts: %d counters, want %d", reveal, got, want)
		}
	}
	for reveal, want := range map[int]int{0: 0, 1: 2, 2: 4} {
		g, id := d033Amplified(t, "Feral Throwback", "Creature — Beast", "{4}{G}{G}", d033Throwback, "Creature — Beast", 2, reveal)
		if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != want {
			t.Errorf("Feral Throwback revealing %d Beasts: %d counters, want %d", reveal, got, want)
		}
	}
	g, id := d033Amplified(t, "Ghastly Remains", "Creature — Zombie", "{B}{B}{B}", d033Remains, "Creature — Zombie", 2, 2)
	if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != 2 {
		t.Errorf("Ghastly Remains revealing 2 Zombies: %d counters, want 2", got)
	}
}

func TestS82OldD033FeralThrowbackHasProvoke(t *testing.T) {
	spec, _ := effects.Lookup(d033Throwback)
	if len(spec.Triggered) != 1 || len(spec.Replacements) != 1 {
		t.Fatalf("Feral Throwback has %d triggers and %d replacements, want provoke and amplify", len(spec.Triggered), len(spec.Replacements))
	}
}

func TestS82OldD033GhastlyRemainsReturnsFromTheGraveyardForBBB(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		remains := effectstest.SeedGraveyardCard(t, g, "Ghastly Remains", "Creature — Zombie", d033Remains)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.B06AddMana(me, "B", "B", "B")
		}
		prompt := effectstest.AnswerPayUnless(t, g, me.ID, pay)
		if prompt.PayCost != "{B}{B}{B}" {
			t.Errorf("payment = %q, want {B}{B}{B}", prompt.PayCost)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if pay && (!me.Hand.Contains(remains) || me.Graveyard.Contains(remains)) {
			t.Error("paying {B}{B}{B} did not return Ghastly Remains to hand")
		}
		if !pay && !me.Graveyard.Contains(remains) {
			t.Error("declining moved Ghastly Remains out of the graveyard")
		}
	}
}

func TestS82OldD033GhastlyRemainsDoesNothingOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	remains := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Ghastly Remains", "Creature — Zombie", d033Remains, false)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, g.Seats[0].ID) {
		t.Error("the graveyard trigger fired from the battlefield")
	}
	if !g.Battlefield.Contains(remains) {
		t.Error("Ghastly Remains left the battlefield")
	}
}

func TestS82OldD033FreneticRaptorStopsBeastsFromBlocking(t *testing.T) {
	try := func(raptor bool, blockerType string) error {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		blocker := effectstest.B12Creature(g, me.ID, "Blocker", blockerType, 2, 2)
		if raptor {
			effectstest.PushCatalogPermanent(g, opp.ID, "Frenetic Raptor", "Creature — Dinosaur Beast", d033Raptor, false)
		}
		effectstest.AdvanceToNextSeatsTurn(t, g)
		raider := effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Bear", 2, 2)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(raider, me.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		return g.DeclareBlocker(blocker, raider)
	}
	if err := try(false, "Creature — Beast"); err != nil {
		t.Fatalf("control: a Beast may block without the Raptor: %v", err)
	}
	if err := try(true, "Creature — Beast"); err == nil {
		t.Error("a Beast blocked while Frenetic Raptor was on the battlefield")
	}
	if err := try(true, "Creature — Bear"); err != nil {
		t.Errorf("a non-Beast was stopped from blocking: %v", err)
	}
}

// d033Cycle cycles `oracle` with `mana` and lets the trigger and the draw resolve.
func d033Cycle(t *testing.T, g *game.Game, name, typeLine, oracle, mana string) uuid.UUID {
	t.Helper()
	id, me := effectstest.CycleFromHand(t, g, name, typeLine, oracle, mana)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(id) {
		t.Fatalf("%s was not cycled", name)
	}
	return id
}

func TestS82OldD033GempalmStriderPumpsEveryElfUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf Warrior", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Elf B", "Creature — Elf Druid", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	d033Cycle(t, g, "Gempalm Strider", "Creature — Elf", d033Strider, "{C}{C}{G}{G}")
	if p := effectstest.EffectivePower(t, g, mine); p != 3 {
		t.Errorf("own Elf power %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, theirs); p != 3 {
		t.Errorf("an opponent's Elf power %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("a Bear was pumped: power %d", p)
	}
}

func TestS82OldD033GempalmAvengerPumpsSoldiersAndGivesFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	soldier := effectstest.B12Creature(g, me.ID, "Soldier", "Creature — Human Soldier", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	d033Cycle(t, g, "Gempalm Avenger", "Creature — Human Soldier", d033Avenger, "{C}{C}{W}")
	if p, tt := effectstest.EffectivePower(t, g, soldier), effectstest.EffectiveToughness(t, g, soldier); p != 3 || tt != 3 {
		t.Errorf("Soldier is %d/%d, want 3/3", p, tt)
	}
	if !effectstest.HasEffectiveKeyword(t, g, soldier, "first strike") {
		t.Error("the Soldier did not gain first strike")
	}
	if effectstest.EffectivePower(t, g, bear) != 2 || effectstest.HasEffectiveKeyword(t, g, bear, "first strike") {
		t.Error("a non-Soldier was affected")
	}
}

func TestS82OldD033GempalmSorcererGivesWizardsFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wizard := effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	d033Cycle(t, g, "Gempalm Sorcerer", "Creature — Human Wizard Sorcerer", d033Sorcerer, "{C}{C}{U}")
	if !effectstest.HasEffectiveKeyword(t, g, wizard, "flying") {
		t.Error("the Wizard did not gain flying")
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("a non-Wizard gained flying")
	}
}

func TestS82OldD033GoblinDynamoPingsAndSacrificesForX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dynamo := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Dynamo", "Creature — Goblin Mutant", d033Dynamo, false)
	effectstest.AdvanceToMain(t, g)
	before := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, dynamo, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}}); err != nil {
		t.Fatalf("ping: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-1 {
		t.Errorf("the ping left the opponent at %d, want %d", opp.Life, before-1)
	}
	if err := g.ActivateCatalogAbility(me.ID, dynamo, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}}); err == nil {
		t.Error("the tap ability was activated while the Dynamo was tapped")
	}
}

func TestS82OldD033GoblinDynamoSacrificeDealsXDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dynamo := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Dynamo", "Creature — Goblin Mutant", d033Dynamo, false)
	effectstest.AdvanceToMain(t, g)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{R}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	before := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, dynamo, 1, game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}}); err != nil {
		t.Fatalf("sacrifice ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dynamo) {
		t.Error("the Dynamo was not sacrificed")
	}
	if opp.Life != before-3 {
		t.Errorf("the opponent is at %d, want %d (X=3)", opp.Life, before-3)
	}
}

func TestS82OldD033GoblinClearcutterSacrificesAForestForThreeMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cutter := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Clearcutter", "Creature — Goblin", d033Clearcutter, false)
	forest := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	mountain := effectstest.B12Permanent(g, me.ID, "Mountain", "Basic Land — Mountain")
	effectstest.AdvanceToMain(t, g)
	spec, _ := effects.Lookup(d033Clearcutter)
	if len(spec.ManaAbilities) != 1 || spec.ManaAbilities[0].Produced != "{R|G}{R|G}{R|G}" {
		t.Fatalf("mana abilities %+v", spec.ManaAbilities)
	}
	if err := g.ActivateManaAbility(me.ID, cutter, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{mountain}}); err == nil {
		t.Fatal("a Mountain is not a Forest")
	}
	if err := g.ActivateManaAbility(me.ID, cutter, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{forest}}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	for _, color := range []string{"R", "G", "G"} {
		c := effectstest.ManaPickFor(g, me.ID)
		if c == nil {
			t.Fatal("a colour pick was not asked")
		}
		if err := g.ResolveManaChoice(c.ID, me.ID, color); err != nil {
			t.Fatalf("ResolveManaChoice: %v", err)
		}
	}
	if g.Battlefield.Contains(forest) {
		t.Error("the Forest was not sacrificed")
	}
	if !g.Battlefield.Contains(mountain) {
		t.Error("a non-Forest was sacrificed")
	}
	if got := effectstest.PoolColors(me); len(got) != 3 {
		t.Errorf("pool %v, want three mana", got)
	}
}

func TestS82OldD033GoblinAssassinMakesEveryPlayerFlipAndTailsSacrifice(t *testing.T) {
	tailsSeen, headsSeen := 0, 0
	for table := 0; table < 12 && (tailsSeen == 0 || headsSeen == 0); table++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		bears := map[uuid.UUID]uuid.UUID{}
		for _, p := range g.Seats {
			bears[p.ID] = effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2, 2)
		}
		assassin := effectstest.CastWithCost(t, g, "Goblin Assassin", "Creature — Goblin Assassin", "{3}{R}{R}", d033Assassin)
		effectstest.PassPriorityAroundTable(t, g)
		flips := 0
		for i := 0; i < 60; i++ {
			if ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall); ask != nil {
				flips++
				if err := g.ResolveCoinCall(ask.ID, ask.Chooser, "heads"); err != nil {
					t.Fatalf("ResolveCoinCall: %v", err)
				}
				effectstest.PassPriorityAroundTable(t, g)
				continue
			}
			answered := false
			for _, p := range g.Seats {
				if effectstest.SacrificeChoiceFor(g, p.ID) != nil {
					effectstest.AnswerSacrifice(t, g, p.ID, bears[p.ID])
					effectstest.PassPriorityAroundTable(t, g)
					answered = true
				}
			}
			if !answered {
				break
			}
		}
		if flips != 4 {
			t.Fatalf("%d coins were flipped, want one per player (4)", flips)
		}
		tails := map[uuid.UUID]bool{}
		for _, ev := range effectstest.RandomEvents(g, game.EventFlipCoin) {
			if !ev.Won {
				tails[ev.Actor] = true
			}
		}
		for _, p := range g.Seats {
			gone := !g.Battlefield.Contains(bears[p.ID])
			if gone != tails[p.ID] {
				t.Errorf("seat %s: lost the flip %v but its Bear is gone %v", p.Name, tails[p.ID], gone)
			}
		}
		if len(tails) > 0 {
			tailsSeen++
		} else {
			headsSeen++
		}
		if !g.Battlefield.Contains(assassin) {
			t.Error("the Assassin itself was sacrificed though each loser chose their Bear")
		}
		_ = me
	}
	if tailsSeen == 0 {
		t.Error("never saw a table where somebody lost the flip")
	}
}
