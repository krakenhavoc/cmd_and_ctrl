package teststo

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_land_entries_only_9896_test.go — #9896 (trig179). A replacement that
// declares ReplacementEffect.LandEntriesOnly is read past by the
// trigger-order check for a batch that can put no land onto the
// battlefield: it is trusted to watch only zone moves and to apply to
// nothing but a land entering (Horizon Explorer's "lands you control enter
// untapped"). A wrong declaration would let a batch resolve unasked in an
// order that matters, so every declaration in the catalog is held to it.

// landEntriesOnlyProblems is what is wrong with r's declaration, or
// nothing, for a row of the catalog card with that oracle ID.
func landEntriesOnlyProblems(t *testing.T, oracle, name string, r game.ReplacementEffect) (problems []string) {
	t.Helper()
	if len(r.Watches) != 1 || r.Watches[0] != game.EventZoneMove {
		problems = append(problems, fmt.Sprintf("it watches %v, want exactly %s", r.Watches, game.EventZoneMove))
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
	landApplied := false
	for _, board := range []bool{false, true} {
		if board {
			t162ReshapeBoard(g)
		}
		for _, s := range g.Seats {
			for _, typeLine := range []string{"Land", "Basic Land — Forest", "Land — Desert", "Artifact Land", "Land Creature — Forest Dryad",
				"Creature — Bear", "Artifact", "Enchantment", "Legendary Planeswalker — Jace", "Artifact Creature — Golem", "Battle — Siege"} {
				land := typeLine == "Land" || typeLine == "Basic Land — Forest" || typeLine == "Land — Desert" || typeLine == "Artifact Land" || typeLine == "Land Creature — Forest Dryad"
				id := effectstest.PushToHand(g, s.ID, "Probe", typeLine)
				for _, tapped := range []bool{false, true} {
					for _, zone := range []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard, game.ZoneExile, game.ZoneLibrary} {
						ev := game.ReplacementEvent{Kind: game.RepEventMove, CardID: id, OldZone: game.ZoneHand, NewZone: zone, EntersTapped: tapped}
						got := applies(ev)
						if got && (!land || zone != game.ZoneBattlefield) {
							problems = append(problems, fmt.Sprintf("it applies to a %s moving to %s", typeLine, zone))
						}
						landApplied = landApplied || got
					}
				}
			}
		}
		// Events of every other kind are none of its business.
		for _, ev := range []game.ReplacementEvent{
			{Kind: game.RepEventLife, LifePlayer: me, LifeDelta: 1},
			{Kind: game.RepEventCounter, CounterPlayer: me, CounterPlacer: me, CounterName: "experience", CounterDelta: 1},
			{Kind: game.RepEventCreateTokens, TokenController: me, TokenGroups: []game.TokenGroup{{Template: game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, Count: 1}}},
			{Kind: game.RepEventMove, CardID: uuid.New(), NewZone: game.ZoneBattlefield, EntersTapped: true},
		} {
			if applies(ev) {
				problems = append(problems, fmt.Sprintf("it applies to a %s event", ev.Kind))
			}
		}
	}
	if !landApplied {
		problems = append(problems, "it applies to no land entering, so nothing here shows the probe reaches it")
	}
	return problems
}

func TestLandEntriesOnlyDeclarations(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, r := range spec.Replacements {
			if !r.LandEntriesOnly {
				continue
			}
			declared++
			for _, p := range landEntriesOnlyProblems(t, spec.OracleID, spec.Name, r) {
				t.Errorf("%s replacement %d (%q) declares LandEntriesOnly, but %s", spec.Name, i, r.Label, p)
			}
		}
		for _, grant := range spec.Grants {
			for i, r := range grant.Replacements {
				if r.LandEntriesOnly {
					t.Errorf("%s grant replacement %d (%q) declares LandEntriesOnly: a granted row is not read by the check", spec.Name, i, r.Label)
				}
			}
		}
	}
	// Horizon Explorer, Vigorous Farming, The Wandering Minstrel and
	// Warp Speed's row at least.
	if declared < 4 {
		t.Errorf("%d declarations found: the test has lost sight of the catalog", declared)
	}
}

// The guard above is only as good as what it catches.
func TestAWrongLandEntriesOnlyDeclarationIsCaught(t *testing.T) {
	explorer := effectstest.OracleByName("Horizon Explorer")
	row := func(applies func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool) game.ReplacementEffect {
		return game.ReplacementEffect{Watches: []game.EventKind{game.EventZoneMove}, AppliesTo: applies, LandEntriesOnly: true}
	}
	good := effects.B16LandsYouControlEnterUntapped()
	if p := landEntriesOnlyProblems(t, explorer, "Horizon Explorer", good); len(p) != 0 {
		t.Fatalf("Horizon Explorer's row is refused: %v", p)
	}
	anyEntry := row(func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) bool {
		return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield && ev.EntersTapped
	})
	anyMove := row(func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ev.Kind == game.RepEventMove && ok && c.IsLand()
	})
	wrongWatch := good
	wrongWatch.Watches = []game.EventKind{game.EventZoneMove, game.EventETB}
	never := row(func(*game.ReplacementEvent, *game.Game, *game.Card) bool { return false })
	for name, r := range map[string]game.ReplacementEffect{"any permanent entering": anyEntry, "a land going anywhere": anyMove, "a second watch": wrongWatch, "never applies": never} {
		if p := landEntriesOnlyProblems(t, explorer, "Horizon Explorer", r); len(p) == 0 {
			t.Errorf("%s: not caught", name)
		}
	}
}
