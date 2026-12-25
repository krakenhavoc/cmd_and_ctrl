package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// become_copy_row_test.go is Config.PriceBecomeCopyRows (#8087, bot87's
// copy and clone audit).

const (
	mirageMirrorRow  = "{2}: This artifact becomes a copy of target artifact, creature, enchantment, or land until end of turn."
	forebearsRow     = "{1}: Until end of turn, this artifact becomes a copy of target creature you control of the chosen type, except it's an artifact in addition to its other types."
	mirrorStackLabel = "Mirage Mirror — becomes a copy until end of turn"
)

func copyRowArtifact(id, name, row, cost string) protocol.CardView {
	c := artifact(id, 0, name)
	c.ManaAbilities = nil
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: row, ManaCost: cost}}
	return c
}

func copyRowMove(t *testing.T, src, name, row string, pick protocol.CardView) legal.Move {
	return activateMove(t, 0, src, name+": "+row+" targeting "+pick.Name, nil,
		map[string]string{"kind": "card", "id": pick.InstanceID})
}

func legend(c protocol.CardView, sub string) protocol.CardView {
	c.TypeLine = "Legendary Creature — " + sub
	return c
}

// mirageBoard is seed 8700007 turn 8 cut down: the bot's Mirage Mirror
// and a Cat token against an opponent's Dragonlord Dromoka.
func mirageBoard(step string, active int, extra ...protocol.CardView) (protocol.GameView, protocol.CardView, protocol.CardView, protocol.CardView) {
	mirror := copyRowArtifact(cardID(1), "Mirage Mirror", mirageMirrorRow, "{2}")
	cat := creature(cardID(2), 0, "Cat", 2, 2)
	cat.TypeLine = "Token Creature — Cat"
	dromoka := legend(creature(cardID(11), 1, "Dragonlord Dromoka", 5, 7, keywords("flying", "lifelink")), "Elder Dragon")
	cards := append([]protocol.CardView{mirror, cat, dromoka}, manaLands(4, 0, 100)...)
	cards = append(cards, extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	return v, mirror, cat, dromoka
}

// With no combat left this turn, Mirage Mirror becoming Dromoka until the
// end of the turn does nothing: the bot passes. Off, the pick is priced as
// Dromoka removed, and the Mirror is activated.
func TestMirageMirrorDoesNotCopyAfterItsCombat(t *testing.T) {
	v, mirror, _, dromoka := mirageBoard("postcombat_main", 0)
	in := input(0, v, passMove(0), copyRowMove(t, mirror.InstanceID, mirror.Name, mirageMirrorRow, dromoka))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceBecomeCopyRows = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Errorf("with PriceBecomeCopyRows off the heuristic passed too; the test shows nothing")
	}
}

// Before its attack the Mirror copies the biggest body on offer, the
// opponent's Dromoka over its own Cat, and the reason is the attack, not
// a removal.
func TestMirageMirrorCopiesTheBiggestBodyToAttack(t *testing.T) {
	v, mirror, cat, dromoka := mirageBoard("precombat_main", 0)
	in := input(0, v, passMove(0),
		copyRowMove(t, mirror.InstanceID, mirror.Name, mirageMirrorRow, cat),
		copyRowMove(t, mirror.InstanceID, mirror.Name, mirageMirrorRow, dromoka))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); !strings.HasSuffix(got, "targeting Dragonlord Dromoka") {
		t.Fatalf("the heuristic chose %q, want the copy of Dromoka", got)
	}
	if !strings.Contains(d.Reason, "to attack") {
		t.Errorf("reason %q, want the attack it copies for", d.Reason)
	}
}

// In an opponent's upkeep the copy waits for their attack (seed 8700003
// turn 6 copied there at +16.21).
func TestMirageMirrorWaitsForTheAttack(t *testing.T) {
	v, mirror, _, dromoka := mirageBoard("upkeep", 1)
	in := input(0, v, passMove(0), copyRowMove(t, mirror.InstanceID, mirror.Name, mirageMirrorRow, dromoka))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q in an opponent's upkeep, want to pass", got)
	}
}

// With its own copy row already on the stack a second activation is
// mana for nothing: the later copy wins (seed 8700007 turn 7). Here the
// bot's begin-combat step holds its first copy (of its Cat) under an
// opponent's trigger, and the bot passes. Off, it pays for a second copy,
// of Dromoka.
func TestMirageMirrorDoesNotCopyTwiceInOneWindow(t *testing.T) {
	v, mirror, _, dromoka := mirageBoard("begin_combat", 0)
	v.StackItems = append(v.StackItems,
		protocol.StackItemView{ID: "mine", Kind: "activated",
			Controller: seatID(0).String(), SourceCardID: mirror.InstanceID, Label: mirrorStackLabel},
		protocol.StackItemView{ID: "theirs", Kind: "triggered",
			Controller: seatID(1).String(), SourceCardID: cardID(11), Label: "Dragonlord Dromoka — trigger"})
	in := input(0, v, passMove(0), copyRowMove(t, mirror.InstanceID, mirror.Name, mirageMirrorRow, dromoka))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q with its own copy on the stack, want to pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceBecomeCopyRows = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Errorf("with PriceBecomeCopyRows off the heuristic passed too; the test shows nothing")
	}
}

// Mirror of the Forebears never copies a legend the bot controls: the
// legend rule keeps one of the two (Riku, on bot87's tables). Off, it
// does.
func TestMirrorOfTheForebearsDoesNotCopyItsOwnLegend(t *testing.T) {
	mirror := copyRowArtifact(cardID(1), "Mirror of the Forebears", forebearsRow, "{1}")
	riku := legend(creature(cardID(2), 0, "Riku of Two Reflections", 2, 2), "Human Wizard")
	cards := append([]protocol.CardView{mirror, riku}, manaLands(2, 0, 100)...)
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(6, 0, "precombat_main")),
		passMove(0), copyRowMove(t, mirror.InstanceID, mirror.Name, forebearsRow, riku))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceBecomeCopyRows = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Errorf("with PriceBecomeCopyRows off the heuristic passed too; the test shows nothing")
	}
}
