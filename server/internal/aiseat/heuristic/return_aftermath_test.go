package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_aftermath_test.go pins #6699's three switches on what a graveyard
// return does besides the card (return_aftermath.go), each with the nearest
// case that must not change.
func TestReturnAftermath(t *testing.T) {
	merchant := creature(cardID(3), 0, "Gray Merchant", 2, 4)
	merchant.ManaCost, merchant.Purpose = "{3}{B}{B}", &protocol.PurposeView{DevotionDrain: "B"}
	titania := creature(cardID(4), 0, "Titania", 5, 3)
	titania.ManaCost = "{3}{G}{G}"
	sheoldred := creature(cardID(5), 0, "Sheoldred", 6, 6)
	sheoldred.ManaCost = "{5}{B}{B}"
	small := creature(cardID(6), 0, "Bear", 2, 2)
	small.ManaCost = "{1}{G}"

	reanimates := protocol.TargetPurposeView{Reanimates: true}
	toHand := protocol.TargetPurposeView{ToHand: true}
	atLife := func(in aiseat.Input, life int) aiseat.Input {
		in.View.Seats[0].Life = life
		return in
	}
	// delver makes the source's row take the pick's mana value in life.
	delver := func(in aiseat.Input) aiseat.Input {
		in.View.Battlefield.Cards[0].AbilityRows[0].Purpose.LosesLifeTargetManaValue = true
		return in
	}
	// zombify puts a reanimation spell in the bot's hand.
	zombify := func(in aiseat.Input, cost string, legal ...string) aiseat.Input {
		z := spellCard(cardID(20), 0, "Zombify", cost, &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{reanimates}})
		z.TypeLine = "Sorcery"
		z.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: legal}
		in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, z)
		return in
	}
	drain := func(c *heuristic.Config) { c.DrainGainsLife = false }
	life := func(c *heuristic.Config) { c.PriceReturnLifeLoss = false }
	keep := func(c *heuristic.Config) { c.KeepReanimationTarget = false }
	for _, tc := range []struct {
		name    string
		in      aiseat.Input
		disable func(*heuristic.Config)
		on, off string
	}{
		{"at 3 life the drain's life is worth more than the body",
			atLife(returnInput(t, reanimates, 0, 5, 0, titania, merchant), 3), drain, "Gray Merchant", "Titania"},
		{"at 5 life a seven-drop would kill the bot",
			delver(atLife(returnInput(t, reanimates, 0, 5, 0, sheoldred, small), 5)), life, "Bear", "Sheoldred"},
		{"at a healthy life the bigger body is worth its life",
			delver(atLife(returnInput(t, reanimates, 0, 5, 0, sheoldred, small), 40)), life, "Sheoldred", "Sheoldred"},
		{"a trigger that takes no life is not charged",
			atLife(returnInput(t, reanimates, 0, 5, 0, sheoldred, small), 5), life, "Sheoldred", "Sheoldred"},
		{"the bigger body stays for the Zombify in hand",
			zombify(returnInput(t, toHand, 0, 7, 0, sheoldred, titania), "{3}{B}", sheoldred.InstanceID, titania.InstanceID), keep, "Titania", "Sheoldred"},
		{"with no such spell the bigger body comes back",
			returnInput(t, toHand, 0, 7, 0, sheoldred, titania), keep, "Sheoldred", "Sheoldred"},
		{"nor for a spell that cannot target it",
			zombify(returnInput(t, toHand, 0, 7, 0, sheoldred, titania), "{3}{B}", titania.InstanceID), keep, "Sheoldred", "Sheoldred"},
		{"nor for one the bot cannot pay for next turn",
			zombify(returnInput(t, toHand, 0, 7, 0, sheoldred, titania), "{8}{B}", sheoldred.InstanceID, titania.InstanceID), keep, "Sheoldred", "Sheoldred"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), tc.in)); got != tc.on {
				t.Errorf("on: chose %q, want %q", got, tc.on)
			}
			off := heuristic.DefaultConfig()
			tc.disable(&off)
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(off), tc.in)); got != tc.off {
				t.Errorf("off: chose %q, want %q", got, tc.off)
			}
		})
	}
}
