package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planechase Anthology plane cards, S82 gap7 batch f007 (#6479).

var (
	PlaneLetheLake     = effectstest.PlaneFixture{Oracle: "85592710-8637-4726-8b92-552b9be677c0", Name: "Lethe Lake", TypeLine: "Plane — Arkhos"}
	PlaneLlanowar      = effectstest.PlaneFixture{Oracle: "11b3fcb2-0b66-4d8b-8e66-a21a5da1c1f5", Name: "Llanowar", TypeLine: "Plane — Dominaria"}
	PlaneHorizon       = effectstest.PlaneFixture{Oracle: "065346cd-cd81-478e-8a62-2c7ea421bdcd", Name: "Horizon Boughs", TypeLine: "Plane — Pyrulea"}
	PlaneKilnspire     = effectstest.PlaneFixture{Oracle: "fc650404-991c-4639-b311-c35df81a254a", Name: "Kilnspire District", TypeLine: "Plane — Ravnica"}
	PlaneAshenIdolLair = effectstest.PlaneFixture{Oracle: "ac4fe2a2-76ff-49d9-b506-26a17b4bf892", Name: "Lair of the Ashen Idol", TypeLine: "Plane — Azgol"}
)

func gap7f007FillLibrary(p *game.Player, n int) {
	for range n {
		effectstest.PushLibraryCardForTest(p, game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
	}
}

func TestLetheLakeMillsTenAtYourUpkeep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneLetheLake)
	g, _ := effectstest.NewPlaneGame(t, PlaneLetheLake)
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		gap7f007FillLibrary(p, 30)
	}
	next := effectstest.ToNextUpkeep(t, g)
	lib, gy := next.Library.Size(), next.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - next.Library.Size(); got != 10 || next.Graveyard.Size()-gy != 10 {
		t.Errorf("the new planar controller milled %d cards, want 10", got)
	}
}

func TestLetheLakeChaosMillsTheTargetPlayer(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneLetheLake)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	gap7f007FillLibrary(opp, 30)
	lib := opp.Library.Size()
	myLib := me.Library.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - opp.Library.Size(); got != 10 {
		t.Errorf("the target milled %d cards, want 10", got)
	}
	if me.Library.Size() != myLib {
		t.Error("the planar controller milled")
	}
}

func TestLlanowarGivesEveryCreatureATapForGG(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneLlanowar)
	g, _ := effectstest.NewPlaneGame(t, PlaneLlanowar)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	land := effectstest.B12Permanent(g, me.ID, "Plain Land", "Land")
	g.BumpLayerVersionForTest()
	for name, id := range map[string]uuid.UUID{"own creature": mine, "opponent's creature": theirs} {
		if got := effectstest.ManaAbilityProduced(t, g, id); len(got) != 1 || got[0] != "{G}{G}" {
			t.Errorf("%s offers %v, want {G}{G}", name, got)
		}
	}
	if got := effectstest.ManaAbilityProduced(t, g, land); len(got) != 0 {
		t.Errorf("a land got %v", got)
	}
	effectstest.ActivateManaFor(t, g, me.ID, mine, 0, game.ManaAbilityParams{})
	if got := effectstest.SortedPool(me); len(got) != 2 || got[0] != "G" || got[1] != "G" {
		t.Errorf("tapping the creature made %v, want GG", got)
	}
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.BumpLayerVersionForTest()
	if got := effectstest.ManaAbilityProduced(t, g, theirs); len(got) != 0 {
		t.Errorf("the grant outlived the plane: %v", got)
	}
}

func TestLlanowarChaosUntapsYourCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneLlanowar)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if id := g.Battlefield.Cards[i].InstanceID; id == mine || id == theirs {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TmtB1Card(t, g, mine).Tapped || !effectstest.TmtB1Card(t, g, theirs).Tapped {
		t.Error("chaos should untap only the planar controller's creatures")
	}
}

func TestHorizonBoughsUntapsEveryPermanentInEveryUntapStep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneHorizon)
	for _, away := range []bool{false, true} {
		g, _ := effectstest.NewPlaneGame(t, PlaneHorizon)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
		land := effectstest.B12Permanent(g, third.ID, "Their Land", "Land")
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == land {
					g.Battlefield.Cards[i].Tapped = true
				}
			}
			if away {
				_ = g.PlaneswalkForEffect(me.ID)
			}
		})
		effectstest.ToNextUpkeep(t, g)
		if tapped := effectstest.TmtB1Card(t, g, land).Tapped; tapped != away {
			t.Errorf("planeswalked away=%v: a third player's land tapped=%v after another player's untap step", away, tapped)
		}
	}
}

func TestHorizonBoughsChaosFetchesUpToThreeBasicsTapped(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneHorizon)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := effectstest.SetLibraryTopFirst(me,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}, game.Card{Name: "Island", TypeLine: "Basic Land — Island"},
		game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"}, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"},
		game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0], ids[1], ids[2])
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range ids[:3] {
		if c, ok := g.LookupCardForEffect(id); !ok || !g.Battlefield.Contains(id) || !c.Tapped {
			t.Errorf("a fetched basic is not on the battlefield tapped")
		}
	}
	if g.Battlefield.Contains(ids[3]) || g.Battlefield.Contains(ids[4]) {
		t.Error("more than three cards, or a nonbasic, were put onto the battlefield")
	}
}

func TestKilnspireDistrictChargesAndAddsRedEachMain(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneKilnspire)
	g, _ := effectstest.NewPlaneGame(t, PlaneKilnspire)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	plane, _ := effectstest.FaceUpPlane(g, PlaneKilnspire.Oracle)
	if plane.Counters["charge"] != 1 || me.ManaPool.Total() != 1 {
		t.Fatalf("first main phase: %d charge counters, %d mana; want 1 and 1", plane.Counters["charge"], me.ManaPool.Total())
	}
	if got := effectstest.PoolColors(me); len(got) != 1 || got[0] != "R" {
		t.Errorf("the mana is %v, want one R", got)
	}
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	plane, _ = effectstest.FaceUpPlane(g, PlaneKilnspire.Oracle)
	if plane.Counters["charge"] != 2 || len(effectstest.PoolColors(next)) != 2 {
		t.Errorf("second main phase: %d counters and %v mana for the new planar controller; want 2 and RR", plane.Counters["charge"], effectstest.PoolColors(next))
	}
}

func TestKilnspireDistrictChaosPaysXForXDamage(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneKilnspire)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	g.WithWriteLock(func() { me.ManaPool = game.ManaPool{} })
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	life := opp.Life
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	for i := 0; i < 4 && effectstest.PayAmountPrompt(g, me.ID) == nil; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AnswerNumber(t, g, me.ID, 2)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 2 {
		t.Errorf("the target took %d damage, want 2", got)
	}
}

func TestLairOfTheAshenIdolSacrificesACreatureAtYourUpkeep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneAshenIdolLair)
	g, _ := effectstest.NewPlaneGame(t, PlaneAshenIdolLair)
	effectstest.AdvanceToMain(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, next.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, next.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the creature was not sacrificed")
	}
	if _, still := effectstest.FaceUpPlane(g, PlaneAshenIdolLair.Oracle); !still {
		t.Error("the plane was planeswalked away from although a creature was sacrificed")
	}
}

func TestLairOfTheAshenIdolPlaneswalksWhenYouCannotSacrifice(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAshenIdolLair)
	effectstest.AdvanceToMain(t, g)
	effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, still := effectstest.FaceUpPlane(g, PlaneAshenIdolLair.Oracle); still {
		t.Error("with no creature to sacrifice the planar controller did not planeswalk")
	}
}

func TestLairOfTheAshenIdolChaosMakesZombiesForTheTargetedPlayers(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneAshenIdolLair)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, effectstest.PlayerRefs(me.ID, opp.ID)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	zombies := func(p *game.Player) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Zombie" && c.Controller == p.ID {
				n++
			}
		}
		return n
	}
	if zombies(me) != 1 || zombies(opp) != 1 {
		t.Errorf("zombies: me %d, opponent %d; want 1 each", zombies(me), zombies(opp))
	}
}
