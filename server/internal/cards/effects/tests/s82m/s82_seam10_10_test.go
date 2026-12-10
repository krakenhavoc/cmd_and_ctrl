package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_10_test.go — S82 GAP10 seam S10-10 (#6479): choose-one spells
// that perform several modes. Far Out's "one or more modes", Your Wish Is
// My Command's additional mode, and a spell written for one mode (Rakdos
// Charm's switch) performing every mode it was cast with.

const (
	farOutOracle      = "562b4a2f-6bf4-4ed1-8391-e6a6c1bfa21e"
	yourWishOracle    = "47a6a5e9-61a2-45a8-b2b9-90d12d16658d"
	rakdosCharmOracle = "5e62b51d-faec-4aa0-9504-cf2c282d08ea"
	thermalFluxOracle = "90fe98df-4f87-49ff-b562-0ed51d1d3a1c"
)

func seam1010Full(t *testing.T, oracle string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec %s: %v (ok %v)", oracle, spec.Completeness, ok)
	}
}

func rakdosCharmInHand(p *game.Player) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: "Rakdos Charm", TypeLine: "Instant", ManaCost: "{B}{R}",
		OracleID: rakdosCharmOracle, Owner: p.ID, Controller: p.ID}
	p.Hand.PushTop(c)
	return c.InstanceID
}

// charmTable is a main phase with an opposing artifact and one creature of
// the caster's: Rakdos Charm's "Destroy target artifact" and "Each creature
// deals 1 damage to its controller" both have something to do.
func charmTable(t *testing.T, farOut bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if farOut {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Far Out", TypeLine: "Enchantment",
			ManaCost: "{2}{W}", OracleID: farOutOracle, Owner: me.ID, Controller: me.ID})
	}
	art := effectstest.B12Permanent(g, opp.ID, "Mox", "Artifact")
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	return g, me, art
}

func castCharm(g *game.Game, me *game.Player, art uuid.UUID, modes []int) error {
	charm := rakdosCharmInHand(me)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}{R}"); err != nil {
		return err
	}
	var targets []game.TargetRef
	for occ, m := range modes {
		if m == 1 {
			targets = append(targets, game.TargetRef{Kind: game.TargetCard, ID: art, Mode: occ, Slot: 0})
		}
	}
	return g.CastSpell(me.ID, charm, game.CastSpellParams{Modes: modes, Targets: targets, Strict: true})
}

func TestSeam1010FarOutChooseOneSpellPerformsEveryChosenMode(t *testing.T) {
	seam1010Full(t, farOutOracle)
	g, me, art := charmTable(t, true)
	life := effectstest.LifeOf(g, me.ID)
	if err := castCharm(g, me, art, []int{1, 2}); err != nil {
		t.Fatalf("Rakdos Charm with two modes under Far Out: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := g.LookupCardForEffect(art); ok && g.Battlefield.Contains(art) {
		t.Error("the artifact was not destroyed (the first mode)")
	}
	if got := effectstest.LifeOf(g, me.ID); got != life-1 {
		t.Errorf("life %d, want %d: the second mode's damage was dropped", got, life-1)
	}
}

func TestSeam1010WithoutFarOutChooseOneStaysOne(t *testing.T) {
	g, me, art := charmTable(t, false)
	if err := castCharm(g, me, art, []int{1, 2}); err == nil {
		t.Fatal("two modes of a choose-one spell were accepted without Far Out")
	}
}

func TestSeam1010FarOutRefusesAModeTwice(t *testing.T) {
	g, me, art := charmTable(t, true)
	if err := castCharm(g, me, art, []int{2, 2}); err == nil {
		t.Fatal("the same mode twice was accepted under Far Out")
	}
	// One mode, as printed, is still a legal choice.
	if err := castCharm(g, me, art, []int{2}); err != nil {
		t.Fatalf("one mode under Far Out: %v", err)
	}
}

func TestSeam1010FarOutThermalFluxDrawsOnce(t *testing.T) {
	g, me, _ := charmTable(t, true)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	plain := effectstest.B12Permanent(g, opp.ID, "Plain Rock", "Artifact")
	snowy := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Snow Rock",
		TypeLine: "Snow Artifact", Owner: opp.ID, Controller: opp.ID})
	flux := game.Card{InstanceID: uuid.New(), Name: "Thermal Flux", TypeLine: "Instant", ManaCost: "{U}",
		OracleID: thermalFluxOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(flux)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}"); err != nil {
		t.Fatal(err)
	}
	before := len(g.DelayedTriggers)
	if err := g.CastSpell(me.ID, flux.InstanceID, game.CastSpellParams{Modes: []int{0, 1}, Strict: true, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: plain, Mode: 0, Slot: 0},
		{Kind: game.TargetCard, ID: snowy, Mode: 1, Slot: 0},
	}}); err != nil {
		t.Fatalf("Thermal Flux with both modes: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var plainSnow, snowySnow bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		plainSnow = effectstest.FindBattlefieldCardByID(g, plain).HasSupertype("snow")
		snowySnow = effectstest.FindBattlefieldCardByID(g, snowy).HasSupertype("snow")
	})
	if !plainSnow || snowySnow {
		t.Errorf("snow after: plain %v, snowy %v; want both modes performed", plainSnow, snowySnow)
	}
	if got := len(g.DelayedTriggers) - before; got != 1 {
		t.Errorf("%d delayed draws, want 1: the text outside the bullets runs once", got)
	}
}

func TestSeam1010YourWishCastsAModalSpellWithAnAdditionalMode(t *testing.T) {
	seam1010Full(t, yourWishOracle)
	side := effectstest.OutsideCard("Rakdos Charm", "Instant")
	side.ManaCost, side.OracleID = "{B}{R}", rakdosCharmOracle
	g := effectstest.NewSideboardCatalogGame(t, 2, side, effectstest.OutsideCard("Bear Cub", "Creature — Bear"))
	me, opp := g.Seats[0], g.Seats[1]
	s8x11ToMain(t, g)
	art := effectstest.B12Permanent(g, opp.ID, "Mox", "Artifact")
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wish := game.Card{InstanceID: uuid.New(), Name: "Your Wish Is My Command", TypeLine: "Sorcery", ManaCost: "{1}{U}",
		OracleID: yourWishOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(wish)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, wish.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Your Wish Is My Command: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChooseCardsFor(g, me.ID)
	if pick == nil {
		t.Fatalf("no sideboard pick: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, pick); !effectstest.EqualNames(got, []string{"Rakdos Charm"}) {
		t.Fatalf("candidates %v, want only the instant", got)
	}
	charm := effectstest.SideCardID(me, "Rakdos Charm")
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{charm}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	offer := effectstest.KeywordCastPromptFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no cast offer: %+v", g.PendingChoices)
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}{R}"); err != nil {
		t.Fatal(err)
	}
	life := effectstest.LifeOf(g, me.ID)
	if err := g.CastForResolutionChoice(me.ID, offer.ID, charm, game.CastSpellParams{FromZone: "outside", Strict: true,
		Modes: []int{1, 2}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: art, Mode: 0, Slot: 0}}}); err != nil {
		t.Fatalf("cast Rakdos Charm with an additional mode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(art) {
		t.Error("the artifact was not destroyed")
	}
	if got := effectstest.LifeOf(g, me.ID); got != life-1 {
		t.Errorf("life %d, want %d: the additional mode was dropped", got, life-1)
	}
}

func TestSeam1010YourWishAllowsOnlyOneAdditionalMode(t *testing.T) {
	side := effectstest.OutsideCard("Rakdos Charm", "Instant")
	side.ManaCost, side.OracleID = "{B}{R}", rakdosCharmOracle
	g := effectstest.NewSideboardCatalogGame(t, 2, side)
	me, opp := g.Seats[0], g.Seats[1]
	s8x11ToMain(t, g)
	art := effectstest.B12Permanent(g, opp.ID, "Mox", "Artifact")
	wish := game.Card{InstanceID: uuid.New(), Name: "Your Wish Is My Command", TypeLine: "Sorcery", ManaCost: "{1}{U}",
		OracleID: yourWishOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(wish)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, wish.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChooseCardsFor(g, me.ID)
	charm := effectstest.SideCardID(me, "Rakdos Charm")
	if pick == nil || g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{charm}) != nil {
		t.Fatal("no pick")
	}
	offer := effectstest.KeywordCastPromptFor(g, me.ID)
	if offer == nil {
		t.Fatal("no offer")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}{R}"); err != nil {
		t.Fatal(err)
	}
	err := g.CastForResolutionChoice(me.ID, offer.ID, charm, game.CastSpellParams{FromZone: "outside", Strict: true,
		Modes: []int{0, 1, 2}, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID, Mode: 0, Slot: 0}, {Kind: game.TargetCard, ID: art, Mode: 1, Slot: 0}}})
	if err == nil || errors.Is(err, game.ErrGameNotActive) {
		t.Fatalf("three modes of a choose-one spell with one additional mode: %v, want refused", err)
	}
}
