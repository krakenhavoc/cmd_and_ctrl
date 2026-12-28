package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// planes_s10_06_test.go — the planes of GAP10 seam S10-06, one-offs: planes
// (batch j007 and the Q27 planes, S82 #6479), on the real Planechase table.

var (
	s1006EventHorizon = effectstest.PlaneFixture{Oracle: "41babf95-a5f8-42a8-92f5-df2032b1ba2a", Name: "Event Horizon", TypeLine: "Plane — Blind Eternities"}
	s1006Circus       = effectstest.PlaneFixture{Oracle: "fb061505-a3d6-45a4-a9ba-2adb1883c77d", Name: "Circus of the Sun", TypeLine: "Plane — Las Vegas"}
	s1006FoodCourt    = effectstest.PlaneFixture{Oracle: "5c28d927-7c8b-4a31-8767-ce053159dfdc", Name: "The Food Court", TypeLine: "Plane — Eldraine"}
	s1006Zendikar     = effectstest.PlaneFixture{Oracle: "da13491e-a6f6-49ec-bcc6-30d70f6c0224", Name: "Jace's Zendikar", TypeLine: "Plane — Zendikar"}
	s1006Preston      = effectstest.PlaneFixture{Oracle: "804c913e-7dcd-4e83-a8d2-47b26e796c2e", Name: "Preston's Stage", TypeLine: "Plane — Las Vegas"}
)

const s1006AncientTombOracle = "23467047-6dba-4498-b783-1ebc4f74b8c2"

// s1006Walk puts `plane` face up as the current plane and resolves its
// planeswalk triggers, if any.
func s1006Walk(t *testing.T, g *game.Game, plane effectstest.PlaneFixture) {
	t.Helper()
	if _, ok := effectstest.FaceUpPlane(g, plane.Oracle); !ok {
		planeswalkToPlane(t, g, plane.Oracle)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// requirePlaneRegisteredReading is requirePlaneRegisteredFull for a plane
// built on an owner-adopted reading: Full, with exactly one reading caveat.
func requirePlaneRegisteredReading(t *testing.T, planes ...effectstest.PlaneFixture) {
	t.Helper()
	for _, p := range planes {
		spec, ok := effects.Lookup(p.Oracle)
		if !ok {
			t.Errorf("%s is not registered", p.Name)
			continue
		}
		if spec.Name != p.Name || spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
			t.Errorf("%s: name %q, completeness %s, reading %v, caveats %v", p.Name, spec.Name, spec.Completeness, spec.CaveatIsReading, spec.Caveats)
		}
	}
}

func TestS1006ReadingPlanesAreRegistered(t *testing.T) {
	requirePlaneRegisteredReading(t, s1006EventHorizon, s1006Circus, s1006Preston)
}

// Event Horizon: a nonbasic land is named Wastes, has no land types and
// none of its own abilities, and taps for {C}, which the plane doubles.
// A basic land is untouched. Off the plane, the land is itself again.
func TestS1006EventHorizonNonbasicLandsAreWastes(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006EventHorizon)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s1006Walk(t, g, s1006EventHorizon)

	tomb := effectstest.B31Push(g, me.ID, "Ancient Tomb", "Land", s1006AncientTombOracle, "", 0, 0)
	vault := effectstest.B12Permanent(g, me.ID, "Desert Vault", "Land — Desert")
	forest := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")

	if c := effectstest.EffectiveCardForTest(t, g, vault); c.Effective().Name != "Wastes" || c.HasSubtype("Desert") || !c.IsLand() || c.HasSupertype("basic") {
		t.Errorf("Desert Vault under Event Horizon: name %q, Desert %v, land %v, basic %v; want a nonbasic land named Wastes with no land type",
			c.Effective().Name, c.HasSubtype("Desert"), c.IsLand(), c.HasSupertype("basic"))
	}
	if c := effectstest.EffectiveCardForTest(t, g, forest); c.Effective().Name != "Forest" || !c.HasSubtype("Forest") {
		t.Errorf("a basic Forest changed: name %q", c.Name)
	}

	life := me.Life
	effectstest.TapForMana(t, g, me.ID, tomb)
	if got := effectstest.SortedPool(me); len(got) != 2 || got[0] != "C" || got[1] != "C" {
		t.Errorf("Ancient Tomb under Event Horizon made %v, want {C} plus the plane's {C}", got)
	}
	if me.Life != life {
		t.Errorf("life %d -> %d: the Tomb's own ability (2 damage) is gone under Event Horizon", life, me.Life)
	}

	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	if c := effectstest.EffectiveCardForTest(t, g, vault); c.Effective().Name != "Desert Vault" || !c.HasSubtype("Desert") {
		t.Errorf("off the plane, Desert Vault is %q (Desert %v); want itself", c.Name, c.HasSubtype("Desert"))
	}
}

// Event Horizon's chaos: the third mode returns the targeted creature card
// on a yes; the second destroys the target.
func TestS1006EventHorizonChaosModes(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006EventHorizon)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006EventHorizon)

	bear := effectstest.PushGraveyardCardTyped(me, "Grizzly Bears", "Creature — Bear")
	rollChaos(t, g, me.ID)
	s1006PickMode(t, g, me.ID, 2)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if !g.Battlefield.Contains(bear) {
		t.Fatalf("the creature card did not return on a yes")
	}

	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	rollChaos(t, g, me.ID)
	s1006PickMode(t, g, me.ID, 1)
	effectstest.AnswerPickTarget(t, g, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Errorf("the targeted permanent was not destroyed")
	}

	hand := me.Hand.Size()
	rollChaos(t, g, me.ID)
	s1006PickMode(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+4 {
		t.Errorf("hand %d -> %d, want four more", hand, me.Hand.Size())
	}
}

// Declining the return leaves the card in the graveyard.
func TestS1006EventHorizonReturnIsOptional(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006EventHorizon)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s1006Walk(t, g, s1006EventHorizon)
	bear := effectstest.PushGraveyardCardTyped(me, "Grizzly Bears", "Creature — Bear")
	rollChaos(t, g, me.ID)
	s1006PickMode(t, g, me.ID, 2)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	if !me.Graveyard.Contains(bear) {
		t.Errorf("a declined return moved the card")
	}
}

func s1006PickMode(t *testing.T, g *game.Game, chooser uuid.UUID, mode int) {
	t.Helper()
	c := effectstest.ModePickChoiceFor(g, chooser)
	if c == nil {
		t.Fatalf("no mode pick for %s: %+v", chooser, g.PendingChoices)
	}
	if err := g.ResolveModePick(c.ID, chooser, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
}

func s1006Performers(g *game.Game, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsToken() && c.Name == "Performer" {
			out = append(out, c)
		}
	}
	return out
}

// Circus of the Sun: planeswalking here makes two 1/1 red Performers with
// flying and haste.
func TestS1006CircusOfTheSunMakesPerformers(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Circus)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	before := len(s1006Performers(g, me.ID))
	planeswalkToPlane(t, g, s1006Circus.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	ps := s1006Performers(g, me.ID)
	if len(ps)-before != 2 {
		t.Fatalf("%d new Performers, want 2", len(ps)-before)
	}
	c := effectstest.EffectiveCardForTest(t, g, ps[len(ps)-1].InstanceID)
	if c.Power != 1 || c.Toughness != 1 || !game.HasKeyword(&c, "flying") || !game.HasKeyword(&c, "haste") || len(c.Colors) != 1 || c.Colors[0] != "R" {
		t.Errorf("Performer = %d/%d %v %v, want a 1/1 red flier with haste", c.Power, c.Toughness, c.Colors, c.Keywords)
	}
}

// A flyer that left and came back before the trigger resolved is a new object
// (CR 400.7), not one of the creatures that dealt the damage.
func TestS1006CircusOfTheSunSkipsAFlyerThatReturned(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Circus)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006Circus)
	bird := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: bird, Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1,
			Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
	})
	effectstest.DealCombatDamageToPlayer(g, bird, opp.ID, 1)
	g.RunStateChecksForTest()
	effectstest.BounceAndReturnForTest(t, g, bird, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChooseCards(g, me.ID); c != nil && effectstest.HasID(c.ChooseCards, bird) {
		t.Error("offered a Bird that has not dealt damage since it returned")
	}
}

// Circus of the Sun, the Q27 reading: two flyers connect with one player in
// one combat damage step; one trigger offers both, you return one, and draw
// cards equal to its power. A ground creature in the same step is not
// offered.
func TestS1006CircusOfTheSunReturnsEachFlyerYouChoose(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Circus)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006Circus)

	drake := effectstest.B12Creature(g, me.ID, "Drake", "Creature — Drake", 3, 2)
	bird := effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{drake, bird} {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].Keywords = []string{"flying"}
				}
			}
		}
		for _, id := range []uuid.UUID{drake, bird, bear} {
			g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: id, Target: opp.ID, Amount: 1, Combat: true})
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	var prompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == me.ID {
			prompt = c
		}
	}
	if prompt == nil {
		t.Fatalf("no return prompt: %+v", g.PendingChoices)
	}
	if len(prompt.ChooseCards) != 2 {
		t.Fatalf("offered %+v, want the two flyers", prompt.ChooseCards)
	}
	hand := me.Hand.Size()
	if err := g.ResolveChooseCards(prompt.ID, me.ID, []uuid.UUID{drake}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if !me.Hand.Contains(drake) || !g.Battlefield.Contains(bird) {
		t.Fatalf("want the Drake returned and the Bird kept")
	}
	if got := me.Hand.Size() - hand; got != 1+3 {
		t.Errorf("hand grew by %d, want the Drake plus three cards (its power)", got)
	}
}

// Circus of the Sun's chaos: a flying counter, and the creature is a
// Performer in addition to its other types.
func TestS1006CircusOfTheSunChaosMakesAPerformer(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Circus)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s1006Walk(t, g, s1006Circus)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EffectiveCardForTest(t, g, bear)
	if c.Counters[game.CounterFlying] != 1 || !game.HasKeyword(&c, "flying") || !c.HasSubtype("Performer") || !c.HasSubtype("Bear") {
		t.Errorf("Bear after chaos: counters %v, flying %v, Performer %v, Bear %v", c.Counters, game.HasKeyword(&c, "flying"), c.HasSubtype("Performer"), c.HasSubtype("Bear"))
	}
}

func s1006Tokens(g *game.Game, controller uuid.UUID, name string) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsToken() && c.Name == name {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// Preston's Stage: an instant is a magic trick and its caster gets a Hat; a
// creature cast normally is not. After chaos, a creature cast from hand
// with the plane's flash is one (the Q23 reading). The Hat makes a Rabbit.
func TestS1006PrestonsStageMagicTricksMakeHats(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Preston)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s1006Walk(t, g, s1006Preston)

	effectstest.CastFor(t, g, me, "Trick", "Instant", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s1006Tokens(g, me.ID, "Hat")); n != 1 {
		t.Fatalf("%d Hats after casting an instant, want 1", n)
	}

	effectstest.CastFor(t, g, me, "Bear", "Creature — Bear", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s1006Tokens(g, me.ID, "Hat")); n != 1 {
		t.Fatalf("%d Hats after an ordinary creature spell, want still 1", n)
	}

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var live bool
	g.WithWriteLock(func() {
		live = g.PlayerHasLiveStaticForEffect(me.ID, "Preston's Stage — creature cards in your hand have flash until your next turn")
	})
	if !live {
		t.Fatalf("no flash grant after chaos: %+v", me.Statics)
	}
	effectstest.CastFor(t, g, me, "Bear", "Creature — Bear", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	hats := s1006Tokens(g, me.ID, "Hat")
	if len(hats) != 2 {
		t.Fatalf("%d Hats after a creature cast with the granted flash, want 2", len(hats))
	}

	effectstest.FillPool(me, 1)
	effectstest.B16Activate(t, g, me.ID, hats[0], 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s1006Tokens(g, me.ID, "Rabbit")); n != 1 || g.Battlefield.Contains(hats[0]) {
		t.Errorf("%d Rabbits after sacrificing a Hat (Hat still here: %v), want 1", n, g.Battlefield.Contains(hats[0]))
	}
}

// The trick's performer gets the Hat: an opponent who turns a face-down
// creature face up creates it, not the planar controller.
func TestS1006PrestonsStageTurningFaceUpIsATrickForWhoeverDoesIt(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Preston)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006Preston)
	morph := effectstest.B12Creature(g, opp.ID, "Morph", "Creature", 2, 2)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventTurnedFaceUp, Actor: opp.ID, CardID: morph, Source: morph})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if len(s1006Tokens(g, opp.ID, "Hat")) != 1 || len(s1006Tokens(g, me.ID, "Hat")) != 0 {
		t.Errorf("the opponent who turned a creature face up should get the Hat")
	}
}

func TestS1006FullPlanesAreRegistered(t *testing.T) {
	requirePlaneRegisteredFull(t, s1006FoodCourt, s1006Zendikar)
}

// The Food Court: every artifact is a Food with the Food ability. The
// plane's mana ability (S10-06) sacrifices three Foods for {W}{U}{B}{R}{G},
// from the command zone, without the stack; it is offered to the planar
// controller, refused a second time this turn and refused to anyone else.
func TestS1006FoodCourtPlaneManaAbility(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006FoodCourt)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006FoodCourt)
	plane, ok := effectstest.FaceUpPlane(g, s1006FoodCourt.Oracle)
	if !ok {
		t.Fatal("The Food Court is not face up")
	}

	var rocks []uuid.UUID
	for range 4 {
		rocks = append(rocks, effectstest.B12Permanent(g, me.ID, "Rock", "Artifact"))
	}
	c := effectstest.EffectiveCardForTest(t, g, rocks[0])
	if !c.HasSubtype("Food") {
		t.Fatalf("an artifact under The Food Court is not a Food: %v", c.Effective().Subtypes)
	}

	offered := false
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeActivateManaAbility && m.Source == plane.InstanceID {
			offered = true
		}
	}
	if !offered {
		t.Errorf("the planar controller is not offered the plane's mana ability")
	}
	for _, m := range legal.EnumerateFor(g, opp.ID) {
		if m.Type == legal.TypeActivateManaAbility && m.Source == plane.InstanceID {
			t.Errorf("another player is offered the plane's mana ability")
		}
	}
	// The view: the row rides the plane's zone_mana_abilities on the
	// planar controller's frame alone, with its sacrifice options.
	// A plane turned face up is known to every seat; the harness put this
	// one there by hand.
	g.WithWriteLock(func() {
		var seats []uuid.UUID
		for _, p := range g.Seats {
			seats = append(seats, p.ID)
		}
		g.PlanarFaceUp.Cards[0].AddKnowersAll(seats)
	})
	rowsFor := func(viewer uuid.UUID) []protocol.ManaAbilityView {
		v := protocol.ViewOfGameFor(g, viewer.String())
		if v.Planechase == nil || len(v.Planechase.FaceUp) != 1 {
			t.Fatalf("no face-up plane in the view")
		}
		return v.Planechase.FaceUp[0].ZoneManaAbilities
	}
	if rows := rowsFor(me.ID); len(rows) != 1 || rows[0].SacrificeOptions == nil || rows[0].Produced != "{W}{U}{B}{R}{G}" {
		t.Errorf("planar controller's mana rows = %+v, want the one row with its sacrifice options", rows)
	}
	if rows := rowsFor(opp.ID); len(rows) != 0 {
		t.Errorf("another player's frame carries the plane's mana rows: %+v", rows)
	}
	if err := g.ActivateManaAbility(opp.ID, plane.InstanceID, 0, game.ManaAbilityParams{SacrificeIDs: rocks[:3]}); err == nil {
		t.Fatalf("a player who is not the planar controller activated the plane")
	}

	stack := g.Stack.Size()
	if err := g.ActivateManaAbility(me.ID, plane.InstanceID, 0, game.ManaAbilityParams{SacrificeIDs: rocks[:3]}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if got := effectstest.SortedPool(me); len(got) != 5 {
		t.Errorf("pool = %v, want {W}{U}{B}{R}{G}", got)
	}
	if g.Stack.Size() != stack {
		t.Errorf("the mana ability used the stack")
	}
	for _, id := range rocks[:3] {
		if g.Battlefield.Contains(id) {
			t.Errorf("a sacrificed Food is still on the battlefield")
		}
	}
	more := []uuid.UUID{rocks[3], effectstest.B12Permanent(g, me.ID, "Rock", "Artifact"), effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")}
	if err := g.ActivateManaAbility(me.ID, plane.InstanceID, 0, game.ManaAbilityParams{SacrificeIDs: more}); err == nil {
		t.Errorf("the plane's mana ability was activated twice in one turn")
	}
}

// The Food Court's chaos: you become the monarch; if you already are, you
// draw a card too.
func TestS1006FoodCourtChaosCrownsOrDraws(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006FoodCourt)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	s1006Walk(t, g, s1006FoodCourt)
	hand := me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Monarch != me.ID || me.Hand.Size() != hand {
		t.Fatalf("after the first chaos: monarch %v (want me), hand %d -> %d (want no draw)", g.Monarch, hand, me.Hand.Size())
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Monarch != me.ID || me.Hand.Size() != hand+1 {
		t.Errorf("after the second chaos: monarch %v, hand %d -> %d (want one draw)", g.Monarch, hand, me.Hand.Size())
	}
}

// Jace's Zendikar: mana lost as a step ends costs that much life, for any
// player, while the plane is face up.
func TestS1006JacesZendikarLostManaBurns(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Zendikar)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006Zendikar)
	effectstest.FillPoolColored(me, "R", 2)
	effectstest.FillPoolColored(opp, "U", 3)
	mine, theirs := me.Life, opp.Life
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if me.Life != mine-2 || opp.Life != theirs-3 {
		t.Errorf("life %d -> %d and %d -> %d; want each player burned for the mana they lost (2 and 3)", mine, me.Life, theirs, opp.Life)
	}
}

// Jace's Zendikar's chaos drains the target: their tapped lands untap, each
// taps for mana (doubled by the plane's own trigger), they lose it all and
// burn for it, and the planar controller adds it.
func TestS1006JacesZendikarChaosDrainsTargetPlayersMana(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s1006Zendikar)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	s1006Walk(t, g, s1006Zendikar)
	a := effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
	b := effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
	g.WithWriteLock(func() {
		_ = g.TapTargetForEffect(a)
		_ = g.TapTargetForEffect(b)
	})
	theirs := opp.Life
	rollChaos(t, g, me.ID)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.SortedPool(me); len(got) != 4 || got[0] != "G" || got[3] != "G" {
		t.Errorf("planar controller's pool = %v, want the four {G} drained", got)
	}
	if len(opp.ManaPool) != 0 || opp.Life != theirs-4 {
		t.Errorf("target: pool %v, life %d -> %d; want an empty pool and 4 life burned", opp.ManaPool, theirs, opp.Life)
	}
}
