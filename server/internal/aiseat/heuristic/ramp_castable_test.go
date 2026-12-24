package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_castable_test.go — #7632: ramp the bot can cast is not passed over
// (idle_rock_payable.go, animate_self_paid.go, searched_land_drop.go).

// signetBesideInstant is the first main phase of a late turn: `open` Swamps
// untapped and seven lands tapped, with Arcane Signet and an instant of cost
// `cost` in hand.
func signetBesideInstant(t *testing.T, open int, cost string) aiseat.Input {
	t.Helper()
	var bf []protocol.CardView
	for i := range 7 {
		c := planSwamp(cardID(100 + i))
		c.Tapped = true
		bf = append(bf, c)
	}
	for i := range open {
		bf = append(bf, planSwamp(cardID(i+1)))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(arcaneSignet(cardID(20), 0), spell(cardID(21), 0, "Big Trick", cost))), newSeat(1)},
		withTurn(9, 0, "precombat_main"),
		withBattlefield(bf...),
	)
	return input(0, v, passMove(0), stampedCast(t, cardID(20), "Cast Arcane Signet", "{2}"))
}

// judged-bac9e9cc-1405-s0: two Swamps open and a three-mana instant in hand.
func TestIdleRockIgnoresAnInstantTheTurnCannotPay(t *testing.T) {
	in := signetBesideInstant(t, 2, "{1}{U}{R}")
	off := func(c *heuristic.Config) { c.IdleRockKeepsPayable = false }
	if d := decideWith(t, in, off); in.Moves[d.Index].Kind != legal.KindPass {
		t.Fatalf("with the switch off the bot makes %q (%s); this board no longer shows the problem", moveLabel(in, d), d.Reason)
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Arcane Signet" {
		t.Errorf("the bot makes %q (%s), want Arcane Signet", moveLabel(in, d), d.Reason)
	}
}

// An instant the open mana pays for keeps it.
func TestIdleRockStillKeepsAPayableInstant(t *testing.T) {
	in := signetBesideInstant(t, 3, "{1}{U}{R}")
	if d := decideWith(t, in, nil); in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("payable now: the bot makes %q (%s), want a pass", moveLabel(in, d), d.Reason)
	}
}

// judged-052c330a-1621-s3: a mana creature an opponent's static kills as it
// enters is not cast with idle mana; one that survives still is.
func TestAnIdleManaCreatureThatDiesIsNotCast(t *testing.T) {
	board := func(owner int, sweep protocol.SweepView, kind string) aiseat.Input {
		lord := creature(cardID(40), owner, "Shrinking Lord", 4, 7)
		lord.AbilityRows = []protocol.AbilityRowView{{Kind: kind, Label: "shrinks"}}
		lord.Purpose = &protocol.PurposeView{Sweep: &sweep}
		bf := []protocol.CardView{lord}
		for i := range 7 {
			bf = append(bf, planForest(cardID(i+1)))
		}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(llanowarElves(cardID(20), 0))), newSeat(1)},
			withTurn(9, 0, "precombat_main"), withBattlefield(bf...))
		return input(0, v, passMove(0), stampedCast(t, cardID(20), "Cast Llanowar Elves", "{G}"))
	}
	minus := protocol.SweepView{Matches: "creatures", How: "minus", Amount: 2, OpponentsOnly: true}
	in := board(1, minus, "static")
	off := func(c *heuristic.Config) { c.IdleRockSurvivesEntry = false }
	if d := decideWith(t, in, off); moveLabel(in, d) != "Cast Llanowar Elves" {
		t.Fatalf("with the switch off the bot makes %q (%s); this board no longer shows the problem", moveLabel(in, d), d.Reason)
	}
	if d := decideWith(t, in, nil); in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("the bot makes %q (%s), want a pass", moveLabel(in, d), d.Reason)
	}
	for name, in := range map[string]aiseat.Input{
		"the bot's own":           board(0, minus, "static"),
		"an enters effect, spent": board(1, minus, "triggered"),
		"a destroy sweep":         board(1, protocol.SweepView{Matches: "creatures", How: "destroy", OpponentsOnly: true}, "static"),
	} {
		if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Llanowar Elves" {
			t.Errorf("%s: the bot makes %q (%s), want Llanowar Elves", name, moveLabel(in, d), d.Reason)
		}
	}
}

const manlandRow = "{3}: Until end of turn, this land becomes a 5/5 green Plant creature with reach. It's still a land."

// manlandBoard is seat 0's first main phase with a manland and `others`
// untapped Forests, and Arcane Signet in hand when rock is set.
func manlandBoard(t *testing.T, others int, rock bool, label string) aiseat.Input {
	t.Helper()
	manland := planForest(cardID(30))
	manland.Name, manland.TypeLine = "Plant Preserve", "Land — Desert"
	manland.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: label, ManaCost: "{3}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"animate"}},
	}}
	bf := []protocol.CardView{manland}
	for i := range others {
		bf = append(bf, planForest(cardID(i+1)))
	}
	for i := range 6 {
		c := planForest(cardID(100 + i))
		c.Tapped = true
		bf = append(bf, c)
	}
	var hand []protocol.CardView
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(30), "animate", nil)}
	if rock {
		hand = append(hand, arcaneSignet(cardID(20), 0))
		moves = append(moves, stampedCast(t, cardID(20), "Cast Arcane Signet", "{2}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withTurn(9, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v, moves...)
}

// judged-8055d270-2764-s3: two Swamps and Cactus Preserve pay the Preserve's
// own {3}, and Mind Stone stays in hand.
func TestAManlandIsNotAnimatedWithItsOwnMana(t *testing.T) {
	in := manlandBoard(t, 2, true, manlandRow)
	off := func(c *heuristic.Config) { c.AnimateNeedsUntapped = false }
	if d := decideWith(t, in, off); moveLabel(in, d) != "animate" {
		t.Fatalf("with the switch off the bot makes %q (%s); this board no longer shows the problem", moveLabel(in, d), d.Reason)
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Arcane Signet" {
		t.Errorf("the bot makes %q (%s), want Arcane Signet", moveLabel(in, d), d.Reason)
	}
}

// With three other lands the manland stays untapped, and a row that also puts
// counters on it lasts past the turn: both keep their price.
func TestAnAnimationThatStaysUntappedOrLastsKeepsItsPrice(t *testing.T) {
	const barrens = "{3}: Put two +1/+1 counters on this land. Then you may have it becomes a 0/0 creature until end of turn."
	off := heuristic.DefaultConfig()
	off.AnimateNeedsUntapped = false
	for name, in := range map[string]aiseat.Input{
		"paid by others": manlandBoard(t, 3, false, manlandRow),
		"with counters":  manlandBoard(t, 2, false, barrens),
	} {
		on, was := rankValue(t, heuristic.New(), in, "animate"), rankValue(t, heuristic.NewWithConfig(off), in, "animate")
		if on != was || on <= 0 {
			t.Errorf("%s: priced %+.2f, want the old %+.2f", name, on, was)
		}
	}
}

// cultivateRank prices a {2}{G} spell with purpose ps for seat 0 on turn 4
// with four mana sources and the six-drop `want` in hand.
func cultivateRank(t *testing.T, on bool, ps protocol.PurposeView, played int, extra []protocol.CardView, bf ...protocol.CardView) float64 {
	t.Helper()
	cult := spell(cardID(20), 0, "Land Search", "{2}{G}")
	cult.TypeLine, cult.Purpose = "Sorcery", &ps
	six := creature(cardID(21), 0, "Six Drop", 6, 6)
	six.ManaCost = "{4}{G}{G}"
	for i := range 4 {
		bf = append(bf, planForest(cardID(i+1)))
	}
	hand := append([]protocol.CardView{cult, six}, extra...)
	drops := func(p *protocol.PlayerView) { p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, played }
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), drops), newSeat(1)},
		withTurn(4, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0), stampedCast(t, cardID(20), "Cast Land Search", "{2}{G}"))
	cfg := heuristic.DefaultConfig()
	cfg.PriceSearchedLandDrop = on
	return rankValue(t, heuristic.NewWithConfig(cfg), in, "Cast Land Search")
}

// judged-893461d7-647-s2: Cultivate with no land in hand is also this turn's
// land drop, with the bot's landfall for it.
func TestASearchedLandIsTheLandDrop(t *testing.T) {
	split := protocol.PurposeView{Lands: 1, Tutors: 1}
	w := heuristic.DefaultWeights()
	gain := func(extra []protocol.CardView, bf ...protocol.CardView) float64 {
		return cultivateRank(t, true, split, 0, extra, bf...) - cultivateRank(t, false, split, 0, extra, bf...)
	}
	want := w.ManaSource - w.Hand + heuristic.DefaultConfig().RampPerMana
	plain := gain(nil)
	if diff := plain - want; diff < -1e-9 || diff > 1e-9 {
		t.Errorf("the land drop adds %+.2f, want %+.2f", plain, want)
	}
	if with := gain(nil, tatyova(cardID(40), 0)); with <= plain {
		t.Errorf("with a landfall payoff out it adds %+.2f, want more than %+.2f", with, plain)
	}
}

// No land drop is supplied when the bot holds a land, has played one, or the
// spell puts no land into the hand.
func TestASearchedLandWithNoDropToFillAddsNothing(t *testing.T) {
	split := protocol.PurposeView{Lands: 1, Tutors: 1}
	for name, c := range map[string]struct {
		ps     protocol.PurposeView
		played int
		extra  []protocol.CardView
	}{
		"land in hand":   {split, 0, []protocol.CardView{planForest(cardID(50))}},
		"drop used":      {split, 1, nil},
		"ramp alone":     {protocol.PurposeView{Lands: 1}, 0, nil},
		"tutor, no land": {protocol.PurposeView{Tutors: 1}, 0, nil},
	} {
		on, off := cultivateRank(t, true, c.ps, c.played, c.extra), cultivateRank(t, false, c.ps, c.played, c.extra)
		if on != off {
			t.Errorf("%s: the switch moves the price from %+.2f to %+.2f", name, off, on)
		}
	}
}
