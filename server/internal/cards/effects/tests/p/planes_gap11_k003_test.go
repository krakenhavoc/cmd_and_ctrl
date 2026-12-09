package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_gap11_k003_test.go — Ikori-All-You-Can-Eat (S82 GAP11 k003, seam
// S11-03, #6479): a perpetually gained mutate {4}.

var k003Ikori = effectstest.PlaneFixture{Oracle: "84f94351-0400-4a67-affa-a4d348ef88c5", Name: "Ikori-All-You-Can-Eat", TypeLine: "Plane — Ikoria"}

const k003GrizzlyBearsOracle = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"

func k003PlaneSettle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for range 12 {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func TestK003IkoriIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, k003Ikori)
}

func k003OnTopOfLibrary(p *game.Player, name, typeLine, oracle string) uuid.UUID {
	id := uuid.New()
	p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	return id
}

func k003OfferKeys(g *game.Game, p *game.Player, id uuid.UUID) map[string]bool {
	out := map[string]bool{}
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(id)
		for _, o := range g.CastOffersForLocked(p.ID, c, game.ZoneHand, nil) {
			if o != nil {
				out[o.Key] = true
			}
		}
	})
	return out
}

// Planeswalking here reveals past a Human to the first non-Human creature
// card, which goes to hand with mutate {4}; the Human goes to the bottom.
// The granted mutate merges the card onto a non-Human creature its owner
// owns, and is refused against a Human.
func TestK003IkoriFindsANonHumanThatPerpetuallyGainsMutate(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, k003Ikori)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bears := k003OnTopOfLibrary(me, "Grizzly Bears", "Creature — Bear", k003GrizzlyBearsOracle)
	human := k003OnTopOfLibrary(me, "Village Elder", "Creature — Human Druid", "")
	planeswalkToPlane(t, g, k003Ikori.Oracle)
	k003PlaneSettle(t, g, me.ID)
	if !me.Hand.Contains(bears) {
		t.Fatal("the non-Human creature card is not in hand")
	}
	if me.Hand.Contains(human) {
		t.Fatal("the Human creature card went to hand")
	}
	if bottom, _ := me.Library.Bottom(); bottom.InstanceID != human {
		t.Errorf("the revealed Human is not on the bottom of the library")
	}
	if !k003OfferKeys(g, me, bears)[game.GrantedMutateKey] {
		t.Fatal("the found card is not offered mutate")
	}
	if k003OfferKeys(g, me, human)[game.GrantedMutateKey] {
		t.Error("a card Ikori did not find is offered mutate")
	}

	// The trigger resolved past the main phase's priority; cast in the next
	// main phase.
	effectstest.AdvanceToMain(t, g)
	humanHost := effectstest.B12Creature(g, me.ID, "Human Soldier", "Creature — Human Soldier", 1, 1)
	cat := effectstest.B12Creature(g, me.ID, "Savannah Cat", "Creature — Cat", 1, 1)
	if err := g.CastSpell(me.ID, bears, game.CastSpellParams{
		AlternativeCost: game.GrantedMutateKey,
		Targets:         []game.TargetRef{{Kind: game.TargetCard, ID: humanHost}},
		Strict:          true,
	}); err == nil {
		t.Fatal("mutate onto a Human was allowed")
	}
	if err := g.CastSpell(me.ID, bears, game.CastSpellParams{
		AlternativeCost: game.GrantedMutateKey,
		Targets:         []game.TargetRef{{Kind: game.TargetCard, ID: cat}},
	}); err != nil {
		t.Fatalf("cast for the granted mutate: %v", err)
	}
	effectstest.ResolveMutate(t, g, me.ID, false)
	f := effectstest.ReadMerged(t, g, cat)
	if !f.OnBattlefield || f.Name != "Grizzly Bears" || len(f.Components) != 2 {
		t.Errorf("after mutating over: %+v, want Grizzly Bears over the Cat", f)
	}
	if g.Battlefield.Contains(bears) && bears != cat {
		t.Error("the mutating spell entered as its own permanent")
	}
}

// Chaos destroys every Human, whoever controls it, and nothing else.
func TestK003IkoriChaosDestroysAllHumans(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, k003Ikori)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	k003OnTopOfLibrary(me, "Grizzly Bears", "Creature — Bear", k003GrizzlyBearsOracle)
	planeswalkToPlane(t, g, k003Ikori.Oracle)
	k003PlaneSettle(t, g, me.ID)
	mine := effectstest.B12Creature(g, me.ID, "Human Soldier", "Creature — Human Soldier", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Human Wizard", "Creature — Human Wizard", 1, 1)
	cat := effectstest.B12Creature(g, me.ID, "Savannah Cat", "Creature — Cat", 1, 1)
	rollChaos(t, g, me.ID)
	k003PlaneSettle(t, g, me.ID)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("a Human survived chaos")
	}
	if !g.Battlefield.Contains(cat) {
		t.Error("a non-Human died to chaos")
	}
}
