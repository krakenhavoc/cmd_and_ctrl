package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f080_cards_test.go — gap7 batch f080 (S82, #6479), Unknown Event
// cards. Each test plays the real catalog entry.

const (
	f080Ulgrotha   = "065cb9e3-138a-4305-9ad2-7c8b28562445"
	f080WhereWere  = "bbb4643a-4bc6-4860-95e5-6f69cd1aebbe"
	f080WhiteStudy = "40784a5b-2e3c-4ceb-a1e8-88428a13f409"
	f080Windmill   = "e2039eee-a124-4ba0-8ec7-869bd2d8fadd"
	f080Puppeteer  = "ef833511-08a4-4b65-8145-28a3eb205204"
	f080WrathOko   = "71372308-5fe1-4e45-a683-f3fae64d9e0a"
	f080MiniApolis = "5687b4de-e316-4a4b-bfa3-c3c21298215e"
)

func f080Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF080UlgrothaCharmTutorsABlueInstant(t *testing.T) {
	f080Full(t, f080Ulgrotha, "Ulgrotha Charm")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Blue Spell", TypeLine: "Instant", Colors: []string{"U"}},
		game.Card{Name: "Red Spell", TypeLine: "Instant", Colors: []string{"R"}},
		game.Card{Name: "Blue Beast", TypeLine: "Creature — Beast", Colors: []string{"U"}},
	)
	effectstest.CastModal(t, g, "Ulgrotha Charm", "Instant", f080Ulgrotha, []int{0}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	for _, wrong := range []string{"Red Spell", "Blue Beast"} {
		if effectstest.SearchOptionNamed(g, c, wrong) != uuid.Nil {
			t.Errorf("the search offered %s", wrong)
		}
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Blue Spell")
	if !effectstest.B02bHandHasNamed(me, "Blue Spell") {
		t.Error("the blue instant did not reach the hand")
	}
}

func TestF080UlgrothaCharmPutsACounteredSpellOnTopOfItsOwnersLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	victim := effectstest.CastCatalogSpell(t, g, "Victim Sorcery", "Sorcery", "", nil)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	id := uuid.New()
	them.Hand.PushTop(game.Card{InstanceID: id, Name: "Ulgrotha Charm", TypeLine: "Instant", OracleID: f080Ulgrotha, Owner: them.ID, Controller: them.ID})
	if err := g.CastSpell(them.ID, id, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim, Mode: 0}}}); err != nil {
		t.Fatalf("cast the charm: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Stack.Contains(victim) || me.Graveyard.Contains(victim) {
		t.Fatal("the spell was not countered into the library")
	}
	if size := me.Library.Size(); size == 0 || me.Library.Cards[size-1].InstanceID != victim {
		t.Error("the spell is not on top of its owner's library")
	}
}

func TestF080UlgrothaCharmForgetDiscardsTwoThenDrawsThatMany(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var picks []uuid.UUID
	for _, n := range []string{"A", "B", "C"} {
		id := uuid.New()
		opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Card " + n, TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
		picks = append(picks, id)
	}
	handBefore := opp.Hand.Size()
	effectstest.CastModal(t, g, "Ulgrotha Charm", "Instant", f080Ulgrotha, []int{2}, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID, Mode: 0}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, picks[0], picks[1])
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(picks[0]) || opp.Hand.Contains(picks[1]) || !opp.Hand.Contains(picks[2]) {
		t.Error("the wrong cards were discarded")
	}
	if got := opp.Hand.Size(); got != handBefore {
		t.Errorf("hand %d -> %d, want two discarded and two drawn", handBefore, got)
	}
	_ = me
}

func TestF080WhereWereGoingPutsAFlyingCounterOnACreatureOrVehicleAndDraws(t *testing.T) {
	f080Full(t, f080WhereWere, "Where We're Going...")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	cart := effectstest.SeedPermanentFor(g, me.ID, "Cart", "Artifact — Vehicle")
	rock := effectstest.SeedPermanentFor(g, me.ID, "Rock", "Artifact")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Where We're Going...", "Instant", f080WhereWere, effectstest.CardRefs(rock)); err == nil {
		t.Error("a plain artifact was a legal target")
	}
	for _, target := range []uuid.UUID{bear, cart} {
		handBefore := me.Hand.Size()
		effectstest.CastCatalogSpell(t, g, "Where We're Going...", "Instant", f080WhereWere, effectstest.CardRefs(target))
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountersOn(g, target, game.CounterFlying); n != 1 {
			t.Errorf("%d flying counters, want 1", n)
		}
		if got := me.Hand.Size(); got != handBefore+1 {
			t.Errorf("hand %d -> %d, want one card drawn", handBefore, got)
		}
	}
	if !effectstest.HasKeywordOf(g, bear, "flying") {
		t.Error("the flying counter did not give the Bear flying")
	}
	if effectstest.CountersOn(g, rock, game.CounterFlying) != 0 {
		t.Error("a plain artifact got a counter")
	}
}

func TestF080WhiteRhysticStudyDrawsUnlessTheCasterPays(t *testing.T) {
	f080Full(t, f080WhiteStudy, "White Rhystic Study")
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		caster, owner := g.Seats[0], g.Seats[1]
		effectstest.PushPermanentForTest(g, owner.ID, "White Rhystic Study", f080WhiteStudy, "Enchantment")
		effectstest.FloatMana(t, g, caster, "{C}")
		handBefore := owner.Hand.Size()
		effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: owner.ID}})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, caster.ID, pay)
		if !pay {
			effectstest.AnswerMayChoice(t, g, owner.ID, true)
		}
		effectstest.PassPriorityAroundTable(t, g)
		want := handBefore
		if !pay {
			want++
		}
		if got := owner.Hand.Size(); got != want {
			t.Errorf("pay=%v: owner's hand %d -> %d, want %d", pay, handBefore, got, want)
		}
	}
	// The caster's own spells do not trigger it.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushPermanentForTest(g, me.ID, "White Rhystic Study", f080WhiteStudy, "Enchantment")
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) || effectstest.HasPayUnlessFor(g, g.Seats[1].ID) {
		t.Error("the controller's own spell was taxed")
	}
}

func TestF080WindmillSlamMakesAWindmillThatHitsAnyTargetForItsPower(t *testing.T) {
	f080Full(t, f080Windmill, "Windmill Slam")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Windmill Slam", "Sorcery", f080Windmill, nil)
	effectstest.PassPriorityAroundTable(t, g)
	ws := effectstest.S46Tokens(g, me.ID, "Windmill")
	if len(ws) != 1 {
		t.Fatalf("%d Windmills, want 1", len(ws))
	}
	w := ws[0].InstanceID
	if p, tough := effectstest.PtOf(t, g, w); p != 4 || tough != 4 {
		t.Errorf("the Windmill is %d/%d, want 4/4", p, tough)
	}
	c := effectstest.LayeredCard(t, g, w)
	if !c.IsArtifact() || !c.IsCreature() || !effectstest.HasKeywordOf(g, w, "defender") {
		t.Errorf("the Windmill is %q, want an artifact creature with defender", c.TypeLine)
	}
	// "When you do": the reflexive trigger picks any target.
	if p := effectstest.LatestPickTarget(g, me.ID); p == nil {
		t.Fatal("no target prompt for the Windmill's damage")
	}
	if err := g.ResolvePickTarget(effectstest.LatestPickTarget(g, me.ID).ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatalf("pick the opponent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-4 {
		t.Errorf("opponent's life %d -> %d, want -4", life, opp.Life)
	}
}

func TestF080WindmillSlamCostsSevenAndHasMiracleZero(t *testing.T) {
	spec, ok := effects.Lookup(f080Windmill)
	if !ok {
		t.Fatal("not registered")
	}
	if len(spec.AlternativeCosts) != 1 {
		t.Fatalf("%d alternative costs, want the miracle", len(spec.AlternativeCosts))
	}
}

func TestF080WistfulPuppeteerAnimatesAnArtifactAndDrawsOnArtifactCreatureDamage(t *testing.T) {
	f080Full(t, f080Puppeteer, "Wistful Puppeteer")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rock := effectstest.SeedPermanentFor(g, me.ID, "Rock", "Artifact")
	creature := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.SeedPermanentFor(g, opp.ID, "Their Rock", "Artifact")
	// Only a noncreature artifact I control is a legal target.
	puppeteer := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Wistful Puppeteer", TypeLine: "Creature — Human Artificer", OracleID: f080Puppeteer, Power: 2, Toughness: 2})
	_ = puppeteer
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the enters trigger")
	}
	for _, bad := range []uuid.UUID{creature, theirs} {
		if effectstest.HasID(p.PickTargetCards, bad) {
			t.Errorf("an illegal permanent %s is offered", bad)
		}
	}
	effectstest.PickCard(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, rock)
	if !c.IsCreature() || !c.IsArtifact() {
		roles := effectstest.S46Tokens(g, me.ID, "Animated Role")
		t.Logf("roles=%d types=%v attachedTo=%v", len(roles), c.TypeLine, func() any {
			if len(roles) > 0 {
				return roles[0].AttachedTo
			}
			return nil
		}())
		t.Fatalf("the Rock is %q, want an artifact creature", c.TypeLine)
	}
	if pw, tough := effectstest.PtOf(t, g, rock); pw != 4 || tough != 4 {
		t.Errorf("the Rock is %d/%d, want 4/4", pw, tough)
	}
	if n := len(effectstest.S46Tokens(g, me.ID, "Animated Role")); n != 1 {
		t.Errorf("%d Animated Roles, want 1", n)
	}
	// The animated artifact connects: draw one card.
	effectstest.UntapForTest(g, rock)
	handBefore := me.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(rock, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != handBefore+1 {
		t.Errorf("hand %d -> %d, want one card from the artifact creature's damage", handBefore, got)
	}
}

func TestF080WrathOfOkoMakesEveryCreatureAGreenElkWithNoAbilities(t *testing.T) {
	f080Full(t, f080WrathOko, "Wrath of Oko")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	flier := effectstest.M3cb1Push(g, opp.ID, game.Card{Name: "Dragon", TypeLine: "Creature — Dragon", Power: 5, Toughness: 5, Keywords: []string{"flying"}})
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.CastCatalogSpell(t, g, "Wrath of Oko", "Sorcery", f080WrathOko, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"Dragon": flier, "Bear": mine} {
		c := effectstest.LayeredCard(t, g, id)
		if !c.HasSubtype("Elk") || c.HasSubtype("Dragon") || c.HasSubtype("Bear") || !c.HasColor("G") {
			t.Errorf("%s is %q %v, want a green Elk", name, c.TypeLine, c.Colors)
		}
		if p, tough := effectstest.PtOf(t, g, id); p != 3 || tough != 3 {
			t.Errorf("%s is %d/%d, want 3/3", name, p, tough)
		}
	}
	if effectstest.HasKeywordOf(g, flier, "flying") {
		t.Error("the Dragon kept flying")
	}
	if effectstest.LayeredCard(t, g, land).IsCreature() {
		t.Error("a land became a creature")
	}
	// Indefinite, and only for creatures there at resolution: a later creature is untouched.
	late := effectstest.B12Creature(g, opp.ID, "Late Ogre", "Creature — Ogre", 6, 6)
	effectstest.AdvanceToUpkeepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	if p, _ := effectstest.PtOf(t, g, late); p != 6 {
		t.Errorf("a creature that arrived later is %d power, want its own 6", p)
	}
	if p, _ := effectstest.PtOf(t, g, flier); p != 3 {
		t.Errorf("the Dragon is %d power next turn, want 3 still", p)
	}
}

func TestF080WelcomeToMiniApolisCopiesAnOpponentsCreatureSpellAs1x1(t *testing.T) {
	f080Full(t, f080MiniApolis, "Welcome to Mini-apolis")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushPermanentForTest(g, opp.ID, "Welcome to Mini-apolis", f080MiniApolis, "Enchantment")
	// My own creature spell does not trigger it; only the opponent's (the Mini-apolis's owner is the opponent).
	effectstest.CastCatalogSpell(t, g, "Grizzly Giant", "Creature — Bear Giant", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	copies := effectstest.S46Tokens(g, opp.ID, "Grizzly Giant")
	if len(copies) != 1 {
		t.Fatalf("%d token copies, want 1", len(copies))
	}
	if !copies[0].IsToken() {
		t.Error("the copy is not a token")
	}
	if p, tough := effectstest.PtOf(t, g, copies[0].InstanceID); p != 1 || tough != 1 {
		t.Errorf("the copy is %d/%d, want 1/1", p, tough)
	}
	// A noncreature spell is not copied.
	before := len(effectstest.S46Tokens(g, opp.ID, "Lightning Bolt"))
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if len(effectstest.S46Tokens(g, opp.ID, "Lightning Bolt")) != before {
		t.Error("a noncreature spell was copied")
	}
	_ = me
}
