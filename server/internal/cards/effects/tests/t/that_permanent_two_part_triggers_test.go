package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_permanent_two_part_triggers_test.go: bodies that act on "it" and then
// do something more. When "it" has left and come back as a new object
// (CR 400.7), the second half must not go on as if the first had happened,
// and what it reads about "it" is the old object as it last existed
// (CR 608.2h).

// enters puts a permanent onto the battlefield and announces it.
func enters(g *game.Game, owner uuid.UUID, c game.Card) uuid.UUID {
	id := effectstest.PushTestPermanent(g, owner, c)
	effectstest.EmitETBForTest(g, owner, id)
	g.RunStateChecksForTest()
	return id
}

func plusOnes(g *game.Game, id uuid.UUID) int {
	return effectstest.CounterCount(g, id, game.CounterPlusOne)
}

func TestGraftKeepsItsCounterWhenTheCreatureCameBack(t *testing.T) {
	for name, oracle := range map[string]string{
		"Llanowar Reborn":       "92acb789-0e42-465c-ac16-40fefec48805",
		"Cytoplast Manipulator": "026ef98e-4f0a-4a6d-b74f-d17ac8b10e37",
		"Helium Squirter":       "a65ba9bd-1bc6-41c1-a2a4-04b97a5e9541",
	} {
		for _, cameBack := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			grafter := effectstest.B12Push(g, me.ID, name, "Artifact Creature — Test", oracle, 2, 2)
			effectstest.SetCountersOn(g, grafter, map[string]int{game.CounterPlusOne: 2})
			bear := enters(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
			subjectTrigger(t, g, bear)
			want := 1
			if cameBack {
				effectstest.FlickerInResponse(t, g, bear)
				want = 0
			}
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
			if got, left := plusOnes(g, bear), plusOnes(g, grafter); got != want || left != 2-want {
				t.Errorf("%s, came back %v: %d counters on the creature and %d left, want %d and %d", name, cameBack, got, left, want, 2-want)
			}
		}
	}
}

// Each Ordeal counts the creature that attacked. The Aura is on another
// creature by then, so it is still there to be sacrificed or kept.
func TestAnOrdealCountsTheCreatureThatAttackedNotTheOneItCameBackAs(t *testing.T) {
	for name, oracle := range map[string]string{
		"Ordeal of Nylea":     "5fff2bf4-9e26-4815-9bf6-672ed7e55b96",
		"Ordeal of Thassa":    "38e7be61-944e-46f2-be76-fde8b0c19905",
		"Ordeal of Erebos":    "e12497ba-2c49-4609-befa-ebba828bedd6",
		"Ordeal of Heliod":    "a6861402-4819-4d85-8b60-677471f40d7d",
		"Ordeal of Purphoros": "652d282d-6dec-4043-a531-480f12ba471e",
	} {
		for _, tc := range []struct {
			name          string
			before, after int
			sacrificed    bool
		}{
			{"the new object has three", 0, 3, false},
			{"the old one had three", 3, 0, true},
		} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			elk := pushSubject(g, me.ID, "Elk", "Creature — Elk")
			aura := effectstest.B12Push(g, me.ID, name, "Enchantment — Aura", oracle, 0, 0)
			effectstest.AttachForTest(t, g, aura, bear)
			effectstest.SetCountersOn(g, bear, map[string]int{game.CounterPlusOne: tc.before})
			subjectAttacks(t, g, me, opp, bear)
			subjectTrigger(t, g, bear)
			effectstest.AttachForTest(t, g, aura, elk)
			effectstest.FlickerInResponse(t, g, bear)
			effectstest.SetCountersOn(g, bear, map[string]int{game.CounterPlusOne: tc.after})
			effectstest.PassPriorityAroundTable(t, g)
			if got := !g.Battlefield.Contains(aura); got != tc.sacrificed {
				t.Errorf("%s, %s: sacrificed %v, want %v", name, tc.name, got, tc.sacrificed)
			}
			if got := plusOnes(g, bear); got != tc.after {
				t.Errorf("%s, %s: %d counters on the new object, want %d", name, tc.name, got, tc.after)
			}
		}
	}
}

func TestATwoPartTriggerDoesNotGoOnWithAPermanentThatCameBack(t *testing.T) {
	type table struct {
		g       *game.Game
		me, opp *game.Player
	}
	for _, tc := range []struct {
		name string
		// setUp leaves the trigger waiting and returns its subject and a
		// second permanent measure may want.
		setUp func(t *testing.T, b table) (subject, other uuid.UUID)
		// flickered runs once the subject is back.
		flickered  func(t *testing.T, b table, subject, other uuid.UUID)
		measure    func(t *testing.T, b table, subject, other uuid.UUID) int
		here, back int
	}{
		{name: "Gatewatch Beacon",
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				beacon := effectstest.B12Push(b.g, b.me.ID, "Gatewatch Beacon", "Artifact", "2a31cd16-fb30-4bb0-b775-d5e8b9221dd4", 0, 0)
				effectstest.SetCountersOn(b.g, beacon, map[string]int{game.CounterLoyalty: 3})
				walker := enters(b.g, b.me.ID, game.Card{Name: "Walker", TypeLine: "Planeswalker — Test", StartingLoyalty: 3, Counters: map[string]int{game.CounterLoyalty: 3}})
				return walker, beacon
			},
			flickered: func(_ *testing.T, b table, walker, _ uuid.UUID) {
				effectstest.SetCountersOn(b.g, walker, map[string]int{game.CounterLoyalty: 3})
			},
			measure: func(_ *testing.T, b table, _, beacon uuid.UUID) int { return effectstest.LoyaltyOf(b.g, beacon) },
			here:    2, back: 3},
		{name: "Holy Frazzle-Cannon", // the new object is one of the "other" creatures
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				cannon := effectstest.B12Push(b.g, b.me.ID, "Holy Frazzle-Cannon", "Artifact — Equipment", effects.InvasionOfNewCapennaOracleID+"#1", 0, 0)
				bear := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				mate := pushSubject(b.g, b.me.ID, "Mate", "Creature — Bear")
				effectstest.AttachForTest(t, b.g, cannon, bear)
				subjectAttacks(t, b.g, b.me, b.opp, bear)
				return bear, mate
			},
			measure: func(_ *testing.T, b table, bear, mate uuid.UUID) int {
				return 10*plusOnes(b.g, mate) + plusOnes(b.g, bear)
			}, here: 11, back: 11},
		{name: "Spider-Man Noir", // surveils for the counters it had
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Spider-Man Noir", "Legendary Creature — Spider Human Hero", "2efd6494-c5e1-41de-bc6e-8490ff046cd1", 4, 4)
				bear := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				effectstest.SetCountersOn(b.g, bear, map[string]int{game.CounterPlusOne: 2})
				subjectAttacks(t, b.g, b.me, b.opp, bear)
				return bear, uuid.Nil
			},
			measure: func(_ *testing.T, b table, _, _ uuid.UUID) int {
				if pc := effectstest.PendingOfKind(b.g, game.PendingChoiceSurveil); pc != nil {
					return len(pc.ScryCards)
				}
				return 0
			}, here: 3, back: 2},
		{name: "Aradesh, the Founder", // draws for the power it had
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Aradesh, the Founder", "Legendary Creature — Human Soldier", "32620b26-10b9-47a7-bfa7-ca590ab5fa50", 1, 4)
				bear := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				effectstest.SetCounters(b.g, bear, map[string]int{game.CounterPlusOne: 2})
				elk := pushSubject(b.g, b.me.ID, "Elk", "Creature — Elk")
				b.g.WithWriteLock(func() {
					b.g.EmitEvent(game.Event{Kind: game.EventEnlist, Actor: b.me.ID, Source: bear, CardID: bear, Target: elk})
				})
				b.g.RunStateChecksForTest()
				return bear, uuid.Nil
			},
			measure: func(_ *testing.T, b table, _, _ uuid.UUID) int { return len(b.me.Hand.Cards) }, here: 1, back: 1},
		{name: `Miles "Tails" Prower`,
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, `Miles "Tails" Prower`, "Legendary Creature — Fox Artificer", "98dd8231-5679-404a-b976-0bbfa6a8493c", 3, 1)
				return enters(b.g, b.me.ID, game.Card{Name: "Airship", TypeLine: "Artifact — Vehicle", Keywords: []string{"flying"}, Power: 2, Toughness: 2}), uuid.Nil
			},
			measure: func(_ *testing.T, b table, _, _ uuid.UUID) int { return len(b.me.Hand.Cards) }, here: 1, back: 0},
		{name: "Hamza, Might of the Yathan", // a Spirit as big as the toughness it had
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Hamza, Might of the Yathan", "Legendary Creature — Elephant Warrior", "a06a5a46-612e-4cd2-8a21-3857ace4b1f9", 5, 6)
				bear := effectstest.B12Creature(b.g, b.me.ID, "Bear", "Creature — Bear", 2, 3)
				effectstest.SetCounters(b.g, bear, map[string]int{game.CounterPlusOne: 4})
				b.g.WithWriteLock(func() {
					b.g.EmitEvent(game.Event{Kind: game.EventTurnedFaceUp, Actor: b.me.ID, CardID: bear})
				})
				b.g.RunStateChecksForTest()
				return bear, uuid.Nil
			},
			measure: func(t *testing.T, b table, _, _ uuid.UUID) int {
				if pc := effectstest.PendingOfKind(b.g, game.PendingChoiceOptionPick); pc != nil {
					return -1 // it is there to take the counters
				}
				for _, c := range b.g.Battlefield.Cards {
					if c.IsToken() {
						return c.Power
					}
				}
				return 0
			}, here: -1, back: 7},
		{name: "Arna Kennerüd, Skycaptain", // copies nothing attached to the new object
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Arna Kennerüd, Skycaptain", "Legendary Creature — Human Knight", "436e7548-f8d5-43af-947d-b382da0d19b3", 4, 4)
				bear := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				blade := effectstest.B12Permanent(b.g, b.me.ID, "Blade", "Artifact — Equipment")
				effectstest.AttachForTest(t, b.g, blade, bear)
				subjectAttacks(t, b.g, b.me, b.opp, bear)
				return bear, blade
			},
			flickered: func(t *testing.T, b table, bear, blade uuid.UUID) {
				effectstest.AttachForTest(t, b.g, blade, bear)
			},
			measure: func(_ *testing.T, b table, _, _ uuid.UUID) int {
				n := 0
				for _, c := range b.g.Battlefield.Cards {
					n += oneIf(c.IsToken())
				}
				return n
			}, here: 1, back: 0},
		{name: "Strength-Testing Hammer", // the greatest power of the new object draws nothing
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				hammer := effectstest.B12Push(b.g, b.me.ID, "Strength-Testing Hammer", "Artifact — Equipment", "4548d471-e78a-473e-84d4-cd2af64c9d28", 0, 0)
				bear := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				effectstest.AttachForTest(t, b.g, hammer, bear)
				subjectAttacks(t, b.g, b.me, b.opp, bear)
				return bear, uuid.Nil
			},
			measure: func(_ *testing.T, b table, _, _ uuid.UUID) int { return len(b.me.Hand.Cards) }, here: 1, back: 0},
		{name: "Ureni's Lair", // the new object did not enter with that batch
			setUp: func(t *testing.T, b table) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Ureni's Lair", "Enchantment", "48123bd2-3007-4c94-b43c-a0c3abcccffa", 0, 0)
				return enters(b.g, b.me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}), uuid.Nil
			},
			measure: func(t *testing.T, b table, bear, _ uuid.UUID) int {
				return effectstest.EffectivePowerWithCounters(t, b.g, bear)
			},
			here: 5, back: 2},
	} {
		for _, cameBack := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.AdvanceToMain(t, g)
			b := table{g, me, opp}
			subject, other := tc.setUp(t, b)
			subjectTrigger(t, g, subject)
			me.Hand.Cards = nil
			want := tc.here
			if cameBack {
				effectstest.FlickerInResponse(t, g, subject)
				if tc.flickered != nil {
					tc.flickered(t, b, subject, other)
				}
				want = tc.back
			}
			for i := 0; i < 4; i++ {
				effectstest.PassPriorityAroundTable(t, g)
				if pc := effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt); pc != nil {
					effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
				}
			}
			if got := tc.measure(t, b, subject, other); got != want {
				t.Errorf("%s, came back %v: got %d, want %d", tc.name, cameBack, got, want)
			}
		}
	}
}
