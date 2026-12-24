package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_removal_test.go is #6596's Config.HoldInstantRemoval: instant
// removal kept for an opponent's turn unless it opens this turn's attack.

func noHoldRemoval() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	return heuristic.NewWithConfig(c)
}

// holdTable is a three-seat table: the bot (seat 0) holds a Mortify-like
// instant, seat 1 has an Ogre. at sets the turn; opts change the view.
func holdTable(t *testing.T, active int, step string, opts ...func(*protocol.GameView)) (in aiseat.Input, castLabel string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(3, 0, 100)...)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	const label = "Mortify the Ogre"
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(ogre.InstanceID))), label
}

func TestInstantRemovalWaitsForAnOpponentsTurn(t *testing.T) {
	attacking := func(v *protocol.GameView) {
		for i := range v.Battlefield.Cards {
			if v.Battlefield.Cards[i].Name == "Ogre" {
				v.Battlefield.Cards[i].AttackingTarget = seatID(0).String()
				v.Battlefield.Cards[i].AttackingTargetKind = "player"
			}
		}
	}
	attackingOther := func(v *protocol.GameView) {
		for i := range v.Battlefield.Cards {
			if v.Battlefield.Cards[i].Name == "Ogre" {
				v.Battlefield.Cards[i].AttackingTarget = seatID(2).String()
				v.Battlefield.Cards[i].AttackingTargetKind = "player"
			}
		}
	}
	theirSpell := withStack(spell(cardID(30), 1, "Divination", "{2}{U}"))
	mySpell := withStack(spell(cardID(30), 0, "Divination", "{2}{U}"))
	for _, tc := range []struct {
		name   string
		active int
		step   string
		opts   []func(*protocol.GameView)
		hold   bool
	}{
		{"own first main phase, nothing to attack with", 0, "precombat_main", nil, true},
		{"own second main phase", 0, "postcombat_main", nil, true},
		{"own end step", 0, "end", nil, true},
		{"own main phase, only its own spell on the stack", 0, "precombat_main", []func(*protocol.GameView){mySpell}, true},
		{"an opponent's main phase", 1, "precombat_main", nil, true},
		{"an opponent's end step, another turn before mine", 1, "end", nil, true},
		{"the Ogre attacks another seat", 1, "declare_attackers", []func(*protocol.GameView){attackingOther}, true},
		{"the end step before my turn", 2, "end", nil, false},
		{"the Ogre attacks me", 1, "declare_attackers", []func(*protocol.GameView){attacking}, false},
		{"an opponent's spell on the stack that does not target the Ogre", 1, "precombat_main", []func(*protocol.GameView){theirSpell}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := holdTable(t, tc.active, tc.step, tc.opts...)
			if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != label {
				t.Fatalf("with the hold off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
					t.Errorf("chose %q (%q), want a pass that holds the removal", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
}

// The one reason to cast removal in the bot's own main phase: the Ogre is
// the only blocker between the bot's 6/6 and a kill at 5 life.
func TestInstantRemovalThatOpensTheAttackIsCastNow(t *testing.T) {
	giant := creature(cardID(5), 0, "Giant", 6, 6)
	in, label := holdTable(t, 0, "precombat_main", func(v *protocol.GameView) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, giant)
		v.Seats[1].Life = 5
	})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q, want %q: the removal opens a lethal attack", got, label)
	}
}

// A burn spell at a face, and removal of the bot's choice at a noncreature
// permanent, are not held.
func TestRemovalAtAPlayerIsNotHeld(t *testing.T) {
	mine := cardID(20)
	bolt := spell(mine, 0, "Lightning Bolt", "{R}")
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(bolt)), newSeat(1, func(s *protocol.PlayerView) { s.Life = 3 })},
		withBattlefield(manaLands(1, 0, 100)...),
		withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Bolt the face", playerTarget(1)))
	on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, noHoldRemoval(), in))
	if on != off {
		t.Errorf("a burn spell at a player: chose %q with the hold, %q without", on, off)
	}
}

func TestBaselineDoesNotHoldRemoval(t *testing.T) {
	if heuristic.BaselineConfig().HoldInstantRemoval {
		t.Error("BaselineConfig holds instant removal; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().HoldInstantRemoval {
		t.Error("DefaultConfig does not hold instant removal (#6596)")
	}
}

// pokeTable is holdTable with an attacker of the given size at the bot:
// two more opponents' turns come before the bot's.
func pokeTable(t *testing.T, power int, opts ...func(*protocol.GameView)) (aiseat.Input, string) {
	t.Helper()
	attack := func(v *protocol.GameView) {
		for i := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[i]; c.Name == "Ogre" {
				c.Power, c.Toughness = power, power
				c.AttackingTarget, c.AttackingTargetKind = seatID(0).String(), "player"
				// A price well over any bar: the hold is not about it.
				c.Abilities = []string{"vigilance", "trample", "flying"}
			}
		}
	}
	return holdTable(t, 1, "declare_attackers", append([]func(*protocol.GameView){attack}, opts...)...)
}

// #6700 (Config.HoldRemovalThroughPokes): a hit too small to matter does
// not spend the removal. A bigger hit does, as does a small one that does
// more than its damage or comes at a low life total.
func TestAPokeDoesNotSpendHeldRemoval(t *testing.T) {
	ogre := func(f func(*protocol.GameView, *protocol.CardView)) []func(*protocol.GameView) {
		return []func(*protocol.GameView){func(v *protocol.GameView) {
			for i := range v.Battlefield.Cards {
				if v.Battlefield.Cards[i].Name == "Ogre" {
					f(v, &v.Battlefield.Cards[i])
					return
				}
			}
		}}
	}
	keyword := func(k string) []func(*protocol.GameView) {
		return ogre(func(_ *protocol.GameView, c *protocol.CardView) { c.Abilities = append(c.Abilities, k) })
	}
	for _, tc := range []struct {
		name  string
		power int
		opts  []func(*protocol.GameView)
		hold  bool
	}{
		{"1 damage at 40", 1, nil, true},
		{"2 damage at 40", 2, nil, true},
		{"3 damage at 40", 3, nil, false},
		{"1 damage at 6", 1, []func(*protocol.GameView){func(v *protocol.GameView) { v.Seats[0].Life = 6 }}, false},
		{"infect", 1, keyword("infect"), false},
		{"toxic", 1, keyword("toxic 1"), false},
		{"double strike", 2, keyword("double strike"), false},
		{"a row that fires on the hit", 1, ogre(func(_ *protocol.GameView, c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", Draws: 1}}}
		}), false},
		{"an Equipment on it", 1, ogre(func(v *protocol.GameView, c *protocol.CardView) {
			eq := artifact(cardID(40), 1, "Blade")
			eq.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: c.InstanceID}
			v.Battlefield.Cards = append(v.Battlefield.Cards, eq)
		}), false},
		{"at the bot's planeswalker", 1, ogre(func(v *protocol.GameView, c *protocol.CardView) {
			c.AttackingTarget, c.AttackingTargetKind = cardID(41), "planeswalker"
			pw := artifact(cardID(41), 0, "Walker")
			pw.TypeLine, pw.Counters = "Planeswalker", map[string]int{"loyalty": 3}
			v.Battlefield.Cards = append(v.Battlefield.Cards, pw)
		}), false},
		{"targeted by an item on the stack", 1, []func(*protocol.GameView){func(v *protocol.GameView) {
			v.StackItems = append(v.StackItems, protocol.StackItemView{ID: cardID(42), Controller: seatID(1).String(),
				Kind: "spell", Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(1)}}})
		}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := pokeTable(t, tc.power, tc.opts...)
			off := withConfig(func(c *heuristic.Config) { c.HoldRemovalThroughPokes = false })
			if got := chose(t, in, decide(t, off, in)); got != label {
				t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			want := label
			if tc.hold {
				want = "Pass priority"
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != want {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, want)
			}
		})
	}
	if heuristic.BaselineConfig().HoldRemovalThroughPokes {
		t.Fatal("baseline must answer any attack as before")
	}
}

// The end step before the bot's turn still spends it: the hold is about
// when, not whether.
func TestAPokersRemovalGoesInTheEndStepBeforeMyTurn(t *testing.T) {
	in, label := pokeTable(t, 1, func(v *protocol.GameView) {
		withTurn(9, 2, "end")(v)
		v.Turn.PriorityHolder = 0
		for i := range v.Battlefield.Cards {
			v.Battlefield.Cards[i].AttackingTarget = ""
		}
	})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q, want %q", got, label)
	}
}

// A damage spell is not held through a poke: what it kills is what it is
// for (keep_answers.go's reason).
func TestADamageSpellAnswersAPoke(t *testing.T) {
	in, _ := pokeTable(t, 1)
	b := myBolt(cardID(20))
	in.View.Seats[0].Hand.Cards = []protocol.CardView{b}
	in.Moves[1].Label = "Bolt the Ogre"
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Bolt the Ogre" {
		t.Errorf("chose %q (%q), want the Bolt", got, d.Reason)
	}
}

// With a much better held pick on offer the card goes there now, poke or
// not (held_pick.go).
func TestAPokesRemovalStillGoesAtTheBetterPick(t *testing.T) {
	dragon := creature(cardID(2), 2, "Dragon", 9, 9, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	in, _ := pokeTable(t, 1, func(v *protocol.GameView) { v.Battlefield.Cards = append(v.Battlefield.Cards, dragon) })
	in.Moves = append(in.Moves, castMove(t, 0, cardID(20), "Mortify the Dragon", cardTarget(dragon.InstanceID)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Mortify the Dragon" {
		t.Errorf("chose %q (%q), want the Dragon", got, d.Reason)
	}
}
