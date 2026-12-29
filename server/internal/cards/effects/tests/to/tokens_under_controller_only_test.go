package teststo

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tokens_under_controller_only_test.go — #10130. A replacement that
// declares ReplacementEffect.TokensUnderControllerOnly is read past by the
// trigger-order check for a batch that creates no token under its
// controller: it is trusted to watch only token creations and to apply to
// none made under any other player (Chatterfang's "If one or more tokens
// would be created under your control"). A wrong declaration would let a
// batch resolve unasked in an order that matters, so every declaration in
// the catalog is held to it here.

// t162ReshapeBoard changes everything a filter reading only its event
// must not see, as scales_only_test.go's reshapeBoard does: more
// permanents for each player, other life totals, a later turn and the
// other player's.
func t162ReshapeBoard(g *game.Game) {
	for _, s := range g.Seats[:2] {
		for i := 0; i < 4; i++ {
			effectstest.PushCatalogPermanent(g, s.ID, "Crowd Bear", "Creature — Bear", "", false)
			effectstest.PushToken(g, s.ID, game.Card{Name: "Crowd Token", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
		}
		effectstest.PushCatalogPermanent(g, s.ID, "Crowd Rock", "Artifact", "", false)
	}
	g.Seats[0].Life, g.Seats[1].Life = 1, 61
	g.Turn.Seq += 3
	g.Turn.ActiveSeat = 1 - g.Turn.ActiveSeat
}

// tokensUnderControllerOnlyProblems is what is wrong with r's declaration,
// or nothing, for a row of the catalog card with that oracle ID.
func tokensUnderControllerOnlyProblems(t *testing.T, oracle, name string, r game.ReplacementEffect) (problems []string) {
	t.Helper()
	if len(r.Watches) != 1 || r.Watches[0] != game.EventTokenCreated {
		problems = append(problems, fmt.Sprintf("it watches %v, want exactly %s", r.Watches, game.EventTokenCreated))
	}
	if r.AppliesTo == nil {
		return append(problems, "it has no AppliesTo")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	srcID := effectstest.SeedReplacementPermanent(g, oracle, name, me)
	applies := func(ev game.ReplacementEvent) (out bool) {
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == srcID {
					out = r.AppliesTo(&ev, g, &g.Battlefield.Cards[i])
				}
			}
		})
		return out
	}
	mineApplied := false
	for _, board := range []bool{false, true} {
		if board {
			t162ReshapeBoard(g)
		}
		for _, s := range g.Seats {
			for _, tmpl := range []game.Card{
				{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1},
				{Name: "Treasure", TypeLine: "Token Artifact — Treasure"},
				{Name: "Squirrel", TypeLine: "Token Creature — Squirrel", Power: 1, Toughness: 1},
			} {
				for _, n := range []int{1, 3} {
					ev := game.ReplacementEvent{Kind: game.RepEventCreateTokens, TokenController: s.ID, TokenGroups: []game.TokenGroup{{Template: tmpl, Count: n}}}
					got := applies(ev)
					if got && s.ID != me {
						problems = append(problems, fmt.Sprintf("it applies to %d %s created under another player", n, tmpl.Name))
					}
					mineApplied = mineApplied || got && s.ID == me
				}
			}
		}
		// Events of every other kind are none of its business.
		for _, ev := range []game.ReplacementEvent{
			{Kind: game.RepEventLife, LifePlayer: me, LifeDelta: 1},
			{Kind: game.RepEventCounter, CounterPlayer: me, CounterPlacer: me, CounterName: "experience", CounterDelta: 1},
			{Kind: game.RepEventMove, CardID: uuid.New(), NewZone: game.ZoneBattlefield},
		} {
			if applies(ev) {
				problems = append(problems, fmt.Sprintf("it applies to a %s event", ev.Kind))
			}
		}
	}
	if !mineApplied {
		problems = append(problems, "it applies to no creation under its own controller, so nothing here shows the probe reaches it")
	}
	return problems
}

func TestTokensUnderControllerOnlyDeclarations(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, r := range spec.Replacements {
			if !r.TokensUnderControllerOnly {
				continue
			}
			declared++
			for _, p := range tokensUnderControllerOnlyProblems(t, spec.OracleID, spec.Name, r) {
				t.Errorf("%s replacement %d (%q) declares TokensUnderControllerOnly, but %s", spec.Name, i, r.Label, p)
			}
		}
		for _, grant := range spec.Grants {
			for i, r := range grant.Replacements {
				if r.TokensUnderControllerOnly {
					t.Errorf("%s grant replacement %d (%q) declares TokensUnderControllerOnly: a granted row is not read by the check", spec.Name, i, r.Label)
				}
			}
		}
	}
	// Chatterfang, Queen Allenal, Ojer Taq, Donatello, Case of the
	// Pilfered Proof and five more at least.
	if declared < 10 {
		t.Errorf("%d declarations found: the test has lost sight of the catalog", declared)
	}
}

// The guard above is only as good as what it catches.
func TestAWrongTokensUnderControllerOnlyDeclarationIsCaught(t *testing.T) {
	const chatterfang = "f15b3b76-d38a-48db-bb44-3296183c8641"
	row := func(applies func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool) game.ReplacementEffect {
		return game.ReplacementEffect{Watches: []game.EventKind{game.EventTokenCreated}, AppliesTo: applies, TokensUnderControllerOnly: true}
	}
	yours := func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
		return ev.Kind == game.RepEventCreateTokens && ev.TokenController == src.Controller
	}
	if p := tokensUnderControllerOnlyProblems(t, chatterfang, "Chatterfang, Squirrel General", row(yours)); len(p) != 0 {
		t.Fatalf("a filter on the creator is refused: %v", p)
	}
	anyone := row(func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) bool {
		return ev.Kind == game.RepEventCreateTokens
	})
	wrongWatch := row(yours)
	wrongWatch.Watches = []game.EventKind{game.EventTokenCreated, game.EventETB}
	never := row(func(*game.ReplacementEvent, *game.Game, *game.Card) bool { return false })
	for name, r := range map[string]game.ReplacementEffect{"any creator": anyone, "a second watch": wrongWatch, "never applies": never} {
		if p := tokensUnderControllerOnlyProblems(t, chatterfang, "Chatterfang, Squirrel General", r); len(p) == 0 {
			t.Errorf("%s: not caught", name)
		}
	}
}
