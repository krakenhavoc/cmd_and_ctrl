package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacker_save_test.go is #7089's Config.CreditAttackerRemoval and
// #7087's Config.DrawSavesFromLethal (attacker_save.go).

func noAttackerSave() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CreditAttackerRemoval = false })
}

func noLifeSave() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DrawSavesFromLethal = false })
}

// hybridization is Rapid Hybridization as the catalog declares it: destroy
// target creature, its controller gets a 3/3 Lizard. Red, so the test
// lands pay for it.
func hybridization(id string) protocol.CardView {
	c := spell(id, 0, "Rapid Hybridization", "{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{
		Slot: 0, Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3},
	}}}
	return c
}

// demonTable is 55705 B T14 cut down: baseline1's declare blockers step,
// the bot at 4 life, two 5/5 flying Demons and a 2/4 attacking it, one
// Demon chump-blocked by the bot's Ojutai, and Rapid Hybridization with
// one land.
func demonTable(t *testing.T, life int) aiseat.Input {
	t.Helper()
	me := seatID(0).String()
	demon := func(id string) protocol.CardView {
		d := creature(id, 1, "Demon", 5, 5, keywords("flying"))
		d.IsToken = true
		d.AttackingTarget = me
		return d
	}
	blocked, open := demon(cardID(1)), demon(cardID(2))
	aminatou := creature(cardID(3), 1, "Aminatou", 2, 4)
	aminatou.AttackingTarget = me
	ojutai := creature(cardID(4), 0, "Ojutai", 4, 4, keywords("flying"))
	ojutai.BlockingTarget = blocked.InstanceID
	hyb := hybridization(cardID(20))
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(hyb), withLife(life)),
		newSeat(1, withHandCount(3)),
		newSeat(2, withHandCount(3)),
	}, withBattlefield(blocked, open, aminatou, ojutai, manaLands(1, 0, 100)[0]), withTurn(14, 1, "declare_blockers"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, hyb.InstanceID, "Hybridize the open Demon", cardTarget(open.InstanceID)),
		castMove(t, 0, hyb.InstanceID, "Hybridize Aminatou", cardTarget(aminatou.InstanceID)),
		castMove(t, 0, hyb.InstanceID, "Hybridize the blocked Demon", cardTarget(blocked.InstanceID)))
}

// 55705 B: the bot passed at 4 life with the unblocked Demon's 5 and
// Aminatou's 2 coming. Killing the Demon leaves 2, and it lives.
func TestRemovalAtTheAttackerThatKills(t *testing.T) {
	in := demonTable(t, 4)
	if got := chose(t, in, decide(t, noAttackerSave(), in)); got == "Hybridize the open Demon" {
		t.Fatalf("with CreditAttackerRemoval off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Hybridize the open Demon" {
		t.Errorf("chose %q (%q), want Rapid Hybridization at the unblocked Demon", got, d.Reason)
	}
}

// At 2 life the Demon gone still leaves Aminatou's lethal 2: no credit,
// so the pick is not the Demon for the save.
func TestNoCreditWhenTheBotDiesAnyway(t *testing.T) {
	in := demonTable(t, 2)
	on, off := decide(t, heuristic.New(), in), decide(t, noAttackerSave(), in)
	if chose(t, in, on) != chose(t, in, off) {
		t.Errorf("chose %q (%q), want the same as without the credit, %q", chose(t, in, on), on.Reason, chose(t, in, off))
	}
}

// revelation is Sphinx's Revelation as the catalog declares it, red so
// the test lands pay for it.
func revelation(id string) protocol.CardView {
	c := spell(id, 0, "Sphinx's Revelation", "{X}{R}{R}")
	c.Purpose = &protocol.PurposeView{DrawsIsX: true, GainLifeX: true, Answers: &[]string{"value"}}
	return c
}

func revelationX(t *testing.T, id string, x int) legal.Move {
	return legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast Sphinx's Revelation", Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x})}
}

// revelationTable is 52014 A T8 cut down: an opponent's declare blockers
// step, the bot at life with no creature, an unblocked 3/3 attacking it,
// Sphinx's Revelation offered at X=3 on five lands.
func revelationTable(t *testing.T, life int) aiseat.Input {
	t.Helper()
	tat := creature(cardID(1), 3, "Tatyova", 3, 3)
	tat.AttackingTarget = seatID(0).String()
	rev := revelation(cardID(20))
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(rev), withLife(life)),
		newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append([]protocol.CardView{tat}, manaLands(5, 0, 100)...)...), withTurn(8, 3, "declare_blockers"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), revelationX(t, rev.InstanceID, 3))
}

// 52014 A: at 1 life with an unblocked 3/3 coming, Revelation for 3 was
// held for the end step and the bot died. Its 3 life keeps it alive.
func TestRevelationCastBeforeLethalDamage(t *testing.T) {
	in := revelationTable(t, 1)
	if got := chose(t, in, decide(t, noLifeSave(), in)); got != "Pass priority" {
		t.Fatalf("with DrawSavesFromLethal off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Sphinx's Revelation" {
		t.Errorf("chose %q (%q), want Revelation before the damage", got, d.Reason)
	}
}

// At 20 life the attack does not kill: the draw is still held.
func TestRevelationHeldWhenTheAttackDoesNotKill(t *testing.T) {
	in := revelationTable(t, 20)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step") {
		t.Errorf("chose %q (%q), want the draw held for the end step", got, d.Reason)
	}
}

func noStackLifeSave() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.LifeSaveReadsStack = false })
}

// lavaAxeTable is an opponent's main phase with its Lava Axe (5 damage
// to target player) on the stack at the bot, at life with no combat, and
// Sphinx's Revelation offered at X=3 on five lands.
func lavaAxeTable(t *testing.T, life int) aiseat.Input {
	t.Helper()
	axe := spell(cardID(30), 1, "Lava Axe", "{4}{R}")
	axe.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 5}}}
	rev := revelation(cardID(20))
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(rev), withLife(life)),
		newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(manaLands(5, 0, 100)...), withTurn(8, 1, "precombat_main"), withStack(axe))
	v.StackItems = []protocol.StackItemView{{ID: "item-axe", Kind: "spell", Controller: seatID(1).String(), Owner: seatID(1).String(),
		SourceCardID: axe.InstanceID, Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(0).String()}}}}
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), revelationX(t, rev.InstanceID, 3))
}

// #7087's second half: at 4 life under a Lava Axe, Revelation for 3
// resolves first and the bot lives on 2. Held for the end step, it dies.
func TestRevelationCastAgainstBurnOnTheStack(t *testing.T) {
	in := lavaAxeTable(t, 4)
	if got := chose(t, in, decide(t, noStackLifeSave(), in)); got != "Pass priority" {
		t.Fatalf("with LifeSaveReadsStack off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Sphinx's Revelation" {
		t.Errorf("chose %q (%q), want Revelation in response to the Lava Axe", got, d.Reason)
	}
}

// At 10 life the Lava Axe does not kill, and at 1 the 3 life is not
// enough: the draw is held either way.
func TestRevelationHeldWhenTheBurnDoesNotDecide(t *testing.T) {
	for _, life := range []int{10, 1} {
		in := lavaAxeTable(t, life)
		on, off := decide(t, heuristic.New(), in), decide(t, noStackLifeSave(), in)
		if chose(t, in, on) != chose(t, in, off) {
			t.Errorf("at %d life chose %q (%q), want the same as without the stack read, %q", life, chose(t, in, on), on.Reason, chose(t, in, off))
		}
	}
}

// noEvasiveSave also turns off AttackerRemovalBigHit (#10348), which
// reads the same step for a lethal hit whether or not a blocker could
// block.
func noEvasiveSave() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) {
		c.EvasiveAttackSave = false
		c.AttackerRemovalBigHit = false
	})
}

// demonAttackTable is 55705 B's attack one step earlier, in the
// declare attackers step: the bot at 6 life with an untapped Grizzly
// Bears, two 5/5 flying Demon tokens attacking it, and Rapid
// Hybridization with one land. With ground, a third attacker, a 2/2
// with no evasion, attacks the bot too.
func demonAttackTable(t *testing.T, ground bool) aiseat.Input {
	t.Helper()
	me := seatID(0).String()
	demon := func(id string) protocol.CardView {
		d := creature(id, 1, "Demon", 5, 5, keywords("flying"))
		d.IsToken = true
		d.AttackingTarget = me
		return d
	}
	a, b := demon(cardID(1)), demon(cardID(2))
	bears := creature(cardID(4), 0, "Grizzly Bears", 2, 2)
	hyb := hybridization(cardID(20))
	cards := []protocol.CardView{a, b, bears, manaLands(1, 0, 100)[0]}
	if ground {
		g := creature(cardID(3), 1, "Raider", 2, 2)
		g.AttackingTarget = me
		cards = append(cards, g)
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(hyb), withLife(6)),
		newSeat(1, withHandCount(3)),
		newSeat(2, withHandCount(3)),
	}, withBattlefield(cards...), withTurn(14, 1, "declare_attackers"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, hyb.InstanceID, "Hybridize a Demon", cardTarget(a.InstanceID)),
		castMove(t, 0, hyb.InstanceID, "Hybridize the Bears", cardTarget(bears.InstanceID)))
}

// Two flying Demons deal 10 to the bot at 6; one gone leaves 5. The
// untapped Grizzly Bears can block neither, so the declare attackers
// step is as settled as the declare blockers step will be, and the
// Hybridization at a Demon is the save. Off, the Bears left the step
// unread and the bot passed to a block it cannot make.
func TestRemovalBeforeBlocksWhenNothingBlocksTheFliers(t *testing.T) {
	in := demonAttackTable(t, false)
	if got := chose(t, in, decide(t, noEvasiveSave(), in)); got == "Hybridize a Demon" {
		t.Fatalf("with EvasiveAttackSave off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Hybridize a Demon" {
		t.Errorf("chose %q (%q), want Rapid Hybridization at a Demon", got, d.Reason)
	}
}

// With a ground 2/2 attacking too, the Bears can block it, so
// EvasiveAttackSave leaves the step unread (the owner's call on #7089):
// the switch changes nothing. AttackerRemovalBigHit (#10348) decides it
// there, the same with the switch on or off.
func TestNoEvasiveSaveWhileABlockerCanBlock(t *testing.T) {
	in := demonAttackTable(t, true)
	evasiveOff := withConfig(func(c *heuristic.Config) { c.EvasiveAttackSave = false })
	on, off := decide(t, heuristic.New(), in), decide(t, evasiveOff, in)
	if chose(t, in, on) != chose(t, in, off) {
		t.Errorf("chose %q (%q), want the same as without the switch, %q", chose(t, in, on), on.Reason, chose(t, in, off))
	}
}
