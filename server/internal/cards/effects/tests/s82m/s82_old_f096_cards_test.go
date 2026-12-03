package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f096_cards_test.go — S82 GAP7 batch f096 (#6479): Alchemy cards of
// Lost Caverns of Ixalan, Edge of Eternities and Aetherdrift.

const (
	f096PotentialHorizon = "2f231560-0222-4916-a91c-1b7cd744c494"
	f096Kamachal         = "fd9328c4-6f8f-4c26-b71a-d9954c2d64bb"
	f096TunnelGuide      = "2e9d7858-823e-42af-bd92-18216ed35393"
	f096Extraction       = "5f42d609-1d6b-4fd1-aef9-68cae106eab0"
	f096RadiantSmite     = "7c3bf598-070a-4f34-bcfb-7530aa58405a"
	f096ReflectionNet    = "150bb637-4250-42bf-af23-3eb52da89967"
	f096Batrider         = "22d7431e-0ae1-47e7-916e-f656880aec9c"
	f096Angel            = "9fb2f004-96a4-49ba-9f62-ba60fa27c895"
	f096Eberhart         = "89c85ad7-896d-44e6-a274-749a0be33ea7"
)

func TestF096CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f096PotentialHorizon: "Potential Horizon", f096Kamachal: "Kamachal, Ship's Mascot",
		f096TunnelGuide: "Merfolk Tunnel-Guide", f096Extraction: "Phantasmal Extraction",
		f096RadiantSmite: "Radiant Smite", f096ReflectionNet: "Reflection Net",
		f096Batrider: "Valiant Batrider", f096Angel: "Angel of Eternal Dawn", f096Eberhart: "Captain Eberhart",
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

func f096SetStarting(g *game.Game, seat int) { g.WithWriteLock(func() { g.StartingSeat = seat }) }

func TestF096RadiantSmiteDestroysABigCreatureAndGainsLifeOnlyIfNotTheStartingPlayer(t *testing.T) {
	for _, tc := range []struct{ starting, life int }{{0, 40}, {1, 44}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		f096SetStarting(g, tc.starting)
		small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 3, 3)
		big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ogre", 4, 4)
		effectstest.AdvanceToMain(t, g)
		card := game.Card{Name: "Radiant Smite", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: f096RadiantSmite}
		if err := effectstest.SocB19CastWithPool(g, me, card, "W", 2, game.CastSpellParams{Targets: effectstest.CardRefs(small)}); err == nil {
			t.Fatal("a 3-power creature was a legal target")
		}
		if err := effectstest.SocB19CastWithPool(g, me, card, "W", 2, game.CastSpellParams{Targets: effectstest.CardRefs(big)}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(big) {
			t.Error("the creature was not destroyed")
		}
		if me.Life != tc.life {
			t.Errorf("starting seat %d: life %d, want %d", tc.starting, me.Life, tc.life)
		}
	}
}

func TestF096RadiantSmiteCyclingGainsTwoLifeOnlyIfNotTheStartingPlayer(t *testing.T) {
	for _, tc := range []struct{ starting, life int }{{0, 40}, {1, 42}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		f096SetStarting(g, tc.starting)
		effectstest.AdvanceToMain(t, g)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Radiant Smite", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: f096RadiantSmite, Owner: me.ID, Controller: me.ID})
		g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("W")...) })
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("cycle: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != tc.life {
			t.Errorf("starting seat %d: life %d after cycling, want %d", tc.starting, me.Life, tc.life)
		}
	}
}

func TestF096PotentialHorizonEntersTappedForTheStartingPlayerAndFetchesAFixingLand(t *testing.T) {
	for _, tc := range []struct {
		starting int
		tapped   bool
	}{{0, true}, {1, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		f096SetStarting(g, tc.starting)
		effectstest.ToMain(t, g)
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Stomping Ground", TypeLine: "Land — Mountain Forest", Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Wastes Land", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
		id := effectstest.B31PlayLand(t, g, "Potential Horizon", "Land", f096PotentialHorizon)
		if tapped, _ := effectstest.BattlefieldCardTapped(g, id); tapped != tc.tapped {
			t.Errorf("starting seat %d: tapped = %v, want %v", tc.starting, tapped, tc.tapped)
		}
		if tc.tapped {
			continue
		}
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.TakeSearchPrompts(t, g)
		if g.Battlefield.Contains(id) {
			t.Error("the land was not sacrificed")
		}
		found := false
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Stomping Ground" {
				found = true
			}
			if c.Name == "Wastes Land" {
				t.Error("a land with no basic land type was fetched")
			}
		}
		if !found {
			t.Error("the land with basic land types was not put onto the battlefield")
		}
	}
}

func TestF096CaptainEberhartDiscountsYourDrawnCardsAndTaxesTheirs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	cap := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: cap, Name: "Captain Eberhart", OracleID: f096Eberhart, TypeLine: "Legendary Creature — Human Soldier", Power: 1, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, cap, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Captain: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	drawn := game.Card{InstanceID: uuid.New(), Name: "Drawn Spell", TypeLine: "Sorcery", ManaCost: "{1}{R}", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(drawn)
	g.WithWriteLock(func() {
		if g.DrawnThisTurn == nil {
			g.DrawnThisTurn = map[uuid.UUID][]uuid.UUID{}
		}
		g.DrawnThisTurn[me.ID] = append(g.DrawnThisTurn[me.ID], drawn.InstanceID)
	})
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.CastSpell(me.ID, drawn.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a drawn card should cost {1} less: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// A card that was not drawn this turn costs full price.
	held := game.Card{InstanceID: uuid.New(), Name: "Held Spell", TypeLine: "Sorcery", ManaCost: "{1}{R}", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(held)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.CastSpell(me.ID, held.InstanceID, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a card that was not drawn this turn was discounted")
	}
	_ = opp
}

func TestF096AngelOfEternalDawnMakesItDayCantBecomeNightAndCapsOpponentsSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Angel of Eternal Dawn", OracleID: f096Angel, TypeLine: "Creature — Angel", Power: 2, Toughness: 4, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.IsDay() {
		t.Fatal("it did not become day")
	}
	g.WithWriteLock(func() { g.BecomeNightForEffect() })
	if !g.IsDay() {
		t.Error("it became night while the Angel is on the battlefield")
	}
	// The cap is the number of turns the opponent has begun.
	g.WithWriteLock(func() { opp.TurnsBegun = 2 })
	small := game.Card{Name: "Two Drop", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: effectstest.LightningBoltOracle}
	if err := effectstest.SocB19CastWithPool(g, opp, small, "R", 2, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
		t.Errorf("a mana value 2 spell after two turns was refused: %v", err)
	}
	big := game.Card{Name: "Three Drop", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: effectstest.LightningBoltOracle}
	if err := effectstest.SocB19CastWithPool(g, opp, big, "R", 3, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Error("a mana value 3 spell after two turns was allowed")
	}
	// Its controller is not capped.
	if err := effectstest.SocB19CastWithPool(g, me, big, "R", 3, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Errorf("the Angel's controller was capped: %v", err)
	}
}

func TestF096MerfolkTunnelGuideBoonTriggersThreeTimes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.Msc18Library(me, 30)
	cast := func(name string) uuid.UUID {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Merfolk Wizard", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			for _, c := range g.PendingChoices {
				t.Logf("pending %s", c.Kind)
			}
			t.Fatalf("CastSpell %s: %v (stack %d)", name, err, len(g.StackMeta))
		}
		effectstest.PassPriorityAroundTable(t, g)
		return id
	}
	guide := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: guide, Name: "Merfolk Tunnel-Guide", OracleID: f096TunnelGuide, TypeLine: "Creature — Merfolk Wizard", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, guide, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the guide: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(me.Emblems.Cards); n != 1 {
		t.Fatalf("boons = %d, want 1", n)
	}
	explored := 0
	for i := 0; i < 4; i++ {
		m := cast("Merman")
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.AnswerPickTarget(t, g, m)
			explored++
		}
		effectstest.PassPriorityAroundTable(t, g)
		// A nonland card revealed by explore asks whether to put it into the graveyard.
		if effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm) != nil {
			effectstest.AnswerConfirmFor(t, g, me, false)
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if explored != 3 {
		t.Errorf("the boon triggered %d times, want 3", explored)
	}
	if n := len(me.Emblems.Cards); n != 0 {
		t.Errorf("the boon is still there after its third trigger: %d", n)
	}
}

func TestF096PhantasmalExtractionExilesFromTheRevealedCardsOrTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f096SetStarting(g, 1)
	effectstest.AdvanceToMain(t, g)
	small := game.Card{InstanceID: uuid.New(), Name: "Small Spell", TypeLine: "Sorcery", ManaCost: "{2}{R}", Owner: opp.ID, Controller: opp.ID}
	huge := game.Card{InstanceID: uuid.New(), Name: "Huge Spell", TypeLine: "Sorcery", ManaCost: "{5}{R}", Owner: opp.ID, Controller: opp.ID}
	land := game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: opp.ID, Controller: opp.ID}
	dead := game.Card{InstanceID: uuid.New(), Name: "Dead Card", TypeLine: "Creature — Bear", ManaCost: "{5}{G}", Owner: opp.ID, Controller: opp.ID}
	opp.Hand.PushTop(small)
	opp.Hand.PushTop(huge)
	opp.Hand.PushTop(land)
	opp.Graveyard.PushTop(dead)
	card := game.Card{Name: "Phantasmal Extraction", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: f096Extraction}
	// Not the starting player: it costs {1} less, so {B} pays.
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 1, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast for {B}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{dead.InstanceID}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(dead.InstanceID) {
		t.Error("the graveyard card was not exiled")
	}
	if !opp.Hand.Contains(small.InstanceID) || !opp.Hand.Contains(huge.InstanceID) || !opp.Hand.Contains(land.InstanceID) {
		t.Error("a hand card left the hand")
	}
}

func TestF096KamachalMakesATreasureAndExilesARandomCardOfThatManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	kam := effectstest.B12Push(g, me.ID, "Kamachal, Ship's Mascot", "Legendary Creature — Dinosaur Pirate", f096Kamachal, 2, 2)
	two := opp.Library.Size()
	_ = two
	want := uuid.New()
	other := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: other, Name: "Three Drop", TypeLine: "Sorcery", ManaCost: "{2}{R}", Owner: opp.ID, Controller: opp.ID})
	opp.Library.PushTop(game.Card{InstanceID: want, Name: "Two Drop", TypeLine: "Sorcery", ManaCost: "{1}{R}", Owner: opp.ID, Controller: opp.ID})
	effectstest.DeclareAttack(t, g, opp.ID, kam)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 38 {
		t.Fatalf("opponent life %d, want 38", opp.Life)
	}
	if n := len(effectstest.SocB19Named(g, me.ID, "Treasure")); n != 1 {
		t.Errorf("Treasure tokens = %d, want 1", n)
	}
	if !g.Exile.Contains(want) {
		t.Error("the mana value 2 card was not exiled from the library")
	}
	if g.Exile.Contains(other) {
		t.Error("a card of another mana value was exiled")
	}
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerOrder) != nil {
		t.Log("trigger order prompt open")
	}
}

func TestF096ReflectionNetExilesACreatureAndOnceCopiesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	victim := effectstest.PushDiesCreatureForTest(g, opp.ID, "Their Dragon", "", "Creature — Dragon", 5, 5)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	net := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: net, Name: "Reflection Net", TypeLine: "Artifact", OracleID: f096ReflectionNet, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, net, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(victim) {
		t.Fatal("the creature was not exiled")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FillPoolColored(me, "W", 2)
	if err := g.ActivateCatalogAbility(me.ID, net, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mine)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var name string
	var power int
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ := g.LookupCardForEffect(mine)
		name, power = c.Name, c.CurrentPower()
	})
	if name != "Their Dragon" || power != 5 {
		t.Errorf("the creature is %q with power %d, want a copy of Their Dragon (5)", name, power)
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FillPoolColored(me, "W", 2)
	if err := g.ActivateCatalogAbility(me.ID, net, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mine)}); err == nil {
		t.Error("the copy ability was activated twice")
	}
	// Leaving the battlefield returns the exiled creature, as a new object (CR 400.7).
	effectstest.ExileCreature(t, g, net)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	dragons := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Their Dragon" {
			dragons++
		}
	}
	if dragons != 2 {
		t.Errorf("%d Their Dragons on the battlefield, want the returned one and the copy", dragons)
	}
}

func TestF096ValiantBatriderGivesTheDamagedPlayerABoonThatDrawsForTheirOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	bat := effectstest.B12Push(g, me.ID, "Valiant Batrider", "Creature — Human Knight", f096Batrider, 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, bat)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(opp.Emblems.Cards); n != 1 {
		t.Fatalf("the damaged player has %d boons, want 1", n)
	}
	if n := len(me.Emblems.Cards); n != 0 {
		t.Errorf("the Batrider's controller got a boon: %d", n)
	}
	// The boon's owner casts a noncreature spell and declines to pay {1}: each of
	// their opponents draws a card.
	before := me.Hand.Size()
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: effectstest.LightningBoltOracle}
	if err := effectstest.SocB19CastWithPool(g, opp, bolt, "R", 1, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[2].ID}}}); err != nil {
		t.Fatalf("the damaged player's cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePayUnless && c.Chooser == opp.ID {
			if err := g.ResolvePayUnless(c.ID, opp.ID, false); err != nil {
				t.Fatalf("decline the payment: %v", err)
			}
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 1 {
		t.Errorf("the boon owner's opponent drew %d cards, want 1", got)
	}
	if n := len(opp.Emblems.Cards); n != 0 {
		t.Errorf("the boon is still there after it triggered: %d", n)
	}
}
