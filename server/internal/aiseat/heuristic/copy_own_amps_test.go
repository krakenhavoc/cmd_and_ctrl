package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_own_amps_test.go is #10289 (doubled_pick.go's pickDamageFrom): a
// damage pick at an opponent's permanent reads the bot's own damage
// amplifiers (Config.DamageAmplifiers).

func noDamageAmplifiers() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DamageAmplifiers = false
	return heuristic.NewWithConfig(c)
}

// grapeshotUnderMarauders is seed 18310007 (data183) in small: the bot's
// Angrath's Marauders doubles its damage, `aimed` Grapeshots (1 each, so
// 2 each) are on the stack at an opposing 2/5 Trostani, and the next
// storm copy, with one more still to aim, is offered Trostani or the
// opponent.
func grapeshotUnderMarauders(t *testing.T, aimed int) (protocol.GameView, []protocol.CardView) {
	t.Helper()
	ping := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}
	marauders := creature(cardID(1), 0, "Angrath's Marauders", 4, 4, func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2}}
	})
	trostani := creature(cardID(2), 1, "Trostani, Selesnya's Voice", 2, 5)
	var spells []protocol.CardView
	var items []protocol.StackItemView
	for i := range aimed {
		g := stackSpell(cardID(10+i), 0, "Grapeshot", ping)
		g.TypeLine = "Sorcery"
		spells = append(spells, g)
		items = append(items, stackItem(g.InstanceID, 0, trostani.InstanceID))
	}
	reason := "Choose new any target for the copy (or re-pick the same)"
	second := copyChoice(spells[0].InstanceID, reason)
	second.ID = "copy-2"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30))},
		withBattlefield(marauders, trostani), withTurn(17, 0, "precombat_main"),
		withStack(spells...), withStackItems(items...),
		withChoice(copyChoice(spells[0].InstanceID, reason)), withChoice(second))
	return v, []protocol.CardView{trostani}
}

// Three Grapeshots at the 2/5 already deal it 6. The copy goes at the
// opponent; with DamageAmplifiers off it reads 3 and picks
// Trostani again, as develop did five times in the seed.
func TestAStormCopyReadsTheBotsOwnDoublerOnTheStack(t *testing.T) {
	v, cs := grapeshotUnderMarauders(t, 3)
	trostani := cs[0]
	in := input(0, v,
		choiceMove(t, 0, "copy", "Trostani", map[string]any{"target": cardTarget(trostani.InstanceID)}),
		choiceMove(t, 0, "copy", "Opponent", map[string]any{"target": playerTarget(1)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Opponent" {
		t.Errorf("chose %q, want the opponent: three doubled Grapeshots already kill the 2/5", got)
	}
	if got := chose(t, in, decide(t, noDamageAmplifiers(), in)); got != "Trostani" {
		t.Errorf("with DamageAmplifiers off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Two at it deal 4, so this copy's doubled 2 is the kill: it still goes
// at Trostani.
func TestAStormCopyStillFinishesTheCreatureUnderTheDoubler(t *testing.T) {
	v, cs := grapeshotUnderMarauders(t, 2)
	trostani := cs[0]
	in := input(0, v,
		choiceMove(t, 0, "copy", "Trostani", map[string]any{"target": cardTarget(trostani.InstanceID)}),
		choiceMove(t, 0, "copy", "Opponent", map[string]any{"target": playerTarget(1)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Trostani" {
		t.Errorf("chose %q, want Trostani: 4 on the stack plus this copy's doubled 2 kill the 2/5", got)
	}
}
