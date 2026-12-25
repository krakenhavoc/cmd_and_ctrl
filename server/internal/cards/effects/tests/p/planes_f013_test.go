package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_f013_test.go — Unknown Event planes, gap batch f013 (#6479, S82).

var (
	f013Tarnation = effectstest.PlaneFixture{Oracle: "08081904-4115-4afd-ac82-f00421e54038", Name: "Tarnation", TypeLine: "Plane — Thunder Junction"}
	f013Raiders   = effectstest.PlaneFixture{Oracle: "33ed1120-82b1-4936-b210-2f0323a9401c", Name: "Raiders' Allegiance", TypeLine: "Plane — Ixalan"}
	f013Bean      = effectstest.PlaneFixture{Oracle: "b977ff66-6c52-4f33-8f25-e310d835be8b", Name: "The Bean", TypeLine: "Plane — Chicago"}
	f013CmdZone   = effectstest.PlaneFixture{Oracle: "eaa5979c-86d3-4647-9a45-fd80ba4bf192", Name: "The Command Zone", TypeLine: "Plane — MagicCon"}
	f013ShyTown   = effectstest.PlaneFixture{Oracle: "05226c5f-1f56-4608-b09a-614d0198ad1b", Name: "Shy Town", TypeLine: "Plane — Chicago"}
	f013SkyDeck   = effectstest.PlaneFixture{Oracle: "8baa42cf-32bc-4d1f-b4bd-02a4fce376c4", Name: "Sky Deck", TypeLine: "Plane — Chicago"}
)

func TestF013PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f013Tarnation, f013SkyDeck, f013ShyTown, f013Raiders, f013Bean, f013CmdZone)
}

func f013Crime(g *game.Game, who game.Event) {
	g.WithWriteLock(func() { g.EmitEvent(who) })
	g.RunStateChecksForTest()
}

func TestF013TarnationLetsTheCriminalDrawNotThePlanarController(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Tarnation)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine, theirs := me.Hand.Size(), opp.Hand.Size()
	f013Crime(g, game.Event{Kind: game.EventBecomesTarget, Actor: opp.ID, Target: me.ID, CrimeCommitted: true})
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != theirs+1 {
		t.Errorf("the player who committed the crime has %d cards, want %d", opp.Hand.Size(), theirs+1)
	}
	if me.Hand.Size() != mine {
		t.Errorf("the planar controller's hand is %d, want %d", me.Hand.Size(), mine)
	}
}

func TestF013TarnationCrimeDrawCanBeDeclinedAndNonCrimesDoNothing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Tarnation)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := opp.Hand.Size()
	f013Crime(g, game.Event{Kind: game.EventBecomesTarget, Actor: opp.ID, Target: me.ID})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != theirs {
		t.Errorf("a targeting that is no crime drew: hand %d, want %d", opp.Hand.Size(), theirs)
	}
	f013Crime(g, game.Event{Kind: game.EventBecomesTarget, Actor: opp.ID, Target: me.ID, CrimeCommitted: true})
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != theirs {
		t.Errorf("declining still drew: hand %d, want %d", opp.Hand.Size(), theirs)
	}
}

func TestF013TarnationChaosDealsOneDamageToAnyTarget(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Tarnation)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life, hand := opp.Life, me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	// Targeting an opponent is itself a crime (CR 700.13): the planar
	// controller who chose the target may draw.
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d, want %d", opp.Life, life-1)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("the planar controller's hand %d, want %d after the crime of targeting an opponent", me.Hand.Size(), hand+1)
	}
}

func TestF013TarnationBlankRollDoesNothing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Tarnation)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("a blank roll changed life to %d", opp.Life)
	}
}

func TestF013SkyDeckPutsAGlassCounterOnArrivalUpkeepAndChaos(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013SkyDeck)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	f013ArriveAtSkyDeck(t, g, bear)
	if n := effectstest.CounterCount(g, bear, "glass"); n != 1 {
		t.Fatalf("%d glass counters after planeswalking here, want 1", n)
	}
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, bear, "glass"); n != 2 {
		t.Errorf("%d glass counters after chaos, want 2", n)
	}
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, bear, "glass"); n != 2 {
		t.Errorf("a blank roll changed the glass counters to %d", n)
	}
	next := effectstest.ToNextUpkeep(t, g)
	other := effectstest.B12Creature(g, next.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.AnswerPickTarget(t, g, other)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, other, "glass"); n != 1 {
		t.Errorf("%d glass counters after the planar controller's upkeep, want 1", n)
	}
}

func TestF013SkyDeckPlaneswalkingAwayDestroysEveryPermanentWithAGlassCounter(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013SkyDeck)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	marked := effectstest.B12Creature(g, opp.ID, "Marked Ogre", "Creature — Ogre", 4, 4)
	mine := effectstest.B12Creature(g, me.ID, "Marked Bear", "Creature — Bear", 2, 2)
	spared := effectstest.B12Creature(g, opp.ID, "Spared Elf", "Creature — Elf", 1, 1)
	f013ArriveAtSkyDeck(t, g, marked)
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTarget(t, g, mine)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{marked, mine} {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			t.Errorf("%s survived the planeswalk away from Sky Deck", id)
		}
	}
	if _, ok := effectstest.BattlefieldCard(g, spared); !ok {
		t.Error("a permanent with no glass counter was destroyed")
	}
}

// f013ArriveAtSkyDeck planeswalks to Sky Deck and answers its arrival trigger
// with `target`. The harness walks away from Sky Deck first when it is the
// starting plane, so its planeswalk-away trigger (nothing marked yet) is
// ordered with the arrival one.
func f013ArriveAtSkyDeck(t *testing.T, g *game.Game, target uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, f013SkyDeck.Oracle)
	effectstest.AnswerPickTarget(t, g, target)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
}

// f013ShyPicks answers Shy Town's per-opponent target clauses, one prompt per
// clause in turn order: `picks[i]` is the creature for the clause bound to the
// i-th seat after the chooser; a clause with no pick is answered with none
// ("up to one").
func f013ShyPicks(t *testing.T, g *game.Game, chooser uuid.UUID, picks map[int]uuid.UUID) {
	t.Helper()
	for slot := 0; slot < 3; slot++ {
		pick := effectstest.LatestPickTarget(g, chooser)
		if pick == nil {
			return
		}
		var refs []game.TargetRef
		if id, ok := picks[slot]; ok {
			refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: id, Slot: slot})
		}
		if err := g.ResolvePickTargets(pick.ID, chooser, refs); err != nil {
			t.Fatalf("clause %d: ResolvePickTargets: %v", slot, err)
		}
	}
}

func TestF013ShyTownMakesEachChosenOpponentCreatureAShyCoward(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013ShyTown)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var theirs []uuid.UUID
	for i := 1; i <= 3; i++ {
		opp := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
		theirs = append(theirs, effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4))
	}
	spare := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Spare", "Creature — Elf", 1, 1)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	planeswalkToPlane(t, g, f013ShyTown.Oracle)
	f013ShyPicks(t, g, me.ID, map[int]uuid.UUID{0: theirs[0], 1: theirs[1], 2: theirs[2]})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range theirs {
		if n := effectstest.CounterCount(g, id, "shy"); n != 1 {
			t.Errorf("%d shy counters on an opponent's creature, want 1", n)
		}
		if c := effectstest.LayeredCard(t, g, id); !c.HasSubtype("Coward") || !c.HasSubtype("Ogre") {
			t.Errorf("an opponent's creature is %q, want an Ogre Coward", c.TypeLine)
		}
	}
	if n := effectstest.CounterCount(g, spare, "shy"); n != 0 {
		t.Errorf("an unchosen creature has %d shy counters", n)
	}
	if n := effectstest.CounterCount(g, mine, "shy"); n != 0 {
		t.Errorf("the planar controller's own creature has %d shy counters", n)
	}
	// Chaos does the same again.
	rollChaos(t, g, me.ID)
	f013ShyPicks(t, g, me.ID, map[int]uuid.UUID{0: theirs[0]})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, theirs[0], "shy"); n != 2 {
		t.Errorf("%d shy counters after chaos, want 2", n)
	}
}

func TestF013ShyTownRefusesACreatureOfTheWrongOpponentForItsClause(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013ShyTown)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	second := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, second.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Elf", "Creature — Elf", 1, 1)
	planeswalkToPlane(t, g, f013ShyTown.Oracle)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no pick_target prompt")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: ogre, Slot: 0}}); err == nil {
		t.Error("the second opponent's creature was accepted for the first opponent's clause")
	}
}

func TestF013ShyTownUpkeepMakesAHastyWarriorThatCowardsCantBlock(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013ShyTown)
	effectstest.AdvanceToMain(t, g)
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var warrior *game.Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Name == "Warrior" && c.Controller == next.ID {
			warrior = c
		}
	}
	if warrior == nil {
		t.Fatal("no Warrior token for the planar controller")
	}
	lc := effectstest.LayeredCard(t, g, warrior.InstanceID)
	if lc.CurrentPower() != 2 || lc.CurrentToughness() != 2 || !lc.HasColor("R") || !lc.HasSubtype("Warrior") || !lc.IsToken() {
		t.Errorf("the Warrior is %d/%d %q, want a red 2/2 Warrior token", lc.CurrentPower(), lc.CurrentToughness(), lc.TypeLine)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, warrior.InstanceID, "haste") {
		t.Error("the Warrior has no haste")
	}
}

func f013Pirates(g *game.Game, who uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == who && c.Name == "Pirate" && c.Power == 2 && c.Toughness == 2 && c.HasColor("B") {
			n++
		}
	}
	return n
}

func TestF013RaidersAllegianceRaidMakesAPointCounterAndAPiratePerDamagedPlayer(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Raiders)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.PushVanillaCreature(g, me.ID, "Raider A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Raider B", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Counters["point"] != 1 {
		t.Errorf("%d point counters, want 1 (one player was dealt combat damage, by two creatures)", me.Counters["point"])
	}
	if n := f013Pirates(g, me.ID); n != 1 {
		t.Errorf("%d Pirates, want 1", n)
	}
	if opp.Counters["point"] != 0 {
		t.Errorf("the damaged player got %d point counters", opp.Counters["point"])
	}
}

func TestF013RaidersAllegianceNoCombatDamageMeansNoRaid(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Raiders)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Counters["point"] != 0 || f013Pirates(g, me.ID) != 0 {
		t.Errorf("%d point counters and %d Pirates with no combat damage dealt", me.Counters["point"], f013Pirates(g, me.ID))
	}
}

func TestF013RaidersAllegiancePlaneswalkingAwayPaysTheLeadersAndClearsTheCounters(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Raiders)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	b := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	c := g.Seats[(g.Turn.ActiveSeat+3)%len(g.Seats)]
	for _, set := range []struct {
		p *game.Player
		n int
	}{{a, 3}, {b, 3}, {c, 1}, {me, 0}} {
		if set.n > 0 {
			if err := g.AddPlayerCounter(set.p.ID, "point", set.n); err != nil {
				t.Fatalf("AddPlayerCounter: %v", err)
			}
		}
	}
	hands := map[uuid.UUID]int{me.ID: me.Hand.Size(), a.ID: a.Hand.Size(), b.ID: b.Hand.Size(), c.ID: c.Hand.Size()}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range []*game.Player{a, b} {
		if n, _ := effectstest.CountTokensNamed(g, p.ID, "Treasure"); n != 3 {
			t.Errorf("a player tied for the most point counters has %d Treasures, want 3", n)
		}
		if p.Hand.Size() != hands[p.ID]+3 {
			t.Errorf("a leader's hand is %d, want %d", p.Hand.Size(), hands[p.ID]+3)
		}
	}
	for _, p := range []*game.Player{c, me} {
		if n, _ := effectstest.CountTokensNamed(g, p.ID, "Treasure"); n != 0 || p.Hand.Size() != hands[p.ID] {
			t.Errorf("a trailing player got %d Treasures and a hand of %d (was %d)", n, p.Hand.Size(), hands[p.ID])
		}
	}
	for _, p := range g.Seats {
		if p.Counters["point"] != 0 {
			t.Errorf("%d point counters left on a player", p.Counters["point"])
		}
	}
}

func TestF013RaidersAllegianceChaosProliferatesOncePerPirate(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Raiders)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Pirate One", "Creature — Human Pirate", 1, 1)
	effectstest.B12Creature(g, me.ID, "Pirate Two", "Creature — Human Pirate", 1, 1)
	effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Their Pirate", "Creature — Human Pirate", 1, 1)
	g.WithWriteLock(func() {
		if err := g.AddCounterByForEffect(me.ID, bear, game.CounterPlusOne, 1); err != nil {
			t.Errorf("AddCounterByForEffect: %v", err)
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerProliferate(t, g, bear)
	if n := effectstest.CounterCount(g, bear, game.CounterPlusOne); n != 2 {
		t.Fatalf("%d +1/+1 counters after the first proliferate, want 2", n)
	}
	effectstest.AnswerProliferate(t, g, bear)
	if n := effectstest.CounterCount(g, bear, game.CounterPlusOne); n != 3 {
		t.Errorf("%d +1/+1 counters after the second proliferate, want 3", n)
	}
	if effectstest.ProliferatePrompt(g) != nil {
		t.Error("a third proliferate was asked: only two Pirates are yours")
	}
}

func TestF013RaidersAllegianceChaosWithNoPiratesDoesNothing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Raiders)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ProliferatePrompt(g) != nil {
		t.Error("a proliferate was asked with no Pirates")
	}
}

// f013Reflections lists the Reflection tokens `who` controls.
func f013Reflections(t *testing.T, g *game.Game, who uuid.UUID) []game.Card {
	t.Helper()
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller != who || !c.IsToken() {
			continue
		}
		if lc := effectstest.LayeredCard(t, g, c.InstanceID); lc.HasSubtype("Reflection") {
			out = append(out, lc)
		}
	}
	return out
}

func TestF013TheBeanEveryPlayerCopiesTheirChosenCreatureAsAShadowReflection(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Bean)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	picks := map[uuid.UUID]uuid.UUID{}
	for i := range 3 {
		p := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
		effectstest.B12Creature(g, p.ID, "Decoy", "Creature — Elf", 1, 1)
		picks[p.ID] = effectstest.B12Creature(g, p.ID, "Ogre", "Creature — Ogre", 4, 4)
	}
	// The fourth player controls no creature: they are not asked and make nothing.
	empty := g.Seats[(g.Turn.ActiveSeat+3)%len(g.Seats)]
	planeswalkToPlane(t, g, f013Bean.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	for i := range 3 {
		p := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
		effectstest.AnswerChooseCards(t, g, p.ID, picks[p.ID])
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := range 3 {
		p := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
		refl := f013Reflections(t, g, p.ID)
		if len(refl) != 1 {
			t.Fatalf("%d Reflection tokens for a player with a creature, want 1", len(refl))
		}
		r := refl[0]
		if r.Name != "Ogre" || r.CurrentPower() != 4 || !r.HasSubtype("Ogre") {
			t.Errorf("the token is %q %d/%d %q, want a copy of the chosen Ogre", r.Name, r.CurrentPower(), r.CurrentToughness(), r.TypeLine)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, r.InstanceID, "shadow") {
			t.Error("a Reflection has no shadow")
		}
		decoys := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID && c.Name == "Decoy" {
				decoys++
			}
		}
		if n := decoys; n != 1 {
			t.Errorf("%d Decoys: the unchosen creature was copied", n)
		}
	}
	if n := len(f013Reflections(t, g, empty.ID)); n != 0 {
		t.Errorf("a player with no creature got %d tokens", n)
	}
	_ = me
}

func TestF013TheBeanChaosCopiesOneOfYourCreaturesAndOpponentsCreaturesAreNotShadow(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013Bean)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	refl := f013Reflections(t, g, me.ID)
	if len(refl) != 1 || refl[0].Name != "Bear" {
		t.Fatalf("Reflections for the planar controller: %v, want one Bear", refl)
	}
	if n := len(f013Reflections(t, g, opp.ID)); n != 0 {
		t.Errorf("the opponent got %d Reflection tokens from the planar controller's chaos", n)
	}
	for _, id := range []uuid.UUID{mine, theirs} {
		if effectstest.HasKeywordOnBattlefield(t, g, id, "shadow") {
			t.Error("a creature that is not a Reflection has shadow")
		}
	}
}

// f013Commander seeds a commander `owner` owns: on the battlefield or in
// their command zone.
func f013Commander(g *game.Game, owner *game.Player, name string, onBattlefield bool) uuid.UUID {
	id := uuid.New()
	c := game.Card{InstanceID: id, Name: name, TypeLine: "Legendary Creature — Human", Power: 2, Toughness: 2, Owner: owner.ID, Controller: owner.ID, IsCommander: true}
	if onBattlefield {
		effectstest.PushBattlefieldCardWithTimestamp(g, c)
		return id
	}
	g.WithWriteLock(func() { owner.Command.PushTop(c) })
	return id
}

func TestF013TheCommandZoneDrawsForCommanderControllersAndOffersTheRest(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013CmdZone)
	effectstest.AdvanceToMain(t, g)
	seat := func(i int) *game.Player { return g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)] }
	me, a, b, c := seat(0), seat(1), seat(2), seat(3)
	f013Commander(g, me, "My Commander", true)
	aCmd := f013Commander(g, a, "A's Commander", false)
	bCmd := f013Commander(g, b, "B's Commander", false)
	// c has no commander at all.
	hands := map[uuid.UUID]int{me.ID: me.Hand.Size(), a.ID: a.Hand.Size(), b.ID: b.Hand.Size(), c.ID: c.Hand.Size()}
	planeswalkToPlane(t, g, f013CmdZone.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hands[me.ID]+1 {
		t.Errorf("the player controlling their commander has %d cards, want %d", me.Hand.Size(), hands[me.ID]+1)
	}
	if a.Hand.Size() != hands[a.ID] || b.Hand.Size() != hands[b.ID] || c.Hand.Size() != hands[c.ID] {
		t.Error("a player who does not control their commander drew")
	}
	for _, ch := range g.PendingChoices {
		if ch != nil && ch.Kind == game.PendingChoiceChooseCards && ch.Chooser == c.ID {
			t.Error("a player with no commander was asked")
		}
		// #8324: the commanders named are put, and the prompt says so.
		if ch != nil && ch.Kind == game.PendingChoiceChooseCards && ch.ChooseDestination != game.ChooseOntoBattlefield {
			t.Errorf("the commander put's prompt declares destination %q, want %q", ch.ChooseDestination, game.ChooseOntoBattlefield)
		}
	}
	effectstest.AnswerChooseCards(t, g, a.ID, aCmd)
	effectstest.AnswerChooseCards(t, g, b.ID)
	if _, ok := effectstest.BattlefieldCard(g, aCmd); !ok {
		t.Error("the commander a player chose to put onto the battlefield is not there")
	}
	if _, ok := effectstest.BattlefieldCard(g, bCmd); ok {
		t.Error("a commander its owner declined to put onto the battlefield entered")
	}
}

func TestF013TheCommandZoneChaosResetsEveryCommanderTax(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f013CmdZone)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := f013Commander(g, me, "My Commander", false)
	theirs := f013Commander(g, opp, "Their Commander", false)
	g.WithWriteLock(func() {
		me.CommanderCasts[mine] = 3
		opp.CommanderCasts[theirs] = 1
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.CommanderCasts[mine] != 0 || opp.CommanderCasts[theirs] != 0 {
		t.Errorf("cast tallies %d and %d, want 0 and 0", me.CommanderCasts[mine], opp.CommanderCasts[theirs])
	}
}

func TestF013TheCommandZoneDoublesYourCommandersTriggersOnYourTurnOnly(t *testing.T) {
	arena := "ee579a32-a048-4335-b966-231ba731cdea" // Phyrexian Arena
	run := func(t *testing.T, commander bool) int {
		g, _ := effectstest.NewPlaneGame(t, f013CmdZone)
		effectstest.AdvanceToMain(t, g)
		next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Phyrexian Arena", OracleID: arena, TypeLine: "Enchantment",
			Owner: next.ID, Controller: next.ID, IsCommander: commander,
		})
		effectstest.ToNextUpkeep(t, g)
		hand := next.Hand.Size()
		effectstest.PassPriorityAroundTable(t, g)
		return next.Hand.Size() - hand
	}
	if got := run(t, true); got != 2 {
		t.Errorf("a commander's upkeep trigger drew %d cards on its owner's turn, want 2", got)
	}
	if got := run(t, false); got != 1 {
		t.Errorf("a card that is not a commander drew %d cards, want 1", got)
	}
}
