package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_09_sue_valgavoth_test.go — Sue, Everlasting Dinosaur and Valgavoth,
// the Lifeline (S82 seam S8-09, #6479).

const (
	s809SueOracle       = "fd641846-ab14-40c3-9fe9-fa0745724f5c"
	s809ValgavothOracle = "81d8ba71-5412-4830-b0f7-cee52b1c0051"
	s809FossilizeRef    = "grant:sue-everlasting-dinosaur/fossilize:0:0"
)

func TestS809SueAndValgavothAreRegisteredFull(t *testing.T) {
	for _, id := range []string{s809SueOracle, s809ValgavothOracle} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, completeness %v, caveats %v", id, ok, spec.Completeness, spec.Caveats)
		}
	}
}

// s809Find is the card `id` in any zone, as it is now.
func s809Find(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var out game.Card
	found := false
	g.WithWriteLock(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			for _, c := range z.Cards {
				if c.InstanceID == id {
					out, found = c, true
				}
			}
		}
	})
	return out, found
}

func s809GraveCreature(g *game.Game, p *game.Player, name, cost string, power, toughness int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Beast", ManaCost: cost,
			Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID})
	})
	g.BumpLayerVersionForTest()
	return id
}

func TestS809SueGrantsFossilizeAtManaCostMinusTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Sue, Everlasting Dinosaur", "Legendary Creature — Dinosaur", s809SueOracle, false)
	beast := s809GraveCreature(g, me, "Old Beast", "{3}{G}{G}", 5, 5)
	cheap := s809GraveCreature(g, me, "Small Beast", "{1}{G}", 2, 2)
	ritual := effectstest.PushGraveyardCardWithTypeLineID(me, "Ritual", "Sorcery")
	g.BumpLayerVersionForTest()

	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.ActivateCatalogAbility(me.ID, beast, 0, game.ActivateAbilityParams{Strict: true, Ref: s809FossilizeRef}); err == nil {
		t.Fatal("fossilized for {G}{G}; the cost is {1}{G}{G}")
	}
	if err := g.ActivateCatalogAbility(me.ID, ritual, 0, game.ActivateAbilityParams{Strict: true, Ref: s809FossilizeRef}); err == nil {
		t.Fatal("a noncreature card has fossilize")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, beast, 0, game.ActivateAbilityParams{Strict: true, Ref: s809FossilizeRef}); err != nil {
		t.Fatalf("fossilize for {1}{G}{G}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(beast) {
		t.Fatal("the fossilized card is not on the battlefield")
	}
	c := effectstest.BattlefieldCardPtr(t, g, beast)
	if c.IsCreature() || !c.IsArtifact() {
		t.Errorf("the fossilized permanent: creature %v, artifact %v; want an artifact and not a creature", c.IsCreature(), c.IsArtifact())
	}
	if n := effectstest.CounterOn(g, beast, game.CounterFinality); n != 1 {
		t.Errorf("%d finality counters, want 1", n)
	}

	// {1}{G} minus {2}: the generic goes, the {G} stays (CR 118.7a).
	if err := g.ActivateCatalogAbility(me.ID, cheap, 0, game.ActivateAbilityParams{Strict: true, Ref: s809FossilizeRef}); err == nil {
		t.Fatal("fossilized {1}{G} minus {2} for nothing; the {G} stays")
	}
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, cheap, 0, game.ActivateAbilityParams{Strict: true, Ref: s809FossilizeRef}); err != nil {
		t.Fatalf("fossilize {1}{G} for {G}: %v", err)
	}
}

func TestS809SuesOwnFossilizeWorksFromTheGraveyardAtInstantSpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	sue := effectstest.PushCatalogGraveyardCard(opp, "Sue, Everlasting Dinosaur", "Legendary Creature — Dinosaur", s809SueOracle, 7, 6)
	_ = me
	// It is not the opponent's turn: fossilize has no timing restriction.
	g.WithWriteLock(func() { g.Turn.PriorityHolder = opp.Seat })
	effectstest.FloatMana(t, g, opp, "{R}{G}")
	if err := g.ActivateCatalogAbility(opp.ID, sue, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("Sue's fossilize was paid with {R}{G}")
	}
	effectstest.FloatMana(t, g, opp, "{W}")
	if err := g.ActivateCatalogAbility(opp.ID, sue, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Sue's own fossilize on another player's turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(sue) {
		t.Fatal("Sue did not return")
	}
	c := effectstest.BattlefieldCardPtr(t, g, sue)
	if c.IsCreature() || !c.IsArtifact() || c.Controller != opp.ID {
		t.Errorf("Sue: creature %v, artifact %v, controller is owner %v", c.IsCreature(), c.IsArtifact(), c.Controller == opp.ID)
	}
	if n := effectstest.CounterOn(g, sue, game.CounterFinality); n != 1 {
		t.Errorf("%d finality counters, want 1", n)
	}
}

func TestS809ValgavothPerpetuallyPumpsHandAndGraveyardCreaturesOnLifeGain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	valg := effectstest.PushCatalogPermanent(g, me.ID, "Valgavoth, the Lifeline", "Legendary Creature — Insect Angel", s809ValgavothOracle, false)
	inHand := uuid.New()
	spell := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: inHand, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	})
	dead := s809GraveCreature(g, me, "Dead Beast", "{2}{G}", 3, 3)
	before, _ := s809Find(g, valg)
	effectstest.GainLifeNow(t, g, valg, me, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	for name, want := range map[string]struct {
		id   uuid.UUID
		p, t int
	}{"hand Bear": {inHand, 3, 3}, "graveyard Beast": {dead, 4, 4}} {
		c, ok := s809Find(g, want.id)
		if !ok || c.CurrentPower() != want.p || c.CurrentToughness() != want.t {
			t.Errorf("%s is %d/%d, want %d/%d", name, c.CurrentPower(), c.CurrentToughness(), want.p, want.t)
		}
	}
	if c, _ := s809Find(g, valg); c.CurrentPower() != before.CurrentPower() {
		t.Errorf("Valgavoth itself went from %d to %d power (only cards in hand and graveyard change)", before.CurrentPower(), c.CurrentPower())
	}
}

func TestS809ValgavothCastsCreaturesFromTheGraveyardOnlyAfterLifeGain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	valg := effectstest.PushCatalogPermanent(g, me.ID, "Valgavoth, the Lifeline", "Legendary Creature — Insect Angel", s809ValgavothOracle, false)
	dead := s809GraveCreature(g, me, "Dead Beast", "{1}{G}", 2, 2)
	ritual := effectstest.PushGraveyardCardWithTypeLineID(me, "Ritual", "Sorcery")

	effectstest.FloatMana(t, g, me, "{C}{G}")
	if err := g.CastSpell(me.ID, dead, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err == nil {
		t.Fatal("cast a creature from the graveyard with no life gained this turn")
	}
	effectstest.GainLifeNow(t, g, valg, me, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, ritual, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err == nil {
		t.Fatal("cast a noncreature spell from the graveyard")
	}
	effectstest.FloatMana(t, g, me, "{C}{G}")
	if err := g.CastSpell(me.ID, dead, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err != nil {
		t.Fatalf("cast the creature from the graveyard after gaining life: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dead) {
		t.Fatal("the creature did not enter")
	}
	if n := effectstest.CounterOn(g, dead, game.CounterFinality); n != 1 {
		t.Errorf("%d finality counters, want 1", n)
	}
}

const s809FalkoOracle = "29aa8814-3c4b-4bee-ad50-e9cb3461628a"

func TestS809FalkoGrantsSpectacleAfterAVehicleHitsAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if spec, ok := effects.Lookup(s809FalkoOracle); !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Falko: registered %v, completeness %v, caveats %v", ok, spec.Completeness, spec.Caveats)
	}
	falko := effectstest.PushCatalogPermanent(g, me.ID, "Falko, Showoff Pilot", "Legendary Creature — Bird Pilot", s809FalkoOracle, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	vehicle := effectstest.B12Creature(g, me.ID, "Skiff", "Artifact Creature — Vehicle", 3, 3)
	spell := effectstest.PushHandCardWithManaCost(me, "Big Sorcery", "Sorcery", "{3}{R}")
	cast := func() error {
		return g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.GrantedAltCostSpectacle})
	}

	// An opponent lost life, but no Vehicle dealt them combat damage.
	s809CombatDamage(g, me.ID, bear, opp.ID, 2)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(bear, opp.ID, -2) })
	effectstest.FloatMana(t, g, me, "{C}{R}")
	if err := cast(); err == nil {
		t.Fatal("spectacle was offered with no Vehicle or Spacecraft having dealt combat damage to an opponent")
	}
	s809CombatDamage(g, me.ID, vehicle, opp.ID, 3)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(vehicle, opp.ID, -3) })
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.GrantedAltCostSpectacle}); err != nil {
		t.Fatalf("spectacle {1}{R} for {3}{R}: %v", err)
	}
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterOn(g, falko, game.CounterPlusOne); n != 1 {
		t.Errorf("Falko has %d +1/+1 counters, want 1", n)
	}
}

func TestS809FalkoSpectacleNeedsTheReducedCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	falko := effectstest.PushCatalogPermanent(g, me.ID, "Falko, Showoff Pilot", "Legendary Creature — Bird Pilot", s809FalkoOracle, false)
	vehicle := effectstest.B12Creature(g, me.ID, "Skiff", "Artifact Creature — Vehicle", 3, 3)
	spell := effectstest.PushHandCardWithManaCost(me, "Big Sorcery", "Sorcery", "{3}{R}")
	s809CombatDamage(g, me.ID, vehicle, opp.ID, 3)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(vehicle, opp.ID, -3) })
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.GrantedAltCostSpectacle}); err == nil {
		t.Fatal("{R} paid the spectacle cost {1}{R}")
	}
	// A spell cast for its mana cost does not trigger Falko.
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for the mana cost: %v", err)
	}
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterOn(g, falko, game.CounterPlusOne); n != 0 {
		t.Errorf("Falko has %d +1/+1 counters after a cast for the mana cost, want 0", n)
	}
}

// A spell Falko gave spectacle has that spectacle cost, so "if its spectacle
// cost was paid" holds for the granted cost as for the printed one (CR
// 702.137a; Herigast's emerge is read the same way).
func TestS809FalkosSpectacleCountsForCardsThatReadSpectacle(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, cost, oracle, pool string
		paid                               func(g *game.Game, me, opp *game.Player) bool
	}{
		{"Rafter Demon", "Creature — Demon", "{2}{B}{R}", "2e7a03ac-44bb-45f1-b209-85fc3b6e90d3", "{B}{R}",
			func(g *game.Game, _, opp *game.Player) bool { return effectstest.DiscardChoiceFor(g, opp.ID) != nil }},
		{"Rix Maadi Reveler", "Creature — Human Shaman", "{1}{R}", "bad5b8d4-9089-4ebd-8eaa-07552737c527", "{R}",
			func(g *game.Game, me, _ *game.Player) bool {
				return effectstest.DiscardChoiceFor(g, me.ID) == nil && me.Hand.Size() == 3
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			effectstest.PushCatalogPermanent(g, me.ID, "Falko, Showoff Pilot", "Legendary Creature — Bird Pilot", s809FalkoOracle, false)
			vehicle := effectstest.B12Creature(g, me.ID, "Skiff", "Artifact Creature — Vehicle", 3, 3)
			spell := effectstest.TrekB39Hand(g, me, tc.name, tc.typeLine, tc.cost, tc.oracle, 2, 2)
			s809CombatDamage(g, me.ID, vehicle, opp.ID, 3)
			g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(vehicle, opp.ID, -3) })
			effectstest.FloatMana(t, g, me, tc.pool)
			if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.GrantedAltCostSpectacle}); err != nil {
				t.Fatalf("cast for Falko's spectacle: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !tc.paid(g, me, opp) {
				t.Error("the granted spectacle cost was not read as its spectacle cost")
			}
		})
	}
}

// s809CombatDamage is the combat damage step's event for one creature
// `controller` controls dealing combat damage to `victim`, which is what the
// turn's combat-damage tally records. Driving a full combat would test the
// combat engine, not Falko.
func s809CombatDamage(g *game.Game, controller, creature, victim uuid.UUID, amount int) {
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Actor: controller, Source: creature, Target: victim, Amount: amount, Combat: true})
	})
}
