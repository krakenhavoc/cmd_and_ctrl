package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f093_cards_test.go — S82 GAP7 batch f093 (#6479): Alchemy
// Aetherdrift, Brothers' War and Duskmourn-adjacent rows.

const (
	f093LonelyEnd       = "2df9d8c4-f884-4a4d-a1e8-d8b1172344e4"
	f093Patchplate      = "a266e841-429c-4b1d-afa3-acda187c5a0b"
	f093SylvanSmite     = "ebcd03ea-04b2-415f-a2d1-afe442e4d014"
	f093BailOut         = "37e4b9fe-e90a-4c65-8ad7-8db603230a89"
	f093DeviantSkytech  = "c34ba73f-9c9a-4f54-b0ad-3e3c12a27ea6"
	f093GoblinCrash     = "62741e6b-9412-4272-8b92-72e2e9162ce6"
	f093RisingChicane   = "27c2fa16-2f86-4c54-bdc0-d13850e3b717"
	f093Sala            = "1fd733a3-95bb-4b23-920e-e3f48a824fa5"
	f093Speedbrood      = "fbba3b02-76d7-4d08-9dbd-824bc63d2222"
	f093UnforgivingOver = "39d250a0-3605-4372-ad9d-bea7fa9308b0"
)

func TestF093CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f093LonelyEnd: "Lonely End", f093Patchplate: "Patchplate Resolute", f093SylvanSmite: "Sylvan Smite",
		f093BailOut: "Bail Out", f093DeviantSkytech: "Deviant Skytech", f093GoblinCrash: "Goblin Crash Pilot",
		f093RisingChicane: "Rising Chicane", f093Sala: "Sala, Deck Boss", f093Speedbrood: "Speedbrood Stalker",
		f093UnforgivingOver: "Unforgiving Overtake",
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

func f093SetStarting(g *game.Game, seat int) { g.WithWriteLock(func() { g.StartingSeat = seat }) }

func TestF093UnforgivingOvertakeCostsOneLessOnlyIfYouWereNotTheStartingPlayer(t *testing.T) {
	for _, tc := range []struct {
		starting int
		paid     int
		ok       bool
	}{{starting: 0, paid: 2, ok: false}, {starting: 0, paid: 3, ok: true}, {starting: 1, paid: 2, ok: true}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		f093SetStarting(g, tc.starting)
		victim := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
		effectstest.AdvanceToMain(t, g)
		card := game.Card{Name: "Unforgiving Overtake", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: f093UnforgivingOver}
		err := effectstest.SocB19CastWithPool(g, me, card, "B", tc.paid, game.CastSpellParams{Targets: effectstest.CardRefs(victim)})
		if (err == nil) != tc.ok {
			t.Fatalf("starting seat %d, paid %d: err %v, want ok=%v", tc.starting, tc.paid, err, tc.ok)
		}
		if !tc.ok {
			continue
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(victim) {
			t.Error("the creature was not destroyed")
		}
		if opp.Life != 38 {
			t.Errorf("the creature's controller has %d life, want 38", opp.Life)
		}
	}
}

func TestF093UnforgivingOvertakeTargetsAVehicleAndNotALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f093SetStarting(g, 1)
	veh := effectstest.B12Creature(g, opp.ID, "Their Ride", "Artifact — Vehicle", 3, 3)
	land := effectstest.B12Creature(g, opp.ID, "Their Forest", "Land", 0, 0)
	effectstest.AdvanceToMain(t, g)
	card := game.Card{Name: "Unforgiving Overtake", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: f093UnforgivingOver}
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 3, game.CastSpellParams{Targets: effectstest.CardRefs(land)}); err == nil {
		t.Fatal("a land was a legal target")
	}
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 3, game.CastSpellParams{Targets: effectstest.CardRefs(veh)}); err != nil {
		t.Fatalf("a Vehicle was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(veh) {
		t.Error("the Vehicle was not destroyed")
	}
}

func TestF093SylvanSmiteGrowsYourCreatureOnlyIfYouWereNotTheStartingPlayer(t *testing.T) {
	for _, tc := range []struct{ starting, wantPower int }{{0, 2}, {1, 3}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		f093SetStarting(g, tc.starting)
		mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
		effectstest.CastCatalogSpell(t, g, "Sylvan Smite", "Instant", f093SylvanSmite, effectstest.CardRefs(mine, theirs))
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.PowerOf(t, g, mine); got != tc.wantPower {
			t.Errorf("starting seat %d: power %d, want %d", tc.starting, got, tc.wantPower)
		}
		if tc.wantPower == 3 && g.Battlefield.Contains(theirs) {
			t.Error("the grown 3/3 bite should kill the 3/3")
		}
		if tc.wantPower == 2 && !g.Battlefield.Contains(theirs) {
			t.Error("a 2-power bite should not kill the 3/3")
		}
	}
}

func TestF093LonelyEndGainsLifeOnlyIfYouWereNotTheStartingPlayer(t *testing.T) {
	for _, tc := range []struct{ starting, life int }{{0, 40}, {1, 43}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		f093SetStarting(g, tc.starting)
		victim := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
		effectstest.AdvanceToMain(t, g)
		hand := game.Card{Name: "Lonely End", TypeLine: "Instant", OracleID: f093LonelyEnd, ManaCost: "{1}{B}", Owner: me.ID, Controller: me.ID, InstanceID: uuid.New()}
		me.Hand.PushTop(hand)
		if err := g.CastSpell(me.ID, hand.InstanceID, game.CastSpellParams{Modes: []int{0}, Targets: effectstest.CardRefs(victim)}); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(victim) {
			t.Error("the creature survived -3/-3")
		}
		if me.Life != tc.life {
			t.Errorf("starting seat %d: life %d, want %d", tc.starting, me.Life, tc.life)
		}
	}
}

func TestF093RisingChicaneEntersTappedOnlyForTheStartingPlayer(t *testing.T) {
	for _, tc := range []struct {
		starting   int
		wantTapped bool
	}{{0, true}, {1, false}} {
		g := effectstest.NewCatalogGame(t)
		f093SetStarting(g, tc.starting)
		id := effectstest.CastAndResolveCreature(t, g, "Rising Chicane", "Artifact Land", f093RisingChicane)
		effectstest.PassPriorityAroundTable(t, g)
		tapped, found := effectstest.BattlefieldCardTapped(g, id)
		if !found {
			t.Fatal("the land is not on the battlefield")
		}
		if tapped != tc.wantTapped {
			t.Errorf("starting seat %d: tapped = %v, want %v", tc.starting, tapped, tc.wantTapped)
		}
	}
}

func TestF093DeviantSkytechMakesTwoThoptersWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastAndResolveCreature(t, g, "Deviant Skytech", "Enchantment", f093DeviantSkytech)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.SocB19Named(g, me.ID, "Thopter")); n != 2 {
		t.Errorf("Thopter tokens = %d, want 2", n)
	}
}

func TestF093PatchplateResoluteBoonPutsACounterOnTheNextCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastAndResolveCreature(t, g, "Patchplate Resolute", "Artifact Creature — Soldier", f093Patchplate)
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.CastAndResolveCreature(t, g, "Grizzly Bears", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("the creature has %d +1/+1 counters, want 1", n)
	}
	bear2 := effectstest.CastAndResolveCreature(t, g, "Grizzly Bears", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bear2, game.CounterPlusOne); n != 0 {
		t.Errorf("the boon is one-time: second creature has %d counters", n)
	}
	_ = me
}

func TestF093SpeedbroodStalkerSacrificesTheChosenPermanentAfterTheirOwnChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "Ogre A", "Creature — Ogre", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Ogre B", "Creature — Ogre", 2, 2)
	c := effectstest.B12Creature(g, opp.ID, "Ogre C", "Creature — Ogre", 2, 2)
	effectstest.CastAndResolveCreature(t, g, "Speedbrood Stalker", "Creature — Insect Assassin", f093Speedbrood)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	f093AnswerPermanents(t, g, me.ID, c)
	effectstest.AnswerSacrifice(t, g, opp.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(c) {
		t.Errorf("A on battlefield %v, C on battlefield %v: both should be sacrificed", g.Battlefield.Contains(a), g.Battlefield.Contains(c))
	}
	if !g.Battlefield.Contains(b) {
		t.Error("B was sacrificed too")
	}
}

func TestF093SpeedbroodStalkerSacrificesNothingMoreIfTheyGaveUpTheChosenOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "Ogre A", "Creature — Ogre", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Ogre B", "Creature — Ogre", 2, 2)
	effectstest.CastAndResolveCreature(t, g, "Speedbrood Stalker", "Creature — Insect Assassin", f093Speedbrood)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	f093AnswerPermanents(t, g, me.ID, a)
	effectstest.AnswerSacrifice(t, g, opp.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) {
		t.Error("A should be sacrificed")
	}
	if !g.Battlefield.Contains(b) {
		t.Error("B was sacrificed: the chosen permanent was already gone")
	}
}

// f093AnswerPermanents answers the open "choose permanents" prompt of a player.
func f093AnswerPermanents(t *testing.T, g *game.Game, chooser uuid.UUID, picks ...uuid.UUID) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTheirPermanents && c.Chooser == chooser {
			if err := g.ResolveTheirPermanents(c.ID, chooser, picks); err != nil {
				t.Fatalf("ResolveTheirPermanents: %v", err)
			}
			return
		}
	}
	t.Fatal("no permanents prompt is open")
}

func TestF093GoblinCrashPilotSacrificesTheVehicleAtTheEndStepAndItDealsItsPower(t *testing.T) {
	s := effectstest.NewCrewScene(t)
	effectstest.ToMain(t, s.G)
	g := s.G
	copter := effectstest.PushVehicleForTest(g, s.Me.ID, "Smuggler's Copter", effectstest.SmugglersCopterOracle, 3, 3)
	pilot := effectstest.PushDiesCreatureForTest(g, s.Me.ID, "Goblin Crash Pilot", f093GoblinCrash, "Creature — Goblin Pilot", 2, 1)
	effectstest.CrewBy(t, g, s.Me.ID, copter, pilot)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(copter) {
		t.Fatal("the Vehicle left before the end step")
	}
	for i := 0; g.Turn.Step != game.StepEnd && i < 20; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, s.Opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(copter) {
		t.Error("the Vehicle was not sacrificed at the end step")
	}
	if s.Opp.Life != 37 {
		t.Errorf("opponent life %d, want 37 (the Copter's 3 power)", s.Opp.Life)
	}
}

func TestF093BailOutReturnsTheDyingCreatureTappedAndPingsEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.PushDiesCreatureForTest(g, me.ID, "My Bear", "", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Bail Out", "Instant", f093BailOut, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the creature did not return to the battlefield")
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, bear); !tapped {
		t.Error("the creature returned untapped")
	}
	if opp.Life != 39 {
		t.Errorf("opponent life %d, want 39", opp.Life)
	}
	// The grant lasted until end of turn only for the first object: it died once, and the returned creature is a new object.
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the returned creature is a new object and has no grant")
	}
}

func TestF093SalaGivesHasteToCreaturesWithExhaustAndCopiesExhaustAbilities(t *testing.T) {
	const knuckleblade = "e4751e45-8bb6-4f21-9659-cc8c1eb22456"
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	racer := effectstest.PushDiesCreatureForTest(g, me.ID, "Audacious Knuckleblade", knuckleblade, "Creature — Elf Pilot", 3, 3)
	plain := effectstest.PushDiesCreatureForTest(g, me.ID, "Plain Bear", "", "Creature — Bear", 2, 2)
	hasHaste := func(id uuid.UUID) bool { return effectstest.HasEffectiveKeyword(t, g, id, "haste") }
	sala := effectstest.CastAndResolveCreature(t, g, "Sala, Deck Boss", "Legendary Creature — Squid Pirate", f093Sala)
	effectstest.PassPriorityAroundTable(t, g)
	if !hasHaste(racer) {
		t.Error("a creature with an exhaust ability did not gain haste")
	}
	if hasHaste(plain) {
		t.Error("a creature without an exhaust ability gained haste")
	}
	_ = sala
	rhino := effectstest.PushDiesCreatureForTest(g, me.ID, "Rough Rhino Cavalry", "3ac94b28-4b0a-4121-99b9-9cd7dff7948c", "Creature — Rhino Pilot", 8, 8)
	if err := g.ActivateCatalogAbility(me.ID, rhino, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate exhaust ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, rhino, game.CounterPlusOne); n != 4 {
		t.Errorf("the Rhino has %d +1/+1 counters, want 4 (the ability and its copy)", n)
	}
}
