package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// polis_the_planeshifter_test.go — S82 GAP12 (#6479): Polis the
// Planeshifter chooses a catalog plane at random as it enters, has all of
// its abilities, and its {W}{U}{B}{R}{G} ability does the plane's chaos
// ensues effect in place on a won flip (game/chaos_in_place.go) or chooses
// a new plane on a lost one.

const polisOracle = "0392f4ee-0614-4330-96ba-36d310c818e4"

var (
	polisTarnation      = effectstest.PlaneFixture{Oracle: "08081904-4115-4afd-ac82-f00421e54038", Name: "Tarnation", TypeLine: "Plane — Thunder Junction"}
	polisNaarIsle       = effectstest.PlaneFixture{Oracle: "3e0bcf65-1eaf-440f-a59b-0b11e1106135", Name: "Naar Isle", TypeLine: "Plane — Wildfire"}
	polisFieldsOfSummer = effectstest.PlaneFixture{Oracle: "81a0d96a-7ac8-4947-8779-2102c9b33d38", Name: "Fields of Summer", TypeLine: "Plane — Moag"}
	polisEventHorizon   = effectstest.PlaneFixture{Oracle: "41babf95-a5f8-42a8-92f5-df2032b1ba2a", Name: "Event Horizon", TypeLine: "Plane — Doctor Who"}
)

// polisPlanes is a game.PlanarCardSource over fixed planes plus one plane
// the catalog does not implement (which Polis never chooses).
type polisPlanes []game.Card

func (p polisPlanes) PlanarCards(game.PlanarKinds) []game.Card { return append([]game.Card(nil), p...) }

func polisInstallPlanes(t *testing.T, planes ...effectstest.PlaneFixture) {
	t.Helper()
	src := polisPlanes{}
	for _, f := range planes {
		c := game.NewCard(f.Name, uuid.Nil)
		c.OracleID, c.TypeLine, c.Layout = f.Oracle, f.TypeLine, "planar"
		src = append(src, c)
	}
	unbuilt := game.NewCard("Not A Catalog Plane", uuid.Nil)
	unbuilt.OracleID, unbuilt.TypeLine, unbuilt.Layout = "00000000-0000-4000-8000-00000000fade", "Plane — Nowhere", "planar"
	src = append(src, unbuilt)
	prev := game.PlanarCards
	game.PlanarCards = src
	t.Cleanup(func() { game.PlanarCards = prev })
}

// polisTable is a started four-seat game (no Planechase) in the active
// player's main phase with Polis on the battlefield under their control,
// its enters trigger resolved.
func polisTable(t *testing.T, key byte, planes ...effectstest.PlaneFixture) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	polisInstallPlanes(t, planes...)
	g := effectstest.NewCatalogGame(t)
	g.SetRNGKeyForTest([32]byte{key, 1})
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	polis := effectstest.GaPut(g, me.ID, "Polis the Planeshifter", "Legendary Creature — Azra Wizard", polisOracle)
	g.WithWriteLock(func() { g.ChooseRandomPlaneForEffect(me.ID, polis, false) })
	g.BumpLayerVersionForTest()
	effectstest.GaLayered(t, g, polis) // the layer pass runs, as at the next boundary
	return g, me, polis
}

func polisChosen(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	return effectstest.GaLayered(t, g, id).ChosenName
}

// polisActivate pays {W}{U}{B}{R}{G}, activates the flip ability and
// resolves it up to the coin call.
func polisActivate(t *testing.T, g *game.Game, me *game.Player, polis uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AddManaForEffect(me.ID, uuid.Nil, "{W}{U}{B}{R}{G}"); err != nil {
			t.Fatalf("AddManaForEffect: %v", err)
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, polis, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("ActivateCatalogAbility: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// polisFlip answers the open coin call and reports whether it was won.
func polisFlip(t *testing.T, g *game.Game, me *game.Player) bool {
	t.Helper()
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if ask == nil || ask.Chooser != me.ID {
		t.Fatalf("no coin call was asked of Polis's controller: %+v", ask)
	}
	flips := len(effectstest.RandomEvents(g, game.EventFlipCoin))
	if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
		t.Fatalf("ResolveCoinCall: %v", err)
	}
	evs := effectstest.RandomEvents(g, game.EventFlipCoin)
	if len(evs) != flips+1 {
		t.Fatalf("%d coins were flipped, want 1", len(evs)-flips)
	}
	return evs[len(evs)-1].Won
}

// polisFlipped builds tables with successive RNG keys until the flip comes
// out as `win`, and returns that table right after the call is answered.
func polisFlipped(t *testing.T, win bool, planes ...effectstest.PlaneFixture) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	for key := byte(1); key < 64; key++ {
		g, me, polis := polisTable(t, key, planes...)
		polisActivate(t, g, me, polis)
		if polisFlip(t, g, me) == win {
			return g, me, polis
		}
	}
	t.Fatalf("no key in 63 gave a flip won=%v", win)
	return nil, nil, uuid.Nil
}

func TestPolisThePlaneshifterIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(polisOracle)
	if !ok {
		t.Fatal("Polis the Planeshifter is not registered")
	}
	if spec.Name != "Polis the Planeshifter" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// The enters trigger chooses a catalog plane (never one the catalog does
// not implement), stores it as the chosen name, and Polis then has the
// plane's text box.
func TestPolisEntersChoosesACatalogPlaneAndHasItsAbilities(t *testing.T) {
	polisInstallPlanes(t, polisTarnation)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	polis := effectstest.GaPut(g, me.ID, "Polis the Planeshifter", "Legendary Creature — Azra Wizard", polisOracle)
	// The enters trigger, as the harvest would build it.
	spec, _ := effects.Lookup(polisOracle)
	g.WithWriteLock(func() {
		item := &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: polis}
		if err := spec.Triggered[0].Effect(g, item); err != nil {
			t.Fatalf("enters effect: %v", err)
		}
	})
	g.BumpLayerVersionForTest()
	if got := polisChosen(t, g, polis); got != polisTarnation.Name {
		t.Fatalf("chosen plane %q, want %q (the only catalog plane)", got, polisTarnation.Name)
	}
	c := effectstest.GaLayered(t, g, polis)
	key := game.CatalogAbilityKey(c)
	want := game.TextBoxPartKey(polisTarnation.Oracle)
	if !containsPart(key, want) {
		t.Fatalf("Polis's ability key %q does not carry %q", key, want)
	}
}

func containsPart(key, part string) bool {
	for i := 0; i+len(part) <= len(key); i++ {
		if key[i:i+len(part)] == part {
			return true
		}
	}
	return false
}

// A lent chaos ability still triggers when an effect says chaos ensues
// (CR 311.7) at a Planechase table, with Polis as its source.
func TestPolisChaosAbilityTriggersWhenChaosEnsues(t *testing.T) {
	// The face-up plane is one the catalog does not implement, so only
	// Polis has a chaos ability.
	g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: "00000000-0000-4000-8000-00000000beef", Name: "Blank Plane", TypeLine: "Plane — Nowhere"})
	polisInstallPlanes(t, polisTarnation)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	polis := effectstest.GaPut(g, me.ID, "Polis the Planeshifter", "Legendary Creature — Azra Wizard", polisOracle)
	g.WithWriteLock(func() { g.ChooseRandomPlaneForEffect(me.ID, polis, false) })
	g.BumpLayerVersionForTest()
	effectstest.GaLayered(t, g, polis)
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, polis) })
	g.RunStateChecksForTest()
	// Tarnation's chaos ability targets: it is being put on the stack,
	// its target asked of Polis's controller.
	pick := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
	if pick == nil || pick.Source != polis || pick.Chooser != me.ID {
		t.Fatalf("Polis's chaos ability did not trigger: %+v", g.PendingChoices)
	}
}

// A won flip does the chaos ensues effect in place: its target is chosen
// now and the damage is dealt by Polis, with nothing put on the stack.
func TestPolisWonFlipDoesTheChaosEffectWithItsTargetChosenNow(t *testing.T) {
	g, me, polis := polisFlipped(t, true, polisTarnation)
	pick := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
	if pick == nil || pick.Chooser != me.ID {
		t.Fatalf("no target was asked of Polis's controller: %+v", g.PendingChoices)
	}
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 {
		t.Fatalf("the chaos effect put something on the stack: %d items, %d pending", len(g.StackMeta), len(g.PendingTriggers))
	}
	victim := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := victim.Life
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: victim.ID}); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	if victim.Life != life-1 {
		t.Fatalf("the target's life is %d, want %d", victim.Life, life-1)
	}
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 {
		t.Fatalf("something is waiting after the chaos effect: %d items, %d pending", len(g.StackMeta), len(g.PendingTriggers))
	}
	var dealt bool
	g.ReadSnapshot(func() {
		for _, ev := range g.EventsThisTurn() {
			if ev.Kind == game.EventDealDamage && ev.Source == polis && ev.Target == victim.ID {
				dealt = true
			}
		}
	})
	if !dealt {
		t.Fatal("no damage event from Polis to the target")
	}
}

// A chaos effect with a "you may" asks it as part of the same resolution.
func TestPolisWonFlipAsksTheChaosEffectsYouMay(t *testing.T) {
	g, me, _ := polisFlipped(t, true, polisFieldsOfSummer)
	life := me.Life
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerPrompt)
	if ask == nil {
		t.Fatalf("no \"you may\" was asked: %+v", g.PendingChoices)
	}
	if err := g.ResolveTriggerPrompt(ask.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveTriggerPrompt: %v", err)
	}
	if me.Life != life+10 {
		t.Fatalf("life %d, want %d", me.Life, life+10)
	}
}

// A modal chaos effect asks its mode as part of the resolution.
func TestPolisWonFlipAsksAModalChaosEffectsMode(t *testing.T) {
	g, me, _ := polisFlipped(t, true, polisEventHorizon)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceModePick)
	if ask == nil || ask.Chooser != me.ID {
		t.Fatalf("no mode was asked of Polis's controller: %+v", g.PendingChoices)
	}
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 {
		t.Fatalf("the chaos effect put something on the stack: %d items, %d pending", len(g.StackMeta), len(g.PendingTriggers))
	}
}

// A lost flip chooses a new plane: the current one is left out.
func TestPolisLostFlipChoosesANewPlane(t *testing.T) {
	g, _, polis := polisFlipped(t, false, polisTarnation, polisNaarIsle)
	before := ""
	for _, ev := range effectstest.RandomEvents(g, game.EventCardNameChosen) {
		if ev.CardID == polis {
			before = ev.Label
			break
		}
	}
	got := polisChosen(t, g, polis)
	if got == before || (got != polisTarnation.Name && got != polisNaarIsle.Name) {
		t.Fatalf("after a lost flip the plane is %q (was %q); want the other catalog plane", got, before)
	}
}

// The planar die does not affect Polis: a chaos roll does not trigger its
// lent chaos ability.
func TestPolisIsNotAffectedByThePlanarDie(t *testing.T) {
	g, me, polis := polisTable(t, 1, polisTarnation)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, polis); n != 0 {
		t.Fatalf("a chaos roll triggered %d of Polis's abilities, want none", n)
	}
}

// "Put a flame counter on Naar Isle" lent to Polis puts it on Polis, and
// the damage that follows counts Polis's counters.
func TestPolisLentUpkeepCountersGoOnPolis(t *testing.T) {
	g, me, polis := polisTable(t, 1, polisNaarIsle)
	life := me.Life
	g.WithWriteLock(func() {
		if n, ok := g.PutCountersOnFaceUpPlanarCardForEffect(polis, "flame", 2); !ok || n != 2 {
			t.Fatalf("counters on Polis: %d, %v; want 2, true", n, ok)
		}
	})
	if n := effectstest.GaLayered(t, g, polis).Counters["flame"]; n != 2 {
		t.Fatalf("Polis has %d flame counters, want 2", n)
	}
	if me.Life != life {
		t.Fatalf("life changed by putting counters")
	}
}

var polisDoctorsBarn = effectstest.PlaneFixture{Oracle: "2a21b90a-7ea7-4090-82ec-359ba8ba1aad", Name: "The Doctor's Childhood Barn", TypeLine: "Plane — Gallifrey"}

// The Doctor's Childhood Barn's chaos effect done by Polis bars the phased-out
// permanents from phasing in for as long as Polis remains face up.
func TestPolisDoctorsBarnBarsPhasingInWhilePolisIsFaceUp(t *testing.T) {
	g, me, polis := polisTable(t, 1, polisDoctorsBarn)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rock := effectstest.GaPut(g, opp.ID, "Opposing Rock", "Artifact", "")
	g.WithWriteLock(func() { g.DoChaosEnsuesEffectForEffect(me.ID, polis) })
	for range 8 {
		pick := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
		if pick == nil {
			break
		}
		ref := game.TargetRef{}
		for _, id := range pick.PickTargetCards {
			if id == rock {
				ref = game.TargetRef{Kind: game.TargetCard, ID: rock}
			}
		}
		if err := g.ResolvePickTarget(pick.ID, me.ID, ref); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
	var out game.Card
	var found bool
	g.ReadSnapshot(func() {
		for _, c := range g.PhasedOutCardsForEffect() {
			if c.InstanceID == rock {
				out, found = c, true
			}
		}
	})
	if !found {
		t.Fatal("the opposing permanent did not phase out")
	}
	if out.PhaseInBarredBy != polis || !out.PhaseInBarredWhileFaceUp {
		t.Fatalf("bar %v while face up %v; want Polis's, while it remains face up", out.PhaseInBarredBy, out.PhaseInBarredWhileFaceUp)
	}
}
