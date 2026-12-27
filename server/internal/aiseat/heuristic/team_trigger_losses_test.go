package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_trigger_losses_test.go pins Config.TeamTriggerLosses (#8643,
// team_trigger_losses.go): the bot's own triggers, and the enters removal
// a cast is priced with, read the teammate's permanent as the bot's own.

// triggerLossPolicy is the default heuristic with TeamTriggerLosses on or
// off.
func triggerLossPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TeamTriggerLosses = on
	return heuristic.NewWithConfig(c)
}

// noPick is the answer to an "up to one" pick with no target.
func noPick(t *testing.T) legal.Move {
	m := choiceMove(t, 0, "pick", noTarget, map[string]any{"targets": []any{}})
	m.AlwaysLegal = true
	return m
}

// pickView is the bot's (seat 0) pick_target for the trigger of src that
// key names, on the given seats and battlefield.
func pickView(seats []protocol.PlayerView, src, key string, min int, bf ...protocol.CardView) protocol.GameView {
	return newView(seats, withBattlefield(bf...), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target",
			Source: src, SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{Min: min, Max: 1},
		}))
}

// judged104, Emperor seed 10410000, turn 9: Loran of the Third Path's
// "destroy up to one target artifact or enchantment" destroyed the
// teammate emperor's Arcane Signet at +0.40. Seat 0 is a general and seat
// 1 its emperor (emperorSeats). "Up to one" takes no target.
func TestADestroyTriggerSparesTheTeammatesArtifact(t *testing.T) {
	loran := creature(cardID(1), 0, "Loran of the Third Path", 2, 1)
	signet := artifact(cardID(2), 1, "Arcane Signet")
	key := loran.InstanceID + "|triggered|0|Loran of the Third Path — destroy up to one target artifact or enchantment|step0"
	in := input(0, pickView(emperorSeats(), loran.InstanceID, key, 0, loran, signet),
		choiceMove(t, 0, "pick", "the teammate's Signet", map[string]any{"target": cardTarget(signet.InstanceID)}),
		noPick(t),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != noTarget {
		t.Errorf("chose %q, want no target", got)
	}
	if got := chose(t, in, decide(t, triggerLossPolicy(false), in)); got != "the teammate's Signet" {
		t.Errorf("switch off chose %q, want the teammate's Signet; the test no longer shows the difference", got)
	}
}

// oRingKey is Oblivion Ring's enters exile, as the engine keys it.
func oRingKey(src string) string {
	return src + "|triggered|0|Oblivion Ring — exile another target nonland permanent|step0"
}

func oRing(id string) protocol.CardView {
	return enchantment(id, 0, "Oblivion Ring", "{2}{W}", func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Exile another target nonland permanent", Enters: true,
				Purpose: &protocol.PurposeView{RemovesByExile: true, Answers: &[]string{"remove"}}},
			{Kind: "triggered", Label: "Return the exiled card"},
		}
	})
}

// judged104, Two-Headed Giant seed 10400003, turn 3: Oblivion Ring's
// exile had only the teammate's Izzet Signet and its commander, Veyran, to
// take, both at +0.40, and the tie went by index. It takes the Signet,
// the smaller loss. Off, the tie takes the first offered, the commander.
func TestAnExileTriggerTakesTheTeammatesCheapestPermanent(t *testing.T) {
	ring := oRing(cardID(1))
	veyran := creature(cardID(2), 1, "Veyran, Voice of Duality", 2, 2, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.IsCommander = "Legendary Creature — Efreet Wizard", "{1}{U}{R}", true
	})
	signet := artifact(cardID(3), 1, "Izzet Signet")
	in := input(0, pickView(teamSeats(30, 30), ring.InstanceID, oRingKey(ring.InstanceID), 1, ring, veyran, signet),
		choiceMove(t, 0, "pick", "the teammate's commander", map[string]any{"target": cardTarget(veyran.InstanceID)}),
		choiceMove(t, 0, "pick", "the teammate's Signet", map[string]any{"target": cardTarget(signet.InstanceID)}),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != "the teammate's Signet" {
		t.Errorf("chose %q, want the teammate's Signet, the smaller loss", got)
	}
	if got := chose(t, in, decide(t, triggerLossPolicy(false), in)); got != "the teammate's commander" {
		t.Errorf("switch off chose %q, want the tie's first pick; the test no longer shows the difference", got)
	}
}

// At a free-for-all table a forced exile of the bot's own permanent is a
// loss too: with only its own commander and Signet to take, it takes the
// Signet. Off, both were the flat +0.40 and the tie took the commander.
func TestAnExileTriggerTakesTheBotsOwnCheapestPermanent(t *testing.T) {
	ring := oRing(cardID(1))
	cmdr := creature(cardID(2), 0, "Elspeth's Champion", 3, 3, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.IsCommander = "Legendary Creature — Human Knight", "{2}{W}{W}", true
	})
	signet := artifact(cardID(3), 0, "Arcane Signet")
	in := input(0, pickView([]protocol.PlayerView{newSeat(0), newSeat(1)}, ring.InstanceID, oRingKey(ring.InstanceID), 1, ring, cmdr, signet),
		choiceMove(t, 0, "pick", "its own commander", map[string]any{"target": cardTarget(cmdr.InstanceID)}),
		choiceMove(t, 0, "pick", "its own Signet", map[string]any{"target": cardTarget(signet.InstanceID)}),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != "its own Signet" {
		t.Errorf("chose %q, want its own Signet, the smaller loss", got)
	}
	if got := chose(t, in, decide(t, triggerLossPolicy(false), in)); got != "its own commander" {
		t.Errorf("switch off chose %q, want the tie's first pick; the test no longer shows the difference", got)
	}
}

// A flicker is no loss: "exile another target creature you control, then
// return it" keeps its old price, the bot's own creature first.
func TestAFlickerTriggerIsNoExileLoss(t *testing.T) {
	src := creature(cardID(1), 0, "Restoration Angel", 3, 4)
	mine := creature(cardID(2), 0, "Mulldrifter", 2, 2)
	key := src.InstanceID + "|triggered|0|Restoration Angel — exile target non-Angel creature you control, then return it|step0"
	v := pickView([]protocol.PlayerView{newSeat(0), newSeat(1)}, src.InstanceID, key, 1, src, mine)
	on := valueOf(t, triggerLossPolicy(true), v, 0,
		choiceMove(t, 0, "pick", "Mulldrifter", map[string]any{"target": cardTarget(mine.InstanceID)}))
	off := valueOf(t, triggerLossPolicy(false), v, 0,
		choiceMove(t, 0, "pick", "Mulldrifter", map[string]any{"target": cardTarget(mine.InstanceID)}))
	if on != off {
		t.Errorf("a flicker's pick is %.2f with the switch, %.2f without; want no change", on, off)
	}
}

// A stun trigger on the teammate's creature is priced as one on the bot's
// own: with only the teammate's 6/6 on offer, "up to one" takes nothing.
func TestAStunTriggerSparesTheTeammatesCreature(t *testing.T) {
	f := fear(cardID(1), false)
	big := creature(cardID(2), 1, "Ulamog's Nullifier", 6, 6)
	in := input(0, pickView(teamSeats(30, 30), f.InstanceID, fearKey, 0, f, big),
		choiceMove(t, 0, "pick", "the teammate's 6/6", map[string]any{"target": cardTarget(big.InstanceID)}),
		noPick(t),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != noTarget {
		t.Errorf("chose %q, want no target", got)
	}
	if got := chose(t, in, decide(t, triggerLossPolicy(false), in)); got != "the teammate's 6/6" {
		t.Errorf("switch off chose %q, want the teammate's 6/6; the test no longer shows the difference", got)
	}
}

// Ravenous Chupacabra's enters removal credits the cast only with the
// other team's creatures: with the teammate's 5/5 the only creature on
// the battlefield it is worth less than with the switch off.
func TestEnterRemovalCountsOnlyTheOtherTeam(t *testing.T) {
	chupa := creature(cardID(1), 0, "Ravenous Chupacabra", 2, 2, func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}{B}"
		c.Purpose = &protocol.PurposeView{EntersRemovesCreature: 1}
	})
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{chupa}
	board := append(manaLands(4, 0, 100), creature(cardID(2), 1, "Craterhoof Behemoth", 5, 5))
	v := newView(seats, withBattlefield(board...), withTurn(6, 0, "precombat_main"))
	m := castMove(t, 0, chupa.InstanceID, "Cast Ravenous Chupacabra")
	on := valueOf(t, triggerLossPolicy(true), v, 1, passMove(0), m)
	off := valueOf(t, triggerLossPolicy(false), v, 1, passMove(0), m)
	if on >= off {
		t.Errorf("cast is %.2f with the switch, %.2f without; want the teammate's creature left out", on, off)
	}
}

// Loran's enters destroy credits the cast only with the other team's
// artifacts: the teammate's Sol Ring is no target worth casting it for.
func TestEnterDestroyCountsOnlyTheOtherTeam(t *testing.T) {
	loran := creature(cardID(1), 0, "Loran of the Third Path", 2, 1, func(c *protocol.CardView) {
		c.ManaCost = "{2}{W}"
		c.Purpose = &protocol.PurposeView{EntersDestroys: "artifact,enchantment"}
	})
	seats := emperorSeats()
	seats[0].Hand.Cards = []protocol.CardView{loran}
	board := append(manaLands(3, 0, 100), artifact(cardID(2), 1, "Sol Ring"))
	v := newView(seats, withBattlefield(board...), withTurn(6, 0, "precombat_main"))
	m := castMove(t, 0, loran.InstanceID, "Cast Loran")
	on := valueOf(t, triggerLossPolicy(true), v, 1, passMove(0), m)
	off := valueOf(t, triggerLossPolicy(false), v, 1, passMove(0), m)
	if on >= off {
		t.Errorf("cast is %.2f with the switch, %.2f without; want the teammate's Sol Ring left out", on, off)
	}
}

func TestTeamTriggerLossesIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().TeamTriggerLosses {
		t.Error("TeamTriggerLosses is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().TeamTriggerLosses {
		t.Error("TeamTriggerLosses is on in BaselineConfig")
	}
}

// judged104, Two-Headed Giant seed 10400003, turn 3: Oblivion Ring was
// cast at the bare enchantment's +1.50 with only the teammate's Signet and
// commander for its enters exile to take. The cast is charged the
// cheapest of them, so it falls below passing; with an opponent's
// permanent on the battlefield it is priced as before.
func TestAnOblivionRingThatMustTakeTheTeammatesPermanentIsNotCast(t *testing.T) {
	cast := func(on bool, extra ...protocol.CardView) float64 {
		ring := oRing(cardID(20))
		seats := teamSeats(30, 30)
		seats[0].Hand.Cards = []protocol.CardView{ring}
		veyran := creature(cardID(1), 1, "Veyran, Voice of Duality", 2, 2, func(c *protocol.CardView) {
			c.TypeLine, c.ManaCost, c.IsCommander = "Legendary Creature — Efreet Wizard", "{1}{U}{R}", true
		})
		board := append([]protocol.CardView{veyran, artifact(cardID(2), 1, "Izzet Signet")}, manaLands(3, 0, 100)...)
		v := newView(seats, withBattlefield(append(board, extra...)...), withTurn(3, 0, "precombat_main"))
		return valueOf(t, triggerLossPolicy(on), v, 1, passMove(0), castMove(t, 0, ring.InstanceID, "Cast Oblivion Ring"))
	}
	if on, off := cast(true), cast(false); on >= 0 || off <= 0 {
		t.Errorf("cast is %.2f with the switch, %.2f without; want below passing only with it", on, off)
	}
	theirs := artifact(cardID(3), 2, "Sol Ring")
	if on, off := cast(true, theirs), cast(false, theirs); on != off {
		t.Errorf("with the other team's Sol Ring the cast is %.2f with the switch, %.2f without; want no change", on, off)
	}
}
