package teststo

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_creature_entries_only_9896_test.go — #9896
// (trig189). A replacement that declares
// ReplacementEffect.CreatureEntriesOnly is read past by the trigger-order
// check for a batch that can put no creature onto the battlefield on the
// declared side of its controller: it is trusted to watch only zone moves
// and to apply to nothing but such a creature entering. A row whose one
// change is "enters tapped" is also read past for an entry already known to
// enter tapped, so it is held to change nothing there. A wrong declaration
// would let a batch resolve unasked in an order that matters, so every
// declaration in the catalog is held to it.

// creatureEntriesOnlyProblems is what is wrong with r's declaration, or
// nothing, for a row of the catalog card with that oracle ID.
func creatureEntriesOnlyProblems(t *testing.T, oracle, name string, r game.ReplacementEffect) (problems []string) {
	t.Helper()
	if len(r.Watches) != 1 || r.Watches[0] != game.EventZoneMove {
		problems = append(problems, fmt.Sprintf("it watches %v, want exactly %s", r.Watches, game.EventZoneMove))
	}
	if r.AppliesTo == nil {
		return append(problems, "it has no AppliesTo")
	}
	switch r.CreatureEntriesOnly {
	case game.CreatureEntriesYours, game.CreatureEntriesNotYours:
	default:
		return append(problems, fmt.Sprintf("its scope %d is not one the check reads", r.CreatureEntriesOnly))
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	srcID := effectstest.SeedReplacementPermanent(g, oracle, name, me)
	withSource := func(f func(src *game.Card)) {
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == srcID {
					f(&g.Battlefield.Cards[i])
				}
			}
		})
	}
	applies := func(ev game.ReplacementEvent) (out bool) {
		withSource(func(src *game.Card) { out = r.AppliesTo(&ev, g, src) })
		return out
	}
	tapsOnly := r.Modification == game.ModifyEntersTapped()
	reached := false
	for _, board := range []bool{false, true} {
		if board {
			t162ReshapeBoard(g)
		}
		for _, s := range g.Seats {
			side := s.ID == me
			if r.CreatureEntriesOnly == game.CreatureEntriesNotYours {
				side = !side
			}
			for _, typeLine := range []string{"Creature — Bear", "Artifact Creature — Golem", "Land Creature — Forest Dryad", "Enchantment Creature — Spirit", "Legendary Creature — Elf", "Creature — Human Wizard Rogue",
				"Land", "Basic Land — Forest", "Artifact", "Enchantment", "Legendary Planeswalker — Jace", "Battle — Siege", "Instant", "Kindred Enchantment — Elf"} {
				creature := strings.Contains(typeLine, "Creature")
				id := effectstest.PushToHand(g, s.ID, "Probe", typeLine)
				for _, tapped := range []bool{false, true} {
					for _, zone := range []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard, game.ZoneExile, game.ZoneLibrary} {
						ev := game.ReplacementEvent{Kind: game.RepEventMove, CardID: id, OldZone: game.ZoneHand, NewZone: zone, EntersTapped: tapped}
						got := applies(ev)
						if got && (!creature || zone != game.ZoneBattlefield || !side) {
							problems = append(problems, fmt.Sprintf("it applies to a %s moving to %s under seat %d", typeLine, zone, t189SeatIndex(g, s.ID)))
						}
						reached = reached || got
						if got && tapped && tapsOnly {
							before := ev
							withSource(func(src *game.Card) {
								if err := r.Replace(&ev, g, src); err != nil {
									problems = append(problems, fmt.Sprintf("its Replace failed: %v", err))
								}
							})
							if !reflect.DeepEqual(before, ev) {
								problems = append(problems, "it declares only \"enters tapped\", but changes an entry already entering tapped")
							}
						}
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
	if !reached {
		problems = append(problems, "it applies to no creature entering, so nothing here shows the probe reaches it")
	}
	return problems
}

func t189SeatIndex(g *game.Game, id uuid.UUID) int {
	for i, s := range g.Seats {
		if s.ID == id {
			return i
		}
	}
	return -1
}

func TestCreatureEntriesOnlyDeclarations(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, r := range spec.Replacements {
			if r.CreatureEntriesOnly == game.CreatureEntriesUndeclared {
				continue
			}
			declared++
			for _, p := range creatureEntriesOnlyProblems(t, spec.OracleID, spec.Name, r) {
				t.Errorf("%s replacement %d (%q) declares CreatureEntriesOnly, but %s", spec.Name, i, r.Label, p)
			}
		}
		for _, grant := range spec.Grants {
			for i, r := range grant.Replacements {
				if r.CreatureEntriesOnly != game.CreatureEntriesUndeclared {
					t.Errorf("%s grant replacement %d (%q) declares CreatureEntriesOnly: a granted row is not read by the check", spec.Name, i, r.Label)
				}
			}
		}
	}
	// Kinjalli's Sunwing, Imposing Sovereign, Curator Beastie, Sage of
	// Fables and Oona's Blackguard at least.
	if declared < 5 {
		t.Errorf("%d declarations found: the test has lost sight of the catalog", declared)
	}
}

// The guard above is only as good as what it catches.
func TestAWrongCreatureEntriesOnlyDeclarationIsCaught(t *testing.T) {
	sunwing := effectstest.OracleByName(t189Sunwing)
	good := effects.B31OpponentsCreaturesEnterTapped("Kinjalli's Sunwing: enters tapped")
	if p := creatureEntriesOnlyProblems(t, sunwing, t189Sunwing, good); len(p) != 0 {
		t.Fatalf("Kinjalli's Sunwing's row is refused: %v", p)
	}
	anyEntry := good
	anyEntry.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield && ok && c.Controller != src.Controller
	}
	wrongSide := good
	wrongSide.CreatureEntriesOnly = game.CreatureEntriesYours
	wrongWatch := good
	wrongWatch.Watches = []game.EventKind{game.EventZoneMove, game.EventETB}
	never := good
	never.AppliesTo = func(*game.ReplacementEvent, *game.Game, *game.Card) bool { return false }
	retaps := good
	retaps.Replace = func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
		ev.EntersTapped = true
		ev.AddCounterAtETB(game.CounterPlusOne, 1)
		return nil
	}
	badScope := good
	badScope.CreatureEntriesOnly = game.CreatureEntryScope(9)
	for name, r := range map[string]game.ReplacementEffect{"any permanent entering": anyEntry, "the wrong side": wrongSide, "a second watch": wrongWatch,
		"never applies": never, "changes a tapped entry": retaps, "an unknown scope": badScope} {
		if p := creatureEntriesOnlyProblems(t, sunwing, t189Sunwing, r); len(p) == 0 {
			t.Errorf("%s: not caught", name)
		}
	}
}
