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

// rootcast_targets_test.go — #7854 on a real engine: Rootcast
// Apprenticeship ("Choose three. You may choose the same mode more than
// once") with two small creatures of the bot's own against a board of
// Hydras and no artifacts, rebuilt from judged59's seed 7990307 window
// (its decision log is not in the repository). Each selection of modes
// gets about one offer of the enumerator's cap, built from the first
// candidate of each clause in the heuristic's TargetOrder: with the bot's
// own seat last and permanents ranked by size, every counter was offered
// on an opponent's creature and every Squirrel to an opponent.

const (
	oracleRootcast      = "ffe13100-99dd-41e3-82ba-eaead6fd0113"
	rootcastCounters    = 0
	rootcastSquirrel    = 2
	rootcastArtifactSac = 3
)

type rootcastTable struct {
	g    *game.Game
	me   *game.Player
	card uuid.UUID
	mine map[string]bool
}

func newRootcastTable(t *testing.T, seats int) rootcastTable {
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
	tb := rootcastTable{g: g, me: g.Seats[g.Turn.ActiveSeat]}
	tb.mine = map[string]bool{tb.me.ID.String(): true}
	// No commander to cast instead: the window's only play is Rootcast.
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
	rc := game.Card{Name: "Rootcast Apprenticeship", TypeLine: "Sorcery", ManaCost: "{3}{G}", OracleID: oracleRootcast,
		InstanceID: uuid.New(), Owner: tb.me.ID, Controller: tb.me.ID}
	known(&rc)
	tb.me.Hand.PushTop(rc)
	tb.card = rc.InstanceID
	for i := 0; i < 4; i++ {
		put(tb.me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	put(tb.me, game.Card{Name: "Small Druid", TypeLine: "Creature — Druid", ManaCost: "{1}{G}", Power: 2, Toughness: 3})
	put(tb.me, game.Card{Name: "Kind Rabbit", TypeLine: "Creature — Rabbit", ManaCost: "{1}{G}{U}", Power: 2, Toughness: 6})
	for k := 1; k < seats; k++ {
		o := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		for i := 0; i < 4; i++ {
			n := 8 + 2*i
			put(o, game.Card{Name: fmt.Sprintf("Hydra %d-%d", k, n), TypeLine: "Creature — Hydra", ManaCost: "{4}{G}{G}", Power: n, Toughness: n})
		}
	}
	return tb
}

// rootcastPicks is one offer: the modes, and whether each occurrence's
// pick is on the bot's side.
type rootcastPicks struct {
	label string
	modes []int
	own   []bool
}

// helps reports whether every helpful mode aims at the bot's own side.
func (r rootcastPicks) helps() bool {
	for i, m := range r.modes {
		if m != rootcastArtifactSac && !r.own[i] {
			return false
		}
	}
	return true
}

func (r rootcastPicks) count(mode int) (n int) {
	for _, m := range r.modes {
		if m == mode {
			n++
		}
	}
	return n
}

func (tb rootcastTable) read(t *testing.T, m legal.Move) rootcastPicks {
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
	r := rootcastPicks{label: m.Label, modes: p.Modes, own: make([]bool, len(p.Modes))}
	if len(p.Targets) != len(p.Modes) {
		t.Fatalf("%q names %d targets for %d modes", m.Label, len(p.Targets), len(p.Modes))
	}
	for _, tg := range p.Targets {
		r.own[tg.Mode] = tb.mine[tg.ID]
	}
	return r
}

// decide enumerates as a bot seat does and lets the policy pick.
func (tb rootcastTable) decide(t *testing.T, cfg heuristic.Config) (offers []rootcastPicks, pick legal.Move, why string) {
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
		t.Fatal("Rootcast Apprenticeship was not offered")
	}
	d, err := pol.Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return offers, in.Moves[d.Index], d.Reason
}

// TestRootcastHelpsTheBotsOwnSide: with the switch off nothing offered
// helps the bot's side with all its helpful modes and the bot casts the
// artifact sacrifice three times at players with no artifact; with it on
// it is offered counters on its own creatures and Squirrels for itself,
// and casts one of those, which resolves on its own side.
func TestRootcastHelpsTheBotsOwnSide(t *testing.T) {
	for _, seats := range []int{2, 4} {
		t.Run(fmt.Sprintf("%d seats", seats), func(t *testing.T) {
			tb := newRootcastTable(t, seats)
			off := heuristic.DefaultConfig()
			off.BeneficialOrdersOwnFirst = false
			// bot281: the Squirrel bullet's Tokens purpose would order it too.
			off.HelpfulModesOrderOwnFirst = false
			offers, pick, why := tb.decide(t, off)
			for _, o := range offers {
				if o.count(rootcastArtifactSac) < 3 && o.helps() {
					t.Errorf("with BeneficialOrdersOwnFirst off %q helps the bot's side; the test no longer shows #7854", o.label)
				}
			}
			if pick.Source != tb.card || tb.read(t, pick).count(rootcastArtifactSac) != 3 {
				t.Errorf("with BeneficialOrdersOwnFirst off the bot chose %q (%s); the test no longer shows #7854", pick.Label, why)
			}

			offers, pick, why = tb.decide(t, heuristic.DefaultConfig())
			var counters, squirrels, sacs int
			for _, o := range offers {
				switch {
				case o.count(rootcastCounters) == 3 && o.helps():
					counters++
				case o.count(rootcastSquirrel) == 3 && o.helps():
					squirrels++
				}
				if o.count(rootcastArtifactSac) > 0 {
					sacs++
				}
				for i, m := range o.modes {
					if m == rootcastArtifactSac && o.own[i] {
						t.Errorf("%q aims the sacrifice at the bot", o.label)
					}
				}
			}
			if counters == 0 || squirrels == 0 {
				t.Errorf("%d offers put all six counters on the bot's creatures and %d make it three Squirrels, want both", counters, squirrels)
			}
			if sacs == 0 {
				t.Error("the mode that harms an opponent is no longer offered")
			}
			if pick.Source != tb.card {
				t.Fatalf("the bot chose %q (%s), want Rootcast Apprenticeship", pick.Label, why)
			}
			if r := tb.read(t, pick); r.count(rootcastArtifactSac) == 3 || !r.helps() {
				t.Errorf("the bot cast %q (%s), want its helpful modes on its own side", pick.Label, why)
			}
			if err := actions.Dispatch(tb.g, actions.Action{Type: actions.Type(pick.Type), Player: tb.me.ID, Caller: tb.me.ID, Params: pick.Params}); err != nil {
				t.Errorf("the engine refused %q: %v", pick.Label, err)
			}
		})
	}
}

// The guards: a candidate of a clause that declares nothing keeps its
// place, the bot's own side comes first only for a Beneficial one, and
// the baseline orders as before.
func TestBeneficialOrdersOwnFirstLeavesOtherClausesAlone(t *testing.T) {
	tb := newRootcastTable(t, 4)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
	off := heuristic.DefaultConfig()
	off.BeneficialOrdersOwnFirst = false
	on, was := heuristic.New().TargetOrder(in), heuristic.NewWithConfig(off).TargetOrder(in)

	var cands []legal.TargetCandidate
	for _, s := range tb.g.Seats {
		cands = append(cands, legal.TargetCandidate{ID: s.ID, Player: true, Source: tb.card})
	}
	for _, c := range tb.g.Battlefield.Cards {
		cands = append(cands, legal.TargetCandidate{ID: c.InstanceID, Source: tb.card})
	}
	for _, c := range cands {
		if a, b := on(c), was(c); a != b {
			t.Errorf("%v in a plain clause: %.3f with the switch, %.3f without; want the same", c.ID, a, b)
		}
		c.Beneficial = true
		a, b := on(c), was(c)
		if own := tb.mine[c.ID.String()]; own && a <= b || !own && a != b {
			t.Errorf("%v (the bot's own: %v) in a Beneficial clause: %.3f with the switch, %.3f without", c.ID, own, a, b)
		}
	}
	if heuristic.BaselineConfig().BeneficialOrdersOwnFirst {
		t.Error("BaselineConfig must order as before")
	}
}
