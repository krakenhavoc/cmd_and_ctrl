package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// picks1_test.go is #7098's Config.BeneficialLandsSkipCreatures and
// #7099's Config.StunSkipsStunned.

func picks1Config(edit func(*heuristic.Config)) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	edit(&c)
	return heuristic.NewWithConfig(c)
}

// judged-b4b51b43-505-s1: Omo's everything counter, now declared
// Beneficial, goes on the bot's own land. A plain Forest beats Forest
// Dryad, a land that is also a creature: the counter goes with the
// creature when it dies. Off, the Dryad's creature value wins.
func TestABeneficialLandPickSkipsACreatureLand(t *testing.T) {
	omo := creature(cardID(1), 0, "Omo, Queen of Vesuva", 1, 5)
	forest := land(cardID(2), 0, func(c *protocol.CardView) { c.Name = "Forest"; c.TypeLine = "Basic Land — Forest" })
	dryad := creature(cardID(3), 0, "Forest Dryad", 1, 1, func(c *protocol.CardView) { c.TypeLine = "Land Creature — Forest Dryad" })
	island := land(cardID(4), 1, func(c *protocol.CardView) { c.Name = "Island"; c.TypeLine = "Basic Land — Island" })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(omo, forest, dryad, island),
		withTurn(4, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{
			ID: "omo", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "up to one target land",
			Source:          omo.InstanceID,
			SharedTargetKey: "021b91ea-18d8-4b50-97da-dd003380cd68|triggered|0|Omo, Queen of Vesuva — put an everything counter on each of up to one target land and up to one target creature|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 0, Max: 1, Beneficial: true},
		}))
	in := input(0, v,
		choiceMove(t, 0, "omo", "Island", map[string]any{"target": cardTarget(island.InstanceID)}),
		choiceMove(t, 0, "omo", "Forest Dryad", map[string]any{"target": cardTarget(dryad.InstanceID)}),
		choiceMove(t, 0, "omo", "Forest", map[string]any{"target": cardTarget(forest.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Forest" {
		t.Errorf("the heuristic chose %q, want its own Forest", got)
	}
	off := picks1Config(func(c *heuristic.Config) { c.BeneficialLandsSkipCreatures = false })
	if got := chose(t, in, decide(t, off, in)); got != "Forest Dryad" {
		t.Errorf("with BeneficialLandsSkipCreatures off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

const fearKey = "a3a1f149-febe-4ff6-9e34-8b82ef21c2ee|triggered|0|Fear of Sleep Paralysis — tap and stun up to one target creature (eerie)|step0"

func fear(id string, lock bool) protocol.CardView {
	return creature(id, 0, "Fear of Sleep Paralysis", 6, 6, func(c *protocol.CardView) {
		c.TypeLine = "Enchantment Creature — Nightmare"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Tap and stun up to one target creature (eerie)"}}
		if lock {
			c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "static", Label: "Stun counters can't be removed from permanents your opponents control."})
		}
	})
}

func stunned(c *protocol.CardView) {
	c.Tapped = true
	c.Counters = map[string]int{"stun": 1}
}

func stunView(players int, bf ...protocol.CardView) protocol.GameView {
	seats := make([]protocol.PlayerView, players)
	for i := range seats {
		seats[i] = newSeat(i)
	}
	return newView(seats, withBattlefield(bf...), withTurn(12, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "stun", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "up to one target creature",
			Source: bf[0].InstanceID, SharedTargetKey: fearKey,
			PickTarget: &protocol.LegalTargetsView{Min: 0, Max: 1},
		}))
}

// judged-694b0452-2110-s0: Pawn of Ulamog is already tapped with a stun
// counter Fear never lets come off, so a second stun does nothing. Under
// the lock a stun is removal that keeps a commander out of the command
// zone, so Yuriko is the pick, not a summoning-sick Morbid Opportunist.
func TestAStunUnderTheLockSkipsTheStunnedAndLocksTheCommander(t *testing.T) {
	f := fear(cardID(1), true)
	pawn := creature(cardID(2), 1, "Pawn of Ulamog", 2, 2, stunned)
	opp := creature(cardID(3), 1, "Morbid Opportunist", 1, 3, func(c *protocol.CardView) { c.SummoningSick = true })
	yuriko := creature(cardID(4), 2, "Yuriko, the Tiger's Shadow", 2, 4, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Human Ninja"
		c.IsCommander = true
	})
	in := input(0, stunView(3, f, pawn, opp, yuriko),
		choiceMove(t, 0, "stun", "Pawn of Ulamog", map[string]any{"target": cardTarget(pawn.InstanceID)}),
		choiceMove(t, 0, "stun", "Morbid Opportunist", map[string]any{"target": cardTarget(opp.InstanceID)}),
		choiceMove(t, 0, "stun", "Yuriko", map[string]any{"target": cardTarget(yuriko.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Yuriko" {
		t.Errorf("the heuristic chose %q, want Yuriko", got)
	}
	off := picks1Config(func(c *heuristic.Config) { c.StunSkipsStunned = false })
	if got := chose(t, in, decide(t, off, in)); got == "Yuriko" {
		t.Errorf("with StunSkipsStunned off the heuristic chose Yuriko; the test no longer shows the difference")
	}
}

// Without the lock, a creature already tapped and stunned still gets
// nothing from a second stun: the untapped creature is the pick.
func TestAStunSkipsACreatureAlreadyStunned(t *testing.T) {
	f := fear(cardID(1), false)
	big := creature(cardID(2), 1, "Pawn of Ulamog", 6, 6, stunned)
	small := creature(cardID(3), 1, "Nadier's Nightblade", 1, 3)
	in := input(0, stunView(2, f, big, small),
		choiceMove(t, 0, "stun", "the stunned 6/6", map[string]any{"target": cardTarget(big.InstanceID)}),
		choiceMove(t, 0, "stun", "the untapped 1/3", map[string]any{"target": cardTarget(small.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the untapped 1/3" {
		t.Errorf("the heuristic chose %q, want the creature not yet stunned", got)
	}
	off := picks1Config(func(c *heuristic.Config) { c.StunSkipsStunned = false })
	if got := chose(t, in, decide(t, off, in)); got != "the stunned 6/6" {
		t.Errorf("with StunSkipsStunned off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// data55, 7700200 T10: every opposing creature is already tapped and
// stunned under the bot's own Fear, and "up to one target" offers no empty
// answer. A second stun on Timothar does nothing; a stun on the bot's own
// Aminatou taps it and costs it its next untap. Off, Aminatou took the
// flat +0.40 an own creature gets as a plain target.
func TestAStunUnderTheLockSparesTheBotsOwnCreature(t *testing.T) {
	f := fear(cardID(1), true)
	aminatou := creature(cardID(2), 0, "Aminatou, Veil Piercer", 2, 4, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Human Wizard"
		c.IsCommander = true
	})
	loran := creature(cardID(3), 0, "Loran of the Third Path", 2, 1)
	timothar := creature(cardID(4), 1, "Timothar, Baron of Bats", 4, 4, stunned)
	clavileno := creature(cardID(5), 2, "Clavileño, First of the Blessed", 2, 2, stunned)
	in := input(0, stunView(3, f, aminatou, loran, timothar, clavileno),
		choiceMove(t, 0, "stun", "Aminatou", map[string]any{"target": cardTarget(aminatou.InstanceID)}),
		choiceMove(t, 0, "stun", "Loran", map[string]any{"target": cardTarget(loran.InstanceID)}),
		choiceMove(t, 0, "stun", "Timothar", map[string]any{"target": cardTarget(timothar.InstanceID)}),
		choiceMove(t, 0, "stun", "Clavileño", map[string]any{"target": cardTarget(clavileno.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Timothar" && got != "Clavileño" {
		t.Errorf("the heuristic chose %q, want an opposing creature already stunned", got)
	}
	off := picks1Config(func(c *heuristic.Config) { c.StunSparesOwn = false })
	if got := chose(t, in, decide(t, off, in)); got != "Aminatou" && got != "Loran" {
		t.Errorf("with StunSparesOwn off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Without the lock, an untapped opposing creature is still the pick over
// the bot's own, and the bot's own small creature is less bad than its
// big one when nothing else is offered.
func TestAStunWithoutTheLockPrefersTheSmallerOwnCreature(t *testing.T) {
	f := fear(cardID(1), false)
	big := creature(cardID(2), 0, "Ulamog's Nullifier", 6, 6)
	small := creature(cardID(3), 0, "Llanowar Elves", 1, 1)
	in := input(0, stunView(2, f, big, small),
		choiceMove(t, 0, "stun", "the own 6/6", map[string]any{"target": cardTarget(big.InstanceID)}),
		choiceMove(t, 0, "stun", "the own 1/1", map[string]any{"target": cardTarget(small.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the own 1/1" {
		t.Errorf("the heuristic chose %q, want its own smallest creature", got)
	}
}

func TestStunSparesOwnIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().StunSparesOwn || heuristic.BaselineConfig().StunSparesOwn {
		t.Error("StunSparesOwn: want on in DefaultConfig and off in BaselineConfig")
	}
}
