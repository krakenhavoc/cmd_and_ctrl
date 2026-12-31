package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_stays_put_8572_test.go — a "when this dies" row and
// a finality counter are set aside only for a batch that can't take their
// permanent off the battlefield, which a step can do without naming it: a
// static that counts what the step removes, steals or creates, or a player
// who leaves with an Aura. It runs on #8742's table: two attackers' combat
// damage triggers, Soulknife Spy's draw as the quiet one.

type t8572Board = func(g *game.Game, me, opp *game.Player)

// t8572Push puts a permanent onto the battlefield and lets edit change it.
func t8572Push(g *game.Game, p *game.Player, name, line string, edit func(c *game.Card)) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, p.ID, name, line, effectstest.OracleByName(name), false)
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == id && edit != nil {
			edit(c)
		}
	}
	return id
}

func t8572Marked(c *game.Card) { c.Counters = map[string]int{game.CounterFinality: 1} }

const t8572Wurm = "Artifact Creature — Phyrexian Wurm"

func t8572Boards(bs ...t8572Board) t8572Board {
	return func(g *game.Game, me, opp *game.Player) {
		for _, b := range bs {
			b(g, me, opp)
		}
	}
}

// t8572Theirs is a permanent of the damaged player's.
func t8572Theirs(name, line string, edit func(c *game.Card)) t8572Board {
	return func(g *game.Game, _, opp *game.Player) { t8572Push(g, opp, name, line, edit) }
}

func TestABatchThatLeavesThePermanentAloneDoesNotAsk8572(t *testing.T) {
	parallelUnlessRace(t)
	bear := t8572Theirs("A Bear", "Creature — Bear", nil)
	relic := t8572Theirs("A Relic", "Artifact", nil)
	for _, c := range []struct {
		name, row string
		board     t8572Board
	}{
		{"a dies row while another creature is destroyed", "Throat Slitter", t8572Boards(bear, t8572Theirs("Wurmcoil Engine", t8572Wurm, nil))},
		{"a finality counter while another creature is destroyed", "Throat Slitter", t8572Boards(bear, t8572Theirs("Marked", "Creature — Bear", t8572Marked))},
		{"a finality counter while artifacts change sides", "Hellkite Tyrant", t8572Boards(relic, t8572Theirs("Marked", "Creature — Bear", t8572Marked))},
		{"a finality counter while a token enters", "Precinct Captain", t8572Theirs("Marked", "Creature — Bear", t8572Marked)},
		{"a marked legend, and no other of its name", "Throat Slitter", t8572Boards(bear, t8572Theirs("Marked", "Legendary Creature — Bear", t8572Marked))},
	} {
		t.Run(c.name, func(t *testing.T) {
			tb := t8742Table{attackers: []string{c.row, "Soulknife Spy"}, setup: c.board}
			g, _ := tb.start(t, game.TriggerOrderWhenItMatters)
			if ch := t8742Settle(t, g, false); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			got := t8742State(g, false)
			if !strings.Contains(got, "Wurmcoil Engine") && !strings.Contains(got, "Marked") {
				t.Fatalf("the watched permanent left:\n%s", got)
			}
			for _, reverse := range []bool{false, true} {
				h, _ := tb.start(t, game.TriggerOrderAlways)
				if t8742Settle(t, h, reverse) == nil {
					t.Fatal("a player who always orders wasn't asked")
				}
				if other := t8742State(h, false); other != got {
					t.Errorf("reversed %v gives another state:\n%s\nwant\n%s", reverse, other, got)
				}
			}
		})
	}
}

func TestABatchThatCanKillThePermanentUnnamedStillAsks8572(t *testing.T) {
	parallelUnlessRace(t)
	bear := t8572Theirs("A Bear", "Creature — Bear", nil)
	relic := t8572Theirs("A Relic", "Artifact", nil)
	hurt := func(c *game.Card) { c.DamageMarked = 1 }
	aura := func(owner int, host string, edit func(*game.Card)) t8572Board {
		return func(g *game.Game, me, opp *game.Player) {
			p := opp
			for _, s := range g.Seats {
				if owner == 3 && s != me && s != opp {
					p = s
				}
			}
			t8572Push(g, p, "Holy Strength", "Enchantment — Aura", func(c *game.Card) {
				for _, h := range g.Battlefield.Cards {
					if h.Name == host {
						c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: h.InstanceID}
					}
				}
				if edit != nil {
					edit(c)
				}
			})
			if owner == 3 {
				p.Life = 2
			}
		}
	}
	for _, c := range []struct {
		name, row string
		board     t8572Board
		dies      bool // the permanent leaves in this game
	}{
		{"an anthem is destroyed", "Throat Slitter", t8572Boards(
			t8572Theirs("Benalish Marshal", "Creature — Human Knight", nil), t8572Theirs("Wurmcoil Engine", t8572Wurm, hurt)), true},
		{"what a static counts is destroyed, for a dies row", "Scion of Calamity", t8572Boards(
			relic, t8572Theirs("Master of Etherium", "Artifact Creature — Vedalken Wizard", nil), t8572Theirs("Wurmcoil Engine", t8572Wurm, hurt)), false},
		{"what a static counts is destroyed, for a finality counter", "Throat Slitter", t8572Boards(
			bear, t8572Theirs("Crusader of Odric", "Creature — Human Soldier", func(c *game.Card) { t8572Marked(c); c.DamageMarked = 1 })), true},
		{"what a static counts is stolen", "Hellkite Tyrant", t8572Boards(
			relic, t8572Theirs("Broodstar", "Creature — Beast", t8572Marked)), true},
		{"a token enters under a static that lowers toughness", "Precinct Captain", t8572Boards(
			t8572Theirs("Night of Souls' Betrayal", "Legendary Enchantment", nil),
			t8572Theirs("Marked", "Creature — Bear", func(c *game.Card) { t8572Marked(c); c.Toughness = 2 })), false},
		{"a player who can lose owns the Aura that keeps it alive", "Hydra Omnivore", t8572Boards(
			t8572Theirs("Marked", "Creature — Bear", func(c *game.Card) { t8572Marked(c); c.DamageMarked = 1 }), aura(3, "Marked", nil)), true},
		{"a marked Aura on another creature", "Throat Slitter", t8572Boards(
			bear, t8572Theirs("Host", "Creature — Bear", nil), aura(1, "Host", t8572Marked)), false},
		{"a marked legend whose namesake another player controls", "Throat Slitter", func(g *game.Game, me, opp *game.Player) {
			bear(g, me, opp)
			t8572Push(g, opp, "Marked", "Legendary Creature — Bear", t8572Marked)
			t8572Push(g, me, "Marked", "Legendary Creature — Bear", nil)
		}, false},
		{"a marked legend while a token enters", "Precinct Captain", t8572Theirs("Marked", "Legendary Creature — Bear", t8572Marked), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The Omnivore's own damage moves no card, so the Slitter does.
			attackers := []string{c.row, "Soulknife Spy"}
			board := c.board
			if c.row == "Hydra Omnivore" {
				attackers = append(attackers, "Throat Slitter")
				board = t8572Boards(bear, board)
			}
			for _, n := range []string{"Benalish Marshal", "Master of Etherium", "Crusader of Odric", "Broodstar", "Holy Strength", "Night of Souls' Betrayal"} {
				if effectstest.OracleByName(n) == "" {
					t.Fatalf("no catalog row for %s", n)
				}
			}
			tb := t8742Table{attackers: attackers, setup: board}
			g, _ := tb.start(t, game.TriggerOrderWhenItMatters)
			ch := t8742Settle(t, g, false)
			if ch == nil {
				t.Error("the permanent can leave, and nothing was asked")
			} else {
				t.Log(ch.TriggerOrderWhy)
			}
			left := true
			for _, b := range g.Battlefield.Cards {
				if b.Counters[game.CounterFinality] > 0 || b.Name == "Wurmcoil Engine" {
					left = false
				}
			}
			if left != c.dies {
				t.Errorf("the permanent left: %v, want %v\n%s", left, c.dies, t8742State(g, false))
			}
		})
	}
}
