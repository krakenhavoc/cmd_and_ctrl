package game

import (
	"testing"

	"github.com/google/uuid"
)

// auto_answer_cant_pay_test.go — #6804, the owner's decision of
// 2026-12-22: a pay-unless its chooser can't pay is declined for them and
// logged, and one they might pay is still asked.

// cantPayTable is a game whose seat 0 can make no mana: it has
// an empty board, hand, graveyard and pool.
func cantPayTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case "zz-signet":
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}
		case "zz-outlet":
			return []ManaAbilityShape{{SacrificeOther: &TargetSpec{Label: "a creature"}, Produced: "{C}", Label: "Sacrifice a creature: Add {C}"}}
		case "zz-gold":
			return []ManaAbilityShape{{SacrificeCost: true, Produced: "{C}", Label: "Sacrifice this: Add {C}"}}
		case "zz-spirit-guide":
			return []ManaAbilityShape{{Zones: []ZoneKind{ZoneHand}, ExileSelf: true, Produced: "{R}", Label: "Exile this from your hand: Add {R}"}}
		case "zz-any-player":
			return []ManaAbilityShape{{TapCost: true, AnyPlayer: true, Produced: "{C}", Label: "Any player may activate"}}
		case "zz-gated":
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}",
				Condition: func(*Game, uuid.UUID, uuid.UUID) bool { return false }}}
		}
		return nil
	})
	g := newActiveGame(t)
	p := g.Seats[0]
	p.ManaPool = nil
	p.Hand.Cards = nil
	p.Graveyard.Cards = nil
	return g, p
}

func queueCantPayTax(t *testing.T, g *Game, payer uuid.UUID, cost string) *PendingChoice {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.QueuePayUnlessForEffect(payer, uuid.Nil, cost, "Test Study — pay "+cost+"?"); err != nil {
			t.Fatal(err)
		}
	})
	return lastChoice(g)
}

func tapForTest(g *Game, id uuid.UUID) {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			g.Battlefield.Cards[i].Tapped = true
		}
	}
}

// The done-when: an unpayable tax is answered without a click and logged,
// and runs the decline branch. It has no standing answer and needs none.
func TestAnUnpayablePayUnlessIsDeclinedAndLogged(t *testing.T) {
	g, payer := cantPayTable(t)
	drawer := g.Seats[1]
	tapForTest(g, pushBattlefieldForTest(g, payer.ID, "Island", "Basic Land — Island", ""))
	var drew bool
	tax := queueTestTax(t, g, payer.ID, drawer.ID, &drew)
	id, chooser, ok := g.NextAutoAnswer()
	if !ok || id != tax.ID || chooser != payer.ID {
		t.Fatalf("NextAutoAnswer = %v %v %v, want the tax its payer can't pay", id, chooser, ok)
	}
	seq, err := g.AutoAnswer(id)
	if err != nil {
		t.Fatal(err)
	}
	if choiceByID(g, tax.ID) != nil {
		t.Fatal("the tax is still open")
	}
	if draw := lastChoice(g); draw == nil || draw.Kind != PendingChoiceConfirm || draw.Chooser != drawer.ID {
		t.Fatalf("the decline branch did not run: %+v", draw)
	}
	var ev *Event
	for i := range g.Events {
		if g.Events[i].Seq == seq {
			ev = &g.Events[i]
		}
	}
	if ev == nil || ev.Kind != EventAutoAnswer || ev.Actor != payer.ID || ev.Call != AutoAnswerCallCantPay ||
		ev.Label != "{1}" || ev.AnswerKey != "" {
		t.Errorf("event = %+v, want the payer's cant_pay for {1} with no key", ev)
	}
}

func TestAnUnpayablePayUnlessCountsWhatThePlayerCouldMake(t *testing.T) {
	forest := func(g *Game, p *Player) { pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "") }
	card := func(name, oracle string) Card {
		return Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: "Creature — Ape Spirit"}
	}
	for _, tc := range []struct {
		name    string
		cost    string
		setup   func(g *Game, p *Player)
		decline bool
	}{
		{"nothing at all", "{1}", func(*Game, *Player) {}, true},
		{"two lands against {4}", "{4}", func(g *Game, p *Player) { forest(g, p); forest(g, p) }, true},
		{"a land and a floating mana against {3}", "{3}", func(g *Game, p *Player) {
			forest(g, p)
			p.ManaPool.AddMana(ManaToken{Color: "G"})
		}, true},
		{"a tapped Signet", "{1}", func(g *Game, p *Player) {
			tapForTest(g, pushBattlefieldForTest(g, p.ID, "Signet", "Artifact", "zz-signet"))
		}, true},
		{"another player's lands", "{1}", func(g *Game, _ *Player) { forest(g, g.Seats[1]) }, true},

		{"one untapped land", "{1}", forest, false},
		{"a land and a floating mana against {2}", "{2}", func(g *Game, p *Player) {
			forest(g, p)
			p.ManaPool.AddMana(ManaToken{Color: "G"})
		}, false},
		{"two of the same mana floating, held as one run", "{2}", func(_ *Game, p *Player) {
			p.ManaPool.AddMana(ManaToken{Color: "C"})
			p.ManaPool.AddMana(ManaToken{Color: "C"})
		}, false},
		{"enough mana of the wrong colour", "{U}", forest, false},
		{"restricted mana floating", "{1}", func(_ *Game, p *Player) {
			p.ManaPool.AddMana(ManaToken{Color: "C", Restrictions: []string{ManaRestrictCast}})
		}, false},
		{"an untapped Signet", "{1}", func(g *Game, p *Player) {
			pushBattlefieldForTest(g, p.ID, "Signet", "Artifact", "zz-signet")
		}, false},
		{"a sacrifice outlet", "{1}", func(g *Game, p *Player) {
			pushBattlefieldForTest(g, p.ID, "Ashnod-like", "Artifact", "zz-outlet")
		}, false},
		{"a tapped permanent that is sacrificed for mana", "{1}", func(g *Game, p *Player) {
			tapForTest(g, pushBattlefieldForTest(g, p.ID, "Gold", "Token Artifact — Gold", "zz-gold"))
		}, false},
		{"a source whose condition isn't met", "{1}", func(g *Game, p *Player) {
			pushBattlefieldForTest(g, p.ID, "Gated", "Land", "zz-gated")
		}, false},
		{"a Spirit Guide in hand", "{1}", func(_ *Game, p *Player) {
			p.Hand.PushTop(card("Spirit Guide", "zz-spirit-guide"))
		}, false},
		{"another player's any-player ability", "{1}", func(g *Game, _ *Player) {
			pushBattlefieldForTest(g, g.Seats[1].ID, "Shared", "Artifact", "zz-any-player")
		}, false},
		{"a Phyrexian symbol", "{W/P}", func(*Game, *Player) {}, false},
		{"an X cost", "{X}", func(*Game, *Player) {}, false},
		{"another answer owed", "{1}", func(g *Game, p *Player) {
			g.PendingChoices = append(g.PendingChoices, &PendingChoice{ID: uuid.New(), Kind: PendingChoiceMana, Chooser: p.ID})
		}, false},
		{"a bot", "{1}", func(_ *Game, p *Player) { p.IsBot = true }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p := cantPayTable(t)
			tc.setup(g, p)
			tax := queueCantPayTax(t, g, p.ID, tc.cost)
			id, _, ok := g.NextAutoAnswer()
			if got := ok && id == tax.ID; got != tc.decline {
				t.Fatalf("declined = %v, want %v", got, tc.decline)
			}
			if tc.decline {
				// The proof must never be stronger than the payment.
				if g.canPayCostLocked(p, payUnlessFrameOf(tax).cost, uuid.Nil) {
					t.Error("declined a cost the payment covers")
				}
			}
			if tax.AskedByHand != "" {
				t.Errorf("AskedByHand = %q, want the prompt unmarked", tax.AskedByHand)
			}
		})
	}
}

// A standing answer: Never declines as it did, with its key and its
// notice; Always has nothing to pay with and nothing to ask.
func TestAnUnpayablePayUnlessBesideAStandingAnswer(t *testing.T) {
	for _, tc := range []struct {
		rule AutoAnswer
		call string
	}{{AutoAnswerNever, AutoAnswerCallDontPay}, {AutoAnswerAlways, AutoAnswerCallCantPay}} {
		g, payer := cantPayTable(t)
		var drew bool
		tax := queueTestTax(t, g, payer.ID, g.Seats[1].ID, &drew)
		if err := g.SetAutoAnswers(payer.ID, map[string]AutoAnswer{tax.AutoAnswerKey: tc.rule}); err != nil {
			t.Fatal(err)
		}
		id, _, ok := g.NextAutoAnswer()
		if !ok {
			t.Fatalf("%s: not answered", tc.rule)
		}
		if _, err := g.AutoAnswer(id); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, ev := range g.Events {
			found = found || ev.Kind == EventAutoAnswer && ev.Call == tc.call
		}
		if !found {
			t.Errorf("%s: no %q answer logged", tc.rule, tc.call)
		}
	}
}

// An undone decline is asked by hand, though the prompt has no key.
func TestAnUndoneCantPayIsAskedByHand(t *testing.T) {
	g, p := cantPayTable(t)
	tax := queueCantPayTax(t, g, p.ID, "{1}")
	g.MarkAskedByHand(tax.ID, AskedByHandUndone)
	if _, _, ok := g.NextAutoAnswer(); ok {
		t.Error("a prompt asked by hand was declined")
	}
}

// #7486: "pay {E}{E}?" asked of a player with one {E} has one answer. It
// is declined for them and logged as can't pay, its decline branch runs,
// and a player with the energy is still asked.
func TestAnUnpayableEnergyPaymentIsDeclinedAndLogged(t *testing.T) {
	for _, tc := range []struct {
		name    string
		energy  int
		mayPay  bool
		decline bool
	}{
		{"none, you may pay", 0, true, true},
		{"one short, you may pay", 1, true, true},
		{"none, unless you pay", 0, false, true},
		{"enough, you may pay", 2, true, false},
		{"enough, unless you pay", 3, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, payer := cantPayTable(t)
			setEnergyForTest(t, g, payer, tc.energy)
			paid, declined := 0, 0
			id := queueEnergyPayment(t, g, EnergyPayment{
				Chooser: payer.ID, Source: uuid.New(), N: 2, Question: "Test Shifter — pay {E}{E}?", MayPay: tc.mayPay,
				Then: testPayUnlessHook, Carry: payUnlessHookCarry(
					func(*Game) error { paid++; return nil },
					func(*Game) error { declined++; return nil }),
			})
			got, chooser, ok := g.NextAutoAnswer()
			if !tc.decline {
				if ok {
					t.Fatalf("a payment the player can make was answered for them (%v)", got)
				}
				return
			}
			if !ok || got != id || chooser != payer.ID {
				t.Fatalf("NextAutoAnswer = %v %v %v, want the energy payment", got, chooser, ok)
			}
			seq, err := g.AutoAnswer(got)
			if err != nil {
				t.Fatal(err)
			}
			if choiceByID(g, id) != nil {
				t.Fatal("the payment is still open")
			}
			if paid != 0 {
				t.Errorf("the pay branch ran %d times", paid)
			}
			if declined != 1 {
				t.Errorf("the decline branch ran %d times, want 1", declined)
			}
			var ev *Event
			for i := range g.Events {
				if g.Events[i].Seq == seq {
					ev = &g.Events[i]
				}
			}
			if ev == nil || ev.Call != AutoAnswerCallCantPay || ev.Label != "{E}{E}" || ev.AnswerKey != "" {
				t.Errorf("event = %+v, want cant_pay for {E}{E} with no key", ev)
			}
		})
	}
}

// A bot is not answered for: it sees the decline alone, as before.
func TestAnUnpayableEnergyPaymentOfABotIsLeftToIt(t *testing.T) {
	g, payer := cantPayTable(t)
	payer.IsBot = true
	queueEnergyPayment(t, g, EnergyPayment{Chooser: payer.ID, Source: uuid.New(), N: 1, Question: "pay {E}?", MayPay: true,
		Then: testPayUnlessHook, Carry: payUnlessHookCarry(func(*Game) error { return nil }, func(*Game) error { return nil })})
	if _, _, ok := g.NextAutoAnswer(); ok {
		t.Error("a bot's energy payment was answered for it")
	}
}
