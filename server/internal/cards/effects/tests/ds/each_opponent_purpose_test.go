package testsds

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// each_opponent_purpose_test.go: the two #7655 declarations, a mill of each
// opponent and a counted sweep's damage to each opponent.

func TestEachOpponentMillsDeclarations(t *testing.T) {
	for name, want := range map[string]int{"Fractured Sanity": 14, "Sphinx Mindbreaker": 10, "Manic Scribe": 3, "Overwhelmed Apprentice": 2} {
		if got := effectstest.SpecNamed(t, name).Purpose.EachOpponentMills; got != want {
			t.Errorf("%s: EachOpponentMills = %d, want %d", name, got, want)
		}
	}
	for name, want := range map[string]game.MillCount{"Folio of Fancies": game.MillCountTheirHand, "The Water Crystal": game.MillCountYourHand} {
		rows := effectstest.SpecNamed(t, name).Activated
		if got := rows[len(rows)-1].Purpose.EachOpponentMillsCounted; got != want {
			t.Errorf("%s: EachOpponentMillsCounted = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"Chandra's Ignition", "Soul Immolation"} {
		if !effectstest.SpecNamed(t, name).Purpose.Sweep.DamagesOpponents {
			t.Errorf("%s: the sweep does not declare its damage to each opponent", name)
		}
	}
	for _, pv := range []protocol.PurposeView{{EachOpponentMills: 3}, {EachOpponentMillsCounted: "cards_in_their_hand"}} {
		if pv.Priced() {
			t.Errorf("%+v displaces the move's own price", pv)
		}
	}
}

func TestEachOpponentPurposeRefusals(t *testing.T) {
	sweep := func(s game.Sweep) game.Purpose {
		s.Matches, s.DamagesOpponents = game.SweepCreatures, true
		return game.Purpose{Sweep: s}
	}
	for name, tc := range map[string]struct {
		p    game.Purpose
		slot effects.PurposeSlot
		want string
	}{
		"on a trigger":       {game.Purpose{EachOpponentMills: 2}, effects.PurposeOnTriggered, "EachOpponentMills"},
		"below zero":         {game.Purpose{EachOpponentMills: -1}, effects.PurposeOnCard, "EachOpponentMills"},
		"both":               {game.Purpose{EachOpponentMills: 2, EachOpponentMillsCounted: game.MillCountYourHand}, effects.PurposeOnCard, "EachOpponentMillsCounted"},
		"an unknown count":   {game.Purpose{EachOpponentMillsCounted: "lands"}, effects.PurposeOnActivated, "EachOpponentMillsCounted"},
		"no damage":          {sweep(game.Sweep{How: game.SweepDestroy}), effects.PurposeOnCard, "DamagesOpponents"},
		"a printed amount":   {sweep(game.Sweep{How: game.SweepDamage, Amount: 2}), effects.PurposeOnCard, "DamageEachOpponent"},
		"legal: a fixed one": {game.Purpose{EachOpponentMills: 2}, effects.PurposeOnCard, ""},
		"legal: a counted":   {game.Purpose{EachOpponentMillsCounted: game.MillCountTheirHand}, effects.PurposeOnActivated, ""},
		"legal: X damage":    {sweep(game.Sweep{How: game.SweepDamage, AmountIsX: true}), effects.PurposeOnCard, ""},
	} {
		got := func() (msg string) {
			defer func() {
				if r := recover(); r != nil {
					msg = fmt.Sprint(r)
				}
			}()
			effects.CheckPurpose("Test Card", "test slot", tc.slot, tc.p)
			return ""
		}()
		if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: refused with %q, want it to name %q", name, got, tc.want)
		}
	}
}
