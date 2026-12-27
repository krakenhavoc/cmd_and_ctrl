package game

import (
	"testing"

	"github.com/google/uuid"
)

// auto_answer_cant_pay_life_test.go — #9049: a payment of life its chooser
// can't pay, alone or beside mana, is declined for them through #6804's
// machinery, and one a mana ability might make payable is still asked.

func TestAnUnpayableLifePaymentIsDeclinedOnlyOnAProof(t *testing.T) {
	self := func(ab ManaAbilityShape) func(*testing.T, *Game, *Player, *PendingChoice) {
		return func(t *testing.T, g *Game, p *Player, _ *PendingChoice) {
			withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
				if oracleID == "zz-life-row" {
					return []ManaAbilityShape{ab}
				}
				return nil
			})
			pushBattlefieldForTest(g, p.ID, "Source", "Artifact", "zz-life-row")
		}
	}
	nothing := func(*testing.T, *Game, *Player, *PendingChoice) {}
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	for _, tc := range []struct {
		name    string
		life    int
		cost    string // the mana beside 3 life; "" is a payment of life alone
		setup   func(*testing.T, *Game, *Player, *PendingChoice)
		decline bool
	}{
		{"one life short", 2, "", nothing, true},
		{"exactly enough", 3, "", nothing, false},
		{"life short beside mana that is floating", 2, "{B}", func(_ *testing.T, _ *Game, p *Player, _ *PendingChoice) {
			p.ManaPool.AddMana(ManaToken{Color: "B"})
		}, true},
		{"enough life, no mana", 3, "{B}", nothing, true},
		{"enough of both", 3, "{B}", func(_ *testing.T, _ *Game, p *Player, _ *PendingChoice) {
			p.ManaPool.AddMana(ManaToken{Color: "B"})
		}, false},

		{"an untapped source that only makes mana", 2, "", self(ManaAbilityShape{TapCost: true, Produced: "{C}"}), true},
		{"a Signet", 2, "", self(ManaAbilityShape{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}"}), true},
		{"a source that costs life", 2, "", self(ManaAbilityShape{TapCost: true, LifeCost: 1, Produced: "{C}"}), true},
		{"a source that gains life", 2, "", self(ManaAbilityShape{TapCost: true, Produced: "{C}", Rider: rider, RiderSelfLifeGain: 1}), false},
		{"a source with a rider nothing can read", 2, "", self(ManaAbilityShape{TapCost: true, Produced: "{C}", Rider: rider}), false},
		{"a painland", 2, "", self(ManaAbilityShape{TapCost: true, Produced: "{C}", Rider: rider, RiderSelfDamage: 1}), false},
		{"a sacrifice outlet", 2, "", self(ManaAbilityShape{SacrificeOther: &TargetSpec{Label: "a creature"}, Produced: "{C}"}), false},
		{"a tapped source that gains life", 2, "", func(t *testing.T, g *Game, p *Player, c *PendingChoice) {
			self(ManaAbilityShape{TapCost: true, Produced: "{C}", Rider: rider, RiderSelfLifeGain: 1})(t, g, p, c)
			tapForTest(g, g.Battlefield.Cards[len(g.Battlefield.Cards)-1].InstanceID)
		}, true},
		{"another player's source that gains life", 2, "", func(t *testing.T, g *Game, _ *Player, c *PendingChoice) {
			self(ManaAbilityShape{TapCost: true, Produced: "{C}", Rider: rider, RiderSelfLifeGain: 1})(t, g, g.Seats[1], c)
		}, true},

		{"a bot", 2, "", func(_ *testing.T, _ *Game, p *Player, _ *PendingChoice) { p.IsBot = true }, false},
		{"another prompt open that may gain life", 2, "", func(_ *testing.T, g *Game, p *Player, _ *PendingChoice) {
			g.PendingChoices = append(g.PendingChoices, &PendingChoice{ID: uuid.New(), Kind: PendingChoiceConfirm, Chooser: p.ID})
		}, false},
		{"undone once", 2, "", func(_ *testing.T, g *Game, _ *Player, c *PendingChoice) {
			g.MarkAskedByHand(c.ID, AskedByHandUndone)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p := cantPayTable(t)
			p.Life = tc.life
			var c *PendingChoice
			label := "3 life"
			if tc.cost == "" {
				c = queueCU6189(t, g, p.ID, uuid.Nil, &PayAction{Kind: PayActionLife, Count: 3, Words: "3 life"}, "3 life", 0)
			} else {
				c = queueCU6189(t, g, p.ID, uuid.Nil, nil, tc.cost, 3)
				label = tc.cost + " and 3 life"
			}
			tc.setup(t, g, p, c)
			id, _, ok := g.NextAutoAnswer()
			if ok = ok && id == c.ID; ok != tc.decline {
				t.Fatalf("declined automatically = %v, want %v", ok, tc.decline)
			}
			if !tc.decline {
				return
			}
			seq, err := g.AutoAnswer(id)
			if err != nil {
				t.Fatal(err)
			}
			if cu6189Outcome.paid != 0 || cu6189Outcome.declined != 1 || p.Life != tc.life {
				t.Errorf("outcome %+v at %d life, want the decline branch once and nothing paid", cu6189Outcome, p.Life)
			}
			for _, ev := range g.Events {
				if ev.Seq == seq && (ev.Call != AutoAnswerCallCantPay || ev.Label != label || ev.AnswerKey != "") {
					t.Errorf("event = %+v, want cant_pay for %q with no key", ev, label)
				}
			}
		})
	}
}
