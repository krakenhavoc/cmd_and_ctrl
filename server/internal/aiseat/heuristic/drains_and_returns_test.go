package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drains_and_returns_test.go pins #6699's second pass: ten switches, each
// with a board where turning it off changes the pick and the nearest board
// where it must not.

func deathRow(pu protocol.PurposeView) func(*protocol.CardView) {
	pu.DeathPayoff = true
	return func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "on a death", Purpose: &pu})
	}
}

func konradDrain(id string) protocol.CardView {
	return creature(id, 0, "Syr Konrad", 5, 4, withCost("{3}{B}{B}"),
		deathRow(protocol.PurposeView{DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}))
}

func freeSacOutlet(id, name string, controller int) protocol.CardView {
	return creature(id, controller, name, 1, 1, withCost("{B}"), func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature", SacrificeOutlet: true}}
	})
}

func wipe(id string) protocol.CardView {
	c := spell(id, 0, "Damnation", "{2}{B}{B}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	return c
}

func bodies(n, controller, from, power, tough int) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = creature(cardID(from+i), controller, "Body", power, tough)
	}
	return out
}

func board(groups ...[]protocol.CardView) viewOpt {
	var all []protocol.CardView
	for _, g := range groups {
		all = append(all, g...)
	}
	return withBattlefield(all...)
}

func one(c protocol.CardView) []protocol.CardView { return []protocol.CardView{c} }

// returnPick is returnInput with the bot's other permanents and hand.
func returnPick(in aiseat.Input, hand []protocol.CardView, bf ...protocol.CardView) aiseat.Input {
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bf...)
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, hand...)
	return in
}

func TestDrainsAndReturns(t *testing.T) {
	reanimates := protocol.TargetPurposeView{Reanimates: true}
	seats := func(hand ...protocol.CardView) []protocol.PlayerView {
		return []protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4))}
	}
	main := withTurn(12, 0, "precombat_main")

	// A sweep or a body, with and without a drain of the bot's out.
	merchant := creature(cardID(3), 0, "Gray Merchant", 2, 4, withCost("{3}{B}{B}"))
	merchant.Purpose = &protocol.PurposeView{DevotionDrain: "B"}
	damnation := wipe(cardID(2))
	sweepOr := func(mine protocol.CardView) aiseat.Input {
		v := newView(seats(damnation, merchant), main,
			board(one(mine), bodies(3, 1, 40, 2, 3), bodies(3, 2, 50, 2, 3), manaLands(6, 0, 100)))
		return input(0, v, passMove(0), castMove(t, 0, damnation.InstanceID, "Damnation"), castMove(t, 0, merchant.InstanceID, "Gray Merchant"))
	}

	// A drain or a bigger body back, with and without a sweep in hand.
	celebrant := creature(cardID(4), 0, "Celebrant", 1, 2, withCost("{W}{B}"),
		deathRow(protocol.PurposeView{LoseLifeEachOpponent: 1, LifeGain: 1}))
	brute := creature(cardID(5), 0, "Brute", 4, 3, withCost("{3}{B}"))
	drainOr := func(hand []protocol.CardView, foes int) aiseat.Input {
		return returnPick(returnInput(t, reanimates, 0, 6, 0, brute, celebrant), hand,
			append(bodies(4, 0, 60, 1, 1), bodies(foes, 1, 70, 4, 4)...)...)
	}

	// An outlet or a bigger body back, with and without payoffs out.
	feeder := freeSacOutlet(cardID(6), "Feeder", 0)
	dictate := protocol.CardView{InstanceID: cardID(7), Name: "Dictate", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{3}{B}{B}", KnownByYou: true}
	deathRow(protocol.PurposeView{Answers: &[]string{"remove"}})(&dictate)
	outletOr := func(extra ...protocol.CardView) aiseat.Input {
		bf := append(bodies(2, 0, 60, 1, 1), bodies(2, 1, 70, 5, 5)...)
		return returnPick(returnInput(t, reanimates, 0, 6, 0, creature(cardID(5), 0, "Brute", 3, 3), feeder), nil, append(append(bf, bodies(2, 2, 80, 5, 5)...), extra...)...)
	}

	// Lhurgoyf's count, and a cast trigger whose source is on the stack.
	goyf := creature(cardID(8), 0, "Lhurgoyf", 0, 0, withCost("{2}{G}{G}"))
	goyf.Purpose = &protocol.PurposeView{SizeCounts: "all_graveyards_creature"}
	castTrigger := func(dead int) aiseat.Input {
		in := returnInput(t, reanimates, 0, 6, 0, creature(cardID(5), 0, "Brute", 3, 3), goyf)
		in.View.Stack.Cards = append(in.View.Stack.Cards, in.View.Battlefield.Cards[0])
		in.View.Battlefield.Cards = in.View.Battlefield.Cards[1:]
		in.View.Seats[1].Graveyard = protocol.ZoneView{Kind: "graveyard", Cards: bodies(dead, 1, 90, 1, 1)}
		return in
	}

	// A bounce land or a basic back.
	basic := land(cardID(9), 0)
	farm := land(cardID(10), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Rot Farm", "Land"
		c.Purpose = &protocol.PurposeView{LandEntry: "tapped", ReturnsLandOnEntry: true}
	})
	landBack := func(tap bool, hand ...protocol.CardView) aiseat.Input {
		in := returnPick(returnInput(t, reanimates, 0, 6, 0, basic, farm), hand)
		in.View.Battlefield.Cards[1].Tapped = tap
		return in
	}

	// A milled card to hand, beside Meren.
	meren := creature(cardID(11), 0, "Meren", 3, 4, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "return it",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{ReturnsWithinExperience: true}}}}}
	})
	dispute := spell(cardID(12), 0, "Dispute", "{1}{B}")
	milled := func(experience int, bf ...protocol.CardView) aiseat.Input {
		small := creature(cardID(13), 0, "Feeder", 1, 1, withCost("{B}"))
		me := newSeat(0, withGraveyardCards(small, dispute))
		me.Counters = map[string]int{"experience": experience}
		v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2)}, main, board(bf, manaLands(6, 0, 100)),
			withChoice(protocol.PendingChoiceView{ID: "mill", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
				Reason: "put a card into your hand", Options: []protocol.CardView{small, dispute}}))
		pick := func(c protocol.CardView) legal.Move {
			return choiceMove(t, 0, "mill", c.Name, map[string]any{"card_ids": []string{c.InstanceID}})
		}
		return input(0, v, pick(small), pick(dispute))
	}

	// Belcher's counters, with and without a sacrifice in hand.
	reap := spell(cardID(14), 0, "Altar's Reap", "{1}{B}")
	reap.Purpose = &protocol.PurposeView{Answers: &[]string{"sac_outlet"}}
	reap.AdditionalCost = &protocol.AdditionalCostView{SacrificeOptions: &protocol.LegalTargetsView{Min: 1, Max: 1}}
	counters := func(hand ...protocol.CardView) aiseat.Input {
		spent := creature(cardID(2), 0, "Spent", 2, 4)
		big := creature(cardID(1), 0, "Belcher", 5, 4, sick())
		payoff := creature(cardID(3), 0, "Artist", 0, 1, rows("triggered", "triggered", "triggered"))
		v := belcherView(append([]protocol.CardView{big, spent, payoff}, manaLands(3, 0, 100)...)...)
		v.Seats[0].Hand.Cards = hand
		pick := func(c protocol.CardView) legal.Move {
			return choiceMove(t, 0, "belcher", c.Name, map[string]any{"target": cardTarget(c.InstanceID)})
		}
		return input(0, v, pick(spent), pick(big))
	}

	// Pongify or a six-drop to hand, with and without a creature to kill.
	pongify := spell(cardID(17), 0, "Pongify", "{U}")
	pongify.TargetMode = "creature"
	pongify.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"},
		Targets: &[]protocol.TargetPurposeView{{Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}
	toHand := func(foe protocol.CardView) aiseat.Input {
		six := creature(cardID(18), 0, "Bane", 2, 2, withCost("{4}{G}{G}"))
		return returnPick(returnInput(t, protocol.TargetPurposeView{ToHand: true}, 0, 6, 0, six, pongify), nil, foe)
	}

	// A kill spell at a commander that adds counters, or a bigger body.
	kill := spell(cardID(15), 0, "Murder", "{1}{B}{B}")
	engine := func(n int) aiseat.Input {
		c := creature(cardID(40), 1, "Grumgully", 3, 3, commander())
		c.Purpose = &protocol.PurposeView{CreatureEntryCounters: n}
		v := newView(seats(kill), main, board(one(c), one(creature(cardID(50), 2, "Brute", 3, 2)), manaLands(3, 0, 100)))
		return input(0, v, passMove(0), castMove(t, 0, kill.InstanceID, "Grumgully", cardTarget(cardID(40))),
			castMove(t, 0, kill.InstanceID, "Brute", cardTarget(cardID(50))))
	}

	// A land to destroy: the leader's, or the other seat's.
	stone := spell(cardID(16), 0, "Stone Rain", "{2}{R}")
	stone.TypeLine = "Sorcery"
	denial := func(leaderHand int) aiseat.Input {
		s := seats(stone)
		s[1].Hand.Count, s[2].Hand.Count = leaderHand, 7
		v := newView(s, main, board(bodies(3, 1, 40, 6, 6), manaLands(8, 1, 200), manaLands(6, 2, 300), manaLands(3, 0, 100)))
		return input(0, v, passMove(0), castMove(t, 0, stone.InstanceID, "leader's land", cardTarget(cardID(200))),
			castMove(t, 0, stone.InstanceID, "other land", cardTarget(cardID(300))))
	}

	for _, tc := range []struct {
		name    string
		in      aiseat.Input
		disable func(*heuristic.Config)
		on, off string
	}{
		{"a wipe that drains with Konrad goes before the Merchant", sweepOr(konradDrain(cardID(1))),
			func(c *heuristic.Config) { c.OwnSweepDrains = false }, "Damnation", "Gray Merchant"},
		{"without a drain out it does not", sweepOr(creature(cardID(1), 0, "Knight", 5, 4, withCost("{3}{B}{B}"))),
			func(c *heuristic.Config) { c.OwnSweepDrains = false }, "Gray Merchant", "Gray Merchant"},

		{"a drain comes back before the held wipe", drainOr(one(damnation), 4),
			func(c *heuristic.Config) { c.HeldSweepFeedsDrains = false }, "Celebrant", "Brute"},
		{"with no wipe in hand the body does", drainOr(nil, 4),
			func(c *heuristic.Config) { c.HeldSweepFeedsDrains = false }, "Brute", "Brute"},
		{"nor for a wipe not worth casting", drainOr(one(damnation), 0),
			func(c *heuristic.Config) { c.HeldSweepFeedsDrains = false }, "Brute", "Brute"},

		{"the outlet comes back beside Dictate and Konrad", outletOr(dictate, konradDrain(cardID(1000))),
			func(c *heuristic.Config) { c.OutletFeedsPayoffs = false }, "Feeder", "Brute"},
		{"with no payoff the body does", outletOr(),
			func(c *heuristic.Config) { c.OutletFeedsPayoffs = false }, "Brute", "Brute"},
		{"nor when the bot has an outlet already", outletOr(dictate, konradDrain(cardID(1000)), freeSacOutlet(cardID(1001), "Seer", 0)),
			func(c *heuristic.Config) { c.OutletFeedsPayoffs = false }, "Brute", "Brute"},

		{"Pongify comes back for a 7/7", toHand(creature(cardID(70), 1, "Mob", 7, 7)),
			func(c *heuristic.Config) { c.ReturnRemovalToHand = false }, "Pongify", "Bane"},
		{"not to make a 3/3 of a 2/2", toHand(creature(cardID(70), 1, "Bear", 2, 2)),
			func(c *heuristic.Config) { c.ReturnRemovalToHand = false }, "Bane", "Bane"},

		{"a cast trigger's pick is what its row says", castTrigger(6),
			func(c *heuristic.Config) { c.PriceCastTriggerPicks = false }, "Lhurgoyf", "Brute"},
		{"and Lhurgoyf is small with empty graveyards", castTrigger(0),
			func(c *heuristic.Config) { c.PriceCastTriggerPicks = false }, "Brute", "Brute"},

		{"a bounce land comes back beside a tapped land", landBack(true),
			func(c *heuristic.Config) { c.ReturnBounceLand = false }, "Rot Farm", "Mountain"},
		{"not with every land untapped", landBack(false),
			func(c *heuristic.Config) { c.ReturnBounceLand = false }, "Mountain", "Mountain"},
		{"nor when an untapped land casts something", landBack(true, spell(cardID(20), 0, "Six Drop", "{5}{B}")),
			func(c *heuristic.Config) { c.ReturnBounceLand = false }, "Mountain", "Mountain"},

		{"what Meren gets back is left for her", milled(1, meren),
			func(c *heuristic.Config) { c.LeaveForRecursion = false }, "Dispute", "Feeder"},
		{"not beyond her experience", milled(0, meren),
			func(c *heuristic.Config) { c.LeaveForRecursion = false }, "Feeder", "Feeder"},
		{"nor without her", milled(1),
			func(c *heuristic.Config) { c.LeaveForRecursion = false }, "Feeder", "Feeder"},

		{"the counters go on the creature Altar's Reap takes", counters(reap),
			func(c *heuristic.Config) { c.ShrinkTheFodder = false }, "Spent", "Belcher"},
		{"with no sacrifice they go where they cost least", counters(),
			func(c *heuristic.Config) { c.ShrinkTheFodder = false }, "Belcher", "Belcher"},

		{"a commander that adds counters is worth killing", engine(1),
			func(c *heuristic.Config) { c.OpposingEntryCounters = false }, "Grumgully", "Brute"},
		{"one that adds none is not", engine(0),
			func(c *heuristic.Config) { c.OpposingEntryCounters = false }, "Brute", "Brute"},

		{"a flooded leader with an empty hand keeps its land", denial(0),
			func(c *heuristic.Config) { c.ManaDenialByHand = false }, "other land", "leader's land"},
		{"a leader with cards to cast loses it", denial(4),
			func(c *heuristic.Config) { c.ManaDenialByHand = false }, "leader's land", "leader's land"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), tc.in)); got != tc.on {
				t.Errorf("on: chose %q, want %q", got, tc.on)
			}
			off := heuristic.DefaultConfig()
			tc.disable(&off)
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(off), tc.in)); got != tc.off {
				t.Errorf("off: chose %q, want %q", got, tc.off)
			}
			if t.Failed() {
				for _, c := range heuristic.NewWithConfig(heuristic.DefaultConfig()).Rank(t.Context(), tc.in) {
					t.Logf("%.2f %s (%s)", c.Value, tc.in.Moves[c.Index].Label, c.Reason)
				}
			}
		})
	}
}
