package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mutate_commander_identity_test.go — a commander that has mutated onto
// another creature is a component of a merged permanent (CR 903.3c), and
// the deck's colour identity is still the commander card's (CR 903.4a):
// Command Tower taps for every colour of it, over or under.
func TestCommandTowerReadsAMutatedCommandersIdentity(t *testing.T) {
	const (
		otrimi       = "c5054364-2a19-4b70-869b-94d48b7b12c0"
		commandTower = "0895c9b7-ae7d-4bb3-af17-3b75deb50a25"
	)
	for _, tc := range []struct {
		name  string
		under bool
	}{{"over", false}, {"under", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			cmdr := effectstest.RprMutatorInHand(t, g, me.ID, game.Card{
				Name: "Otrimi, the Ever-Playful", TypeLine: "Legendary Creature — Nightmare Beast Elemental",
				OracleID: otrimi, ManaCost: "{3}{B}{G}{U}", Colors: []string{"B", "G", "U"}, ColorIdentity: []string{"B", "G", "U"},
				Keywords: []string{"trample", "mutate"}, Power: 6, Toughness: 6, IsCommander: true,
			})
			host := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: "Host", TypeLine: "Creature — Beast", ManaCost: "{1}{G}",
				Colors: []string{"G"}, ColorIdentity: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
			})
			if err := g.CastSpell(me.ID, cmdr, game.CastSpellParams{
				FromZone:        string(game.ZoneHand),
				AlternativeCost: game.MutateKey,
				Targets:         []game.TargetRef{{Kind: game.TargetCard, ID: host}},
			}); err != nil {
				t.Fatalf("cast mutating: %v", err)
			}
			effectstest.ResolveMutate(t, g, me.ID, tc.under)

			for _, color := range []string{"B", "G", "U"} {
				tower := effectstest.B12Push(g, me.ID, "Command Tower", "Land", commandTower, 0, 0)
				if err := g.ActivateManaAbility(me.ID, tower, 0, game.ManaAbilityParams{Colors: []string{color}}); err != nil {
					t.Errorf("Command Tower for {%s}: %v", color, err)
				}
			}
			tower := effectstest.B12Push(g, me.ID, "Command Tower", "Land", commandTower, 0, 0)
			if err := g.ActivateManaAbility(me.ID, tower, 0, game.ManaAbilityParams{Colors: []string{"W"}}); err == nil {
				t.Error("Command Tower made {W}, which is outside the commander's identity")
			}
		})
	}
}
