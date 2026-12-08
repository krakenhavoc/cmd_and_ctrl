package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_06_cards_test.go — S82 seam S9-06 (#6479), player resources
// and designations II, batch h013, driven through the engine.

const (
	s906AcorneliaOracle    = "c4edcdc0-91de-410c-95dd-219efcef692a"
	s906BumbleflowerOracle = "fccab581-b198-46aa-97bb-b4ae5e97f7a4"
)

var s906MerchBooth = effectstest.PlaneFixture{Oracle: "d5ffad08-6601-4186-8b4f-2c22860f1b4d", Name: "The Merch Booth", TypeLine: "Plane — MagicCon"}

func TestS906CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s906AcorneliaOracle:    "Acornelia, Fashionable Filcher",
		s906MerchBooth.Oracle:  "The Merch Booth",
		s906BumbleflowerOracle: "Ms. Bumbleflower, No Longer Kind",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec.Name)
		}
	}
}

func s906Counters(g *game.Game, p *game.Player, kind string) int {
	n := 0
	g.ReadSnapshot(func() { n = p.Counters[kind] })
	return n
}

func s906Give(t *testing.T, g *game.Game, p *game.Player, kind string, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AddPlayerCounterForEffect(p.ID, kind, n); err != nil {
			t.Fatal(err)
		}
	})
}

// --- Acornelia, Fashionable Filcher ----------------------------------

func s906Acornelia(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, opp := effectstest.P7Table(t)
	acornelia := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Acornelia, Fashionable Filcher", TypeLine: "Legendary Creature — Squirrel",
		ManaCost: "{3}{B}", OracleID: s906AcorneliaOracle, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	return g, me, opp, acornelia
}

func s906SquirrelArt() *game.PrintedFacts {
	return &game.PrintedFacts{IllustrationID: "11111111-1111-4111-8111-111111111111", ArtTagged: true, ArtTags: []string{"squirrel", "tree"}}
}

// A spell with a squirrel in its art gets {A}; one whose art shows none, or
// whose art is not known, does not. A Squirrel you control entering gets
// {A}, and so does one dying; an opponent's Squirrel does neither.
func TestAcorneliaGetsAcornsFromSquirrelArtAndSquirrels(t *testing.T) {
	g, me, opp, _ := s906Acornelia(t)
	// A Squirrel creature spell whose art shows a squirrel: two acorns (the
	// cast and the Squirrel entering).
	sq := effectstest.CastFromHand(t, g, game.Card{Name: "Squirrel Spell", TypeLine: "Creature — Squirrel", ManaCost: "{G}",
		Power: 1, Toughness: 1, Printed: s906SquirrelArt()}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 2 {
		t.Fatalf("acorns after a squirrel-art Squirrel %d, want 2", got)
	}
	// A spell whose art shows no squirrel, and one whose art is unknown.
	for _, printed := range []*game.PrintedFacts{
		{IllustrationID: "22222222-2222-4222-8222-222222222222", ArtTagged: true, ArtTags: []string{"tree"}},
		{IllustrationID: "33333333-3333-4333-8333-333333333333"},
		nil,
	} {
		effectstest.CastFromHand(t, g, game.Card{Name: "Plain Spell", TypeLine: "Artifact", ManaCost: "{1}", Printed: printed}, game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := s906Counters(g, me, effects.CounterAcorn); got != 2 {
		t.Fatalf("acorns after spells with no squirrel art %d, want 2", got)
	}
	// The Squirrel dies: one more.
	effectstest.KillCreature(t, g, me.ID, sq)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 3 {
		t.Fatalf("acorns after a Squirrel died %d, want 3", got)
	}
	// An opponent's Squirrel enters and dies: nothing.
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Squirrel",
		TypeLine: "Creature — Squirrel", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	effectstest.KillCreature(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 3 {
		t.Fatalf("acorns after an opponent's Squirrel died %d, want 3", got)
	}
	if got := s906Counters(g, opp, effects.CounterAcorn); got != 0 {
		t.Fatalf("the opponent has %d acorns", got)
	}
}

// Acornelia is a Squirrel: she gets you {A} as she dies.
func TestAcorneliaHerselfDyingGetsAnAcorn(t *testing.T) {
	g, me, _, acornelia := s906Acornelia(t)
	effectstest.KillCreature(t, g, me.ID, acornelia)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s906Counters(g, me, effects.CounterAcorn); got != 1 {
		t.Fatalf("acorns after Acornelia died %d, want 1", got)
	}
}

// "{2}{B}, Pay X {A}: Target creature gets -X/-X" spends exactly X acorns;
// X may not exceed what you have (CR 118.3), and a refused activation spends
// nothing. "{G}, Pay X {A}" pumps by X.
func TestAcorneliaPaysXAcorns(t *testing.T) {
	g, me, opp, acornelia := s906Acornelia(t)
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ogre",
		TypeLine: "Creature — Ogre", Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID})
	s906Give(t, g, me, effects.CounterAcorn, 3)
	at := []game.TargetRef{{Kind: game.TargetCard, ID: victim}}
	err := g.ActivateCatalogAbility(me.ID, acornelia, 0, game.ActivateAbilityParams{XValue: 4, Targets: at})
	if !errors.Is(err, game.ErrInsufficientPlayerCounters) {
		t.Fatalf("X=4 with 3 acorns: err = %v, want ErrInsufficientPlayerCounters", err)
	}
	if got := s906Counters(g, me, effects.CounterAcorn); got != 3 {
		t.Fatalf("a refused activation left %d acorns, want 3", got)
	}
	if !game.AbilityCost(effects.PayXPlayerCounters(effects.CounterAcorn)).DemandsX() {
		t.Fatal("Pay X {A} does not demand an X")
	}
	effectstest.P7Activate(t, g, me, acornelia, 0, game.ActivateAbilityParams{XValue: 2, Targets: at})
	if got := s906Counters(g, me, effects.CounterAcorn); got != 1 {
		t.Fatalf("acorns after paying X=2: %d, want 1", got)
	}
	if p, tg := effectstest.EffectivePower(t, g, victim), effectstest.EffectiveToughness(t, g, victim); p != 2 || tg != 2 {
		t.Fatalf("Ogre %d/%d after -2/-2, want 2/2", p, tg)
	}
	effectstest.P7Activate(t, g, me, acornelia, 1, game.ActivateAbilityParams{XValue: 1,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: acornelia}}})
	if got := s906Counters(g, me, effects.CounterAcorn); got != 0 {
		t.Fatalf("acorns after paying X=1: %d, want 0", got)
	}
	if p := effectstest.EffectivePower(t, g, acornelia); p != 4 {
		t.Fatalf("Acornelia power %d after +1/+1, want 4", p)
	}
	// X=0 with no acorns is a legal payment of nothing.
	effectstest.P7Activate(t, g, me, acornelia, 1, game.ActivateAbilityParams{XValue: 0,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: acornelia}}})
}

// --- The Merch Booth ---------------------------------------------------

func s906Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for range 12 {
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 {
			return
		}
	}
}

func s906RollPlanarDie(t *testing.T, g *game.Game, roller uuid.UUID, face string) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: face})
	})
	g.RunStateChecksForTest()
	s906Settle(t, g)
}

// Rolling the planar die, any face, gets the planar controller ❖; another
// player's roll, or an ordinary die, gets nothing.
func TestMerchBoothRollingThePlanarDieGetsMerch(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s906MerchBooth)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	s906RollPlanarDie(t, g, me.ID, game.PlanarFaceBlank)
	s906RollPlanarDie(t, g, me.ID, game.PlanarFaceChaos)
	if got := s906Counters(g, me, effects.CounterMerch); got != 2 {
		t.Fatalf("❖ after two planar rolls %d, want 2", got)
	}
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6}) })
	g.RunStateChecksForTest()
	s906Settle(t, g)
	s906RollPlanarDie(t, g, opp.ID, game.PlanarFaceBlank)
	if got := s906Counters(g, me, effects.CounterMerch); got != 2 {
		t.Fatalf("❖ after an ordinary roll and an opponent's roll %d, want 2", got)
	}
	if got := s906Counters(g, opp, effects.CounterMerch); got != 0 {
		t.Fatalf("the opponent has %d ❖", got)
	}
}

// Planeswalking here gets ❖; so does the planar controller's upkeep.
func TestMerchBoothPlaneswalkingHereAndYourUpkeepGetMerch(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s906MerchBooth)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
		c, err := g.PlanarDeck.Remove(effectstest.PlaneID(g, s906MerchBooth.Oracle))
		if err != nil {
			t.Fatalf("The Merch Booth is not in the planar deck: %v", err)
		}
		g.PlanarDeck.PushTop(c)
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	s906Settle(t, g)
	if got := s906Counters(g, me, effects.CounterMerch); got != 1 {
		t.Fatalf("❖ after planeswalking here %d, want 1", got)
	}
	// The next player's upkeep: they are the planar controller now.
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 0; !(g.Turn.Step == game.StepUpkeep && g.Seats[g.Turn.ActiveSeat].ID == next.ID); i++ {
		if i > 40 {
			t.Fatal("never reached the next player's upkeep")
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	s906Settle(t, g)
	if got := s906Counters(g, next, effects.CounterMerch); got != 1 {
		t.Fatalf("❖ after the next player's upkeep %d, want 1", got)
	}
	if got := s906Counters(g, me, effects.CounterMerch); got != 1 {
		t.Fatalf("❖ of the previous planar controller %d, want 1", got)
	}
}

// The ❖ abilities spend that many ❖, only the planar controller may
// activate them, and only during their turn.
func TestMerchBoothSpendsMerch(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, s906MerchBooth)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); !errors.Is(err, game.ErrInsufficientPlayerCounters) {
		t.Fatalf("❖ with none: err = %v, want ErrInsufficientPlayerCounters", err)
	}
	s906Give(t, g, me, effects.CounterMerch, 7)
	s906Give(t, g, opp, effects.CounterMerch, 4)
	if err := g.ActivateCatalogAbility(opp.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a player who is not the planar controller spent ❖ on the opponent's turn")
	}
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("❖ ❖ ❖ ❖: %v", err)
	}
	s906Settle(t, g)
	if got := me.Hand.Size() - hand; got != 2 {
		t.Fatalf("drew %d, want 2", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("❖ ❖: %v", err)
	}
	s906Settle(t, g)
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("❖: %v", err)
	}
	s906Settle(t, g)
	if got := s906Counters(g, me, effects.CounterMerch); got != 0 {
		t.Fatalf("❖ left %d, want 0", got)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Food"); n != 1 {
		t.Fatalf("%d Foods, want 1", n)
	}
	var fblthp *game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == me.ID && c.IsToken() && c.Name == "Fblthp" {
			fblthp = c
		}
	}
	if fblthp == nil {
		t.Fatal("no Fblthp token")
	}
	if !fblthp.IsCreature() || !fblthp.IsArtifact() || !fblthp.HasSubtype("Toy") || fblthp.Power != 1 || fblthp.Toughness != 1 || len(fblthp.Colors) != 0 {
		t.Fatalf("Fblthp is %s %d/%d %v, want a 1/1 colorless Toy artifact creature", fblthp.TypeLine, fblthp.Power, fblthp.Toughness, fblthp.Colors)
	}
	if got := s906Counters(g, opp, effects.CounterMerch); got != 4 {
		t.Fatalf("the opponent's ❖ %d, want 4", got)
	}
}

// --- Ms. Bumbleflower, No Longer Kind -----------------------------------

const s906BumbleflowerTL = "Legendary Creature — Rabbit Horror"

func s906Poison(g *game.Game, p *game.Player) int {
	return s906Counters(g, p, game.CounterPoison)
}

func s906CastFiller(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastFromHand(t, g, game.Card{Name: "Filler Trinket", TypeLine: "Artifact", ManaCost: "{1}"}, game.CastSpellParams{})
	for range 4 {
		effectstest.PassPriorityAroundTable(t, g)
	}
}

// "When Ms. Bumbleflower enters, you become the head chef."
func TestBumbleflowerMakesYouTheHeadChef(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Ms. Bumbleflower, No Longer Kind", s906BumbleflowerTL, s906BumbleflowerOracle, nil)
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !g.IsHeadChefForEffect(me.ID) {
		t.Fatalf("head chef = %v, want the caster", g.HeadChef)
	}
}

// Each spell you cast makes each opponent blight 1, and the blighted
// creature loses flying until end of turn. The second spell this turn
// poisons each opponent while you're the head chef, and only then.
func TestBumbleflowerBlightsAndPoisonsOnTheSecondSpellAsHeadChef(t *testing.T) {
	for _, chef := range []bool{true, false} {
		g, me, opp, _ := s906Acornelia(t) // a main-phase table
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ms. Bumbleflower, No Longer Kind",
			TypeLine: s906BumbleflowerTL, ManaCost: "{2}{B}{R}", OracleID: s906BumbleflowerOracle, Power: 5, Toughness: 1,
			Owner: me.ID, Controller: me.ID})
		if chef {
			g.WithWriteLock(func() {
				if err := g.BecomeHeadChefForEffect(me.ID); err != nil {
					t.Fatal(err)
				}
			})
		}
		bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Big Bird",
			TypeLine: "Creature — Bird", Power: 3, Toughness: 3, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
		s906CastFiller(t, g)
		if c := effectstest.FindBattlefieldCardForTest(g, bird); c == nil || c.Counters[game.CounterMinusOne] != 1 {
			t.Fatal("the Bird was not blighted")
		}
		if effectstest.HasEffectiveKeyword(t, g, bird, "flying") {
			t.Fatal("the blighted creature kept flying")
		}
		if got := s906Poison(g, opp); got != 0 {
			t.Fatalf("poison after the first spell %d, want 0", got)
		}
		s906CastFiller(t, g)
		want := 0
		if chef {
			want = 1
		}
		for _, p := range g.Seats {
			if p.ID == me.ID {
				if got := s906Poison(g, p); got != 0 {
					t.Fatalf("you got %d poison", got)
				}
				continue
			}
			if got := s906Poison(g, p); got != want {
				t.Fatalf("head chef %v: an opponent has %d poison after the second spell, want %d", chef, got, want)
			}
		}
		// The third spell poisons nobody.
		s906CastFiller(t, g)
		if got := s906Poison(g, opp); got != want {
			t.Fatalf("head chef %v: poison after the third spell %d, want %d", chef, got, want)
		}
	}
}
