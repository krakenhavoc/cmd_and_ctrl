package testscm

import (
	"reflect"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_grant_declared_test.go — #8402, ADR 0251: a Background declares
// what it gives a commander creature, on its card.
func TestBackgroundsDeclareTheirCommanderGrant(t *testing.T) {
	for oracle, want := range map[string]struct {
		name  string
		grant game.CommanderGrant
	}{
		"2e342aa3-2590-4b59-852a-9adb31bafe5c": {"Noble Heritage", game.CommanderGrant{AsItEnters: true, Does: &game.Purpose{Fires: game.FiresYourUpkeep, TargetCounters: 2}}},
		"7c5cd912-eddb-47c8-a31b-8ad2af46abd3": {"Tavern Brawler", game.CommanderGrant{Does: &game.Purpose{Fires: game.FiresYourUpkeep, Impulse: 1}}},
		"d46dcc75-55ff-4226-a392-a49755d269d2": {"Inspiring Leader", game.CommanderGrant{Team: &game.StandingGrant{Pump: game.Pump{Power: 2, Toughness: 2}, TokensOnly: true}}},
		"aceac269-5100-428a-a4a3-bac57031e30b": {"Guild Artisan", game.CommanderGrant{Does: &game.Purpose{Fires: game.FiresSelfAttacks, Tokens: 2}}},
		"6bbf1410-800d-4d05-93d2-ba3c1656728e": {"Veteran Soldier", game.CommanderGrant{Does: &game.Purpose{Fires: game.FiresSelfAttacks, PerOpponent: true, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}}},
		"b2142d8b-ea53-443e-bd60-9e70d9da9bd7": {"Agent of the Shadow Thieves", game.CommanderGrant{Does: &game.Purpose{Fires: game.FiresSelfAttacks, SourceCounters: 1}}},
		"f9516b60-36dd-4f8a-bebb-ac1bc0961f07": {"Candlekeep Sage", game.CommanderGrant{AsItEnters: true, Does: &game.Purpose{Draws: 1}}},
		"cbc93912-2c36-4554-9b42-1dcca059fbb5": {"Feywild Visitor", game.CommanderGrant{Does: &game.Purpose{Fires: game.FiresCombatDamageToPlayer, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}}},
		"54ad73d1-a17d-468c-a0ba-05c532a02cb2": {"Criminal Past", game.CommanderGrant{Pump: game.Pump{Keywords: []string{"menace"}}}},
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != want.name {
			t.Errorf("%s is not registered under %s", want.name, oracle)
			continue
		}
		if got := spec.Purpose.CommanderGrant; got == nil || !reflect.DeepEqual(*got, want.grant) {
			t.Errorf("%s declares %+v, want %+v", want.name, got, want.grant)
		}
	}
}

func TestCheckPurposeRefusesABadCommanderGrant(t *testing.T) {
	upkeep := &game.Purpose{Fires: game.FiresYourUpkeep, Draws: 1}
	for name, c := range map[string]struct {
		slot effects.PurposeSlot
		g    game.CommanderGrant
	}{
		"on a row":            {effects.PurposeOnTriggered, game.CommanderGrant{Does: upkeep}},
		"gives nothing":       {effects.PurposeOnCard, game.CommanderGrant{}},
		"enters with no does": {effects.PurposeOnCard, game.CommanderGrant{AsItEnters: true, Pump: game.Pump{Power: 1}}},
		"does says nothing":   {effects.PurposeOnCard, game.CommanderGrant{AsItEnters: true, Does: &game.Purpose{}}},
		"no frequency":        {effects.PurposeOnCard, game.CommanderGrant{Does: &game.Purpose{Draws: 1}}},
		"a shrink":            {effects.PurposeOnCard, game.CommanderGrant{Pump: game.Pump{Power: -1}}},
		"an empty team pump":  {effects.PurposeOnCard, game.CommanderGrant{Team: &game.StandingGrant{TokensOnly: true}}},
		"a grant in a grant":  {effects.PurposeOnCard, game.CommanderGrant{Does: &game.Purpose{Fires: game.FiresYourUpkeep, CommanderGrant: &game.CommanderGrant{Does: upkeep}}}},
	} {
		msg := effectstest.Refusal(func() { effects.CheckPurpose("Test Card", "card", c.slot, game.Purpose{CommanderGrant: &c.g}) })
		if !strings.Contains(msg, "Test Card") {
			t.Errorf("%s: refusal %q, want one", name, msg)
		}
	}
	if msg := effectstest.Refusal(func() {
		effects.CheckPurpose("Test Card", "card", effects.PurposeOnCard, game.Purpose{CommanderGrant: &game.CommanderGrant{Does: upkeep}})
	}); msg != "" {
		t.Errorf("an upkeep draw is refused: %s", msg)
	}
}
