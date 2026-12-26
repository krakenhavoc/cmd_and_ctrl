package testss82v

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// scales_only_test.go — #8095. A replacement that declares
// ReplacementEffect.ScalesOnly is read past by the trigger-order check: it
// is trusted to scale the amount of one kind of event, as its Modification
// says, and to decide whether it applies from that event alone. A wrong
// declaration would let a batch resolve unasked in an order that matters,
// so every declaration in the catalog is held to it here.

// scalesOnlyProbe is one event a declared row is tried on, and whether it
// may apply at all (a player's counters and a loss of life never may).
type scalesOnlyProbe struct {
	name     string
	ev       game.ReplacementEvent
	mayApply bool
}

// scalesOnlyProbes builds the events for one ScaledEvent on g, whose seat
// 0 controls the source.
func scalesOnlyProbes(g *game.Game, kind game.ScaledEvent) []scalesOnlyProbe {
	me, opp := g.Seats[0], g.Seats[1]
	var out []scalesOnlyProbe
	switch kind {
	case game.ScaledCounterPlacement:
		mine := effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
		theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Probe Bear", "Creature — Bear", "", false)
		rock := effectstest.PushCatalogPermanent(g, me.ID, "Probe Rock", "Artifact", "", false)
		for _, target := range []uuid.UUID{mine, theirs, rock} {
			for _, name := range []string{game.CounterPlusOne, "charge"} {
				for _, n := range []int{1, 3} {
					ev := game.ReplacementEvent{Kind: game.RepEventCounter, CounterTarget: target, CounterPlacer: me.ID, CounterName: name, CounterDelta: n}
					out = append(out, scalesOnlyProbe{fmt.Sprintf("%d %s on %v", n, name, target), ev, true})
				}
			}
		}
		for _, p := range []uuid.UUID{me.ID, opp.ID} {
			for _, name := range []string{"poison", "experience"} {
				ev := game.ReplacementEvent{Kind: game.RepEventCounter, CounterPlayer: p, CounterPlacer: me.ID, CounterName: name, CounterDelta: 1}
				out = append(out, scalesOnlyProbe{"a player's " + name, ev, false})
			}
		}
	case game.ScaledTokenCreation:
		for _, p := range []uuid.UUID{me.ID, opp.ID} {
			for _, n := range []int{1, 3} {
				ev := game.ReplacementEvent{Kind: game.RepEventCreateTokens, TokenController: p, TokenGroups: []game.TokenGroup{
					{Template: game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, Count: n},
				}}
				out = append(out, scalesOnlyProbe{fmt.Sprintf("%d tokens for %v", n, p), ev, true})
				// An artifact token, for an adder that sees only
				// artifacts or Treasures (#8382).
				treasure := game.ReplacementEvent{Kind: game.RepEventCreateTokens, TokenController: p, TokenGroups: []game.TokenGroup{
					{Template: game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"}, Count: n},
				}}
				out = append(out, scalesOnlyProbe{fmt.Sprintf("%d Treasures for %v", n, p), treasure, true})
			}
		}
	case game.ScaledEntryCounters:
		// Cards entering from each player's hand: a creature, a Human
		// creature and an artifact (#8535).
		for _, p := range []*game.Player{me, opp} {
			for _, tl := range []string{"Creature — Bear", "Creature — Human Soldier", "Artifact"} {
				id := uuid.New()
				p.Hand.PushTop(game.Card{InstanceID: id, Name: "Probe Entry", TypeLine: tl, Owner: p.ID, Controller: p.ID})
				ev := game.ReplacementEvent{Kind: game.RepEventMove, CardID: id, NewZone: game.ZoneBattlefield}
				out = append(out, scalesOnlyProbe{fmt.Sprintf("a %s entering for %v", tl, p.ID), ev, true})
			}
		}
	case game.ScaledLifeGain:
		for _, p := range []uuid.UUID{me.ID, opp.ID} {
			for _, n := range []int{1, 3} {
				out = append(out,
					scalesOnlyProbe{fmt.Sprintf("a gain of %d", n), game.ReplacementEvent{Kind: game.RepEventLife, LifePlayer: p, LifeDelta: n}, true},
					scalesOnlyProbe{fmt.Sprintf("a loss of %d", n), game.ReplacementEvent{Kind: game.RepEventLife, LifePlayer: p, LifeDelta: -n}, false})
			}
		}
	}
	return out
}

// reshapeBoard changes everything a filter reading only its event must
// not see: more permanents for each player, other life totals, a later
// turn and the other player's.
func reshapeBoard(g *game.Game) {
	for _, s := range g.Seats[:2] {
		for i := 0; i < 4; i++ {
			effectstest.PushCatalogPermanent(g, s.ID, "Crowd Bear", "Creature — Bear", "", false)
			effectstest.PushToken(g, s.ID, game.Card{Name: "Crowd Token", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
		}
		effectstest.PushCatalogPermanent(g, s.ID, "Crowd Rock", "Artifact", "", false)
		effectstest.PushCatalogPermanent(g, s.ID, "Crowd Land", "Land", "", false)
	}
	g.Seats[0].Life, g.Seats[1].Life = 1, 61
	g.Turn.Seq += 3
	g.Turn.ActiveSeat = 1 - g.Turn.ActiveSeat
}

// scalesOnlyProblems is what is wrong with r's ScalesOnly declaration, or
// nothing, for a row of the catalog card with that oracle ID.
func scalesOnlyProblems(t *testing.T, oracle, name string, r game.ReplacementEffect) (problems []string) {
	t.Helper()
	_, _, adds := r.Modification.AddsTokens()
	_, _, entryCounters := r.Modification.AddsEntryCounters()
	switch {
	case r.ScalesOnly == game.ScaledEntryCounters:
		if !entryCounters {
			problems = append(problems, "its Modification is not a ModifyEntersWithCounters")
		}
	case !r.Modification.ScalesAmount() && !(adds && r.ScalesOnly == game.ScaledTokenCreation):
		problems = append(problems, "its Modification is not a ModifyAdd or ModifyMultiply, or a ModifyAddTokens on a token creation")
	}
	if r.Optional {
		problems = append(problems, "it is a may")
	}
	want := game.WatchOfScaledEvent(r.ScalesOnly)
	if want == "" {
		return append(problems, fmt.Sprintf("ScalesOnly %q is not a known kind", r.ScalesOnly))
	}
	if len(r.Watches) != 1 || r.Watches[0] != want {
		problems = append(problems, fmt.Sprintf("it watches %v, want exactly %s", r.Watches, want))
	}
	if r.AppliesTo == nil {
		return append(problems, "it has no AppliesTo")
	}
	g := effectstest.NewCatalogGame(t)
	srcID := effectstest.SeedReplacementPermanent(g, oracle, name, g.Seats[0].ID)
	probes := scalesOnlyProbes(g, r.ScalesOnly)
	answer := func() []bool {
		out := make([]bool, len(probes))
		g.WithWriteLock(func() {
			var src *game.Card
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == srcID {
					src = &g.Battlefield.Cards[i]
				}
			}
			for i := range probes {
				ev := probes[i].ev
				out[i] = r.AppliesTo(&ev, g, src)
			}
		})
		return out
	}
	before := answer()
	reshapeBoard(g)
	after := answer()
	applied := false
	for i, p := range probes {
		if before[i] {
			applied = true
		}
		if before[i] && !p.mayApply {
			problems = append(problems, "it applies to "+p.name)
		}
		if before[i] != after[i] {
			problems = append(problems, fmt.Sprintf("whether it applies to %s changes with the board (%v, then %v)", p.name, before[i], after[i]))
		}
	}
	if !applied {
		problems = append(problems, "it applies to none of the probe events, so nothing here shows its filter is stable")
	}
	return problems
}

func TestScalesOnlyDeclarationsReadOnlyTheirEvent(t *testing.T) {
	declared := map[game.ScaledEvent]int{}
	for _, spec := range effects.All() {
		for i, r := range spec.Replacements {
			if r.ScalesOnly == "" {
				continue
			}
			declared[r.ScalesOnly]++
			for _, p := range scalesOnlyProblems(t, spec.OracleID, spec.Name, r) {
				t.Errorf("%s replacement %d (%q) declares ScalesOnly %s, but %s", spec.Name, i, r.Label, r.ScalesOnly, p)
			}
		}
		for _, grant := range spec.Grants {
			for i, r := range grant.Replacements {
				if r.ScalesOnly != "" {
					t.Errorf("%s grant replacement %d (%q) declares ScalesOnly: a granted row is not read by the check", spec.Name, i, r.Label)
				}
			}
		}
	}
	// Doubling Season's two rows, Hardened Scales, Parallel Lives,
	// Anointed Procession, Angel of Vitality and Rhox Faithmender at least;
	// the token adders (#8382) count toward the tokens; Grumgully's entry
	// counter (#8535).
	for kind, least := range map[game.ScaledEvent]int{game.ScaledCounterPlacement: 2, game.ScaledTokenCreation: 8, game.ScaledLifeGain: 2, game.ScaledEntryCounters: 1} {
		if declared[kind] < least {
			t.Errorf("%d %s declarations found, want at least %d: the test has lost sight of the catalog", declared[kind], kind, least)
		}
	}
}

// The guard above is only as good as what it catches.
func TestAWrongScalesOnlyDeclarationIsCaught(t *testing.T) {
	const doublingSeason = "01546b7d-a233-4176-8843-d732074dc5b6"
	tokens := func(applies func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool) game.ReplacementEffect {
		return game.ReplacementEffect{
			Watches: []game.EventKind{game.EventTokenCreated}, AppliesTo: applies,
			Replace:      func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error { ev.MultiplyTokens(2); return nil },
			Modification: game.ModifyMultiply(2), ScalesOnly: game.ScaledTokenCreation,
		}
	}
	yours := func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
		return ev.Kind == game.RepEventCreateTokens && ev.TokenController == src.Controller
	}
	if p := scalesOnlyProblems(t, doublingSeason, "Doubling Season", tokens(yours)); len(p) != 0 {
		t.Fatalf("a plain token doubler is refused: %v", p)
	}
	crowd := tokens(func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == src.Controller && c.IsCreature() {
				n++
			}
		}
		return yours(ev, g, src) && n < 3
	})
	lowLife := tokens(func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		return yours(ev, g, src) && g.Seats[0].Life > 10
	})
	wrongWatch := tokens(yours)
	wrongWatch.Watches = []game.EventKind{game.EventTokenCreated, game.EventETB}
	halve := tokens(yours)
	halve.Modification = game.ModifyHalve()
	lifeLoss := game.ReplacementEffect{
		Watches: []game.EventKind{game.EventChangeLife},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return ev.Kind == game.RepEventLife && ev.LifePlayer != src.Controller
		},
		Modification: game.ModifyMultiply(2), ScalesOnly: game.ScaledLifeGain,
	}
	entryTapped := game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) bool {
			return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield
		},
		Modification: game.ModifyEntersTapped(), ScalesOnly: game.ScaledEntryCounters,
	}
	entryCrowd := game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield && len(g.Battlefield.Cards) < 5
		},
		Modification: game.ModifyEntersWithCounters(game.CounterPlusOne, 1), ScalesOnly: game.ScaledEntryCounters,
	}
	for name, r := range map[string]game.ReplacementEffect{
		"a board count":                      crowd,
		"a life threshold":                   lowLife,
		"a second watched kind":              wrongWatch,
		"a halving":                          halve,
		"a loss amplifier as a gain one":     lifeLoss,
		"an enters-tapped as entry counters": entryTapped,
		"an entry counter on a board count":  entryCrowd,
	} {
		if len(scalesOnlyProblems(t, doublingSeason, "Doubling Season", r)) == 0 {
			t.Errorf("%s: the declaration was accepted", name)
		}
	}
}
