package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tap_counter_before_mana_left_test.go — #8484's last part. tap63 made
// the held-cards judge count a counter row as a Keep source, as a mana
// creature is. That tied the two, and the judge's next key, the mana left
// untapped, kept a creature that makes two mana and spent a counter no
// later turn gets back. The counter is now weighed first, below every key
// that reads the held cards. Ordering only (#1212).

var (
	tapCounterDruid  = tap61Source{"Greenweaver Druid", "Creature — Elf Druid", "5e35a7c9-1e6e-41a7-9f59-5ea1bc53bc65", nil}
	tapCounterCore   = tap61Source{"Mirrodin's Core", "Land", "ea53adbe-3f9a-4847-87c7-723ac2789918", map[string]int{game.CounterCharge: 1}}
	tapCounterPlains = tap61Source{"Plains", "Basic Land — Plains", "", nil}
	tapCounterTundra = tap61Source{"Tundra", "Land — Plains Island", "", nil}
)

func TestTapCounterSparedBesideATwoManaCreature(t *testing.T) {
	cases := []struct {
		name  string
		plane effectstest.PlaneFixture
		board []tap61Source
		cost  string
		held  []string
		want  []string
	}{
		{"Birds under Llanowar beside Vivid Grove", tap61Llanowar, []tap61Source{tap63Birds, tapCounterPlains, tap61Grove}, "{R}", []string{"{2}{U}"}, []string{"Birds of Paradise"}},
		{"Birds under Llanowar beside Mirrodin's Core", tap61Llanowar, []tap61Source{tapCounterPlains, tapCounterCore, tap63Birds}, "{U}", nil, []string{"Birds of Paradise"}},
		{"Birds under Llanowar beside Vivid Creek and Tundra", tap61Llanowar, []tap61Source{tapCounterTundra, tap61Creek, tap63Birds}, "{R}", []string{"{W}{U}"}, []string{"Birds of Paradise"}},
		{"Greenweaver Druid beside Vivid Creek, no plane", tap61None, []tap61Source{tapCounterDruid, tap61Creek}, "{G}", nil, []string{"Greenweaver Druid"}},
		{"Greenweaver Druid beside Tendo Ice Bridge, no plane", tap61None, []tap61Source{tap61Tendo, tapCounterDruid, tapCounterPlains}, "{G}", []string{"{W}"}, []string{"Greenweaver Druid"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { tapCounterCastOn(t, tc.plane, tc.board, tc.cost, tc.held, tc.want) })
	}
}

// The guards: a held card only the creature pays for still outranks the
// counter, and a plain land still pays before either.
func TestTapCounterStillPaysForAHeldCard(t *testing.T) {
	tapCounterCastOn(t, tap61None, []tap61Source{tapCounterDruid, tap61Creek}, "{G}", []string{"{G}{G}"}, []string{"Vivid Creek"})
	tapCounterCastOn(t, tap61Llanowar, []tap61Source{tap63Birds, tapCounterCore}, "{U}", []string{"{G}{G}"}, []string{"Mirrodin's Core"})
	tapCounterCastOn(t, tap61None, []tap61Source{tapCounterDruid, tap61Creek, tap63Forest}, "{G}", nil, []string{"Forest"})
}

func tapCounterCastOn(t *testing.T, plane effectstest.PlaneFixture, board []tap61Source, cost string, held, want []string) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, plane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	names := map[uuid.UUID]string{}
	for _, s := range board {
		c := game.Card{InstanceID: uuid.New(), Name: s.name, TypeLine: s.typeLine, OracleID: s.oracle, Owner: me.ID, Controller: me.ID}
		if c.IsCreature() {
			c.Power, c.Toughness = 1, 1
		}
		if s.counters != nil {
			c.Counters = map[string]int{}
			for k, v := range s.counters {
				c.Counters[k] = v
			}
		}
		names[c.InstanceID] = s.name
		g.Battlefield.PushTop(c)
	}
	g.BumpLayerVersionForTest()
	for _, h := range held {
		effectstest.PushHandCardWithManaCost(me, "Held "+h, "Instant", h)
	}
	spell := effectstest.PushHandCardWithManaCost(me, "Probe Instant", "Instant", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
	tapped := map[string]bool{}
	for _, c := range g.Battlefield.Cards {
		if c.Tapped && names[c.InstanceID] != "" {
			tapped[names[c.InstanceID]] = true
		}
	}
	ok := len(tapped) == len(want)
	for _, w := range want {
		ok = ok && tapped[w]
	}
	if !ok {
		t.Errorf("%s with %v held: tapped %v, want %v", cost, held, tapped, want)
	}
}
