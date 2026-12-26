package testsp

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// phenomena_s7_01_test.go — the phenomena of GAP7 batches f102–f103 (seam
// S7-01, ADR 0216 slice 5, #6479). Each test plays the real entry: the
// active player planeswalks to the phenomenon (CR 701.31d), which is an
// encounter (CR 312.5); its encounter ability triggers from the command
// zone, resolves, and the next state check makes the planar controller
// planeswalk away from it (CR 704.6f).

var (
	phChaoticAether   = effectstest.PlaneFixture{Oracle: "6dc67a65-31bf-4535-9e02-8f6d6ecefde5", Name: "Chaotic Aether", TypeLine: "Phenomenon"}
	phMutualEpiphany  = effectstest.PlaneFixture{Oracle: "c871974e-54e6-411f-8408-3708823fa2df", Name: "Mutual Epiphany", TypeLine: "Phenomenon"}
	phPlanewide       = effectstest.PlaneFixture{Oracle: "a34b272b-084b-4ff1-8b02-d95116ccfeab", Name: "Planewide Disaster", TypeLine: "Phenomenon"}
	phRealityShaping  = effectstest.PlaneFixture{Oracle: "3fc15821-1add-4321-aecd-33f8a8c5f9a7", Name: "Reality Shaping", TypeLine: "Phenomenon"}
	phTimeDistortion  = effectstest.PlaneFixture{Oracle: "e19e8895-f8a4-4995-8dd4-2821c6469126", Name: "Time Distortion", TypeLine: "Phenomenon"}
	phFixedPoint      = effectstest.PlaneFixture{Oracle: "be9870be-cf1b-44ea-a129-8f3711901b16", Name: "Fixed Point in Time", TypeLine: "Phenomenon"}
	phProbabilityFlux = effectstest.PlaneFixture{Oracle: "b3a7f6b9-1a07-4da8-a90c-6f53a1c4eb28", Name: "Probability Flux", TypeLine: "Phenomenon"}
	phUnleashTheFlux  = effectstest.PlaneFixture{Oracle: "14066888-66f6-4903-8de2-cc961aa45d8d", Name: "Unleash the Flux", TypeLine: "Phenomenon"}
	phParallel        = effectstest.PlaneFixture{Oracle: "c265447b-a8ce-4d77-b620-865f7d4e0722", Name: "Caught in a Parallel Universe", TypeLine: "Phenomenon"}
)

func TestS701PhenomenaAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, phChaoticAether, phMutualEpiphany, phPlanewide, phRealityShaping,
		phTimeDistortion, phFixedPoint, phProbabilityFlux, phUnleashTheFlux, phParallel)
}

// encounterPhenomenon is a started Planechase table in the active
// player's main phase that has just planeswalked to the phenomenon: its
// encounter ability is waiting. It returns the phenomenon's instance ID.
func encounterPhenomenon(t *testing.T, fx effectstest.PlaneFixture) (*game.Game, uuid.UUID) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, fx)
	effectstest.AdvanceToMain(t, g)
	// The harness put the phenomenon face up without an encounter; the
	// state checks on the way to the main phase planeswalked away from it.
	if _, ok := effectstest.FaceUpPlane(g, fx.Oracle); ok {
		t.Fatalf("%s is still face up with nothing of it waiting (CR 704.6f)", fx.Name)
	}
	planeswalkToPlane(t, g, fx.Oracle)
	id := effectstest.PlaneID(g, fx.Oracle)
	if n := effectstest.ItemsFromPlane(g, id); n != 1 {
		t.Fatalf("%s: %d abilities waiting after the encounter, want its encounter ability", fx.Name, n)
	}
	for _, c := range effectstest.PlaneTriggerControllers(g, id) {
		if c != g.Seats[g.Turn.ActiveSeat].ID {
			t.Errorf("%s's ability is controlled by %v, want the planar controller", fx.Name, c)
		}
	}
	return g, id
}

// resolveEncounter resolves the waiting encounter ability and runs the
// state checks that planeswalk away from the phenomenon.
func resolveEncounter(t *testing.T, g *game.Game, fx effectstest.PlaneFixture) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, fx)
}

func requirePlaneswalkedAway(t *testing.T, g *game.Game, fx effectstest.PlaneFixture) {
	t.Helper()
	if _, ok := effectstest.FaceUpPlane(g, fx.Oracle); ok {
		t.Fatalf("%s is still face up once its ability left the stack (CR 704.6f)", fx.Name)
	}
	up := g.PlanarFaceUpCards()
	if len(up) != 1 || up[0].TypeLine == "Phenomenon" {
		t.Fatalf("face up after %s: %d cards, want one plane", fx.Name, len(up))
	}
}

// A table waiting on an encounter ability is a restore point, and the
// phenomenon stays face up until it resolves.
func TestS701AnEncounterAbilityIsARestorePoint(t *testing.T) {
	g, id := encounterPhenomenon(t, phMutualEpiphany)
	g.RunStateChecksForTest()
	if _, ok := effectstest.FaceUpPlane(g, phMutualEpiphany.Oracle); !ok {
		t.Fatal("planeswalked away before the encounter ability resolved")
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap game.GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("not a restore point: %v", err)
	}
	if effectstest.ItemsFromPlane(r, id) != 1 {
		t.Fatal("the restore dropped the encounter ability")
	}
}

func TestS701ChaoticAetherMakesBlanksChaosUntilAPlaneIsLeft(t *testing.T) {
	g, _ := encounterPhenomenon(t, phChaoticAether)
	if g.Planechase.BlankIsChaos {
		t.Fatal("the rule is on before the ability resolved")
	}
	resolveEncounter(t, g, phChaoticAether)
	// Planeswalking away from Chaotic Aether itself is not leaving a plane.
	if !g.Planechase.BlankIsChaos {
		t.Fatal("blank rolls are not chaos after the encounter")
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(g.Seats[g.Turn.ActiveSeat].ID); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if g.Planechase.BlankIsChaos {
		t.Fatal("planeswalking away from a plane did not end the rule")
	}
}

func TestS701MutualEpiphanyEachPlayerDrawsFour(t *testing.T) {
	g, _ := encounterPhenomenon(t, phMutualEpiphany)
	before := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		before[i] = p.Hand.Size()
	}
	resolveEncounter(t, g, phMutualEpiphany)
	for i, p := range g.Seats {
		if got := p.Hand.Size() - before[i]; got != 4 {
			t.Errorf("seat %d drew %d, want 4", i, got)
		}
	}
}

func TestS701PlanewideDisasterDestroysAllCreatures(t *testing.T) {
	g, _ := encounterPhenomenon(t, phPlanewide)
	var creatures []uuid.UUID
	for _, p := range g.Seats {
		creatures = append(creatures, effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2, 2))
	}
	land := effectstest.B12Permanent(g, g.Seats[0].ID, "Plains", "Basic Land — Plains")
	resolveEncounter(t, g, phPlanewide)
	for _, id := range creatures {
		if g.Battlefield.Contains(id) {
			t.Error("a creature survived")
		}
	}
	if !g.Battlefield.Contains(land) {
		t.Error("a land was destroyed")
	}
}

func TestS701TimeDistortionReversesTheTurnOrder(t *testing.T) {
	g, _ := encounterPhenomenon(t, phTimeDistortion)
	if g.TurnOrderReversedForEffect() {
		t.Fatal("reversed before the ability resolved")
	}
	resolveEncounter(t, g, phTimeDistortion)
	if !g.TurnOrderReversedForEffect() {
		t.Fatal("the turn order was not reversed")
	}
	active := g.Turn.ActiveSeat
	want := (active - 1 + len(g.Seats)) % len(g.Seats)
	if got := g.SeatInTurnOrderForEffect(active, 1); got != want {
		t.Errorf("the next seat is %d, want %d", got, want)
	}
}

// Fixed Point in Time: a planeswalker roll of the planar die makes chaos
// ensue instead, until the planar controller's next turn.
func TestS701FixedPointInTimeTurnsADieWalkIntoChaos(t *testing.T) {
	g, _ := encounterPhenomenon(t, phFixedPoint)
	resolveEncounter(t, g, phFixedPoint)
	me := g.Seats[g.Turn.ActiveSeat].ID
	plane := g.PlanarFaceUpCards()[0]
	chaosBefore := countChaosEnsues(g)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me, Sides: 6, PlanarFace: game.PlanarFacePlaneswalk})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if up := g.PlanarFaceUpCards(); len(up) != 1 || up[0].InstanceID != plane.InstanceID {
		t.Fatal("the planar die's planeswalk was not replaced")
	}
	if countChaosEnsues(g) != chaosBefore+1 {
		t.Fatal("chaos did not ensue instead")
	}
	// Until the planar controller's next turn: after a full round it ends.
	for range len(g.Seats) {
		effectstest.ToNextUpkeep(t, g)
	}
	if g.Seats[g.Turn.ActiveSeat].ID != me {
		t.Fatal("not back on the encountering player's turn")
	}
	for _, e := range g.ScopedEffects {
		for _, m := range e.Mods {
			if m.Kind == game.ModPlanarDieWalkIsChaos {
				t.Fatal("the rule lasted into its controller's next turn")
			}
		}
	}
}

func countChaosEnsues(g *game.Game) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventChaosEnsues {
			n++
		}
	}
	return n
}

// Probability Flux: until your next turn every roll is one die more, and
// the player who rolled ignores one.
func TestS701ProbabilityFluxAddsADieToEveryRoll(t *testing.T) {
	g, _ := encounterPhenomenon(t, phProbabilityFlux)
	resolveEncounter(t, g, phProbabilityFlux)
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: other.ID, Sides: 20, N: 1}); err != nil {
			t.Fatal(err)
		}
	})
	if len(g.PendingChoices) != 1 {
		t.Fatalf("%d pending choices, want the ignore question", len(g.PendingChoices))
	}
	pc := g.PendingChoices[0]
	if pc.Chooser != other.ID || len(pc.PickOptions) != 2 {
		t.Fatalf("the question goes to %v with %d options, want the roller with two", pc.Chooser, len(pc.PickOptions))
	}
	if err := g.ResolveOptionPick(pc.ID, pc.Chooser, 1); err != nil {
		t.Fatal(err)
	}
	kept := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventRollDie && ev.Actor == other.ID {
			kept++
		}
	}
	if kept != 1 {
		t.Errorf("%d kept rolls, want 1", kept)
	}
}

// Reality Shaping: starting with you, each player may put a permanent card
// from their hand onto the battlefield; a nonpermanent card is never
// offered, a player may decline, and the picks enter together.
func TestS701RealityShapingEachPlayerMayPutAPermanentCard(t *testing.T) {
	g, _ := encounterPhenomenon(t, phRealityShaping)
	n := len(g.Seats)
	order := make([]*game.Player, n)
	for i := range n {
		order[i] = g.Seats[g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, i)]
	}
	picks := map[uuid.UUID]uuid.UUID{}
	instants := map[uuid.UUID]uuid.UUID{}
	for i, p := range order {
		creature := effectstest.B20HandCard(p, "Shaped Bear", "Creature — Bear")
		instants[p.ID] = effectstest.B20HandCard(p, "Shaped Bolt", "Instant")
		if i != 2 {
			picks[p.ID] = creature
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range order {
		g.RunStateChecksForTest()
		if _, ok := effectstest.FaceUpPlane(g, phRealityShaping.Oracle); !ok {
			t.Fatal("planeswalked away while a player was still choosing")
		}
		if len(g.PendingChoices) != 1 || g.PendingChoices[0].Chooser != p.ID {
			t.Fatalf("the next question is not %s's", p.Name)
		}
		pc := g.PendingChoices[0]
		// #8324: the pick is put, and the prompt says so.
		if pc.ChooseDestination != game.ChooseOntoBattlefield {
			t.Errorf("%s's prompt declares destination %q, want %q", p.Name, pc.ChooseDestination, game.ChooseOntoBattlefield)
		}
		for _, c := range pc.ChooseCards {
			if c == instants[p.ID] {
				t.Errorf("%s was offered an instant", p.Name)
			}
		}
		var pick []uuid.UUID
		if id, ok := picks[p.ID]; ok {
			pick = []uuid.UUID{id}
		}
		if err := g.ResolveChooseCards(pc.ID, p.ID, pick); err != nil {
			t.Fatalf("ResolveChooseCards: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phRealityShaping)
	for _, p := range order {
		on := 0
		for _, c := range g.Battlefield.Cards {
			if c.Owner == p.ID && c.Name == "Shaped Bear" {
				on++
			}
		}
		want := 0
		if _, ok := picks[p.ID]; ok {
			want = 1
		}
		if on != want {
			t.Errorf("%s has %d Shaped Bears on the battlefield, want %d", p.Name, on, want)
		}
	}
}

// Unleash the Flux: each player sacrifices a nonland permanent, then you
// flip; a lost flip repeats the round, a won one ends it.
func TestS701UnleashTheFluxRepeatsUntilTheFlipIsWon(t *testing.T) {
	g, _ := encounterPhenomenon(t, phUnleashTheFlux)
	me := g.Seats[g.Turn.ActiveSeat].ID
	var nonland []uuid.UUID
	var lands []uuid.UUID
	for _, p := range g.Seats {
		for range 3 {
			nonland = append(nonland, effectstest.B12Creature(g, p.ID, "Flux Bear", "Creature — Bear", 2, 2))
		}
		lands = append(lands, effectstest.B12Permanent(g, p.ID, "Island", "Basic Land — Island"))
	}
	effectstest.PassPriorityAroundTable(t, g)
	rounds, won := 0, false
	for step := 0; step < 200 && !won; step++ {
		if len(g.PendingChoices) == 0 {
			t.Fatal("the loop stopped before a flip was won")
		}
		if _, ok := effectstest.FaceUpPlane(g, phUnleashTheFlux.Oracle); !ok {
			t.Fatal("planeswalked away in the middle of the loop")
		}
		pc := g.PendingChoices[0]
		switch pc.Kind {
		case game.PendingChoiceCoinCall:
			if pc.Chooser != me {
				t.Fatalf("the flip is called by %v, want the planar controller", pc.Chooser)
			}
			rounds++
			if err := g.ResolveCoinCall(pc.ID, pc.Chooser, "heads"); err != nil {
				t.Fatal(err)
			}
			last := lastFlip(g)
			won = last.Won
			if !won && len(g.PendingChoices) == 0 && countNonland(g, nonland) > 0 {
				t.Fatal("a lost flip did not repeat the process")
			}
		default:
			var pick []uuid.UUID
			for _, id := range pc.ChooseCards {
				pick = []uuid.UUID{id}
				break
			}
			if err := g.ResolveChooseCards(pc.ID, pc.Chooser, pick); err != nil {
				t.Fatalf("sacrifice answer: %v", err)
			}
		}
	}
	if !won {
		t.Fatal("no flip was won in 200 steps")
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phUnleashTheFlux)
	if want := max(0, len(nonland)-rounds*len(g.Seats)); countNonland(g, nonland) != want {
		t.Errorf("%d nonland permanents left after %d rounds, want %d", countNonland(g, nonland), rounds, want)
	}
	for _, id := range lands {
		if !g.Battlefield.Contains(id) {
			t.Error("a land was sacrificed")
		}
	}
}

func lastFlip(g *game.Game) game.Event {
	for i := len(g.Events) - 1; i >= 0; i-- {
		if g.Events[i].Kind == game.EventFlipCoin {
			return g.Events[i]
		}
	}
	return game.Event{}
}

func countNonland(g *game.Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if g.Battlefield.Contains(id) {
			n++
		}
	}
	return n
}

// Caught in a Parallel Universe: each player chooses a creature controlled
// by the player to their left (only those are offered); a player whose
// neighbour has none is not asked; each chooser gets a token copy with
// menace.
func TestS701CaughtInAParallelUniverseCopiesTheLeftNeighboursCreature(t *testing.T) {
	g, _ := encounterPhenomenon(t, phParallel)
	creatures := map[uuid.UUID][]uuid.UUID{}
	// The last seat in APNAP order controls nothing, so the player to
	// whose left it sits is not asked.
	order := effects.ApnapPlayers(g)
	for _, p := range order[:len(order)-1] {
		creatures[p] = []uuid.UUID{
			effectstest.B12Creature(g, p, "Mirror Bear", "Creature — Bear", 2, 2),
			effectstest.B12Creature(g, p, "Mirror Elk", "Creature — Elk", 3, 3),
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	asked := map[uuid.UUID]uuid.UUID{}
	for range len(order) {
		if len(g.PendingChoices) == 0 {
			break
		}
		pc := g.PendingChoices[0]
		left := g.NearestOpponentForEffect(pc.Chooser, game.AttackDirectionLeft)
		if len(pc.ChooseCards) != len(creatures[left]) {
			t.Fatalf("%v is offered %d creatures, want the %d its left neighbour controls", pc.Chooser, len(pc.ChooseCards), len(creatures[left]))
		}
		for _, id := range pc.ChooseCards {
			if c := effectstest.LayeredCard(t, g, id); c.Controller != left {
				t.Fatalf("%v is offered a creature its left neighbour does not control", pc.Chooser)
			}
		}
		pick := creatures[left][1]
		asked[pc.Chooser] = pick
		if err := g.ResolveChooseCards(pc.ID, pc.Chooser, []uuid.UUID{pick}); err != nil {
			t.Fatal(err)
		}
	}
	if len(asked) != len(order)-1 {
		t.Fatalf("%d players chose, want %d", len(asked), len(order)-1)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phParallel)
	for chooser := range asked {
		found := false
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Controller == chooser && c.Name == "Mirror Elk" {
				found = true
				if v := effectstest.LayeredCard(t, g, c.InstanceID); !game.HasKeyword(&v, "menace") {
					t.Errorf("%v's copy has no menace", chooser)
				}
			}
		}
		if !found {
			t.Errorf("%v has no token copy", chooser)
		}
	}
}

var phOmenpath = effectstest.PlaneFixture{Oracle: "c3b5f778-8857-498e-9b1c-f89cfb6f34b2", Name: "Omenpath Instability", TypeLine: "Phenomenon"}

func phTokenOf(t *testing.T, g *game.Game, p uuid.UUID, name string) uuid.UUID {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.Name == name {
			return c.InstanceID
		}
	}
	t.Fatalf("%v has no %s token", p, name)
	return uuid.Nil
}

// Omenpath Instability: each player gets an Entropy and an Omenpath. The
// Entropy makes chaos ensue at sorcery speed; the Omenpath planeswalks for
// the planar controller and does nothing for anyone else (CR 701.31a).
func TestS701OmenpathInstabilityTokens(t *testing.T) {
	requirePlaneRegisteredFull(t, phOmenpath)
	g, _ := encounterPhenomenon(t, phOmenpath)
	resolveEncounter(t, g, phOmenpath)
	for _, p := range g.Seats {
		for _, name := range []string{"Entropy", "Omenpath"} {
			c := effectstest.LayeredCard(t, g, phTokenOf(t, g, p.ID, name))
			if !c.IsEnchantment() || c.IsCreature() || len(c.Colors) != 0 {
				t.Errorf("%s: %s, colours %v, want a colorless enchantment", name, c.TypeLine, c.Colors)
			}
		}
	}
	// The passes that resolved the encounter may have moved the turn on.
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]

	// Sorcery speed: not while something is on the stack. The Entropy is
	// refused at instant timing (another player's token on my turn).
	if err := g.ActivateCatalogAbility(other.ID, phTokenOf(t, g, other.ID, "Entropy"), 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("an Entropy was activated outside its controller's main phase")
	}

	chaos := countChaosEnsues(g)
	if err := g.ActivateCatalogAbility(me.ID, phTokenOf(t, g, me.ID, "Entropy"), 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("Entropy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if countChaosEnsues(g) != chaos+1 {
		t.Fatal("sacrificing the Entropy did not make chaos ensue")
	}

	plane := g.PlanarFaceUpCards()[0]
	if err := g.ActivateCatalogAbility(me.ID, phTokenOf(t, g, me.ID, "Omenpath"), 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("Omenpath: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if up := g.PlanarFaceUpCards(); len(up) != 1 || up[0].InstanceID == plane.InstanceID {
		t.Fatal("sacrificing the Omenpath did not planeswalk")
	}
}

var (
	phHighAndDry = effectstest.PlaneFixture{Oracle: "4b0e9c83-867a-4dc1-ac15-3b00952f75c7", Name: "High and Dry Black Market", TypeLine: "Phenomenon"}
	phTunnel     = effectstest.PlaneFixture{Oracle: "7812174b-2dc1-43e8-b98f-639905e20ab7", Name: "Interplanar Tunnel", TypeLine: "Phenomenon"}
	phSpatial    = effectstest.PlaneFixture{Oracle: "aa166578-b13b-4adb-a78e-d5183e987112", Name: "Spatial Merging", TypeLine: "Phenomenon"}
)

func phAnswerOption(t *testing.T, g *game.Game, chooser uuid.UUID, label string) {
	t.Helper()
	if len(g.PendingChoices) != 1 {
		t.Fatalf("%d pending choices, want one question", len(g.PendingChoices))
	}
	pc := g.PendingChoices[0]
	if pc.Chooser != chooser {
		t.Fatalf("the question is %v's, want %v's", pc.Chooser, chooser)
	}
	for i, o := range pc.PickOptions {
		if o.Label == label {
			if err := g.ResolveOptionPick(pc.ID, chooser, i); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("no option %q among %v", label, pc.PickOptions)
}

// High and Dry Black Market: starting with you, each player chooses up to
// five ♦ of modes, the same mode more than once allowed; then each gets
// them.
func TestS701HighAndDryBlackMarketModes(t *testing.T) {
	requirePlaneRegisteredFull(t, phHighAndDry, phTunnel, phSpatial)
	g, _ := encounterPhenomenon(t, phHighAndDry)
	effectstest.PassPriorityAroundTable(t, g)
	order := effects.PlayersInTurnOrderFrom(g, g.Seats[g.Turn.ActiveSeat].ID)
	answers := []string{"5 Treasures", "1 Treasure, 2 cards drawn", "1 card drawn, 1 Shapeshifter", "Nothing"}
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	if n := len(g.PendingChoices[0].PickOptions); n != 16 {
		t.Errorf("%d ways to spend up to five ♦, want 16", n)
	}
	for i, p := range order {
		if _, ok := effectstest.FaceUpPlane(g, phHighAndDry.Oracle); !ok {
			t.Fatal("planeswalked away while a player was still choosing")
		}
		phAnswerOption(t, g, p, answers[i])
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phHighAndDry)
	want := []struct{ treasures, cards, shapeshifters int }{{5, 0, 0}, {1, 2, 0}, {0, 1, 1}, {0, 0, 0}}
	for i, p := range order {
		tr, _ := effectstest.CountTokensNamed(g, p, "Treasure")
		sh, _ := effectstest.CountTokensNamed(g, p, "Shapeshifter")
		drew := playerByID(g, p).Hand.Size() - hands[p]
		if tr != want[i].treasures || drew != want[i].cards || sh != want[i].shapeshifters {
			t.Errorf("player %d: %d Treasures, %d cards, %d Shapeshifters; want %+v", i, tr, drew, sh, want[i])
		}
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Shapeshifter" {
			v := effectstest.LayeredCard(t, g, c.InstanceID)
			if v.Power != 3 || v.Toughness != 2 || !game.HasKeyword(&v, "changeling") {
				t.Errorf("Shapeshifter %d/%d, changeling %v", v.Power, v.Toughness, game.HasKeyword(&v, "changeling"))
			}
		}
	}
}

func playerByID(g *game.Game, id uuid.UUID) *game.Player {
	for _, p := range g.Seats {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func phEventCount(g *game.Game, kind game.EventKind) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == kind {
			n++
		}
	}
	return n
}

// Interplanar Tunnel: reveal until five planes (a phenomenon among them is
// revealed too), the chosen plane goes on top, the rest to the bottom, and
// planeswalking away from the phenomenon lands on the chosen plane.
func TestS701InterplanarTunnelPutsTheChosenPlaneOnTop(t *testing.T) {
	g, id := encounterPhenomenon(t, phTunnel)
	me := g.Seats[g.Turn.ActiveSeat].ID
	odd := uuid.New()
	g.WithWriteLock(func() {
		// A phenomenon second from the top is revealed and not counted.
		top, _ := g.PlanarDeck.PopTop()
		g.PlanarDeck.PushTop(game.Card{InstanceID: odd, Name: "Odd Event", TypeLine: "Phenomenon", Owner: me, Controller: me})
		g.PlanarDeck.PushTop(top)
	})
	reveals := phEventCount(g, game.EventPlanarReveal)
	effectstest.PassPriorityAroundTable(t, g)
	if got := phEventCount(g, game.EventPlanarReveal) - reveals; got != 6 {
		t.Fatalf("%d cards revealed, want six (five planes and the phenomenon)", got)
	}
	pc := g.PendingChoices[0]
	if len(pc.PickOptions) != 5 {
		t.Fatalf("%d planes offered, want 5", len(pc.PickOptions))
	}
	chosen := pc.PickOptions[3].Label
	if err := g.ResolveOptionPick(pc.ID, me, 3); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phTunnel)
	if up := g.PlanarFaceUpCards(); up[0].Name != chosen {
		t.Fatalf("planeswalked to %s, want the chosen %s", up[0].Name, chosen)
	}
	deck := g.PlanarDeckCards()
	if deck[0].InstanceID != id {
		t.Error("the phenomenon is not on the bottom")
	}
	bottom := map[uuid.UUID]bool{}
	for _, c := range deck[1:6] {
		bottom[c.InstanceID] = true
	}
	if !bottom[odd] || len(bottom) != 5 {
		t.Error("the other revealed cards are not on the bottom")
	}
}

// Spatial Merging: reveal until two planes, planeswalk to both at once
// (each one's planeswalk-to is announced), the phenomenon goes to the
// bottom, and the other revealed cards go under it in the chosen order.
func TestS701SpatialMergingPlaneswalksToTwoPlanes(t *testing.T) {
	g, id := encounterPhenomenon(t, phSpatial)
	me := g.Seats[g.Turn.ActiveSeat].ID
	odd1, odd2 := uuid.New(), uuid.New()
	var want []uuid.UUID
	g.WithWriteLock(func() {
		top, _ := g.PlanarDeck.PopTop()
		g.PlanarDeck.PushTop(game.Card{InstanceID: odd1, Name: "Odd Event", TypeLine: "Phenomenon", Owner: me, Controller: me})
		g.PlanarDeck.PushTop(game.Card{InstanceID: odd2, Name: "Odder Event", TypeLine: "Phenomenon", Owner: me, Controller: me})
		g.PlanarDeck.PushTop(top)
		want = []uuid.UUID{top.InstanceID, g.PlanarDeck.Cards[len(g.PlanarDeck.Cards)-4].InstanceID}
	})
	tos := phEventCount(g, game.EventPlaneswalkTo)
	effectstest.PassPriorityAroundTable(t, g)
	up := g.PlanarFaceUpCards()
	if len(up) != 2 || !((up[0].InstanceID == want[0] && up[1].InstanceID == want[1]) || (up[0].InstanceID == want[1] && up[1].InstanceID == want[0])) {
		t.Fatalf("face up %d cards, want the two revealed planes", len(up))
	}
	if phEventCount(g, game.EventPlaneswalkTo)-tos != 2 {
		t.Error("planeswalking to both was not announced twice")
	}
	// The two phenomena: the planar controller orders them.
	phAnswerOption(t, g, me, "Odder Event goes to the bottom next")
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	deck := g.PlanarDeckCards()
	if deck[0].InstanceID != odd1 || deck[1].InstanceID != odd2 || deck[2].InstanceID != id {
		t.Errorf("bottom of the deck is %s, %s, %s; want Odd Event, Odder Event, Spatial Merging", deck[0].Name, deck[1].Name, deck[2].Name)
	}
	if len(g.PlanarFaceUpCards()) != 2 {
		t.Error("the two planes did not stay face up")
	}
}

var phMorphicTide = effectstest.PlaneFixture{Oracle: "302e4ac2-522b-4a0a-850a-d856639ea2a4", Name: "Morphic Tide", TypeLine: "Phenomenon"}

// phLibraryOf replaces a player's library with n cards of one kind.
func phLibraryOf(p *game.Player, n int, c game.Card) {
	for len(p.Library.Cards) > 0 {
		_, _ = p.Library.Remove(p.Library.Cards[0].InstanceID)
	}
	for range n {
		x := c
		x.InstanceID = uuid.New()
		x.Owner, x.Controller = p.ID, p.ID
		p.Library.PushTop(x)
	}
}

func phControls(g *game.Game, p uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p {
			out = append(out, c)
		}
	}
	return out
}

// Morphic Tide: Warp World with planeswalker cards in the first group. A
// token shuffled in ceases to exist but still counts; a planeswalker card
// revealed enters; a sorcery card revealed goes back to the library.
func TestS701MorphicTideShufflesAndReveals(t *testing.T) {
	requirePlaneRegisteredFull(t, phMorphicTide)
	g, _ := encounterPhenomenon(t, phMorphicTide)
	walker, charm, sorcerer := g.Seats[0], g.Seats[1], g.Seats[2]
	phLibraryOf(walker, 5, game.Card{Name: "Test Walker", TypeLine: "Planeswalker — Test", StartingLoyalty: 3})
	phLibraryOf(charm, 5, game.Card{Name: "Charm", TypeLine: "Enchantment"})
	phLibraryOf(sorcerer, 5, game.Card{Name: "Spell", TypeLine: "Sorcery"})
	// Each player owns one permanent; the sorcery player's second is a
	// token, which ceases to exist but still counts, and may be revealed.
	effectstest.B12Permanent(g, walker.ID, "Walker's Rock", "Artifact")
	effectstest.B12Permanent(g, charm.ID, "Rock", "Artifact")
	effectstest.B12Creature(g, sorcerer.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Sorcerer's Token", TypeLine: "Token Creature — Goblin",
		Power: 1, Toughness: 1, Owner: sorcerer.ID, Controller: sorcerer.ID})
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 10 && len(g.PendingChoices) > 0; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePutInLibrary {
				if err := g.ResolvePutInLibrary(c.ID, c.Chooser, c.ScryCards, nil); err != nil {
					t.Fatalf("order: %v", err)
				}
				break
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phMorphicTide)
	// One card revealed: a Test Walker (a planeswalker card enters) or the
	// Rock (an artifact enters).
	mine := phControls(g, walker.ID)
	if len(mine) != 1 || (mine[0].Name != "Test Walker" && mine[0].Name != "Walker's Rock") {
		t.Fatalf("the walker player controls %d permanents, want the one card revealed", len(mine))
	}
	if mine[0].Name == "Test Walker" && !mine[0].IsPlaneswalker() {
		t.Error("the Test Walker is not a planeswalker")
	}
	if n := len(phControls(g, charm.ID)); n != 1 {
		t.Errorf("the charm player controls %d permanents, want 1 (the Rock or a Charm)", n)
	}
	for _, c := range phControls(g, sorcerer.ID) {
		if c.TypeLine == "Sorcery" || c.IsToken() {
			t.Errorf("%s entered the battlefield", c.Name)
		}
	}
	nonToken := 0
	for _, c := range sorcerer.Library.Cards {
		if !c.IsToken() {
			nonToken++
		}
	}
	if got := nonToken + len(phControls(g, sorcerer.ID)); got != 6 {
		t.Errorf("the sorcery player's cards are not conserved: %d, want 6", got)
	}
}
