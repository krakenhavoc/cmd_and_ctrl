package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loyalty_choice_test.go is #7620: which loyalty ability the bot picks,
// and when (Config.PriceStunRows, LifeLossDrawsAfterCombat and
// SpendDoomedLoyalty).

const (
	surveilRow  = "0: Surveil 2. Then draw a card for each opponent who lost life this turn."
	stunRow     = "−2: Tap target creature. Put two stun counters on it."
	beastRow    = "+1: Create a 3/3 green Beast creature token."
	drawFourRow = "−3: Draw cards equal to the greatest power among creatures you control."
)

func walker(id string, loyalty int, rows ...protocol.ActivatedAbilityView) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Walker", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{2}{U}{B}", KnownByYou: true,
		Counters: map[string]int{"loyalty": loyalty}, StartingLoyalty: 4, ActivatedAbilities: rows,
	}
}

func loyaltyMove(t *testing.T, w protocol.CardView, index, cost int, label string, targets ...map[string]string) legal.Move {
	params := map[string]any{"source_card_id": w.InstanceID, "ability_index": index}
	if len(targets) > 0 {
		params["targets"] = targets
	}
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(w.InstanceID), Params: mustJSON(t, params),
		Cost: &legal.MoveCost{Loyalty: cost},
	}
}

func without(f func(*heuristic.Config)) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	f(&c)
	return heuristic.NewWithConfig(c)
}

// lifeLossBoard is the bot with a 2/2 flier and a 1/3, a planeswalker with
// a stun and a life-loss draw, and three opponents: one with no creature,
// two with an untapped ground creature. hit is the opponents the log shows
// being dealt damage this turn.
func lifeLossBoard(t *testing.T, step string, attackers bool, hit ...int) aiseat.Input {
	w := walker(cardID(1), 4,
		protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: surveilRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(0),
			Purpose: &protocol.PurposeView{DrawsCounted: "opponents_lost_life"}},
		protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: stunRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(-2),
			Purpose: &protocol.PurposeView{StunsTarget: 2}})
	bear := creature(cardID(5), 2, "Bear", 3, 4)
	// 1 power, so the stun does not leave the planeswalker in reach of an
	// attack: that is PriceExposedLoyalty's charge (#7720), not this rule's.
	cards := []protocol.CardView{w, bear, creature(cardID(6), 3, "Wall", 1, 3)}
	opts := []cardOpt{}
	if !attackers {
		opts = append(opts, tapped())
	}
	cards = append(cards,
		creature(cardID(2), 0, "Bird", 2, 2, append(opts, keywords("flying"))...),
		creature(cardID(3), 0, "Ninja", 1, 3, opts...))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 0, step))
	if step == "precombat_main" {
		withUpcoming("begin_combat", "declare_attackers", "combat_damage", "postcombat_main", "end")(&v)
	} else {
		withUpcoming("end", "cleanup")(&v)
	}
	// Damage from the turn before does not count.
	last := 1
	v.Log = append(v.Log, protocol.LogEvent{Seq: 1, Kind: protocol.LogDamage, Turn: 8, TargetSeat: &last, Amount: 3})
	for i := range hit {
		v.Log = append(v.Log, protocol.LogEvent{Seq: uint64(2 + i), Kind: protocol.LogDamage, Turn: 9, TargetSeat: &hit[i], Amount: 2})
	}
	return input(0, v, passMove(0),
		loyaltyMove(t, w, 0, 0, surveilRow),
		loyaltyMove(t, w, 1, -2, stunRow, cardTarget(bear.InstanceID)))
}

// judged-f169e2ec-642-s2 in small: the attack reaches two opponents, so
// the planeswalker waits for the second main phase.
func TestLifeLossDrawWaitsForCombat(t *testing.T) {
	in := lifeLossBoard(t, "precombat_main", true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want combat first", got)
	}
	off := without(func(c *heuristic.Config) { c.LifeLossDrawsAfterCombat = false })
	if got := chose(t, in, decide(t, off, in)); got != stunRow {
		t.Errorf("with LifeLossDrawsAfterCombat off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With no attacker to send, waiting gains nothing.
func TestLifeLossDrawDoesNotWaitWithoutAnAttack(t *testing.T) {
	in := lifeLossBoard(t, "precombat_main", false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Error("the heuristic held the planeswalker with no attack to wait for")
	}
}

// After combat the draw is worth the opponents hit this turn, and beats
// the stun; with nobody hit it does not.
func TestLifeLossDrawAfterCombat(t *testing.T) {
	in := lifeLossBoard(t, "postcombat_main", false, 1, 2, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != surveilRow {
		t.Errorf("the heuristic chose %q, want the three cards", got)
	}
	off := without(func(c *heuristic.Config) { c.LifeLossDrawsAfterCombat = false })
	if got := chose(t, in, decide(t, off, in)); got != stunRow {
		t.Errorf("with LifeLossDrawsAfterCombat off the heuristic chose %q; the test no longer shows the difference", got)
	}
	in = lifeLossBoard(t, "postcombat_main", false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != stunRow {
		t.Errorf("with nobody hit the heuristic chose %q, want the stun", got)
	}
}

// Two untaps missed are not a removal: with two opponents hit, the two
// cards beat the stun only when it is priced as one.
func TestAStunIsNotPricedAsRemoval(t *testing.T) {
	in := lifeLossBoard(t, "postcombat_main", false, 1, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != surveilRow {
		t.Errorf("the heuristic chose %q, want the two cards", got)
	}
	off := without(func(c *heuristic.Config) { c.PriceStunRows = false })
	if got := chose(t, in, decide(t, off, in)); got != stunRow {
		t.Errorf("with PriceStunRows off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// doomBoard is the bot at `life` with a 4/4 and a planeswalker on three
// loyalty, facing `soldiers` 3/3s.
func doomBoard(t *testing.T, life, soldiers int) aiseat.Input {
	w := walker(cardID(1), 3,
		protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: beastRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(1)},
		protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: drawFourRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(-3),
			Purpose: &protocol.PurposeView{DrawsCounted: "greatest_power"}})
	cards := []protocol.CardView{w, creature(cardID(2), 0, "Angel", 4, 4)}
	for i := range soldiers {
		cards = append(cards, creature(cardID(10+i), 1, "Soldier", 3, 3))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)},
		withBattlefield(cards...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), loyaltyMove(t, w, 0, 1, beastRow), loyaltyMove(t, w, 1, -3, drawFourRow))
}

// judged-bfd727c2-2471-s3 in small: eight 3/3s kill the bot at 11 through
// one blocker or two, so the last loyalty buys the cards.
func TestDoomedLoyaltyIsSpent(t *testing.T) {
	in := doomBoard(t, 11, 8)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != drawFourRow {
		t.Errorf("the heuristic chose %q, want the four cards", got)
	}
	off := without(func(c *heuristic.Config) { c.SpendDoomedLoyalty = false })
	if got := chose(t, in, decide(t, off, in)); got != beastRow {
		t.Errorf("with SpendDoomedLoyalty off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Where the bot survives the swing, or one more body would make it
// survive, the planeswalker is kept.
func TestLoyaltyIsKeptWhileTheBotLives(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"a healthy life total": doomBoard(t, 40, 8),
		"the token stops it":   doomBoard(t, 6, 3),
	} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != beastRow {
			t.Errorf("%s: the heuristic chose %q, want the token", name, got)
		}
	}
}

func TestLoyaltyChoiceSwitchDefaults(t *testing.T) {
	d, b := heuristic.DefaultConfig(), heuristic.BaselineConfig()
	if !d.PriceStunRows || !d.LifeLossDrawsAfterCombat || !d.SpendDoomedLoyalty {
		t.Error("#7620's switches: want on in DefaultConfig")
	}
	if b.PriceStunRows || b.LifeLossDrawsAfterCombat || b.SpendDoomedLoyalty {
		t.Error("#7620's switches: want off in BaselineConfig")
	}
}
