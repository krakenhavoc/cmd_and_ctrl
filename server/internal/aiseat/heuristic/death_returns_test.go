package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_returns_test.go is #8665's Config.RemovalSeesDeathReturns: a
// destroy or a damage kill at an opposing creature that comes back after
// it dies (undying, persist) is worth only a share of it. The tables are
// destroy_kept_picks_test.go's: the pick at seat 1, a 3/3 Ogre at seat 2.

func blindToDeathReturns() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.RemovalSeesDeathReturns = false
	return heuristic.NewWithConfig(c)
}

// undyingWurm is seat 1's 4/4 with undying (Geralf's Messenger's shape,
// bigger than the Ogre so the old price takes it).
func undyingWurm(opts ...func(*protocol.CardView)) protocol.CardView {
	c := creature(cardID(3), 1, "Undying Wurm", 4, 4, keywords("undying"))
	for _, o := range opts {
		o(&c)
	}
	return c
}

// burnTable is keptPickTable for a burn spell.
func burnTable(t *testing.T, burn protocol.CardView, pick protocol.CardView) (aiseat.Input, string, string) {
	t.Helper()
	ogre := creature(cardID(2), 2, "Ogre", 3, 3)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(burn)), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{pick, ogre}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	atPick, atOgre := "Burn "+pick.Name, "Burn the Ogre"
	in := input(0, v, passMove(0),
		castMove(t, 0, burn.InstanceID, atPick, cardTarget(pick.InstanceID)),
		castMove(t, 0, burn.InstanceID, atOgre, cardTarget(ogre.InstanceID)))
	return in, atPick, atOgre
}

// Murder at Geralf's Messenger: it comes back, so the destroy goes at the
// Ogre. With the switch off it goes at the undying creature.
func TestDestroyPassesAnUndyingCreature(t *testing.T) {
	in, atWurm, atOgre := keptPickTable(t, myGrip(cardID(20)), undyingWurm())
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, blindToDeathReturns(), in)); got != atWurm {
		t.Errorf("with RemovalSeesDeathReturns off the heuristic chose %q; the test no longer shows #8665", got)
	}
}

// Persist is the same with -1/-1 counters (Kitchen Finks).
func TestDestroyPassesAPersistCreature(t *testing.T) {
	p := creature(cardID(3), 1, "Persist Wurm", 4, 4, keywords("persist"))
	in, atP, atOgre := keptPickTable(t, myGrip(cardID(20)), p)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	on, off := rankValue(t, noHoldRemoval(), in, atP), rankValue(t, blindToDeathReturns(), in, atP)
	if !(on < off) {
		t.Errorf("a destroy at a persist 4/4 priced %.3f, want below the old %.3f", on, off)
	}
}

// An undying creature that already has a +1/+1 counter, and a persist one
// with a -1/-1 counter, stay dead (CR 702.93a, 702.79a), and a token
// ceases to exist (CR 111.7): each keeps its whole price.
func TestDestroyKeepsItsPriceAtACreatureThatStaysDead(t *testing.T) {
	for name, pick := range map[string]protocol.CardView{
		"undying with a +1/+1 counter": undyingWurm(func(c *protocol.CardView) { c.Counters = map[string]int{"+1/+1": 1} }),
		"persist with a -1/-1 counter": creature(cardID(3), 1, "Persist Wurm", 4, 4, keywords("persist"),
			func(c *protocol.CardView) { c.Counters = map[string]int{"-1/-1": 1} }),
		"an undying token": asToken(undyingWurm()),
	} {
		in, at, _ := keptPickTable(t, myGrip(cardID(20)), pick)
		on, off := rankValue(t, noHoldRemoval(), in, at), rankValue(t, blindToDeathReturns(), in, at)
		if on != off {
			t.Errorf("%s: priced %.3f with the switch, %.3f without; want the same", name, on, off)
		}
		if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != at {
			t.Errorf("%s: the heuristic chose %q, want %q", name, got, at)
		}
	}
}

// An exile is no death: it keeps its whole price at the undying creature.
func TestExileKeepsItsPriceAtAnUndyingCreature(t *testing.T) {
	in, atWurm, _ := keptPickTable(t, myUnmaking(cardID(20)), undyingWurm())
	on, off := rankValue(t, noHoldRemoval(), in, atWurm), rankValue(t, blindToDeathReturns(), in, atWurm)
	if on != off {
		t.Errorf("an exile at an undying 4/4 priced %.3f with the switch, %.3f without; want the same", on, off)
	}
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atWurm {
		t.Errorf("the heuristic chose %q, want the exile at the undying creature", got)
	}
}

// Lightning Bolt at a 3/3 with undying kills it and it comes back with a
// counter; at the Ogre it kills for good.
func TestBurnPassesAnUndyingCreature(t *testing.T) {
	small := creature(cardID(3), 1, "Undying Bear", 3, 3, keywords("undying"))
	in, atBear, atOgre := burnTable(t, myBolt(cardID(20)), small)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, blindToDeathReturns(), in)); got != atBear {
		t.Errorf("with RemovalSeesDeathReturns off the heuristic chose %q; the test no longer shows #8665", got)
	}
}

// Bloodghast's declared return is read by the damage kill too.
func TestBurnAtACreatureThatReturnsByItself(t *testing.T) {
	bg := creature(cardID(3), 1, "Bloodghast", 3, 3)
	bg.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return it from your graveyard to the battlefield",
		Purpose: &protocol.PurposeView{ReturnsSource: "battlefield"}}}
	in, atBG, _ := burnTable(t, myBolt(cardID(20)), bg)
	on, off := rankValue(t, noHoldRemoval(), in, atBG), rankValue(t, blindToDeathReturns(), in, atBG)
	if !(on < off) {
		t.Errorf("a Bolt at a self-returning 3/3 priced %.3f, want below the old %.3f", on, off)
	}
}
