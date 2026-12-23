package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_phyrexian_test.go is Config.PlanPhyrexianLife (#7495): a Phyrexian
// symbol is paid with life when the mana that saves casts another spell
// this turn.

const (
	probeMana = "Cast Gitaxian Probe"
	probeLife = "Cast Gitaxian Probe (life)"
)

func phyrexianManaOnly() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PlanPhyrexianLife = false
	return heuristic.NewWithConfig(cfg)
}

// lifePaid is id's cast with n Phyrexian symbols paid in life and `mana`
// left to pay, as the enumerator stamps it (legal's allLifePayment).
func lifePaid(t *testing.T, id, label, mana string, n int) legal.Move {
	t.Helper()
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "phyrexian_life": n})
	m.Cost = &legal.MoveCost{Mana: mana, Life: 2 * n, PhyrexianLife: 2 * n}
	return m
}

func gitaxianProbe(id string) protocol.CardView {
	c := spell(id, 0, "Gitaxian Probe", "{U/P}")
	c.TypeLine = "Sorcery"
	return c
}

// probeCasts are the Probe's two payments, aimed at the next seat's hand.
func probeCasts(t *testing.T, id string) []legal.Move {
	t.Helper()
	mana, life := stampedCast(t, id, probeMana, "{U}"), lifePaid(t, id, probeLife, "{0}", 1)
	at := []map[string]string{playerTarget(1)}
	mana.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "targets": at})
	life.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "targets": at, "phyrexian_life": 1})
	return []legal.Move{mana, life}
}

// probeInput is the audit's board (seed 7560204, turn 1): one Island, the
// Probe and a held blue creature.
func probeInput(t *testing.T, life int, held protocol.CardView, moves ...legal.Move) aiseat.Input {
	t.Helper()
	probe := gitaxianProbe(cardID(10))
	hand := []protocol.CardView{probe}
	if held.InstanceID != "" {
		hand = append(hand, held)
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(1, 0, "precombat_main"),
		withBattlefield(planIsland(cardID(1))),
	)
	all := append([]legal.Move{passMove(0)}, probeCasts(t, probe.InstanceID)...)
	all = append(all, moves...)
	return input(0, v, all...)
}

func ascendantSpirit() protocol.CardView {
	c := creature(cardID(11), 0, "Ascendant Spirit", 2, 1)
	c.ManaCost = "{U}"
	return c
}

func TestPhyrexianLifeIsPaidForTheOneDropTheManaCasts(t *testing.T) {
	spirit := ascendantSpirit()
	in := probeInput(t, 40, spirit, stampedCast(t, spirit.InstanceID, "Cast Ascendant Spirit", "{U}"))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != probeLife {
		t.Errorf("chose %q (%s), want the Probe for 2 life and the Island for the Spirit", got, d.Reason)
	}
	if got := chose(t, in, decide(t, phyrexianManaOnly(), in)); got == probeLife {
		t.Error("PlanPhyrexianLife off pays the life too; this board no longer shows the difference")
	}
}

// With nothing for the Island to cast the mana pays, as before.
func TestPhyrexianLifeIsNotPaidForManaNothingWants(t *testing.T) {
	in := probeInput(t, 40, protocol.CardView{})
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != probeMana {
		t.Errorf("chose %q (%s), want the Island: nothing else is in hand", got, d.Reason)
	}
}

// Nor when the saved mana does not pay for the held card.
func TestPhyrexianLifeIsNotPaidForACardItCannotCast(t *testing.T) {
	big := creature(cardID(11), 0, "Riddlesmith", 2, 1)
	big.ManaCost = "{1}{U}"
	in := probeInput(t, 40, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != probeMana {
		t.Errorf("chose %q, want the Island: one mana does not cast Riddlesmith", got)
	}
}

// The floor holds: 11 life less 2 is under it, 12 less 2 is not.
func TestPhyrexianLifeForTheSavedManaKeepsTheFloor(t *testing.T) {
	spirit := ascendantSpirit()
	for life, want := range map[int]bool{11: false, 12: true} {
		in := probeInput(t, life, spirit, stampedCast(t, spirit.InstanceID, "Cast Ascendant Spirit", "{U}"))
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d) == probeLife; got != want {
			t.Errorf("at %d life paid life = %v (%s), want %v", life, got, d.Reason, want)
		}
	}
}

// Two Probes and two one-drops on two Islands: each payment is counted
// against the floor, so 13 life pays for one Probe and not for both.
func TestTwoPhyrexianPaymentsShareTheFloor(t *testing.T) {
	a, b := gitaxianProbe(cardID(10)), gitaxianProbe(cardID(12))
	x, y := ascendantSpirit(), ascendantSpirit()
	y.InstanceID = cardID(13)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(13), withHand(a, b, x, y)), newSeat(1)},
		withTurn(2, 0, "precombat_main"),
		withBattlefield(planIsland(cardID(1)), planIsland(cardID(2))),
	)
	moves := append([]legal.Move{passMove(0)}, probeCasts(t, a.InstanceID)...)
	moves = append(moves, probeCasts(t, b.InstanceID)...)
	moves = append(moves, stampedCast(t, x.InstanceID, "Cast Ascendant Spirit", "{U}"),
		stampedCast(t, y.InstanceID, "Cast Ascendant Spirit", "{U}"))
	in := input(0, v, moves...)
	d, tr, err := heuristic.New().DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	paid := 0
	for _, m := range tr.Plan {
		if m.Label == probeLife {
			paid++
		}
	}
	if paid != 1 {
		t.Errorf("the plan %+v (%s) pays life for %d Probes, want 1 at 13 life", tr.Plan, d.Reason, paid)
	}
}

// Seed 7560101's board: on five lands Act of Aggression and Porcelain
// Legionnaire are both cast only if both pay life (3 and 2 mana).
func TestTwoPhyrexianPaymentsAreWeighedTogether(t *testing.T) {
	act := spell(cardID(10), 0, "Act of Aggression", "{3}{R/P}{R/P}")
	act.Purpose = &protocol.PurposeView{Draws: 2}
	legionnaire := creature(cardID(11), 0, "Porcelain Legionnaire", 3, 1, keywords("first_strike"))
	legionnaire.ManaCost = "{2}{W/P}"
	var bf []protocol.CardView
	for i := range 3 {
		c := planIsland(cardID(1 + i))
		c.Name, c.TypeLine = "Mountain", "Basic Land — Mountain"
		c.ManaAbilities[0].Produced = "{R}"
		bf = append(bf, c)
	}
	bf = append(bf, custodyPlains(cardID(4)), custodyPlains(cardID(5)))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40), withHand(act, legionnaire)), newSeat(1)},
		withTurn(5, 0, "precombat_main"), withBattlefield(bf...))
	const actLife, legionnaireLife = "Cast Act of Aggression (life)", "Cast Porcelain Legionnaire (life)"
	in := input(0, v,
		passMove(0),
		stampedCast(t, act.InstanceID, "Cast Act of Aggression", "{3}{R}{R}"),
		lifePaid(t, act.InstanceID, actLife, "{3}", 2),
		stampedCast(t, legionnaire.InstanceID, "Cast Porcelain Legionnaire", "{2}{W}"),
		lifePaid(t, legionnaire.InstanceID, legionnaireLife, "{2}", 1),
	)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != actLife && got != legionnaireLife {
		t.Errorf("chose %q (%s), want both spells, both paying life", got, d.Reason)
	}
}

// Four Swamps, two Dismembers and one creature worth killing: the plan
// prices both at it, and 4 life for the mana to kill it twice is wasted.
func TestPhyrexianLifeIsNotPaidToKillOneCreatureTwice(t *testing.T) {
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, planSwamp(cardID(1+i)))
	}
	dragon := creature(cardID(5), 1, "Moltensteel Dragon", 4, 4, keywords("flying"))
	bf = append(bf, dragon)
	a, b := spell(cardID(10), 0, "Dismember", "{1}{B/P}{B/P}"), spell(cardID(11), 0, "Dismember", "{1}{B/P}{B/P}")
	const manaPaid, lifeLabel = "Cast Dismember", "Cast Dismember (life)"
	moves := []legal.Move{passMove(0)}
	for i := range 2 {
		c := []*protocol.CardView{&a, &b}[i]
		c.TypeLine = "Sorcery"
		at := []map[string]string{cardTarget(dragon.InstanceID)}
		mana, life := stampedCast(t, c.InstanceID, manaPaid, "{1}{B}{B}"), lifePaid(t, c.InstanceID, lifeLabel, "{1}", 2)
		mana.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "targets": at})
		life.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "targets": at, "phyrexian_life": 2})
		moves = append(moves, mana, life)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40), withHand(a, b)), newSeat(1)},
		withTurn(5, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, moves...)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != manaPaid {
		t.Errorf("chose %q (%s), want one Dismember for mana", got, d.Reason)
	}
}

func TestPlanPhyrexianLifeIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PlanPhyrexianLife || heuristic.BaselineConfig().PlanPhyrexianLife {
		t.Error("want PlanPhyrexianLife on in DefaultConfig and off in BaselineConfig")
	}
}
