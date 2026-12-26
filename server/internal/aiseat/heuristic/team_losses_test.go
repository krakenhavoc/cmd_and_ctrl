package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_losses_test.go pins Config.TeamLosses (data119, team_losses.go):
// at a Two-Headed Giant table what a move costs the teammate costs the
// bot. Seats 0 and 1 are team 1 (teamSeats).

// lossPolicy is the default heuristic with TeamLosses on or off; TeamAware
// stays on either way.
func lossPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TeamLosses = on
	return heuristic.NewWithConfig(c)
}

// data119 seed 1190101, round 4: Abrade's "3 damage to target creature"
// killed the teammate's commander, Grumgully, with the other team's 2/4
// on offer. The kill is the team's loss: the bot passes.
func TestDamageNeverKillsTheTeammatesCreature(t *testing.T) {
	abrade := spell(cardID(20), 0, "Abrade", "{1}{R}")
	dmg := []protocol.TargetPurposeView{{Slot: 0, Damage: 3}}
	abrade.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &dmg}
	grum := creature(cardID(1), 1, "Grumgully, the Generous", 3, 3)
	teysa := creature(cardID(2), 3, "Teysa Karlov", 2, 4)
	seats := teamSeats(25, 22)
	seats[0].Hand.Cards = []protocol.CardView{abrade}
	v := newView(seats, withBattlefield(append([]protocol.CardView{grum, teysa}, manaLands(2, 0, 100)...)...),
		withTurn(8, 2, "end"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, abrade.InstanceID, "Abrade Grumgully", cardTarget(grum.InstanceID)),
		castMove(t, 0, abrade.InstanceID, "Abrade Teysa", cardTarget(teysa.InstanceID)))
	if got := chose(t, in, decide(t, lossPolicy(true), in)); got == "Abrade Grumgully" {
		t.Errorf("chose %q, want no kill of the teammate's commander", got)
	}
	if got := chose(t, in, decide(t, lossPolicy(false), in)); got != "Abrade Grumgully" {
		t.Errorf("switch off chose %q, want the teammate's commander; the test no longer shows the difference", got)
	}
}

// data119 seed 1190200, round 6: Lord Windgrace's −11 destroyed the
// teammate's Tezzeret and Teferi. An undeclared destroy row's pick of the
// teammate's permanent is harm (own_removal_row.go): with only the
// teammate's artifact on offer the Seal stays.
func TestARemovalRowSparesTheTeammatesPermanent(t *testing.T) {
	seal := sealOfCleansing(cardID(1))
	ring := artifact(cardID(2), 1, "Sol Ring")
	in := input(0, newView(teamSeats(30, 30),
		withBattlefield(seal, ring, land(cardID(3), 0)),
		withTurn(6, 0, "postcombat_main")),
		passMove(0),
		sealMove(t, seal.InstanceID, ring.InstanceID, "Sol Ring"),
	)
	if got := chose(t, in, decide(t, lossPolicy(true), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep the teammate's Sol Ring", got)
	}
	if got := chose(t, in, decide(t, lossPolicy(false), in)); got == "Pass priority" {
		t.Errorf("switch off passed too; the test no longer shows the difference")
	}
}

// data119 seed 1190003, round 5: Reclamation Sage's trigger had to target
// something, took the teammate's Treasure, and said yes to "destroy it?".
// It says no, as it does for its own permanent (own_loss_prompt.go).
func TestAMayDestroyDeclinesTheTeammatesPermanent(t *testing.T) {
	sage := creature(cardID(1), 0, "Reclamation Sage", 2, 1)
	pod := artifact(cardID(2), 1, "Mind Stone")
	const choice = "00000000-0000-4000-8000-0000000d1190"
	v := newView(teamSeats(21, 19), withBattlefield(sage, pod),
		withTurn(10, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "trigger_prompt", Chooser: seatID(0).String(), Source: sage.InstanceID,
			Reason: "Reclamation Sage — destroy an artifact or enchantment?",
		}))
	v.StackItems = []protocol.StackItemView{{
		Kind: "triggered", Controller: seatID(0).String(), SourceCardID: sage.InstanceID,
		Label:   "Reclamation Sage — destroy target artifact or enchantment",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: pod.InstanceID}},
	}}
	in := input(0, v,
		choiceMove(t, 0, choice, "no", map[string]any{"apply": false}),
		choiceMove(t, 0, choice, "yes", map[string]any{"apply": true}))
	if got := chose(t, in, decide(t, lossPolicy(true), in)); got != "no" {
		t.Errorf("chose %q, want to keep the teammate's artifact", got)
	}
	if got := chose(t, in, decide(t, lossPolicy(false), in)); got != "yes" {
		t.Errorf("switch off chose %q, want yes; the test no longer shows the difference", got)
	}
}

// data119 seed 1190004, round 4: Fleshbag Marauder's "each player
// sacrifices a creature" took the teammate's only creature, its commander
// cast that turn, for two of the other team's 1/1s. The teammate's loss
// is charged to the cast.
func TestAnEnterEdictChargesTheTeammatesCreature(t *testing.T) {
	row := protocol.AbilityRowView{Kind: "triggered", Label: "Each player sacrifices a creature",
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}
	orc := creature(cardID(1), 0, "Fleshbag Marauder", 3, 1, func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}"
		c.AbilityRows = []protocol.AbilityRowView{row}
	})
	token := func(c *protocol.CardView) { c.IsToken = true }
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{orc}
	board := append(manaLands(4, 0, 100),
		creature(cardID(2), 1, "Y'shtola, Night's Blessed", 2, 4),
		creature(cardID(3), 2, "Goblin", 1, 1, token),
		creature(cardID(4), 3, "Goblin", 1, 1, token))
	v := newView(seats, withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	m := castMove(t, 0, cardID(1), "Cast Fleshbag Marauder")
	on := valueOf(t, lossPolicy(true), v, 1, passMove(0), m)
	off := valueOf(t, lossPolicy(false), v, 1, passMove(0), m)
	if on >= off-1 {
		t.Errorf("the cast scored %.2f with the teammate's loss and %.2f without, want the 2/4 charged", on, off)
	}
}

// At a table with no teams the switch changes nothing.
func TestTeamLossesIsInertWithoutTeams(t *testing.T) {
	sphinx := creature(cardID(1), 1, "Consecrated Sphinx", 4, 6)
	mine := cardID(20)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(myThroat(mine, "remove"))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{sphinx}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"))
	m := castMove(t, 0, mine, "Throat the Sphinx", cardTarget(sphinx.InstanceID))
	if on, off := valueOf(t, lossPolicy(true), v, 1, passMove(0), m), valueOf(t, lossPolicy(false), v, 1, passMove(0), m); on != off {
		t.Errorf("free-for-all: %.2f with the switch, %.2f without", on, off)
	}
}

// data119 seed 1190101, round 4: Arc Trail's capped "creature and …"
// pairs each took the top-ranked seat as the second pick, and the top
// seat was the teammate, so 1 damage went at the team's own life. The
// teammate ranks after every opponent, just before the bot.
func TestTargetOrderPutsTheTeammateAfterTheOpponents(t *testing.T) {
	seats := teamSeats(25, 30)
	seats[1].Hand.Count = 7
	v := newView(seats, withBattlefield(creature(cardID(1), 1, "Colossus", 11, 11)))
	for _, on := range []bool{true, false} {
		order := orderOf(t, lossPolicy(on), v, 0)
		mate := order(legal.TargetCandidate{ID: seatID(1), Player: true})
		opp := order(legal.TargetCandidate{ID: seatID(2), Player: true})
		me := order(legal.TargetCandidate{ID: seatID(0), Player: true})
		if on && (mate >= opp || mate <= me) {
			t.Errorf("teammate %v, opponent %v, bot %v: want the teammate between them", mate, opp, me)
		}
		if !on && mate <= opp {
			t.Errorf("switch off: teammate %v below the opponent's %v; the test no longer shows the difference", mate, opp)
		}
	}
}
