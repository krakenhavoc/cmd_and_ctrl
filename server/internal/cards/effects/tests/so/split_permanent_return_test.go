package testsso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// split_permanent_return_test.go — #9409: an effect that returns what a melded
// or mutated permanent became returns every card of it, and does the same to
// each (CR 712.21c, 730.3c), whether or not a commander among them went to the
// command zone.

const (
	cloudshiftOracle        = "6879f5ce-7a1b-4606-bad1-885779b0d456"
	staminaOracle           = "65756e6d-9825-4ed6-91c4-79f1e3bd4ae5"
	hallowedOracle          = "dcaaddee-00b1-495c-9161-40c91c900aac"
	otrimiSplitOracle       = "c5054364-2a19-4b70-869b-94d48b7b12c0"
	flickerwispReturnOracle = "b23a3d30-6b8e-4aad-890f-db0c3af43ace"
	journeyReturnOracle     = "4a080242-412d-4968-ad57-2667dab977f5"
	regrowthOracle          = "e6e4a8bd-5c40-4654-8de1-0da9afed90fd"
	returnMurderOracle      = "938b4e2c-88d9-4637-bc00-e228920c9a78"
	stoneName               = "The Mightstone and Weakstone"
	splitHost, splitTop     = "Host", "Otrimi, the Ever-Playful"
)

func returnTestCreature(g *game.Game, me *game.Player, commander bool) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Hero", TypeLine: "Legendary Creature — Elf", ManaCost: "{2}{G}",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID, IsCommander: commander,
	})
}

func castAt(t *testing.T, g *game.Game, name, typeLine, oracle string, target uuid.UUID) {
	t.Helper()
	var targets []game.TargetRef
	if target != uuid.Nil {
		targets = []game.TargetRef{{Kind: game.TargetCard, ID: target}}
	}
	effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, targets)
	effectstest.PassPriorityAroundTable(t, g)
}

// mutateOnto resolves a mutating creature spell over `host`.
func mutateOnto(t *testing.T, g *game.Game, me *game.Player, name string, commander bool, host uuid.UUID) uuid.UUID {
	t.Helper()
	id := effectstest.RprMutatorInHand(t, g, me.ID, game.Card{
		Name: name, TypeLine: "Creature — Nightmare Beast Elemental", OracleID: otrimiSplitOracle,
		ManaCost: "{3}{B}{G}{U}", Colors: []string{"B", "G", "U"}, Keywords: []string{"trample", "mutate"},
		Power: 6, Toughness: 6, IsCommander: commander,
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "hand", AlternativeCost: game.MutateKey,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}); err != nil {
		t.Fatal(err)
	}
	effectstest.ResolveMutate(t, g, me.ID, false)
	return id
}

// wantBack checks each named card is on the battlefield as its own permanent,
// or is not.
func wantBack(t *testing.T, g *game.Game, what string, want map[string]bool) {
	t.Helper()
	for name, back := range want {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Name == name {
				n++
			}
		}
		if (n == 1) != back || n > 1 {
			t.Errorf("%s: %d %q on the battlefield, want back = %v", what, n, name, back)
		}
	}
}

func answerOrderPrompts(t *testing.T, g *game.Game, who uuid.UUID) {
	t.Helper()
	for i := 0; i < 3 && effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, who) != nil; i++ {
		effectstest.AnswerOptionPick(t, g, who, 0)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestCloudshiftReturnsEveryCardOfAMutatedPermanent(t *testing.T) {
	for _, commander := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.PushVanillaCreature(g, me.ID, splitHost, 2, 2)
		mutateOnto(t, g, me, splitTop, commander, host)
		mutateOnto(t, g, me, "Third", false, host)
		castAt(t, g, "Cloudshift", "Instant", cloudshiftOracle, host)
		wantBack(t, g, "Cloudshift", map[string]bool{splitHost: true, splitTop: true, "Third": true})
	}
}

// The merged permanent is the token's object; only the cards can return
// (CR 111.8).
func TestCloudshiftReturnsTheCardsThatMutatedOntoAToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.PushToken(g, me.ID, game.Card{Name: "Beast", TypeLine: "Token Creature — Beast", Power: 3, Toughness: 3})
	mutateOnto(t, g, me, splitTop, false, host)
	castAt(t, g, "Cloudshift", "Instant", cloudshiftOracle, host)
	wantBack(t, g, "Cloudshift", map[string]bool{splitTop: true, "Beast": false})
}

// Flickerwisp's return finds the cards when it resolves, so one that has moved
// on, a commander in the command zone or a card since put elsewhere, is not
// followed and does not hide the others.
func TestFlickerwispReturnsEveryCardOfAMutatedPermanent(t *testing.T) {
	for _, c := range []struct {
		what            string
		hostIsCommander bool
		topIsCommander  bool
		topMoved        bool
		want            map[string]bool
	}{
		{"no commander", false, false, false, map[string]bool{splitHost: true, splitTop: true, "Third": true}},
		{"the permanent's own card sent home", true, false, false, map[string]bool{splitHost: false, splitTop: true, "Third": true}},
		{"a mutated commander sent home", false, true, false, map[string]bool{splitHost: true, splitTop: false, "Third": true}},
		{"a card exiled again since", false, false, true, map[string]bool{splitHost: true, splitTop: false, "Third": true}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: splitHost, TypeLine: "Creature — Elf", ManaCost: "{1}{G}",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, IsCommander: c.hostIsCommander,
		})
		top := mutateOnto(t, g, me, splitTop, c.topIsCommander, host)
		mutateOnto(t, g, me, "Third", false, host)
		castAt(t, g, "Flickerwisp", "Creature — Elemental", flickerwispReturnOracle, uuid.Nil)
		effectstest.PickTriggerTarget(t, g, me.ID, host)
		effectstest.PassPriorityAroundTable(t, g)
		if c.hostIsCommander || c.topIsCommander {
			effectstest.AnswerCommanderReturn(t, g, me.ID, true)
		}
		if c.topMoved {
			g.WithWriteLock(func() {
				if err := g.PutCardsIntoGraveyardKeyedForEffect([]uuid.UUID{top}, game.KeyedTail{}); err != nil {
					t.Fatal(err)
				}
				if err := g.ExileCardForEffect(top); err != nil {
					t.Fatal(err)
				}
			})
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		wantBack(t, g, c.what, c.want)
	}
}

// CR 903.3c: a permanent with a commander merged into it is a commander, so
// Tevesh Szat's +1 draws the third card for sacrificing it, wherever the
// commander is put.
func TestTeveshSzatDrawsThreeForAMergedCommander(t *testing.T) {
	for _, c := range []struct {
		commander, home bool
		want            int
	}{{false, false, 2}, {true, false, 3}, {true, true, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		tevesh := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Tevesh Szat, Doom of Fools", TypeLine: "Legendary Planeswalker — Szat",
			OracleID: "79a1783f-ea7e-4cdf-95f5-53b383d38c66", Owner: me.ID, Controller: me.ID,
			Counters: map[string]int{game.CounterLoyalty: 4},
		})
		host := effectstest.PushVanillaCreature(g, me.ID, splitHost, 2, 2)
		mutateOnto(t, g, me, splitTop, c.commander, host)
		effectstest.AuraSeedLibrary(me, 6)
		hand := me.Hand.Size()
		if err := g.ActivateCatalogAbility(me.ID, tevesh, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerOwnPermanents(t, g, me.ID, host)
		if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, me.ID) != nil {
			effectstest.AnswerOptionPick(t, g, me.ID, 0) // the two cards' order in the graveyard
		}
		if c.commander {
			effectstest.AnswerCommanderReturn(t, g, me.ID, c.home)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Size() - hand; got != c.want {
			t.Errorf("commander %v, sent home %v: drew %d, want %d", c.commander, c.home, got, c.want)
		}
	}
}

func TestFlickerwispReturnsBothCardsOfAMeldedPermanent(t *testing.T) {
	for _, commander := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		melded := meldUrza(t, g, me, commander)
		castAt(t, g, "Flickerwisp", "Creature — Elemental", flickerwispReturnOracle, uuid.Nil)
		effectstest.PickTriggerTarget(t, g, me.ID, melded)
		effectstest.PassPriorityAroundTable(t, g)
		if commander {
			effectstest.AnswerCommanderReturn(t, g, me.ID, true)
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		wantBack(t, g, "Flickerwisp", map[string]bool{"Urza, Lord Protector": !commander, stoneName: true})
	}
}

// Otherworldly Journey's own ruling example: each card has the counter.
func TestOtherworldlyJourneyPutsACounterOnEachCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.PushVanillaCreature(g, me.ID, splitHost, 2, 2)
	mutateOnto(t, g, me, splitTop, false, host)
	castAt(t, g, "Otherworldly Journey", "Instant — Arcane", journeyReturnOracle, host)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	wantBack(t, g, "Otherworldly Journey", map[string]bool{splitHost: true, splitTop: true})
	for _, c := range g.Battlefield.Cards {
		if (c.Name == splitHost || c.Name == splitTop) && c.Counters[game.CounterPlusOne] != 1 {
			t.Errorf("%s has counters %v, want one +1/+1", c.Name, c.Counters)
		}
	}
}

// Supernatural Stamina: "when this creature dies, return it tapped".
func TestADiesReturnFindsEveryCardOfAMutatedPermanent(t *testing.T) {
	for _, c := range []struct {
		what      string
		commander bool
		home      bool
	}{{"no commander", false, false}, {"the commander sent home", true, true}, {"the commander left there", true, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := returnTestCreature(g, me, c.commander)
		mutateOnto(t, g, me, splitTop, false, host)
		mutateOnto(t, g, me, "Third", false, host)
		castAt(t, g, "Supernatural Stamina", "Instant", staminaOracle, host)
		effectstest.CastCatalogSpell(t, g, "Murder", "Instant", returnMurderOracle, []game.TargetRef{{Kind: game.TargetCard, ID: host}})
		effectstest.PassPriorityAroundTable(t, g)
		if c.commander {
			effectstest.AnswerCommanderReturn(t, g, me.ID, c.home)
		}
		answerOrderPrompts(t, g, me.ID)
		wantBack(t, g, c.what, map[string]bool{"Test Hero": !c.home, splitTop: true, "Third": true})
		for _, card := range g.Battlefield.Cards {
			if (card.Name == splitTop || card.Name == "Third") && !card.Tapped {
				t.Errorf("%s: %s returned untapped", c.what, card.Name)
			}
		}
	}
}

// An effect that targets one card in a graveyard returns that card alone.
func TestRegrowthReturnsOnlyTheTargetedCardOfAMutatedPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.PushVanillaCreature(g, me.ID, splitHost, 2, 2)
	top := mutateOnto(t, g, me, splitTop, false, host)
	castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
	answerOrderPrompts(t, g, me.ID)
	castAt(t, g, "Regrowth", "Sorcery", regrowthOracle, host)
	if !me.Hand.Contains(host) || !me.Graveyard.Contains(top) {
		t.Errorf("host in hand %v, the other in the graveyard %v; want both", me.Hand.Contains(host), me.Graveyard.Contains(top))
	}
}

// CR 903.9c: the cards that are not the commander go where the move was going,
// the bottom of the library.
func TestATuckedCommanderLeavesTheOtherCardsOnTheBottom(t *testing.T) {
	t.Run("mutated", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.PushVanillaCreature(g, me.ID, splitHost, 2, 2)
		cmdr := mutateOnto(t, g, me, splitTop, true, host)
		third := mutateOnto(t, g, me, "Third", false, host)
		castAt(t, g, "Hallowed Burial", "Sorcery", hallowedOracle, uuid.Nil)
		effectstest.AnswerOptional(t, g, me, true)
		wantTucked(t, me, cmdr, host, third)
	})
	t.Run("melded", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		melded := meldUrza(t, g, me, true)
		// Urza, Planeswalker is no creature, so the move is asked for directly.
		g.WithWriteLock(func() {
			if err := g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{melded}, game.TuckOptions{ToBottom: true}, game.KeyedTail{}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.AnswerOptional(t, g, me, true)
		if me.Library.Cards[0].Name != stoneName {
			t.Errorf("the bottom card is %q, want %q", me.Library.Cards[0].Name, stoneName)
		}
	})
}

func wantTucked(t *testing.T, me *game.Player, cmdr uuid.UUID, rest ...uuid.UUID) {
	t.Helper()
	if !me.Command.Contains(cmdr) {
		t.Error("the commander is not in the command zone")
	}
	for i := range rest {
		if !slices.Contains(rest, me.Library.Cards[i].InstanceID) {
			t.Errorf("card %d from the bottom is %q, want one of the tucked cards", i, me.Library.Cards[i].Name)
		}
	}
}

func meldUrza(t *testing.T, g *game.Game, me *game.Player, commander bool) uuid.UUID {
	t.Helper()
	urza, _ := effectstest.PushUrzaPair(g, me.ID)
	effectstest.FindBattlefieldCardByID(g, urza).IsCommander = commander
	if err := effectstest.ActivateUrzaMeld(t, g, me, urza); err != nil {
		t.Fatal(err)
	}
	return effectstest.MeldedUrza(t, g).InstanceID
}

// The links survive a restore point between the exile and the return.
func TestADelayedReturnFindsEveryCardAfterARestore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := returnTestCreature(g, me, true)
	mutateOnto(t, g, me, splitTop, false, host)
	castAt(t, g, "Otherworldly Journey", "Instant — Arcane", journeyReturnOracle, host)
	effectstest.AnswerCommanderReturn(t, g, me.ID, true)
	g = effectstest.RestoreThroughJSON(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	wantBack(t, g, "restored", map[string]bool{"Test Hero": false, splitTop: true})
}

// #9706, CR 702.140e, 603.10a: a mutated permanent has
// every ability of the cards under it, so "when this creature dies" on one of
// them triggers, read off the permanent as it last was.

func mutatedOver(t *testing.T, g *game.Game, me *game.Player, name, oracle string) (host, top uuid.UUID) {
	t.Helper()
	host = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: "Creature — Beast", ManaCost: "{2}{G}",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	return host, mutateOnto(t, g, me, splitTop, false, host)
}

func TestADiesTriggerUnderAMutatedPermanentFires(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AuraSeedLibrary(me, 5)
	host, _ := mutatedOver(t, g, me, "Filigree Familiar", "b544f690-e4bf-4a5b-984d-9256518fd574")
	hand := me.Hand.Size()
	castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
	answerOrderPrompts(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d as the creature on Filigree Familiar died, want 1", got)
	}
}

// CR 730.3c: "return it" finds both cards.
func TestADiesReturnUnderAMutatedPermanentFindsBothCards(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		zone         game.ZoneKind
	}{
		{"Mortus Strider", "15af3bd0-022b-472e-b21e-29b925b7692b", game.ZoneHand},
		{"Infernal Vessel", "0e13c283-f462-441f-a8a5-0c75a59ff1d9", game.ZoneBattlefield},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host, top := mutatedOver(t, g, me, c.name, c.oracle)
		castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
		answerOrderPrompts(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{host, top} {
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != c.zone {
				t.Errorf("%s: a card of the mutated permanent is not in the %s", c.name, c.zone)
			}
		}
	}
}

// An ability-removing effect takes the merged abilities too.
func TestAMutatedPermanentThatLostItsAbilitiesHasNoDiesTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AuraSeedLibrary(me, 5)
	host, _ := mutatedOver(t, g, me, "Filigree Familiar", "b544f690-e4bf-4a5b-984d-9256518fd574")
	castAt(t, g, "Kenrith's Transformation", "Enchantment — Aura", "a492a323-df8a-40fd-bff0-50091baa7700", host)
	hand := me.Hand.Size()
	castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
	answerOrderPrompts(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 0 {
		t.Errorf("drew %d with its abilities gone, want 0", got)
	}
}
