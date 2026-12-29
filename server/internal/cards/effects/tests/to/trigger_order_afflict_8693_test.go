package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_afflict_8693_test.go — #8693's afflict row: "Whenever this
// creature becomes blocked, defending player loses N life" (CR 702.130a,
// Frontline Devastator; Vedalken Ghoul's printed twin) declares
// FootprintBlockedDefenderLosesLife, so beside another described block
// trigger it no longer asks "can't yet compare".

// t8693Defender is seat 1, whose Bears block in t8683Blocked.
func t8693Defender(g *game.Game) *game.Player {
	return g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// Two afflicts, and an afflict beside a described pump of a blocked
// attacker: neither order changes anything.
func TestAfflictBesideDescribedBlockTriggersDoesNotAsk(t *testing.T) {
	for _, tc := range []struct {
		pair [2]string
		loss int
	}{
		{[2]string{"Frontline Devastator", "Vedalken Ghoul"}, 6},
		{[2]string{"Kitsune Blademaster", "Frontline Devastator"}, 2},
		{[2]string{"Vedalken Ghoul", "Numai Outcast"}, 4},
	} {
		t.Run(tc.pair[0]+"+"+tc.pair[1], func(t *testing.T) {
			g, _ := t8683Blocked(t, tc.pair[0], tc.pair[1])
			def := t8693Defender(g)
			life := def.Life
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("the block asked: %q", ch.TriggerOrderWhy)
			}
			if def.Life != life-tc.loss {
				t.Errorf("defending player at %d, want %d", def.Life, life-tc.loss)
			}
		})
	}
}

// The step reads only a becomes-blocked event's defending player, who
// loses the life: on any other event, or with no defender, it is refused.
func TestAfflictStepReadsOnlyABecomesBlockedEvent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, def := g.Seats[0], g.Seats[1]
	src := effectstest.PushCatalogPermanent(g, me.ID, "Frontline Devastator", "Creature", effectstest.OracleByName("Frontline Devastator"), false)
	card := effectstest.CardByID(g, src)
	step := game.FootprintStep{Kind: game.FootprintBlockedDefenderLosesLife, N: 2}
	for _, c := range []struct {
		name string
		ev   game.Event
		want bool
	}{
		{"becomes blocked", game.Event{Kind: game.EventBecomesBlocked, Actor: def.ID, Target: src}, true},
		{"an attack", game.Event{Kind: game.EventAttack, Actor: def.ID, Target: src}, false},
		{"no defender", game.Event{Kind: game.EventBecomesBlocked, Target: src}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			g.WithWriteLock(func() {
				item := game.NewTriggeredItem(&card, "afflict probe")
				item.Trigger = &game.TriggerContext{Event: c.ev}
				d, ok := g.FootprintDeclarationForTest(item, step)
				if ok != c.want {
					t.Fatalf("described = %v, want %v", ok, c.want)
				}
				if ok && (!d.LifeDown[def.ID] || d.LifeDown[me.ID] || !d.Emits[game.EventChangeLife]) {
					t.Errorf("declared %+v, want only the defending player's loss", d)
				}
			})
		})
	}
}

// t8693LifeProbe is a described "Whenever this creature becomes blocked,
// if an opponent has 3 or more life, you gain 1 life": a fall in the
// defending player's life can turn its "if".
const t8693LifeProbe = "test-8693-blocked-life-probe"

func init() {
	effects.Register(effects.Spec{
		OracleID: t8693LifeProbe,
		Name:     "Blocked Life Probe",
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfPlayers("an opponent has 3 or more life",
				effects.PlayerReads{effects.LifeAtLeast(game.FootprintOpponents)}, func(g *game.Game, you uuid.UUID) bool {
					for _, p := range g.Seats {
						if p != nil && p.ID != you && !p.Eliminated && p.Life >= 3 {
							return true
						}
					}
					return false
				},
				effects.On(game.EventBecomesBlocked, effects.ThisBecomesBlocked, "Blocked Life Probe — you gain 1 life", effects.Do(effects.GainLife{Amount: 1}))),
		},
	})
}

// Where the loss can show, it still asks: afflict first takes a defender
// at 3 below the probe's "if"; the probe first gains its life.
func TestAfflictStillAsksWhereTheOrderShows(t *testing.T) {
	g, me, opp := t8683Game(t)
	ids := t8683Push(g, me, "Frontline Devastator", "Blocked Life Probe")
	bears := t8683Push(g, opp, "Grizzly Bears", "Grizzly Bears")
	for _, p := range g.Seats {
		if p.ID != me.ID {
			p.Life = 3
		}
	}
	effectstest.DeclareAttack(t, g, opp.ID, ids...)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("the attack asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	for i, b := range bears {
		if err := g.DeclareBlocker(b, ids[i]); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	effectstest.FinishBlockDeclarations(t, g)
	ch := t8616Settle(t, g)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	if want := "Blocked Life Probe's trigger checks its \"if\" again as it resolves, and another of these triggers can change the answer."; ch.TriggerOrderWhy != want {
		t.Errorf("why = %q, want %q", ch.TriggerOrderWhy, want)
	}
}
