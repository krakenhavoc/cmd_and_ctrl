package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// precombat_removal_test.go is #7631's three switches on instant removal
// spent in the bot's own first main phase: OpenedAttackMeetsReturn
// (opened_attack_return.go), UpToRemovalNeedsPick (up_to_removal.go) and
// WeakPickKeepsCard (held_pick.go).

// returnTable is barTable's board with a six-power ground creature only the
// 7/7 Ogre holds back, and removal that gives the Ogre's controller ret.
func returnTable(t *testing.T, active int, step string, ret *protocol.TargetReturnView) (aiseat.Input, string) {
	t.Helper()
	return holdTable(t, active, step, func(v *protocol.GameView) {
		for i := range v.Battlefield.Cards {
			if v.Battlefield.Cards[i].Name == "Ogre" {
				v.Battlefield.Cards[i].Power, v.Battlefield.Cards[i].Toughness = 7, 7
			}
		}
		v.Seats[0].Hand.Cards[0].Purpose.Targets = &[]protocol.TargetPurposeView{{Slot: 0, Returns: ret}}
		v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(6), 0, "Jegantha", 6, 5))
	})
}

func TestTheReturnedCreatureBlocksTheAttackTheRemovalOpens(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.OpenedAttackMeetsReturn = false })
	token, label := returnTable(t, 0, "precombat_main", &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 5, TokenToughness: 5})
	// A 2/2 for the last two life is chumped by a face-down card.
	faceDown, _ := returnTable(t, 0, "precombat_main", &protocol.TargetReturnView{FaceDown: 1})
	for i := range faceDown.View.Battlefield.Cards {
		if c := &faceDown.View.Battlefield.Cards[i]; c.Name == "Jegantha" {
			c.Power, c.Toughness = 2, 2
		}
	}
	faceDown.View.Seats[1].Life = 2
	for name, in := range map[string]aiseat.Input{"a 5/5 token": token, "a face-down 2/2": faceDown} {
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != passLabel || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
			t.Errorf("%s: chose %q (%s), want the removal held", name, chose(t, in, d), d.Reason)
		}
		if got := chose(t, in, decide(t, off, in)); got != label {
			t.Errorf("%s: with OpenedAttackMeetsReturn off it chose %q; the test no longer shows the difference", name, got)
		}
	}
}

// The attack is still opened by removal that returns nothing able to stop it.
func TestRemovalThatStillOpensTheAttackIsCast(t *testing.T) {
	for name, ret := range map[string]*protocol.TargetReturnView{
		"nothing": nil, "a land": {Lands: 1}, "life": {LifeEqualToPower: true},
		"a 1/1 token": {CreatureTokens: 1, TokenPower: 1, TokenToughness: 1},
	} {
		in, label := returnTable(t, 0, "precombat_main", ret)
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
			t.Errorf("returning %s: chose %q (%s), want the removal cast for the attack", name, chose(t, in, d), d.Reason)
		}
	}
	// In the air a ground token can't block, and the attack kills.
	in, label := returnTable(t, 0, "precombat_main", &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 5, TokenToughness: 5})
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; isTestCreature(c) {
			c.Abilities = append(c.Abilities, "flying")
		}
	}
	in.View.Seats[1].Life = 6
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
		t.Errorf("in the air: chose %q (%s), want the removal cast for the kill", chose(t, in, d), d.Reason)
	}
}

func isTestCreature(c *protocol.CardView) bool { return strings.Contains(c.TypeLine, "Creature") }

// Held is not never: the end step before the bot's turn casts it.
func TestHeldRemovalWithAReturnIsCastInTheEndStep(t *testing.T) {
	in, label := returnTable(t, 2, "end", &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 5, TokenToughness: 5})
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
		t.Errorf("chose %q (%s), want the held removal cast in the end step", chose(t, in, d), d.Reason)
	}
}

// absence is Unexplained Absence as the catalog declares it: "remove", and
// "up to one" target per player.
func absence(id string) protocol.CardView {
	c := spell(id, 0, "Unexplained Absence", "{3}{W}")
	c.TargetMode = "permanent"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.LegalTargets = &protocol.LegalTargetsView{Max: 1}
	c.Clauses = []protocol.LegalTargetsView{{Max: 1}, {Max: 1}}
	return c
}

func absenceTable(t *testing.T, edit func(*protocol.CardView)) aiseat.Input {
	t.Helper()
	card := absence(cardID(20))
	if edit != nil {
		edit(&card)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(card)), newSeat(1), newSeat(2)},
		withBattlefield(manaLands(4, 0, 100)...), withTurn(7, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Absence at nothing"))
}

func TestUpToRemovalIsNotCastAtNothing(t *testing.T) {
	in := absenceTable(t, nil)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != passLabel {
		t.Errorf("chose %q (%s), want the card kept", chose(t, in, d), d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.UpToRemovalNeedsPick = false })
	if got := chose(t, in, decide(t, off, in)); got == passLabel {
		t.Error("with UpToRemovalNeedsPick off it passed; the test no longer shows the difference")
	}
}

// A spell that also does something else, and one with a target it must take,
// keep their price.
func TestOtherCastsAtNothingKeepTheirPrice(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.UpToRemovalNeedsPick = false })
	for name, edit := range map[string]func(*protocol.CardView){
		"draws":          func(c *protocol.CardView) { c.Purpose.Draws = 2 },
		"also protects":  func(c *protocol.CardView) { c.Purpose.Answers = &[]string{"remove", "protect"} },
		"no declaration": func(c *protocol.CardView) { c.Purpose = nil },
		"a must target":  func(c *protocol.CardView) { c.Clauses[1].Min = 1 },
	} {
		in := absenceTable(t, edit)
		if on, was := rankValue(t, heuristic.New(), in, "Absence at nothing"), rankValue(t, off, in, "Absence at nothing"); on != was {
			t.Errorf("%s: priced %+.2f, want %+.2f as before", name, on, was)
		}
	}
}

// weakPickTable is seed 11500100's shape: Abrade in hand, an opponent's 3/2
// and an opponent's artifact.
func weakPickTable(t *testing.T, active int, step string, theirs protocol.CardView) aiseat.Input {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 3, 2)
	id := cardID(20)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(myAbrade(id))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre, theirs}, manaLands(2, 0, 100)...)...),
		withTurn(7, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		abradeMove(t, id, "Abrade the Ogre", 0, ogre.InstanceID),
		abradeMove(t, id, "Abrade the artifact", 1, theirs.InstanceID))
}

func TestAWeakArtifactPickDoesNotReleaseTheHeldCard(t *testing.T) {
	mindStone := rockCard(cardID(2), "Mind Stone", "{2}", "{C}")
	mindStone.Owner, mindStone.Controller = seatID(1).String(), seatID(1).String()
	in := weakPickTable(t, 0, "precombat_main", mindStone)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != passLabel || !strings.Contains(d.Reason, "Abrade the Ogre") {
		t.Errorf("chose %q (%s), want Abrade held for the Ogre", chose(t, in, d), d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.WeakPickKeepsCard = false })
	if got := chose(t, in, decide(t, off, in)); got != "Abrade the Ogre" {
		t.Errorf("with WeakPickKeepsCard off it chose %q; the test no longer shows the difference", got)
	}
	// Held is not never.
	end := weakPickTable(t, 2, "end", mindStone)
	if d := decide(t, heuristic.New(), end); chose(t, end, d) != "Abrade the Ogre" {
		t.Errorf("in the end step before its turn it chose %q (%s), want Abrade at the Ogre", chose(t, end, d), d.Reason)
	}
}

// A free pick worth more than the hold still releases the card.
func TestAStrongArtifactPickStillReleasesTheCard(t *testing.T) {
	in := weakPickTable(t, 0, "precombat_main", solRing(cardID(2), 1))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == passLabel {
		t.Errorf("passed (%s), want Abrade cast while Sol Ring is there", d.Reason)
	}
}

// A best pick that is a real threat is removed now, as before: the weak
// artifact pick is under half its price, and still lets the card go.
func TestARealThreatIsRemovedDespiteAWeakPick(t *testing.T) {
	mindStone := rockCard(cardID(2), "Mind Stone", "{2}", "{C}")
	mindStone.Owner, mindStone.Controller = seatID(1).String(), seatID(1).String()
	in := weakPickTable(t, 0, "precombat_main", mindStone)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Ogre" {
			c.Power, c.Toughness = 7, 3
			c.Abilities = append(c.Abilities, "flying")
		}
	}
	threat, weak := rankValue(t, heuristic.New(), in, "Abrade the Ogre"), rankValue(t, heuristic.New(), in, "Abrade the artifact")
	if threat < heuristic.DefaultConfig().KeepAnswerThreat || weak > threat/2 {
		t.Fatalf("the Ogre is priced %+.2f and the artifact %+.2f; the test needs a real threat and a weak pick", threat, weak)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Abrade the Ogre" {
		t.Errorf("chose %q (%s), want the threat removed", chose(t, in, d), d.Reason)
	}
}

func TestPrecombatRemovalSwitches(t *testing.T) {
	d, b := heuristic.DefaultConfig(), heuristic.BaselineConfig()
	if !d.OpenedAttackMeetsReturn || !d.UpToRemovalNeedsPick || !d.WeakPickKeepsCard {
		t.Error("a #7631 switch is off in DefaultConfig")
	}
	if b.OpenedAttackMeetsReturn || b.UpToRemovalNeedsPick || b.WeakPickKeepsCard {
		t.Error("a #7631 switch is on in BaselineConfig")
	}
}
