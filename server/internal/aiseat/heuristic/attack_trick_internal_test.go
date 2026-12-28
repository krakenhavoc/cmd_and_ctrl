package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_trick_internal_test.go — Config.AttackTrickRisk (#8362
// look-ahead): an attack weighs the pump a defender could cast on its
// blocker, from public information only (the hand count, open mana, the
// colours its open sources make and its commander has).

// trickBoard is the bot's Centaur Courser 3/3 attacking "them", whose
// Grizzly Bears 2/2 dies to it without killing it, and whose land is
// open. hand is their hand count; cmdr, when not "", gives them a
// commander of that colour in the command zone.
func trickBoard(hand int, land protocol.CardView, cmdr string) (*state, *SeatEval, *protocol.CardView, []*protocol.CardView) {
	view := &protocol.GameView{}
	view.Seats = []protocol.PlayerView{{ID: "me"}, {ID: "them"}}
	if cmdr != "" {
		view.Seats[1].Command.Cards = []protocol.CardView{{InstanceID: "cmdr", Owner: "them", Controller: "them",
			TypeLine: "Legendary Creature — Elf", IsCommander: true, Colors: []string{cmdr}}}
	}
	view.Battlefield.Cards = []protocol.CardView{
		{InstanceID: "courser", Name: "Centaur Courser", Controller: "me", Owner: "me", TypeLine: "Creature — Centaur", Power: 3, Toughness: 3},
		{InstanceID: "bears", Name: "Grizzly Bears", Controller: "them", Owner: "them", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		land,
	}
	def, me := &SeatEval{ID: "them", Life: 30, Hand: hand}, &SeatEval{ID: "me", Life: 30}
	st := &state{me: "me", myTurn: true, step: "declare_attackers", view: view, w: DefaultWeights(),
		opps: []*SeatEval{def}, evals: map[string]*SeatEval{"them": def, "me": me}, myEval: me, bf: map[string]*protocol.CardView{}}
	bf := view.Battlefield.Cards
	for i := range bf {
		st.bf[bf[i].InstanceID] = &bf[i]
	}
	return st, def, &bf[0], []*protocol.CardView{&bf[1]}
}

func trickLand(name, produced string, tapped bool) protocol.CardView {
	return protocol.CardView{InstanceID: "land", Name: name, Controller: "them", Owner: "them", TypeLine: "Basic Land — " + name,
		Tapped: tapped, ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: produced}}}
}

// trickPrices is the attack's value with the switch on and off.
func trickPrices(st *state, def *SeatEval, atk *protocol.CardView, defenders []*protocol.CardView) (on, off float64) {
	cfg := DefaultConfig()
	cfg.AttackTrickRisk = true
	on, _ = NewWithConfig(cfg).attackValueOf(st, atk, def, defenders, 0, 0)
	cfg.AttackTrickRisk = false
	off, _ = NewWithConfig(cfg).attackValueOf(st, atk, def, defenders, 0, 0)
	return on, off
}

// The attack is priced down when the defender could pump its blocker,
// and only then.
func TestAttackPricesAPumpOnTheBlocker(t *testing.T) {
	forest := trickLand("Forest", "{G}", false)
	for _, c := range []struct {
		name   string
		hand   int
		land   protocol.CardView
		cmdr   string
		priced bool
	}{
		{"a Forest open and three cards", 3, forest, "", true},
		{"a green commander", 3, forest, "G", true},
		{"no card in hand", 0, forest, "", false},
		{"the Forest tapped", 3, trickLand("Forest", "{G}", true), "", false},
		{"only an Island open", 3, trickLand("Island", "{U}", false), "", false},
		{"a mono-blue commander", 3, forest, "U", false},
	} {
		st, def, atk, defenders := trickBoard(c.hand, c.land, c.cmdr)
		on, off := trickPrices(st, def, atk, defenders)
		if c.priced && !(on < off) {
			t.Errorf("%s: %.3f on, %.3f off; want the pump priced", c.name, on, off)
		}
		if !c.priced && on != off {
			t.Errorf("%s: %.3f on, %.3f off; want no pump priced", c.name, on, off)
		}
	}
}

// The window: a blocker a +AttackTrickPump pump brings to lethal, that
// does not already kill and that deals damage at all.
func TestAttackTrickWindow(t *testing.T) {
	for _, c := range []struct {
		name   string
		ap, at int
		bp, bt int
		priced bool
	}{
		{"3/3 into a 1/1 (+2 kills)", 3, 3, 1, 1, true},
		{"3/3 into a 3/2 (kills already)", 3, 3, 3, 2, false},
		{"3/3 into a 0/4 (no damage)", 3, 3, 0, 4, false},
		{"4/4 into a 1/1 (past +2)", 4, 4, 1, 1, false},
	} {
		st, def, atk, defenders := trickBoard(3, trickLand("Forest", "{G}", false), "")
		atk.Power, atk.Toughness = c.ap, c.at
		defenders[0].Power, defenders[0].Toughness = c.bp, c.bt
		on, off := trickPrices(st, def, atk, defenders)
		if c.priced && !(on < off) || !c.priced && on != off {
			t.Errorf("%s: %.3f on, %.3f off; want priced %v", c.name, on, off, c.priced)
		}
	}
}

// Fair play: a pump named in the defender's hand changes nothing (the
// price reads the count), and neither does one in its library.
func TestAttackTrickReadsNoHiddenCard(t *testing.T) {
	st, def, atk, defenders := trickBoard(3, trickLand("Forest", "{G}", false), "")
	base, _ := trickPrices(st, def, atk, defenders)
	pump := protocol.CardView{InstanceID: "gg", Name: "Giant Growth", Owner: "them", TypeLine: "Instant", ManaCost: "{G}"}
	st.view.Seats[1].Hand = protocol.ZoneView{Kind: "hand", Owner: "them", Count: 3, Cards: []protocol.CardView{pump}}
	st.view.Seats[1].Library = protocol.ZoneView{Kind: "library", Owner: "them", Count: 1, Cards: []protocol.CardView{pump}}
	if got, _ := trickPrices(st, def, atk, defenders); got != base {
		t.Errorf("a hidden pump moved the price: %.3f, want %.3f", got, base)
	}
}

// judged-72a61490-1086-s1: the guessed pump on Jolrael 1/2 is no reason
// to Chaos Warp it in the main phase to open Scrawling Crawler 3/2's
// attack. The opened attack is priced without the trick, and the bot
// casts Lightning Greaves as the judge does, with the switch on or off.
func TestAGuessedTrickOpensNoAttack(t *testing.T) {
	in := loadStrengthWindow(t, "judged-72a61490-1086-s1")
	for _, on := range []bool{true, false} {
		cfg := DefaultConfig()
		cfg.AttackTrickRisk = on
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if got := in.Moves[d.Index].Label; got != "Cast Lightning Greaves" {
			t.Errorf("AttackTrickRisk %v: chose %q (%s); want Lightning Greaves", on, got, d.Reason)
		}
	}
}
