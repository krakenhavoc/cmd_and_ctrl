package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mutate_commander_damage_test.go — a commander that mutates onto another
// creature is a component of a merged permanent that keeps the creature's
// ID, and the merged permanent is that player's commander (CR 903.3c). The
// 21 combat damage of CR 903.10a is counted for the commander, so it adds
// up across every creature the commander has merged with, on top or
// underneath.

const otrimiMutateOracle = "c5054364-2a19-4b70-869b-94d48b7b12c0"

func TestMutatedCommanderKeepsOneDamageTotalAcrossHosts(t *testing.T) {
	for _, tc := range []struct {
		name  string
		under bool
	}{{"over", false}, {"under", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			cmdr := effectstest.RprMutatorInHand(t, g, me.ID, game.Card{
				Name: "Otrimi, the Ever-Playful", TypeLine: "Legendary Creature — Nightmare Beast Elemental",
				OracleID: otrimiMutateOracle, ManaCost: "{3}{B}{G}{U}", Colors: []string{"B", "G", "U"},
				Keywords: []string{"trample", "mutate"}, Power: 11, Toughness: 11, IsCommander: true,
			})
			first := effectstest.PushVanillaCreature(g, me.ID, "First Host", 11, 11)
			second := effectstest.PushVanillaCreature(g, me.ID, "Second Host", 11, 11)

			mutate := func(from game.ZoneKind, host uuid.UUID) {
				t.Helper()
				if err := g.CastSpell(me.ID, cmdr, game.CastSpellParams{
					FromZone:        string(from),
					AlternativeCost: game.MutateKey,
					Targets:         []game.TargetRef{{Kind: game.TargetCard, ID: host}},
				}); err != nil {
					t.Fatalf("cast mutating from %s: %v", from, err)
				}
				effectstest.ResolveMutate(t, g, me.ID, tc.under)
				if c := effectstest.FindBattlefieldCardByID(g, host); c == nil || !c.IsCommander {
					t.Fatalf("CR 903.3c: the merged permanent is the commander: %+v", c)
				}
			}

			mutate(game.ZoneHand, first)
			effectstest.AttackWith(t, g, opp.ID, first)
			if got := opp.CommanderDamage[first]; got != 11 {
				t.Fatalf("after one hit the merged commander reads %d commander damage, want 11", got)
			}

			if err := g.DestroyPermanentForEffect(first); err != nil {
				t.Fatalf("destroy: %v", err)
			}
			effectstest.AnswerOptionPick(t, g, me.ID, 0) // the two cards' graveyard order
			effectstest.AnswerCommanderReturn(t, g, me.ID, true)
			if !effectstest.ZoneHolds(me.Command, cmdr) {
				t.Fatal("the commander is not in the command zone")
			}
			if got := opp.CommanderDamage[cmdr]; got != 11 {
				t.Errorf("once apart, the commander card reads %d commander damage, want 11", got)
			}
			if got := opp.CommanderDamage[first]; got != 0 {
				t.Errorf("the creature it merged with keeps %d commander damage, want 0", got)
			}

			effectstest.NextTurnOfMine(t, g)
			mutate(game.ZoneCommand, second)
			effectstest.AttackWith(t, g, opp.ID, second)
			if !opp.Eliminated || opp.Life <= 0 {
				t.Errorf("22 combat damage from one commander: eliminated %v at %d life, damage %v; want out by CR 903.10a",
					opp.Eliminated, opp.Life, opp.CommanderDamage)
			}
		})
	}
}
