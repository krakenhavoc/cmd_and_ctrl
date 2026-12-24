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
		case "ClampDropsSpentRows":
			c.ClampDropsSpentRows = false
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
// the mana a held instant needs. With that mana to spare it is made onto a
// host that attacks, and still not onto a summoning-sick 2/4 it adds nothing
// to.
func TestClampSurvivorWaitsForAHeldInstant(t *testing.T) {
	board := func(lands int, sick ...cardOpt) protocol.GameView {
		cards := []protocol.CardView{creature(cardID(1), 0, "Aminatou", 2, 4, append(sick, commander())...), skullclamp(cardID(3), 0)}
		for i := 0; i < lands; i++ {
			cards = append(cards, land(cardID(10+i), 0))
		}
		grasp := permanent(cardID(30), "Infernal Grasp", "Instant")
		grasp.ManaCost = "{1}{B}"
		return newView([]protocol.PlayerView{newSeat(0, withHand(grasp)), newSeat(1)}, withBattlefield(cards...), withTurn(6, 0, "precombat_main"))
	}
	move := clampMove(t, cardID(3), cardID(1), "Aminatou")
	move.Cost = &legal.MoveCost{Mana: "{1}"}
	if got := clampPick(t, heuristic.New(), board(2, clampSick), move); got == move.Label {
		t.Error("the bot spent the instant's mana on an equip that draws nothing")
	}
	if got := clampPick(t, clampSwitchOff("ClampHostByGain"), board(2, clampSick), move); got != move.Label {
		t.Errorf("with the switch off the bot chose %q, want the old equip", got)
	}
	if got := clampPick(t, heuristic.New(), board(3), move); got != move.Label {
		t.Errorf("with a land to spare the bot chose %q, want the equip on the attacker", got)
	}
	if got := clampPick(t, heuristic.New(), board(3, clampSick), move); got == move.Label {
		t.Error("with a land to spare the bot paid for an equip that adds nothing")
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

// Live games on develop f3af525c1 and 4cb74a090 (#7619's comments): equips
// onto creatures the clamp does not kill, all at the flat +0.90. Each is
// the clamp's one legal equip, with one land open and nothing in hand.
func TestClampLeavesASurvivorItAddsNothingTo(t *testing.T) {
	wall := creature(cardID(40), 1, "Wall", 4, 4)
	clamp, land := skullclamp(cardID(3), 0), land(cardID(10), 0)
	on := func(id string) protocol.CardView { return skullclamp(cardID(3), 0, attachedToCard(id)) }
	other := func(p, tough int, opts ...cardOpt) protocol.CardView {
		return creature(cardID(4), 0, "Other", p, tough, opts...)
	}
	outlet := permanent(cardID(5), "Altar", "Artifact")
	outlet.Controller, outlet.Owner = seatID(0).String(), seatID(0).String()
	outlet.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Scry 1.", SacrificeOutlet: true}}
	for _, tc := range []struct {
		name  string
		host  protocol.CardView
		rest  []protocol.CardView
		equip bool
	}{
		// 7863006 turn 9.
		{"summoning-sick Ancient Cellarspawn", creature(cardID(1), 0, "Ancient Cellarspawn", 3, 3, clampSick), []protocol.CardView{clamp}, false},
		// 7862001 turns 6, 9 and 11.
		{"Scion of Calamity with no good attack", creature(cardID(1), 0, "Scion of Calamity", 5, 5, tapped()), []protocol.CardView{clamp, wall}, false},
		{"moved from one attacker to a bigger one", creature(cardID(1), 0, "Octavia", 8, 8), []protocol.CardView{on(cardID(4)), other(5, 3)}, false},
		{"moved onto a bigger summoning-sick creature", creature(cardID(1), 0, "Octavia", 8, 8, clampSick), []protocol.CardView{on(cardID(4)), other(5, 3)}, false},
		{"Aurelia's flying attack", creature(cardID(1), 0, "Aurelia", 4, 4, commander(), keywords("flying")), []protocol.CardView{clamp, wall}, true},
		{"Scion of Calamity with an open attack", creature(cardID(1), 0, "Scion of Calamity", 5, 5), []protocol.CardView{clamp}, true},
		{"a sick 2/2 the clamp leaves with one toughness", creature(cardID(1), 0, "Sram", 2, 2, clampSick), []protocol.CardView{clamp}, true},
		{"a sick 3/3 beside a sacrifice outlet", creature(cardID(1), 0, "Cellarspawn", 3, 3, clampSick), []protocol.CardView{clamp, outlet}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			move := clampMove(t, cardID(3), cardID(1), tc.host.Name)
			v := twoSeats(append([]protocol.CardView{tc.host, land}, tc.rest...)...)
			want := move.Label
			if !tc.equip {
				want = passMove(0).Label
				if got := clampPick(t, clampSwitchOff("ClampHostByGain"), v, move); got != move.Label {
					t.Errorf("with the switch off the bot chose %q, want the old equip", got)
				}
			}
			if got := clampPick(t, heuristic.New(), v, move); got != want {
				t.Errorf("the bot chose %q, want %q", got, want)
			}
		})
	}
}

// judged-a484f6a6-791-s1: two mana cracks a Clue rather than putting the
// clamp on Morska, which attacks for one more and lives.
func TestAClueBeatsAClampOnASurvivor(t *testing.T) {
	clue := asToken(permanent(cardID(20), "Clue", "Token Artifact — Clue"))
	clue.Controller, clue.Owner = seatID(0).String(), seatID(0).String()
	const crack = "{2}, Sacrifice this artifact: Draw a card."
	clue.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: crack}}
	v := twoSeats(creature(cardID(1), 0, "Morska", 4, 5, commander()), clue, skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0))
	equip, draw := clampMove(t, cardID(3), cardID(1), "Morska"), activateMove(t, 0, cardID(20), crack, nil)
	if got := clampPick(t, heuristic.New(), v, equip, draw); got != draw.Label {
		t.Errorf("the bot chose %q, want the Clue", got)
	}
	if got := clampPick(t, clampSwitchOff("ClampHostByGain"), v, equip, draw); got != equip.Label {
		t.Errorf("with the switch off the bot chose %q, want the old equip", got)
	}
}

// judged-7b5279b7-1257-s0: Cloud of Faeries' untap fired as it entered, so
// the clamp gives up a 1/1 flier. A trigger that lasts is still charged, and
// so is a spent one the bot can flicker for again.
func TestClampDoesNotChargeASpentTrigger(t *testing.T) {
	board := func(row protocol.AbilityRowView, hand ...protocol.CardView) protocol.GameView {
		row.Kind, row.Label = "triggered", "Untap up to two lands"
		cloud := creature(cardID(2), 0, "Cloud of Faeries", 1, 1, withCost("{1}{U}"), keywords("flying"))
		cloud.AbilityRows = []protocol.AbilityRowView{row}
		return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(cloud, skullclamp(cardID(3), 0), land(cardID(10), 0)), withTurn(6, 0, "precombat_main"))
	}
	kill := clampMove(t, cardID(3), cardID(2), "Cloud of Faeries")
	spent := protocol.AbilityRowView{Spent: true}
	if got := clampPick(t, heuristic.New(), board(spent), kill); got != kill.Label {
		t.Errorf("the bot chose %q, want the clamp for two cards", got)
	}
	if got := clampPick(t, clampSwitchOff("ClampDropsSpentRows"), board(spent), kill); got == kill.Label {
		t.Error("with the switch off the bot still clamped it: the test does not pin the spent row")
	}
	if got := clampPick(t, heuristic.New(), board(protocol.AbilityRowView{}), kill); got == kill.Label {
		t.Error("a trigger that lasts was not charged")
	}
	blink := permanent(cardID(30), "Eldrazi Confluence", "Instant")
	blink.ManaCost = "{9}"
	blink.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Flickers: true}}}
	if got := clampPick(t, heuristic.New(), board(spent, blink), kill); got == kill.Label {
		t.Error("the bot holds a flicker, so the trigger can fire again")
	}
}
