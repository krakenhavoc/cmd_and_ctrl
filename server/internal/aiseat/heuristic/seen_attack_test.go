package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_attack_test.go is #9457: the all-in kill reads a seat's seen
// instant removal (Config.AttackReadsSeenRemoval) and a seen flash
// blocker (Config.AttackReadsSeenFlash), and the two-turn race reads a
// seen fog (Config.RaceReadsSeenFog).

// swords is a Swords to Plowshares ({W}, exile target creature) in seat
// controller's hand, known to the bot when known is set.
func swords(id string, controller int, known bool) protocol.CardView {
	c := spell(id, controller, "Swords to Plowshares", "{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.TargetMode = "creature"
	c.KnownByYou = known
	return c
}

// restoAngel is a Restoration Angel ({3}{W}, 3/4 flash, flying) in seat
// controller's hand, known to the bot when known is set.
func restoAngel(id string, controller int, known bool) protocol.CardView {
	c := creature(id, controller, "Restoration Angel", 3, 4)
	c.TypeLine, c.ManaCost = "Creature — Angel", "{3}{W}"
	c.Abilities = []string{"Flash", "Flying"}
	c.KnownByYou = known
	return c
}

// seenAttackTable is seenFogTable with seat 1 at life, with plains
// Plains, the first tapped of them tapped.
func seenAttackTable(t *testing.T, life, plains, tapped int, giantIn bool, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	pl := seenWipePlains(plains, 1, 300)
	for i := range tapped {
		pl[i].Tapped = true
	}
	opp := newSeat(1, withLife(life))
	opp.Hand = protocol.ZoneView{Kind: "hand", Owner: opp.ID, Count: len(hand) + 1, Cards: hand}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(8)), opp, newSeat(2, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{
			creature(cardID(10), 0, "Giant", 6, 6, func(c *protocol.CardView) {
				if giantIn {
					c.AttackingTarget, c.Tapped = seatID(1).String(), true
				}
			}),
			creature(cardID(11), 0, "Bear", 2, 2),
			creature(cardID(20), 2, "Ogre", 4, 4),
			creature(cardID(21), 2, "Troll", 4, 4),
		}, pl...)...),
		withTurn(9, 0, "declare_attackers"),
	)
	if giantIn {
		return input(0, v, passMove(0), attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(11), 2))
	}
	return input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1),
		attackMove(t, 0, cardID(10), 2), attackMove(t, 0, cardID(11), 2))
}

// seenRaceTable is seenAttackTable for a two-turn race: the bot at my
// life and seat 2's Troll a 3/3. Seat 2's 7 power then can't finish a
// seat on 8 or more before the bot's next turn (Config.NextKillFirst,
// #9813), and its crack-back twice, 3 + 3 past the Bear, leaves the bot
// alive (Config.RaceSurvivesSecondCrack, #10112).
func seenRaceTable(t *testing.T, my, life int, giantIn bool, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := seenAttackTable(t, life, 1, 0, giantIn, hand...)
	in.View.Seats[0].Life = my
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == cardID(21) {
			c.Power, c.Toughness = 3, 3
		}
	}
	return in
}

func seenAttackPolicy(set func(*heuristic.Config)) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	if set != nil {
		set(&c)
	}
	return heuristic.NewWithConfig(c)
}

const bearAtSeat1 = "Attack Seat1 with " + "10000000-0000-0000-0000-000000000011"

// With the Giant declared at seat 1 (7 life, no creatures), the Bear joins
// the all-in kill unless the bot has seen, in that hand, a Swords to
// Plowshares with a Plains open (the Giant is exiled, and 2 is short of 7)
// or a Restoration Angel with four (the Giant is blocked). A tapped Plains
// or an unseen card leaves the kill as it was.
func TestKillSwingReadsSeenRemovalAndFlash(t *testing.T) {
	removalOff := func(c *heuristic.Config) { c.AttackReadsSeenRemoval = false }
	flashOff := func(c *heuristic.Config) { c.AttackReadsSeenFlash = false }
	for _, tc := range []struct {
		name           string
		plains, tapped int
		card           protocol.CardView
		off            func(*heuristic.Config)
		on, offWant    string // "" is the pass
	}{
		{"seen Swords, Plains open", 1, 0, swords(cardID(40), 1, true), removalOff, "", bearAtSeat1},
		{"seen Swords, Plains tapped", 1, 1, swords(cardID(40), 1, true), removalOff, bearAtSeat1, bearAtSeat1},
		{"Swords not seen", 1, 0, swords(cardID(40), 1, false), removalOff, bearAtSeat1, bearAtSeat1},
		{"seen Angel, four Plains open", 4, 0, restoAngel(cardID(40), 1, true), flashOff, "", bearAtSeat1},
		{"seen Angel, one Plains tapped", 4, 1, restoAngel(cardID(40), 1, true), flashOff, bearAtSeat1, bearAtSeat1},
		{"Angel not seen", 4, 0, restoAngel(cardID(40), 1, false), flashOff, bearAtSeat1, bearAtSeat1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := seenAttackTable(t, 7, tc.plains, tc.tapped, true, tc.card)
			on := decide(t, seenAttackPolicy(nil), in)
			if got := chose(t, in, on); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, on.Reason, orPass(tc.on))
			}
			off := decide(t, seenAttackPolicy(tc.off), in)
			if got := chose(t, in, off); !matches(got, tc.offWant) {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, orPass(tc.offWant))
			}
		})
	}
}

// A Lightning Bolt takes the attacker its 3 damage kills, not the biggest
// one: with seat 1 at 6, the Giant still kills alone, so the Bolt takes
// the Bear and the swing is still read as the kill.
func TestSeenBoltTakesOnlyWhatItKills(t *testing.T) {
	bolt := spell(cardID(40), 1, "Lightning Bolt", "{W}")
	bolt.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"},
		Targets: &[]protocol.TargetPurposeView{{Damage: 3}}}
	bolt.TargetMode = "any"
	first := seenAttackTable(t, 6, 1, 0, false, bolt)
	d := decide(t, seenAttackPolicy(nil), first)
	if !strings.Contains(d.Reason, "all-in for the kill") {
		t.Errorf("chose %q (%s), want the all-in kill", chose(t, first, d), d.Reason)
	}
	// At 7 the Giant's 6 is short once the Bolt takes the Bear.
	in := seenAttackTable(t, 7, 1, 0, true, bolt)
	if d := decide(t, seenAttackPolicy(nil), in); chose(t, in, d) == bearAtSeat1 {
		t.Errorf("the Bear joined a kill the seen Bolt stops (%s)", d.Reason)
	}
}

// The race counts no damage this turn into a seen Holy Day: at 9 life the
// Giant's "6 now + 8 next" race is gone, since 8 next turn alone is short.
// At 8 it races on "0 now + 8 next", where without the read it is the
// "8 now" swing the fog prevents.
func TestRaceReadsASeenFog(t *testing.T) {
	for _, tc := range []struct {
		name    string
		life    int
		known   bool
		onRace  string // the race Reason wanted with the switch on; "" none
		offRace string
	}{
		{"seen Holy Day, 9 life", 9, true, "", "6 now + 8 next"},
		{"seen Holy Day, 8 life", 8, true, "0 now + 8 next", "8 now + 0 next"},
		{"Holy Day not seen, 9 life", 9, false, "6 now + 8 next", "6 now + 8 next"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := seenRaceTable(t, 9, tc.life, false, holyDay(cardID(40), 1, tc.known))
			on := decide(t, seenAttackPolicy(nil), in)
			race := strings.Contains(on.Reason, "two-turn race")
			if tc.onRace == "" && race || tc.onRace != "" && !strings.Contains(on.Reason, tc.onRace) {
				t.Errorf("on: chose %q (%s), want race %q", chose(t, in, on), on.Reason, tc.onRace)
			}
			off := decide(t, seenAttackPolicy(func(c *heuristic.Config) { c.RaceReadsSeenFog = false }), in)
			if !strings.Contains(off.Reason, tc.offRace) {
				t.Errorf("off: chose %q (%s), want race %q", chose(t, in, off), off.Reason, tc.offRace)
			}
		})
	}
}

// #9967: the race, attrition and the wide swing read the seen Swords too.
// With the Giant declared at seat 1 (9 life) and the bot at 15, the Bear
// stays home rather than join an "8 now + 8 next" race the Swords takes
// the Giant out of. Before the Giant is declared, with the bot at 9,
// there is no "6 now + 8 next" race on it. With the Swords unseen both
// settings race.
func TestAttackPlansReadSeenRemoval(t *testing.T) {
	const giant = "Attack Seat1 with " + "10000000-0000-0000-0000-000000000010"
	for _, tc := range []struct {
		name     string
		my, life int
		giantIn  bool
		known    bool
		on, off  string // "" is the pass
	}{
		{"seen Swords, Giant declared", 15, 9, true, true, "", bearAtSeat1},
		{"seen Swords, first declaration", 9, 9, false, true, "", giant},
		{"Swords not seen, Giant declared", 15, 9, true, false, bearAtSeat1, bearAtSeat1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := seenRaceTable(t, tc.my, tc.life, tc.giantIn, swords(cardID(40), 1, tc.known))
			on := decide(t, seenAttackPolicy(nil), in)
			if got := chose(t, in, on); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, on.Reason, orPass(tc.on))
			}
			off := decide(t, seenAttackPolicy(func(c *heuristic.Config) { c.AttackPlansReadSeenRemoval = false }), in)
			if got := chose(t, in, off); !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, orPass(tc.off))
			}
		})
	}
}

// #9967 window 2: the ordinary attack price reads a seen fog. Seat 1 on 10
// with Holy Day seen and a Plains open: the Bear's "undefended" attack,
// priced on its damage and on next turn's kill, gave up its block
// against seat 2 for nothing, and stays home. On 7 the wide swing sent
// both creatures for "8 through" and passes too. With the Plains tapped
// or the Holy Day unseen, the switch changes nothing.
func TestAttackPriceReadsASeenFog(t *testing.T) {
	const giant = "Attack Seat1 with " + "10000000-0000-0000-0000-000000000010"
	tapPlains := func(in aiseat.Input) {
		for i := range in.View.Battlefield.Cards {
			if c := &in.View.Battlefield.Cards[i]; c.Name == "Plains" {
				c.Tapped = true
			}
		}
	}
	for _, tc := range []struct {
		name    string
		in      func() aiseat.Input
		on, off string // "" is the pass
	}{
		{"seen Holy Day, 10 life", func() aiseat.Input {
			return seenRaceTable(t, 9, 10, false, holyDay(cardID(40), 1, true))
		}, "", bearAtSeat1},
		{"seen Holy Day, wide swing at 7", func() aiseat.Input {
			return seenAttackTable(t, 7, 1, 0, false, holyDay(cardID(40), 1, true))
		}, "", giant},
		{"seen Holy Day, Plains tapped, 10 life", func() aiseat.Input {
			in := seenRaceTable(t, 9, 10, false, holyDay(cardID(40), 1, true))
			tapPlains(in)
			return in
		}, giant, giant},
		{"Holy Day not seen, 10 life", func() aiseat.Input {
			return seenRaceTable(t, 9, 10, false, holyDay(cardID(40), 1, false))
		}, giant, giant},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in()
			on := decide(t, seenAttackPolicy(nil), in)
			if got := chose(t, in, on); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, on.Reason, orPass(tc.on))
			}
			off := decide(t, seenAttackPolicy(func(c *heuristic.Config) { c.AttackPriceReadsSeenFog = false }), in)
			if got := chose(t, in, off); !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, orPass(tc.off))
			}
		})
	}
}
