package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_host_test.go — #7619: which creature a clamp goes on, kills, or is
// given up for.

func clampPick(t *testing.T, pol *heuristic.Policy, v protocol.GameView, moves ...legal.Move) string {
	t.Helper()
	in := input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
	return chose(t, in, decide(t, pol, in))
}

func clampSwitchOff(name string) *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) {
		switch name {
		case "ClampHostByGain":
			c.ClampHostByGain = false
		case "ClampFodderReturns":
			c.ClampFodderReturns = false
		case "ClampKeepsUseful":
			c.ClampKeepsUseful = false
		case "SacrificeReadsClamps":
			c.SacrificeReadsClamps = false
		}
	})
}

func twoSeats(board ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(6, 0, "precombat_main"))
}

func clampSick(c *protocol.CardView) { c.SummoningSick = true }

// judged-ac3bec77-613-s1: a kill worth +0.70 lost to the flat +0.90 of a
// host the clamp does not kill.
func TestClampKillBeatsTheFlatPriceOfASurvivor(t *testing.T) {
	v := twoSeats(
		creature(cardID(1), 0, "Trostani", 2, 5, commander()),
		asToken(creature(cardID(2), 0, "Human", 1, 1, keywords("trample"))),
		skullclamp(cardID(3), 0), land(cardID(10), 0))
	big, kill := clampMove(t, cardID(3), cardID(1), "Trostani"), clampMove(t, cardID(3), cardID(2), "Human")
	if got := clampPick(t, heuristic.New(), v, big, kill); got != kill.Label {
		t.Errorf("the bot chose %q, want the token that draws two", got)
	}
	if got := clampPick(t, clampSwitchOff("ClampHostByGain"), v, big, kill); got != big.Label {
		t.Errorf("with the switch off the bot chose %q, want the old pick", got)
	}
}

// judged-7a8f723e-1465-s2: the clamp goes on the creature that can attack.
func TestClampGoesOnTheHostThatAttacks(t *testing.T) {
	v := twoSeats(
		creature(cardID(1), 0, "Gonti", 5, 5, clampSick),
		creature(cardID(2), 0, "Oni", 4, 3),
		skullclamp(cardID(3), 0), land(cardID(10), 0))
	gonti, oni := clampMove(t, cardID(3), cardID(1), "Gonti"), clampMove(t, cardID(3), cardID(2), "Oni")
	if got := clampPick(t, heuristic.New(), v, gonti, oni); got != oni.Label {
		t.Errorf("the bot chose %q, want the host that attacks this turn", got)
	}
	if got := clampPick(t, clampSwitchOff("ClampHostByGain"), v, gonti, oni); got != gonti.Label {
		t.Errorf("with the switch off the bot chose %q, want the first host listed", got)
	}
}

// judged-bebcd802-2528-s2: an equip that draws nothing now does not spend
// the mana a held instant needs. With that mana to spare it is still made.
func TestClampSurvivorWaitsForAHeldInstant(t *testing.T) {
	board := func(lands int) protocol.GameView {
		cards := []protocol.CardView{creature(cardID(1), 0, "Aminatou", 2, 4, commander(), clampSick), skullclamp(cardID(3), 0)}
		for i := 0; i < lands; i++ {
			cards = append(cards, land(cardID(10+i), 0))
		}
		grasp := permanent(cardID(30), "Infernal Grasp", "Instant")
		grasp.ManaCost = "{1}{B}"
		return newView([]protocol.PlayerView{newSeat(0, withHand(grasp)), newSeat(1)}, withBattlefield(cards...), withTurn(6, 0, "precombat_main"))
	}
	move := clampMove(t, cardID(3), cardID(1), "Aminatou")
	move.Cost = &legal.MoveCost{Mana: "{1}"}
	if got := clampPick(t, heuristic.New(), board(2), move); got == move.Label {
		t.Error("the bot spent the instant's mana on an equip that draws nothing")
	}
	if got := clampPick(t, clampSwitchOff("ClampHostByGain"), board(2), move); got != move.Label {
		t.Errorf("with the switch off the bot chose %q, want the old equip", got)
	}
	if got := clampPick(t, heuristic.New(), board(3), move); got != move.Label {
		t.Errorf("with a land to spare the bot chose %q, want the equip", got)
	}
}

// judged-507a68ad-927-s2: Bloodghast comes back, so its two cards are taken.
// A view whose row does not declare the return is charged the whole creature.
func TestClampKillsACreatureThatReturnsItself(t *testing.T) {
	board := func(returns *protocol.PurposeView) protocol.GameView {
		ghast := creature(cardID(2), 0, "Bloodghast", 2, 1, withCost("{B}{B}"))
		ghast.AbilityRows = []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Return it from your graveyard to the battlefield", Purpose: returns},
			{Kind: "static", Label: "Can't block."},
			{Kind: "static", Label: "Gives haste while your life total is high enough."},
		}
		return twoSeats(ghast, skullclamp(cardID(3), 0), land(cardID(10), 0))
	}
	kill := clampMove(t, cardID(3), cardID(2), "Bloodghast")
	own := board(&protocol.PurposeView{ReturnsSource: "battlefield"})
	if got := clampPick(t, heuristic.New(), own, kill); got != kill.Label {
		t.Errorf("the bot chose %q, want the clamp on a creature that comes back", got)
	}
	if got := clampPick(t, clampSwitchOff("ClampFodderReturns"), own, kill); got == kill.Label {
		t.Error("with the switch off the bot still clamped it: the test does not pin the return")
	}
	if got := clampPick(t, heuristic.New(), board(nil), kill); got == kill.Label {
		t.Error("a creature that declares no return was priced as one that returns itself")
	}
}

// The bot's only blocker against a lethal swing is not clamped away; with
// life to spare it is. A lifelinking blocker's own life counts.
func TestClampKeepsTheBlockItNeedsToLive(t *testing.T) {
	board := func(life int, extra ...protocol.CardView) protocol.GameView {
		cards := append([]protocol.CardView{
			asToken(creature(cardID(2), 0, "Human", 1, 1)),
			creature(cardID(40), 1, "Ogre", 6, 6),
			skullclamp(cardID(3), 0), land(cardID(10), 0),
		}, extra...)
		return newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)}, withBattlefield(cards...), withTurn(6, 0, "postcombat_main"))
	}
	kill := clampMove(t, cardID(3), cardID(2), "Human")
	if got := clampPick(t, heuristic.New(), board(6), kill); got == kill.Label {
		t.Error("the bot clamped away the only blocker that keeps it alive")
	}
	if got := clampPick(t, clampSwitchOff("ClampKeepsUseful"), board(6), kill); got != kill.Label {
		t.Errorf("with the switch off the bot chose %q, want the old clamp", got)
	}
	if got := clampPick(t, heuristic.New(), board(20), kill); got != kill.Label {
		t.Errorf("at 20 life the bot chose %q, want the clamp", got)
	}
	// Two attackers for 12 at 7 life: the Human's block leaves 6. Without it
	// a 6/6 lifelinker still blocks one, and gains more than the other deals.
	linked := board(6, creature(cardID(41), 1, "Ogre", 6, 6), creature(cardID(4), 0, "Angel", 6, 6, keywords("lifelink")))
	if got := clampPick(t, heuristic.New(), linked, kill); got != kill.Label {
		t.Errorf("beside a lifelinking blocker the bot chose %q, want the clamp", got)
	}
}

// Of two bodies the clamp kills for the same price, the one that makes mana
// is kept.
func TestClampKeepsTheManaCreature(t *testing.T) {
	birds := creature(cardID(2), 0, "Llanowar Elves", 1, 1, withCost("{G}"))
	birds.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	v := twoSeats(birds, creature(cardID(4), 0, "Elvish Warrior", 1, 1, withCost("{G}")), skullclamp(cardID(3), 0),
		land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0), land(cardID(13), 0), land(cardID(14), 0))
	mana, plain := clampMove(t, cardID(3), cardID(2), "Llanowar Elves"), clampMove(t, cardID(3), cardID(4), "Elvish Warrior")
	if got := clampPick(t, heuristic.New(), v, mana, plain); got != plain.Label {
		t.Errorf("the bot chose %q, want the body without the mana", got)
	}
	if got := clampPick(t, clampSwitchOff("ClampKeepsUseful"), v, mana, plain); got != mana.Label {
		t.Errorf("with the switch off the bot chose %q, want the first listed", got)
	}
	if got := clampPick(t, heuristic.New(), v, mana); got != mana.Label {
		t.Errorf("with no other body the bot chose %q, want the clamp on the elf", got)
	}
}

// judged-e722502e-419-s3: a sacrifice paid as a cost takes the creature that
// wears the clamp, not the clamp. With no creature to clamp, the clamp is
// only its board value, as before.
func TestASacrificeCostTakesTheClampedCreature(t *testing.T) {
	dispute := permanent(cardID(30), "Deadly Dispute", "Instant")
	dispute.ManaCost = "{1}{B}"
	dispute.Purpose = &protocol.PurposeView{Draws: 2}
	give := func(id, name string) legal.Move {
		m := castMove(t, 0, cardID(30), "Deadly Dispute (sacrificing "+name+")")
		m.Params = mustJSON(t, map[string]any{"instance_id": cardID(30), "from_zone": "hand", "sacrifice_ids": []string{id}})
		return m
	}
	view := func(cards ...protocol.CardView) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withHand(dispute)), newSeat(1)}, withBattlefield(cards...), withTurn(3, 0, "precombat_main"))
	}
	elf := creature(cardID(2), 0, "Halfling", 2, 1, withCost("{G}"))
	worn := view(elf, skullclamp(cardID(3), 0, attachedToCard(cardID(2))), land(cardID(10), 0), land(cardID(11), 0))
	clamp, body := give(cardID(3), "Skullclamp"), give(cardID(2), "Halfling")
	if got := clampPick(t, heuristic.New(), worn, clamp, body); got != body.Label {
		t.Errorf("the bot chose %q, want the clamped creature", got)
	}
	if got := clampPick(t, clampSwitchOff("SacrificeReadsClamps"), worn, clamp, body); got != clamp.Label {
		t.Errorf("with the switch off the bot chose %q, want the clamp it used to give up", got)
	}
	alone := view(skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0))
	on, off := valueOf(t, heuristic.New(), alone, 1, passMove(0), clamp), valueOf(t, clampSwitchOff("SacrificeReadsClamps"), alone, 1, passMove(0), clamp)
	if on != off {
		t.Errorf("with no creature the clamp costs %.2f more: it has nothing to kill", off-on)
	}
}

// judged-387f4bf0-1478-s3: the clamp's point of power puts Satya in range of
// Elspeth's -3, so it goes on Sram. Without the loyalty for the -3, or for a
// host already in range, nothing changes.
func TestClampKeepsItsHostOutOfAWalkersSweep(t *testing.T) {
	minus := -3
	board := func(loyalty, power int) protocol.GameView {
		elspeth := permanent(cardID(40), "Elspeth, Sun's Champion", "Legendary Planeswalker — Elspeth")
		elspeth.Controller, elspeth.Owner = seatID(1).String(), seatID(1).String()
		elspeth.Counters = map[string]int{"loyalty": loyalty}
		elspeth.ActivatedAbilities = []protocol.ActivatedAbilityView{{
			Index: 1, Label: "−3: Destroy all creatures with power 4 or greater.", LoyaltyCost: &minus,
			Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures_power_4_or_greater", How: "destroy"}},
		}}
		return twoSeats(
			creature(cardID(1), 0, "Satya", power, 5, commander(), keywords("menace")),
			creature(cardID(2), 0, "Sram", 2, 2, clampSick),
			elspeth, skullclamp(cardID(3), 0), land(cardID(10), 0))
	}
	satya, sram := clampMove(t, cardID(3), cardID(1), "Satya"), clampMove(t, cardID(3), cardID(2), "Sram")
	for _, tc := range []struct {
		name           string
		policy         *heuristic.Policy
		loyalty, power int
		want           string
	}{
		{"in range", heuristic.New(), 8, 3, sram.Label},
		{"off", clampSwitchOff("ClampHostByGain"), 8, 3, satya.Label},
		{"no loyalty", heuristic.New(), 2, 3, satya.Label},
		{"already in range", heuristic.New(), 8, 4, satya.Label},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampPick(t, tc.policy, board(tc.loyalty, tc.power), satya, sram); got != tc.want {
				t.Errorf("the bot chose %q, want %q", got, tc.want)
			}
		})
	}
}
