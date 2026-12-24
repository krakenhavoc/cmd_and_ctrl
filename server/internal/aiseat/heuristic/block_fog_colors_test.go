package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_fog_colors_test.go pins Config.HeldFogPaysColors (block_fog.go,
// #3615 data66) on the board of seed 7970402, turn 8: group-hug on 6
// life, Aetherborn Marauder (5/4) and Olivia, Opulent Outlaw (3/3), both
// flying with lifelink, coming at it, Faerie Mastermind home, Fog in hand
// and one untapped Clifftop Retreat. The bot blocked nothing, counting on
// a Fog its open land could not pay for, and died.

// fog is a held "prevent" shield costing {G}, as the catalog declares Fog.
func fog(id string) protocol.CardView {
	c := spell(id, 0, "Fog", "{G}")
	a := []string{"prevent"}
	c.Purpose = &protocol.PurposeView{Answers: &a}
	return c
}

func fogColorsOff(c *heuristic.Config) { c.HeldFogPaysColors = false }

// fogColorBlock decides seat 0's first block with one untapped land
// that makes produced.
func fogColorBlock(t *testing.T, produced string, tweak func(*heuristic.Config)) string {
	t.Helper()
	flier := func(id string, name string, p, tough int) protocol.CardView {
		c := creature(id, 1, name, p, tough)
		c.Abilities = []string{"flying", "lifelink"}
		c.Tapped = true
		c.AttackingTarget = seatID(0).String()
		return c
	}
	marauder := flier(cardID(900), "Aetherborn Marauder", 5, 4)
	olivia := flier(cardID(901), "Olivia, Opulent Outlaw", 3, 3)
	mastermind := creature(cardID(1), 0, "Faerie Mastermind", 2, 1)
	mastermind.Abilities = []string{"flash", "flying"}
	retreat := land(cardID(700), 0)
	retreat.Name, retreat.TypeLine = "Clifftop Retreat", "Land"
	retreat.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	me := newSeat(0, withLife(6), withHand(fog(cardID(50))))
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(retreat, marauder, olivia, mastermind), withTurn(8, 1, "declare_blockers"))
	names := []string{"Block Aetherborn Marauder with Faerie Mastermind", "Block Olivia, Opulent Outlaw with Faerie Mastermind", "No blocks"}
	d := decideWith(t, input(0, v,
		blockMove(t, 0, mastermind.InstanceID, marauder.InstanceID),
		blockMove(t, 0, mastermind.InstanceID, olivia.InstanceID),
		finishBlocksMove(0)), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// A {G} Fog behind a land that makes R or W is no Fog: the bot chumps
// the bigger flier and lives on 3. With the switch off it counts the
// Fog by mana value and blocks nothing.
func TestAFogTheOpenColoursCantPayIsNoFog(t *testing.T) {
	want := "Block Aetherborn Marauder with Faerie Mastermind"
	if got := fogColorBlock(t, "{R|W}", nil); got != want {
		t.Fatalf("Fog held behind Clifftop Retreat: chose %q; want %q", got, want)
	}
	if got := fogColorBlock(t, "{R|W}", fogColorsOff); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want No blocks (the Fog counted by mana value)", got)
	}
}

// A land that pays the Fog keeps BlockHeldFog's answer: no chump, the
// Fog comes.
func TestAFogTheOpenColoursPayStillKeepsTheChumpHome(t *testing.T) {
	if got := fogColorBlock(t, "{G|W}", nil); got != "No blocks" {
		t.Fatalf("Fog held behind a land that makes G: chose %q; want No blocks", got)
	}
}
