package botarena_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// helpful_mode_targets_test.go — bot281 on a real engine: Prismari
// Command ("Choose two") in a four-seat game, rebuilt from the arena
// window where the bot cast it as "Treasure for an opponent, destroy an
// artifact" (m3c-eldrazi-incursion, blc-family-matters,
// m3c-creative-energy, otc-quick-draw, rotated, seed 8, turn 6). Its six
// selections of two bullets get two offers each of the enumerator's
// cap, and the heuristic ordered every player clause by threat, so the
// Treasure and the loot were only ever offered to opponents.
// Config.HelpfulModesOrderOwnFirst reads legal.TargetCandidate.Helps.

const (
	oraclePrismariCommand = "fa3e28b1-131c-4223-81e0-18dfbab22c26"
	prismariDamage        = 0
	prismariLoot          = 1
	prismariTreasure      = 2
	prismariArtifact      = 3
)

type prismariTable struct {
	g     *game.Game
	me    *game.Player
	card  uuid.UUID
	mine  map[string]bool
	elves map[string]bool
}

func newPrismariTable(t *testing.T, seats int) prismariTable {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < seats; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 40 && g.Turn.Step != game.StepPrecombatMain; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	tb := prismariTable{g: g, me: g.Seats[g.Turn.ActiveSeat]}
	tb.mine = map[string]bool{tb.me.ID.String(): true}
	tb.elves = map[string]bool{}
	tb.me.Hand.Cards, tb.me.Command.Cards = nil, nil
	known := func(c *game.Card) {
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	put := func(p *game.Player, c game.Card) {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		known(&c)
		g.Battlefield.PushTop(c)
		if p == tb.me {
			tb.mine[c.InstanceID.String()] = true
		}
	}
	pc := game.Card{Name: "Prismari Command", TypeLine: "Instant", ManaCost: "{1}{U}{R}", OracleID: oraclePrismariCommand,
		InstanceID: uuid.New(), Owner: tb.me.ID, Controller: tb.me.ID}
	known(&pc)
	tb.me.Hand.PushTop(pc)
	tb.card = pc.InstanceID
	for _, l := range []string{"Island", "Mountain", "Island"} {
		put(tb.me, game.Card{Name: l, TypeLine: "Basic Land — " + l})
	}
	for k := 1; k < seats; k++ {
		o := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		put(o, game.Card{Name: fmt.Sprintf("Golem %d", k), TypeLine: "Artifact Creature — Golem", ManaCost: "{5}", Power: 5, Toughness: 5})
		put(o, game.Card{Name: fmt.Sprintf("Hydra %d", k), TypeLine: "Creature — Hydra", ManaCost: "{4}{G}{G}", Power: 6, Toughness: 6})
		elf := game.Card{Name: fmt.Sprintf("Elf %d", k), TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1}
		put(o, elf)
		tb.elves[g.Battlefield.Cards[len(g.Battlefield.Cards)-1].InstanceID.String()] = true
	}
	return tb
}

// prismariPicks is one offer: its bullets, and whether each bullet's
// pick is the bot or its own permanent.
type prismariPicks struct {
	label string
	modes []int
	own   []bool
	elf   []bool
}

func (r prismariPicks) ownPick(mode int) bool {
	for i, m := range r.modes {
		if m == mode && r.own[i] {
			return true
		}
	}
	return false
}

func (r prismariPicks) shootsElf() bool {
	for i, m := range r.modes {
		if m == prismariDamage && r.elf[i] {
			return true
		}
	}
	return false
}

func (tb prismariTable) read(t *testing.T, m legal.Move) prismariPicks {
	t.Helper()
	var p struct {
		Modes   []int `json:"modes"`
		Targets []struct {
			ID   string `json:"id"`
			Mode int    `json:"mode"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	r := prismariPicks{label: m.Label, modes: p.Modes, own: make([]bool, len(p.Modes)), elf: make([]bool, len(p.Modes))}
	for _, tg := range p.Targets {
		r.own[tg.Mode] = tb.mine[tg.ID]
		r.elf[tg.Mode] = tb.elves[tg.ID]
	}
	return r
}

func (tb prismariTable) decide(t *testing.T, cfg heuristic.Config) (offers []prismariPicks, pick legal.Move, why string) {
	t.Helper()
	pol := heuristic.NewWithConfig(cfg)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
	in.Moves = legal.EnumerateForWithOptions(tb.g, tb.me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	for _, m := range in.Moves {
		if m.Source == tb.card {
			offers = append(offers, tb.read(t, m))
		}
	}
	if len(offers) == 0 {
		t.Fatal("Prismari Command was not offered")
	}
	d, err := pol.Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return offers, in.Moves[d.Index], d.Reason
}

// TestPrismariCommandOffersTheTreasureToItsCaster: with the switch off no
// offer gives the bot the Treasure; with it on some do, the damage and
// the artifact kill are still aimed at opponents, and the bot casts the
// artifact kill with the Treasure for itself.
func TestPrismariCommandOffersTheTreasureToItsCaster(t *testing.T) {
	for _, seats := range []int{2, 4} {
		t.Run(fmt.Sprintf("%d seats", seats), func(t *testing.T) {
			tb := newPrismariTable(t, seats)
			off := heuristic.DefaultConfig()
			off.HelpfulModesOrderOwnFirst = false
			offers, _, _ := tb.decide(t, off)
			if seats == 4 {
				for _, o := range offers {
					if o.ownPick(prismariTreasure) {
						t.Errorf("with HelpfulModesOrderOwnFirst off %q gives the bot the Treasure; the test no longer shows bot281", o.label)
					}
				}
			}

			offers, pick, why := tb.decide(t, heuristic.DefaultConfig())
			var ownTreasure, ownLoot int
			for _, o := range offers {
				if o.ownPick(prismariTreasure) {
					ownTreasure++
				}
				if o.ownPick(prismariLoot) {
					ownLoot++
				}
				if o.ownPick(prismariDamage) || o.ownPick(prismariArtifact) {
					t.Errorf("%q aims its damage or its artifact kill at the bot's own side", o.label)
				}
			}
			if ownTreasure == 0 || ownLoot == 0 {
				t.Errorf("%d offers give the bot the Treasure and %d the loot, want both", ownTreasure, ownLoot)
			}
			if pick.Source != tb.card {
				t.Fatalf("the bot chose %q (%s), want Prismari Command", pick.Label, why)
			}
			r := tb.read(t, pick)
			for i, m := range r.modes {
				if m == prismariTreasure && !r.own[i] {
					t.Errorf("the bot cast %q (%s), which gives an opponent the Treasure", pick.Label, why)
				}
			}
			if err := actions.Dispatch(tb.g, actions.Action{Type: actions.Type(pick.Type), Player: tb.me.ID, Caller: tb.me.ID, Params: pick.Params}); err != nil {
				t.Errorf("the engine refused %q: %v", pick.Label, err)
			}
		})
	}
}

// The guard: a candidate whose clause doesn't help keeps its place, and
// the baseline orders as before.
func TestHelpfulModesOrderOwnFirstLeavesOtherClausesAlone(t *testing.T) {
	tb := newPrismariTable(t, 4)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
	off := heuristic.DefaultConfig()
	off.HelpfulModesOrderOwnFirst = false
	on, was := heuristic.New().TargetOrder(in), heuristic.NewWithConfig(off).TargetOrder(in)
	for _, s := range tb.g.Seats {
		c := legal.TargetCandidate{ID: s.ID, Player: true, Source: tb.card}
		if a, b := on(c), was(c); a != b {
			t.Errorf("seat %v in a plain clause: %.3f with the switch, %.3f without; want the same", s.ID, a, b)
		}
		c.Helps = true
		a, b := on(c), was(c)
		if own := s.ID == tb.me.ID; own && a <= b || !own && a != b {
			t.Errorf("seat %v (the bot: %v) in a helpful clause: %.3f with the switch, %.3f without", s.ID, own, a, b)
		}
	}
	if heuristic.BaselineConfig().HelpfulModesOrderOwnFirst {
		t.Error("BaselineConfig must order as before")
	}
}

// TestPrismariCommandOffersItsDamageAtACreatureItKills: with
// ModeDamageOrdersKills off every offer of the 2 damage is at a face
// (the 4-seat cap); with it on some are at an opponent's 1/1.
func TestPrismariCommandOffersItsDamageAtACreatureItKills(t *testing.T) {
	tb := newPrismariTable(t, 4)
	off := heuristic.DefaultConfig()
	off.ModeDamageOrdersKills = false
	offers, _, _ := tb.decide(t, off)
	for _, o := range offers {
		if o.shootsElf() {
			t.Errorf("with ModeDamageOrdersKills off %q shoots an Elf; the test no longer shows bot281", o.label)
		}
	}
	offers, pick, why := tb.decide(t, heuristic.DefaultConfig())
	var elves int
	for _, o := range offers {
		if o.shootsElf() {
			elves++
		}
		if o.ownPick(prismariDamage) {
			t.Errorf("%q aims its damage at the bot's own side", o.label)
		}
	}
	if elves == 0 {
		t.Error("no offer aims the 2 damage at an Elf it kills")
	}
	if pick.Source != tb.card {
		t.Fatalf("the bot chose %q (%s), want Prismari Command", pick.Label, why)
	}
}

// The guard: the damage lifts only an opponent's creature it kills, and
// an opponent's face it kills.
func TestModeDamageOrdersKillsLiftsOnlyWhatItKills(t *testing.T) {
	tb := newPrismariTable(t, 4)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
	off := heuristic.DefaultConfig()
	off.ModeDamageOrdersKills = false
	on, was := heuristic.New().TargetOrder(in), heuristic.NewWithConfig(off).TargetOrder(in)
	for _, c := range tb.g.Battlefield.Cards {
		cand := legal.TargetCandidate{ID: c.InstanceID, Source: tb.card, Damage: 2}
		a, b := on(cand), was(cand)
		if kill := tb.elves[c.InstanceID.String()]; kill && a <= b || !kill && a != b {
			t.Errorf("%s (killed: %v) under 2 damage: %.3f with the switch, %.3f without", c.Name, kill, a, b)
		}
	}
	for _, s := range tb.g.Seats {
		cand := legal.TargetCandidate{ID: s.ID, Player: true, Source: tb.card, Damage: 2}
		if a, b := on(cand), was(cand); a != b {
			t.Errorf("seat %v at 40 life under 2 damage: %.3f with the switch, %.3f without", s.ID, a, b)
		}
	}
	if heuristic.BaselineConfig().ModeDamageOrdersKills {
		t.Error("BaselineConfig must order as before")
	}
}
