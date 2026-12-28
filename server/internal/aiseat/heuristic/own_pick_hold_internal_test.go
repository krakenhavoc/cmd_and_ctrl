package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_pick_hold_test.go is #9467's Config.OwnPickKeepsHold, on the two
// windows of seeds 13571201 and 13571001 where Unexplained Absence exiled
// the bot's own Swiftfoot Boots and Arcane Signet.

func ownPickPolicies() (on, off *Policy) {
	cfg := DefaultConfig()
	cfg.OwnPickKeepsHold = false
	return New(), NewWithConfig(cfg)
}

func aimChosen(t *testing.T, p *Policy, in aiseat.Input) string {
	t.Helper()
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func aimValue(t *testing.T, p *Policy, in aiseat.Input, label string) float64 {
	t.Helper()
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label == label {
			v, _ := p.valueOf(st, m)
			return v
		}
	}
	t.Fatalf("no move %q", label)
	return 0
}

const (
	absenceAt        = "Cast Unexplained Absence targeting "
	bootsWindow      = "own-exile-f1fcc182-2178-s2"
	signetWindow     = "own-exile-01666525-1995-s1"
	bootsAndEsix     = absenceAt + "Swiftfoot Boots and Esix, Fractal Bloom"
	signetAndVampire = absenceAt + "Arcane Signet and Vampire Demon"
)

func TestOwnPermanentIsNoReasonToSpendAHeldExile(t *testing.T) {
	on, off := ownPickPolicies()
	for window, own := range map[string]string{bootsWindow: bootsAndEsix, signetWindow: signetAndVampire} {
		in := loadStrengthPosition(t, window)
		if got := aimChosen(t, off, in); got != own {
			t.Errorf("%s: with the switch off chose %q, want the game's %q", window, got, own)
		}
		got := aimChosen(t, on, in)
		if rest, ok := strings.CutPrefix(got, absenceAt); ok && rest != "Esix, Fractal Bloom" && rest != "Vampire Demon" {
			t.Errorf("%s: chose %q, which exiles the bot's own permanent", window, got)
		}
	}
}

// Whenever the cast is made, the own slot is worth less filled than empty.
func TestOwnRockOrEquipmentIsWorthMoreThanTheCloak(t *testing.T) {
	on, off := ownPickPolicies()
	for _, tc := range []struct{ window, own, alone string }{
		{bootsWindow, bootsAndEsix, absenceAt + "Esix, Fractal Bloom"},
		{signetWindow, signetAndVampire, absenceAt + "Vampire Demon"},
	} {
		in := loadStrengthPosition(t, tc.window)
		if a, b := aimValue(t, on, in, tc.own), aimValue(t, on, in, tc.alone); a >= b {
			t.Errorf("%s: with the own pick %.2f, without it %.2f", tc.window, a, b)
		}
	}
	in := loadStrengthPosition(t, signetWindow)
	if a, b := aimValue(t, off, in, signetAndVampire), aimValue(t, off, in, absenceAt+"Vampire Demon"); a <= b {
		t.Errorf("switch off: with the Signet %.2f, without it %.2f; the test shows no difference", a, b)
	}
}

// ownPermanentOf edits the named battlefield permanent of a window.
func ownPermanentOf(t *testing.T, in *aiseat.Input, name string, edit func(*protocol.CardView)) string {
	t.Helper()
	cards := in.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name == name {
			edit(&cards[i])
			return cards[i].InstanceID
		}
	}
	t.Fatalf("no %q on the battlefield", name)
	return ""
}

// A permanent an opponent's spell on the stack already takes is still
// worth exiling for the 2/2, and lets the cast go now.
func TestDoomedOwnPermanentIsStillCloaked(t *testing.T) {
	in := loadStrengthPosition(t, bootsWindow)
	kaust := ownPermanentOf(t, &in, "Kaust, Eyes of the Glade", func(*protocol.CardView) {})
	var opp string
	for _, s := range in.View.Seats {
		if s.ID != in.Seat.String() && !s.Eliminated {
			opp = s.ID
		}
	}
	const murder = "00000000-0000-0000-0000-00000000a467"
	answers := []string{"remove"}
	in.View.Stack.Cards = append(in.View.Stack.Cards, protocol.CardView{InstanceID: murder, Name: "Murder", TypeLine: "Instant",
		ManaCost: "{1}{B}{B}", Owner: opp, Controller: opp, KnownByYou: true, Purpose: &protocol.PurposeView{Answers: &answers}})
	in.View.StackItems = append(in.View.StackItems, protocol.StackItemView{ID: "murder", Kind: "spell", Controller: opp,
		SourceCardID: murder, Targets: []protocol.TargetRefView{{Kind: "card", ID: kaust}}})

	on, off := ownPickPolicies()
	withKaust, alone := absenceAt+"Kaust, Eyes of the Glade and Esix, Fractal Bloom", absenceAt+"Esix, Fractal Bloom"
	if a, b := aimValue(t, on, in, withKaust), aimValue(t, on, in, alone); a <= b {
		t.Errorf("exiling the doomed Kaust too is worth %.2f, Esix alone %.2f: the 2/2 is free", a, b)
	}
	if a, b := aimValue(t, off, in, withKaust), aimValue(t, on, in, withKaust); a >= b {
		t.Errorf("the switch adds nothing for the 2/2: %.2f off, %.2f on", a, b)
	}
	if got := aimChosen(t, on, in); got != withKaust {
		t.Errorf("chose %q, want %q while Kaust is dying anyway", got, withKaust)
	}
}

// The bot's own 1/1 token, and a creature an opponent's Aura holds, are
// worth less than the 2/2.
func TestOwnTokenOrPacifiedCreatureIsWorthCloaking(t *testing.T) {
	on, off := ownPickPolicies()
	withKaust, alone := absenceAt+"Kaust, Eyes of the Glade and Esix, Fractal Bloom", absenceAt+"Esix, Fractal Bloom"
	for name, edit := range map[string]func(*protocol.CardView){
		"token": func(c *protocol.CardView) {
			*c = protocol.CardView{InstanceID: c.InstanceID, Name: c.Name, Owner: c.Owner, Controller: c.Controller,
				TypeLine: "Token Creature — Snake", IsToken: true, Power: 1, Toughness: 1}
		},
		"pacified": func(c *protocol.CardView) {
			*c = protocol.CardView{InstanceID: c.InstanceID, Name: c.Name, Owner: c.Owner, Controller: c.Controller,
				TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Restrictions: []string{"cant_attack", "cant_block"}}
		},
	} {
		in := loadStrengthPosition(t, bootsWindow)
		ownPermanentOf(t, &in, "Kaust, Eyes of the Glade", edit)
		if a, b := aimValue(t, on, in, withKaust), aimValue(t, on, in, alone); a <= b {
			t.Errorf("%s: with it %.2f, without %.2f, want it worth the 2/2", name, a, b)
		}
		if a, b := aimValue(t, off, in, withKaust), aimValue(t, off, in, alone); a >= b {
			t.Errorf("%s: with the switch off it is already worth it (%.2f against %.2f)", name, a, b)
		}
		// But it doesn't let a held cast go.
		if got := aimChosen(t, on, in); strings.HasPrefix(got, absenceAt) {
			t.Errorf("%s: chose %q now, want Esix held for an opponent's turn", name, got)
		}
	}
}

func TestOwnPickKeepsHoldIsOffInTheBaseline(t *testing.T) {
	if !DefaultConfig().OwnPickKeepsHold || BaselineConfig().OwnPickKeepsHold {
		t.Error("OwnPickKeepsHold is on in the default and off in the baseline")
	}
}
