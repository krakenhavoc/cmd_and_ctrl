package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #6677, #6678: Options.KeepManaSources names the sources a cast's move
// asks the auto-tapper to leave alone, highest price first and each only
// while the cast stays affordable without it. With no hook no move names
// any, and the engine pays a locked cast from the rest.
func TestKeepManaSourcesLocksWhatTheCastCanSpare(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	bear := handCard(active, creature("Grizzly Bears", "{1}{G}", 2, 2))
	forest := battlefieldCard(g, active, basic("Forest", "Forest"))
	elves := battlefieldCard(g, active, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1, OracleID: oracleLlanowarElves})
	mountain := battlefieldCard(g, active, basic("Mountain", "Mountain"))
	advanceTo(t, g, game.StepPrecombatMain)

	castOf := func(moves []legal.Move) legal.Move {
		t.Helper()
		for _, m := range moves {
			if m.Source == bear && m.Type == legal.TypeCastSpell {
				return m
			}
		}
		t.Fatalf("no cast of Grizzly Bears offered: %v", labels(moves))
		return legal.Move{}
	}

	if got := lockedSources(t, castOf(legal.EnumerateFor(g, active.ID))); len(got) != 0 {
		t.Fatalf("without the hook the cast locks nothing, got %v", got)
	}

	// The Elves are worth keeping, and so (less) is the Mountain; the
	// Forest is not. The cast can spare the Elves, but not the Elves and
	// the Mountain both.
	price := map[uuid.UUID]float64{elves: 1, mountain: 0.5, forest: 0}
	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		KeepManaSources: func(cast legal.ManaKeepCast, c legal.TargetCandidate) float64 {
			if cast.Spell != bear || cast.Mana != "{1}{G}" {
				return 0
			}
			return price[c.ID]
		},
	})
	m := castOf(moves)
	got := lockedSources(t, m)
	if len(got) != 1 || got[0] != elves {
		t.Fatalf("locked_sources = %v, want only the Elves %v", got, elves)
	}
	// Every move the hook shaped is one the engine accepts.
	dispatchAll(t, g, active.ID, moves)

	if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: active.ID, Caller: active.ID, Params: m.Params}); err != nil {
		t.Fatalf("the locked cast must be one the engine accepts: %v", err)
	}
	tapped := map[uuid.UUID]bool{}
	for _, c := range g.Battlefield.Cards {
		tapped[c.InstanceID] = c.Tapped
	}
	if tapped[elves] || !tapped[forest] || !tapped[mountain] {
		t.Errorf("after the cast: Elves tapped %v, Forest %v, Mountain %v; want the lands paying and the Elves untapped",
			tapped[elves], tapped[forest], tapped[mountain])
	}
}

func lockedSources(t *testing.T, m legal.Move) []uuid.UUID {
	t.Helper()
	var p struct {
		LockedSources []string `json:"locked_sources"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	var out []uuid.UUID
	for _, s := range p.LockedSources {
		out = append(out, uuid.MustParse(s))
	}
	return out
}

// Sources priced exactly the same are one group, locked whole or not at
// all: a held card's reserve that the cast cannot spare in full is not
// half kept, and the next group is still tried.
func TestKeepManaSourcesLocksAGroupWholeOrNotAtAll(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	bear := handCard(active, creature("Grizzly Bears", "{1}{G}", 2, 2))
	forest := battlefieldCard(g, active, basic("Forest", "Forest"))
	elves := battlefieldCard(g, active, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1, OracleID: oracleLlanowarElves})
	mountain := battlefieldCard(g, active, basic("Mountain", "Mountain"))
	advanceTo(t, g, game.StepPrecombatMain)

	// The Forest and the Mountain are one reserve: locking both leaves
	// only the Elves, so neither is locked, and the Elves after them are.
	price := map[uuid.UUID]float64{forest: 2, mountain: 2, elves: 1}
	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		KeepManaSources: func(_ legal.ManaKeepCast, c legal.TargetCandidate) float64 { return price[c.ID] },
	})
	for _, m := range moves {
		if m.Source != bear || m.Type != legal.TypeCastSpell {
			continue
		}
		if got := lockedSources(t, m); len(got) != 1 || got[0] != elves {
			t.Errorf("locked_sources = %v, want only the Elves %v: a group the cast cannot spare is not half locked", got, elves)
		}
		return
	}
	t.Fatalf("no cast of Grizzly Bears offered: %v", labels(moves))
}

// A lock never makes the payment dearer: keeping the Mountain would
// leave the Forest and a Treasure to pay {1}{G}, so the Treasure would
// be cracked to keep a land untapped, and the Mountain is not locked.
func TestKeepManaSourcesNeverCracksATreasureForALock(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	bear := handCard(active, creature("Grizzly Bears", "{1}{G}", 2, 2))
	battlefieldCard(g, active, basic("Forest", "Forest"))
	mountain := battlefieldCard(g, active, basic("Mountain", "Mountain"))
	battlefieldCard(g, active, game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []game.ManaAbilityShape{{
		TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
	}}})
	advanceTo(t, g, game.StepPrecombatMain)

	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		KeepManaSources: func(_ legal.ManaKeepCast, c legal.TargetCandidate) float64 {
			if c.ID == mountain {
				return 1
			}
			return 0
		},
	})
	for _, m := range moves {
		if m.Source != bear || m.Type != legal.TypeCastSpell {
			continue
		}
		if got := lockedSources(t, m); len(got) != 0 {
			t.Errorf("locked_sources = %v, want none: keeping the Mountain would crack the Treasure", got)
		}
		return
	}
	t.Fatalf("no cast of Grizzly Bears offered: %v", labels(moves))
}
