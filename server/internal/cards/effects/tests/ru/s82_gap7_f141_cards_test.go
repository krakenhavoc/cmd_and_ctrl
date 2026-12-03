package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f141_cards_test.go — S82 GAP7 batch f141 (#6479): Lukamina,
// Moon Druid and its five forms, Lae'zel, Wrathful Warrior and Rasaad,
// Radiant Monk (S7-07).

const (
	f141LaezelWrathful = "3f520cbb-4c02-468d-9861-be2cc6cbf6a9"
	f141LukaminaBear   = "f5f80c00-464b-4758-897a-b0c5ebfc7488"
	f141LukaminaCroc   = "56cb1a5d-4256-467c-a185-8f3d31030158"
	f141LukaminaHawk   = "02374eee-d408-4ef5-b057-d2e158e3b0cb"
	f141LukaminaMoon   = "10ef0ff6-60aa-43f7-9daa-e87aa62b28b6"
	f141LukaminaScorp  = "c2783db6-33a2-4f8f-a50d-63566bf74d58"
	f141LukaminaWolf   = "e0157b20-172e-4656-a70d-bb00510302fa"
	f141RasaadRadiant  = "d58fdb22-4ff3-4cd6-91c8-aaaa76f85071"
)

func TestF141EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f141LaezelWrathful: "Lae'zel, Wrathful Warrior", f141LukaminaBear: "Lukamina, Bear Form",
		f141LukaminaCroc: "Lukamina, Crocodile Form", f141LukaminaHawk: "Lukamina, Hawk Form",
		f141LukaminaMoon: "Lukamina, Moon Druid", f141LukaminaScorp: "Lukamina, Scorpion Form",
		f141LukaminaWolf: "Lukamina, Wolf Form", f141RasaadRadiant: "Rasaad, Radiant Monk",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f141Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f141Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func f141Mana(p *game.Player, n int) {
	for i := 0; i < n; i++ {
		p.ManaPool.AddMana(game.ManaToken{Color: "C"})
	}
}

func f141Colored(p *game.Player, colors ...string) {
	for _, c := range colors {
		p.ManaPool.AddMana(game.ManaToken{Color: c})
	}
}

func f141Lands(g *game.Game, me *game.Player, n int) {
	for i := 0; i < n; i++ {
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
}

func f141Moon(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.ApcB1Push(g, me.ID, "Lukamina, Moon Druid", "Legendary Creature — Human Druid", f141LukaminaMoon, "{2}{G}", 2, 2)
}

func f141Specialize(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, color string) error {
	t.Helper()
	discard := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Discard", TypeLine: "Instant", ManaCost: "{1}",
			Colors: []string{color}, Owner: me.ID, Controller: me.ID})
	})
	f141Mana(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
		return err
	}
	effectstest.PassPriorityAroundTable(t, g)
	return nil
}

func f141Tokens(g *game.Game, controller uuid.UUID, subtype string) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == controller && c.HasSubtype(subtype) {
			out = append(out, c)
		}
	}
	return out
}

// Wild Shape: Specialize {3} needs six or more lands; with them, each color
// of discarded card makes the matching 4/4 form, the same object.
func TestF141WildShapeNeedsSixLandsAndEachColorMakesItsForm(t *testing.T) {
	g, me, _ := f141Table(t)
	id := f141Moon(g, me)
	f141Lands(g, me, 5)
	if err := f141Specialize(t, g, me, id, "G"); err == nil {
		t.Fatal("Wild Shape activated with five lands")
	}
	f141Lands(g, me, 1)
	for color, want := range map[string]struct {
		name string
		kw   string
	}{
		"W": {"Lukamina, Hawk Form", "flying"}, "U": {"Lukamina, Crocodile Form", ""},
		"B": {"Lukamina, Scorpion Form", "deathtouch"}, "R": {"Lukamina, Wolf Form", "menace"},
		"G": {"Lukamina, Bear Form", "trample"},
	} {
		g2, me2, _ := f141Table(t)
		f141Lands(g2, me2, 6)
		id2 := f141Moon(g2, me2)
		if err := f141Specialize(t, g2, me2, id2, color); err != nil {
			t.Fatalf("%s: %v", color, err)
		}
		c, ok := f141Card(g2, id2)
		if !ok || c.Name != want.name || c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
			t.Errorf("%s: %q %d/%d, want %s 4/4", color, c.Name, c.CurrentPower(), c.CurrentToughness(), want.name)
		}
		if want.kw != "" && !game.HasKeyword(&c, want.kw) {
			t.Errorf("%s has no %s", want.name, want.kw)
		}
	}
	_ = id
}

// Entering from a cast seeks a land card with a basic land type; an
// uncast Lukamina seeks nothing.
func TestF141MoonDruidSeeksABasicTypedLandOnlyWhenCast(t *testing.T) {
	g, me, _ := f141Table(t)
	me.Hand.Cards = nil
	effectstest.GsSetLibrary(me,
		game.Card{Name: "Command Tower", TypeLine: "Land"},
		game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}"},
		game.Card{Name: "Snow Plains", TypeLine: "Basic Snow Land — Plains"})
	f141Colored(me, "G", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Lukamina, Moon Druid", "Legendary Creature — Human Druid", "{2}{G}", f141LukaminaMoon, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 || me.Hand.Cards[0].Name != "Snow Plains" {
		t.Fatalf("hand %v, want only the Snow Plains", me.Hand.Cards)
	}
	g2, me2, _ := f141Table(t)
	me2.Hand.Cards = nil
	effectstest.GsSetLibrary(me2, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	f141Moon(g2, me2)
	effectstest.PassPriorityAroundTable(t, g2)
	if me2.Hand.Size() != 0 {
		t.Errorf("a Lukamina that was not cast sought %d cards", me2.Hand.Size())
	}
}

// Bear Form: other creatures you control get +1/+1 and trample; an
// opponent's do not.
func TestF141BearFormAnthem(t *testing.T) {
	g, me, opp := f141Table(t)
	f141Lands(g, me, 6)
	other := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Troll", "Creature — Troll", 3, 3)
	id := f141Moon(g, me)
	if err := f141Specialize(t, g, me, id, "G"); err != nil {
		t.Fatal(err)
	}
	if c, _ := f141Card(g, other); c.CurrentPower() != 4 || !game.HasKeyword(&c, "trample") {
		t.Errorf("Ogre %d/%d trample %v, want 4/4 with trample", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "trample"))
	}
	if c, _ := f141Card(g, theirs); c.CurrentPower() != 3 || game.HasKeyword(&c, "trample") {
		t.Errorf("the opponent's Troll is %d/%d, want it untouched", c.CurrentPower(), c.CurrentToughness())
	}
	if c, _ := f141Card(g, id); c.CurrentPower() != 4 {
		t.Errorf("Bear Form itself is %d power, want 4", c.CurrentPower())
	}
}

// Every form: when it dies it unspecializes and returns tapped, as Lukamina,
// Moon Druid, which can specialize again.
func TestF141FormsDieUnspecializeAndReturnTapped(t *testing.T) {
	for _, color := range []string{"W", "U", "B", "R", "G"} {
		g, me, opp := f141Table(t)
		f141Lands(g, me, 6)
		// The Crocodile asks for a target as it specializes.
		effectstest.B12Creature(g, opp.ID, "Troll", "Creature — Troll", 3, 3)
		id := f141Moon(g, me)
		if err := f141Specialize(t, g, me, id, color); err != nil {
			t.Fatal(err)
		}
		f141AnswerFirstTarget(t, g, me, opp)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.KillCreature(t, g, me.ID, id)
		effectstest.PassPriorityAroundTable(t, g)
		c, ok := f141Card(g, id)
		z := g.FindCardZoneForEffect(id)
		if !ok || z == nil || z.Kind != game.ZoneBattlefield || c.Name != "Lukamina, Moon Druid" || !c.Tapped {
			t.Errorf("%s: after dying it is %q in %v tapped=%v, want a tapped Lukamina, Moon Druid on the battlefield", color, c.Name, z, c.Tapped)
		}
		if c.SpecializedFrom != nil {
			t.Errorf("%s: it is still specialized", color)
		}
	}
}

func f141AnswerFirstTarget(t *testing.T, g *game.Game, me, opp *game.Player) {
	t.Helper()
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		return
	}
	var ref game.TargetRef
	for _, c := range g.Battlefield.Cards {
		if c.Controller == opp.ID && c.IsCreature() {
			ref = game.TargetRef{Kind: game.TargetCard, ID: c.InstanceID}
		}
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{ref}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
}

// Crocodile Form: taps the target and holds it while you control Lukamina.
func TestF141CrocodileFormTapsAndHoldsAPermanent(t *testing.T) {
	g, me, opp := f141Table(t)
	f141Lands(g, me, 6)
	troll := effectstest.B12Creature(g, opp.ID, "Troll", "Creature — Troll", 3, 3)
	id := f141Moon(g, me)
	if err := f141Specialize(t, g, me, id, "U"); err != nil {
		t.Fatal(err)
	}
	f141AnswerFirstTarget(t, g, me, opp)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.TappedForTest(t, g, troll) || effectstest.HoldCount(t, g, troll) != 1 {
		t.Fatalf("after the trigger: tapped %v holds %d, want tapped with one hold", effectstest.TappedForTest(t, g, troll), effectstest.HoldCount(t, g, troll))
	}
	for round := 0; round < 2; round++ {
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		if !effectstest.TappedForTest(t, g, troll) {
			t.Fatalf("round %d: the held permanent untapped while Lukamina is under your control", round+1)
		}
		effectstest.AdvanceToUpkeepOf(t, g, 0)
	}
}

// Wolf Form: a Wolf as it specializes and one each time it attacks.
func TestF141WolfFormMakesAWolfOnSpecializingAndOnAttacking(t *testing.T) {
	g, me, opp := f141Table(t)
	f141Lands(g, me, 6)
	id := f141Moon(g, me)
	if err := f141Specialize(t, g, me, id, "R"); err != nil {
		t.Fatal(err)
	}
	if n := len(f141Tokens(g, me.ID, "Wolf")); n != 1 {
		t.Fatalf("%d Wolves after specializing, want 1", n)
	}
	effectstest.AttackWith(t, g, opp.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f141Tokens(g, me.ID, "Wolf")); n != 2 {
		t.Fatalf("%d Wolves after attacking, want 2", n)
	}
}

// Scorpion Form must be blocked if able: the defender cannot pass without
// blocking it with a creature that can.
func TestF141ScorpionFormMustBeBlockedIfAble(t *testing.T) {
	g, me, opp := f141Table(t)
	f141Lands(g, me, 6)
	wall := effectstest.ReqCreature(g, opp.ID, "Wall", "", 0, 4)
	id := f141Moon(g, me)
	if err := f141Specialize(t, g, me, id, "B"); err != nil {
		t.Fatal(err)
	}
	effectstest.ReqToBlockers(t, g, id)
	br := effectstest.ReqRefusal(t, g.PassPriority())
	if got := br.Sentence(opp.ID); got != "Lukamina, Scorpion Form must be blocked if able." {
		t.Errorf("sentence = %q", got)
	}
	if err := effectstest.ReqBlock(t, g, id, wall); err != nil {
		t.Fatal(err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("pass with the Scorpion blocked: %v", err)
	}
}

func TestF141LaezelWrathfulMakesTwoSoldiersOnEnteringAndSpecializing(t *testing.T) {
	g, me, _ := f141Table(t)
	f141Colored(me, "R", "W", "C", "C", "C")
	id := effectstest.CastFromHandForTest(t, g, me, "Lae'zel, Wrathful Warrior", "Legendary Creature — Gith Warrior", "{3}{R}{W}", f141LaezelWrathful, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f141Tokens(g, me.ID, "Soldier")); n != 2 {
		t.Fatalf("%d Soldiers after entering, want 2", n)
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventSpecialize, Actor: me.ID, CardID: id, OldZone: game.ZoneBattlefield})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f141Tokens(g, me.ID, "Soldier")); n != 4 {
		t.Fatalf("%d Soldiers after specializing, want 4", n)
	}
}

func TestF141RasaadRadiantMonkShrinksTheExiledCreature(t *testing.T) {
	g, me, opp := f141Table(t)
	monk := effectstest.ApcB1Push(g, me.ID, "Rasaad, Radiant Monk", "Legendary Creature — Human Monk", f141RasaadRadiant, "{2}{W}{W}", 4, 4)
	mc, _ := f141Card(g, monk)
	victim := uuid.New()
	other := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: victim, Name: "Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3,
			Owner: opp.ID, Controller: opp.ID, ExiledWith: game.PermissionCardRef{ID: monk, Epoch: mc.ObjectEpoch}})
		g.Exile.PushTop(game.Card{InstanceID: other, Name: "Troll", TypeLine: "Creature — Troll", Power: 5, Toughness: 5,
			Owner: opp.ID, Controller: opp.ID})
		g.EmitEvent(game.Event{Kind: game.EventSpecialize, Actor: me.ID, CardID: monk, OldZone: game.ZoneBattlefield})
	})
	g.RunStateChecksForTest()
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: other}}); err == nil {
		t.Fatal("a creature card that is not exiled with Rasaad was accepted")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: victim}}); err != nil {
		t.Fatalf("the exiled creature card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := f141Card(g, victim)
	if !ok || c.CurrentPower() != 1 || c.CurrentToughness() != 1 {
		t.Errorf("the exiled card is %d/%d, want 1/1", c.CurrentPower(), c.CurrentToughness())
	}
	if o, _ := f141Card(g, other); o.CurrentPower() != 5 {
		t.Errorf("the other card changed: %d power", o.CurrentPower())
	}
}
