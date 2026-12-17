package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #6694: a hybrid cast the enumerator offers is one the engine pays,
// whatever order the cost prints its symbols in. Forest + Arcane Signet
// pays Kaust's {R/W}{G}: the planner books the Signet for the hybrid and
// the Forest for the {G}, and the executor must pay in those colours.
// It used to colour-pick greedily, so the Signet (first in the plan)
// made the {G}, the Forest had nothing left to pay, and the cast was
// refused — 51 times in 11 precon-table seat-games, mostly with
// KeepManaSources having locked the other sources for a held spell.
func TestHybridCastPaysInThePlannedColours(t *testing.T) {
	for _, tc := range []struct {
		name, cost string
		lock       bool
	}{
		{"hybrid first", "{R/W}{G}", false},
		{"hybrid last", "{G}{R/W}", false},
		{"hybrid first, other sources locked", "{R/W}{G}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTable(t)
			active := g.Seats[g.Turn.ActiveSeat]
			clearHand(active)
			kaust := commandZoneCard(active, game.Card{Name: "Kaust, Eyes of the Glade", TypeLine: "Legendary Creature — Dryad Detective", ManaCost: tc.cost, Power: 2, Toughness: 2,
				IsCommander: true, ColorIdentity: []string{"W", "R", "G"}, OracleID: "af78c13f-67f8-42bf-b012-482a48af4f31"})
			forest := battlefieldCard(g, active, basic("Forest", "Forest"))
			signet := battlefieldCard(g, active, game.Card{Name: "Arcane Signet", TypeLine: "Artifact", ManaCost: "{2}", OracleID: oracleArcaneSignetHA})
			price := map[uuid.UUID]float64{}
			if tc.lock {
				// The seat's reserve for a held {1}{G}: a second Forest and
				// a Mind Stone, which the cast can spare.
				price[battlefieldCard(g, active, basic("Forest", "Forest"))] = 2
				price[battlefieldCard(g, active, game.Card{Name: "Mind Stone", TypeLine: "Artifact", ManaCost: "{2}", OracleID: oracleMindStoneHT})] = 1
			}
			advanceTo(t, g, game.StepPrecombatMain)
			moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
				KeepManaSources: func(_ legal.ManaKeepCast, c legal.TargetCandidate) float64 { return price[c.ID] },
			})
			for _, m := range moves {
				if m.Source != kaust || m.Type != legal.TypeCastSpell {
					continue
				}
				if got := lockedSources(t, m); len(got) != len(price) {
					t.Fatalf("locked_sources = %v, want the %d reserve sources", got, len(price))
				}
				if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: active.ID, Caller: active.ID, Params: m.Params}); err != nil {
					t.Fatalf("the offered cast must be one the engine accepts: %v", err)
				}
				for _, c := range g.Battlefield.Cards {
					if (c.InstanceID == forest || c.InstanceID == signet) && !c.Tapped {
						t.Errorf("%s untapped: the Forest and the Signet pay the cast", c.Name)
					}
					if price[c.InstanceID] > 0 && c.Tapped {
						t.Errorf("%s tapped: it was locked", c.Name)
					}
				}
				return
			}
			t.Fatalf("no cast of Kaust offered: %v", labels(moves))
		})
	}
}
