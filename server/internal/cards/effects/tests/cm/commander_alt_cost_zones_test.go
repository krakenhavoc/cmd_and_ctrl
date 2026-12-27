package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_alt_cost_zones_test.go — Brokkos, Apex of Forever and Sabin,
// Master Monk print mutate and blitz, which a commander is cast for from
// the command zone like any other alternative cost (CR 118.9), and a second
// permission to use them from the graveyard, which opens the graveyard only.

const brokkosMutateOracle = "e9137b54-3464-4f57-95e3-f94bf2ac854e"

func TestCommanderWithAGraveyardOfferUsesItsKeywordFromTheCommandZone(t *testing.T) {
	for _, tc := range []struct {
		key  string
		card game.Card
	}{
		{game.MutateKey, game.Card{
			Name: "Brokkos, Apex of Forever", TypeLine: "Legendary Creature — Nightmare Beast Elemental",
			OracleID: brokkosMutateOracle, ManaCost: "{2}{B}{G}{U}", Colors: []string{"B", "G", "U"},
			Keywords: []string{"trample", "mutate"}, Power: 6, Toughness: 6,
		}},
		{"blitz", game.Card{
			Name: "Sabin, Master Monk", TypeLine: "Legendary Creature — Human Noble Monk",
			OracleID: "7234bbf8-b962-4515-bedf-68d111c6137e", ManaCost: "{4}{R}", Colors: []string{"R"},
			Power: 4, Toughness: 3,
		}},
	} {
		t.Run(tc.card.Name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			c := tc.card
			c.InstanceID, c.Owner, c.Controller, c.IsCommander = uuid.New(), me.ID, me.ID, true
			me.Command.PushTop(c)
			host := effectstest.PushVanillaCreature(g, me.ID, "Host", 2, 2)
			discard := effectstest.HandCardFull(me, "Filler", "Sorcery", "{1}", "", nil)
			effectstest.AdvanceToMainForTest(t, g)

			var offers []string
			g.WithWriteLock(func() {
				for _, o := range g.CastOffersForLocked(me.ID, c, game.ZoneCommand, nil) {
					if o != nil {
						offers = append(offers, o.Key)
					}
				}
			})
			if len(offers) != 1 || offers[0] != tc.key {
				t.Errorf("offers from the command zone %v, want %s alone", offers, tc.key)
			}

			params := game.CastSpellParams{FromZone: string(game.ZoneCommand), AlternativeCost: tc.key}
			if tc.key == game.MutateKey {
				params.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: host}}
			} else {
				params.AltCostIDs = []uuid.UUID{discard}
			}
			bad := params
			bad.AlternativeCost += "-graveyard"
			if err := g.CastSpell(me.ID, c.InstanceID, bad); err == nil {
				t.Fatal("the graveyard's offer was claimed from the command zone")
			}
			if err := g.CastSpell(me.ID, c.InstanceID, params); err != nil {
				t.Fatalf("%s from the command zone: %v", tc.key, err)
			}
			if me.CommanderCasts[c.InstanceID] != 1 {
				t.Errorf("commander casts %d, want 1 (CR 903.8)", me.CommanderCasts[c.InstanceID])
			}
		})
	}
}
