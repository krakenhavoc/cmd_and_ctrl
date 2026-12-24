package testss82v

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestSelfReturnRows is #7242's catalog half: which cards declare that
// they return themselves from the graveyard, where to and for what, and
// some that must not, because the return has another cost or condition.
func TestSelfReturnRows(t *testing.T) {
	specs := map[string]effects.Spec{}
	for _, s := range effects.All() {
		specs[s.Name] = s
	}
	hand, field := game.ZoneHand, game.ZoneBattlefield
	for name, want := range map[string]*game.SelfReturn{
		"Bloodghast":            {To: field},
		"Squee, Goblin Nabob":   {To: hand},
		"Master of Death":       {To: hand, Life: 1},
		"Pyre Zombie":           {To: hand, Mana: "{1}{B}{B}"},
		"Silvan Reveler":        {To: hand, Mana: "{1}{G}{U}"},
		"Hormagaunt Horde":      {To: hand, Mana: "{2}{G}"},
		"Ghastly Remains":       {To: hand, Mana: "{B}{B}{B}"},
		"Akoum Firebird":        {To: field, Mana: "{4}{R}{R}"},
		"Reassembling Skeleton": {To: field, Mana: "{1}{B}"},
		"Persistent Specimen":   {To: field, Mana: "{2}{B}"},
		"Sanitarium Skeleton":   {To: hand, Mana: "{2}{B}"},
		"Teacher's Pest":        {To: field, Mana: "{B}{G}"},
		"Clay Revenant":         {To: hand, Mana: "{2}{B}"},
		"Merchant of Many Hats": {To: hand, Mana: "{2}{B}"},
		"Abzan Devotee":         {To: hand, Mana: "{2}{B}"},

		"Gigapede":           nil, // discards a card
		"Ichorid":            nil, // exiles a black creature card
		"Arden Angel":        nil, // a die roll
		"Nether Shadow":      nil, // three creature cards above it
		"Kami of Transience": nil, // an enchantment died this turn
		"Anger":              nil, // works from the graveyard, never returns
	} {
		var got *game.SelfReturn
		s := effectstest.SpecNamed(t, name)
		for _, tr := range s.Triggered {
			if tr.Purpose.SelfReturn != nil {
				got = tr.Purpose.SelfReturn
			}
		}
		for _, a := range s.Activated {
			if a.Purpose.SelfReturn != nil {
				got = a.Purpose.SelfReturn
			}
		}
		switch {
		case (got == nil) != (want == nil):
			t.Errorf("%s: SelfReturn is %+v, want %+v", name, got, want)
		case got != nil && *got != *want:
			t.Errorf("%s: SelfReturn is %+v, want %+v", name, *got, *want)
		}
	}
}

// A SelfReturn says which row returns the card, so the guard refuses it on
// the card, and to a zone that is no return.
func TestSelfReturnGuard(t *testing.T) {
	refused := func(name string, f func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s: not refused", name)
			}
		}()
		f()
	}
	refused("on the card", func() {
		effects.CheckPurpose("X", "card", effects.PurposeOnCard, effects.ReturnsSelfToHand("", 0))
	})
	refused("to exile", func() {
		effects.CheckPurpose("X", "row", effects.PurposeOnTriggered, game.Purpose{SelfReturn: &game.SelfReturn{To: game.ZoneExile}})
	})
	effects.CheckPurpose("X", "row", effects.PurposeOnTriggered, effects.ReturnsSelfToHand("{1}", 1))
}
