package testsr

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// restored_face_clause_test.go: a spell cast as another face than the first
// keeps that face's target clause and modes through a restart (#9635).

const (
	rfWearTear       = "9842734c-1eac-4509-a731-4c22017ae586"
	rfRevivalRevenge = "836ecd67-6487-4f3d-9e08-013746be829a"
)

// rfTable is a table at its first main phase with something of every kind
// on it for a target clause to find.
func rfTable(t *testing.T) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats[:2] {
		for _, line := range []string{"Artifact", "Enchantment", "Land", "Legendary Planeswalker — Test",
			"Creature — Test", "Creature — Test", "Artifact Creature — Test"} {
			id := effectstest.PushDiesCreatureForTest(g, p.ID, "A "+line, "", line, 2, 2)
			if strings.Contains(line, "Planeswalker") {
				g.WithWriteLock(func() {
					effectstest.FindBattlefieldCardForTest(g, id).Counters = map[string]int{"loyalty": 5}
				})
			}
		}
		for _, line := range []string{"Creature — Test", "Instant", "Artifact", "Enchantment", "Sorcery"} {
			p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old " + line, TypeLine: line,
				ManaCost: "{1}", Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID})
		}
	}
	g.BumpLayerVersionForTest()
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	return g
}

func rfSplit(p *game.Player, oracle, left, right, line, text string) uuid.UUID {
	return effectstest.S39Split(p, oracle, "hand",
		game.Face{Name: left, TypeLine: line, ManaCost: "{1}", OracleText: text},
		game.Face{Name: right, TypeLine: line, ManaCost: "{1}", OracleText: text})
}

// rfTargets is one legal target for each clause of an announcement.
func rfTargets(g *game.Game, caster uuid.UUID, spec *game.TargetSpec, ms *game.ModeSpec, modes []int) []game.TargetRef {
	var out []game.TargetRef
	steps := game.AnnouncedClauses(spec, ms, modes)
	g.WithWriteLock(func() {
		for _, st := range steps {
			lt := g.LegalTargetsForEffect(game.SourceChooser(caster), &st.Clause)
			used := func(id uuid.UUID) bool {
				return slices.ContainsFunc(out, func(r game.TargetRef) bool { return r.ID == id })
			}
			ref := game.TargetRef{Slot: st.Slot, Mode: st.Mode}
			for _, id := range lt.Cards {
				if !used(id) {
					ref.Kind, ref.ID = game.TargetCard, id
				}
			}
			for _, id := range lt.Players {
				if ref.Kind != game.TargetCard && !used(id) {
					ref.Kind, ref.ID = game.TargetPlayer, id
				}
			}
			if ref.ID != uuid.Nil {
				out = append(out, ref)
			}
		}
	})
	return out
}

func rfItem(t *testing.T, g *game.Game, spell uuid.UUID) *game.StackItem {
	t.Helper()
	it := g.StackMeta[spell]
	if it == nil {
		t.Fatal("the spell is not on the stack")
	}
	return it
}

// rfSame checks that every target of the spell is as legal after a restart
// as it was before, and that the chosen modes read the same.
func rfSame(t *testing.T, g *game.Game, spell uuid.UUID) *game.Game {
	t.Helper()
	r := rfRestart(t, g)
	was, now := rfItem(t, g, spell), rfItem(t, r, spell)
	for _, ref := range was.Targets {
		var before, after, good, stillGood bool
		g.WithWriteLock(func() { before, good = g.TargetStillLegalForEffect(was, ref), was.TargetClauseBeneficial(ref) })
		r.WithWriteLock(func() { after, stillGood = r.TargetStillLegalForEffect(now, ref), now.TargetClauseBeneficial(ref) })
		if before != after || good != stillGood {
			t.Errorf("target slot %d mode %d: legal %v, after the restart %v (beneficial %v, %v)", ref.Slot, ref.Mode, before, after, good, stillGood)
		}
	}
	if a, b := was.ModeLabels(), now.ModeLabels(); !slices.Equal(a, b) {
		t.Errorf("modes %q, after the restart %q", a, b)
	}
	return r
}

func rfFizzled(g *game.Game) bool {
	return slices.ContainsFunc(g.Events, func(ev game.Event) bool { return ev.Kind == game.EventFizzle })
}

// Every catalog entry of a second face with targets or modes: a split
// card's right half, an aftermath half, an adventure, an omen, a modal
// double-faced card's back, a prepared spell. Each is cast as that face.
func TestEverySecondFaceKeepsItsClausesThroughARestart(t *testing.T) {
	cast, both := 0, 0
	for _, spec := range effects.All() {
		base, isBack := strings.CutSuffix(spec.OracleID, "#1")
		if !isBack || (spec.Targets == nil && spec.Modes == nil) {
			continue
		}
		front, _ := effects.Lookup(base)
		g := rfTable(t)
		me := g.Seats[0]
		id := rfSplit(me, base, "Front", "Back", "Sorcery", "")
		params := game.CastSpellParams{Face: 1, TargetsStamped: true}
		if spec.Modes != nil {
			for m := range max(1, spec.Modes.Min) {
				params.Modes = append(params.Modes, m)
			}
		}
		params.Targets = rfTargets(g, me.ID, spec.Targets, spec.Modes, params.Modes)
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Logf("%s: not cast by this test: %v", spec.Name, err)
			continue
		}
		cast++
		if front.Targets != nil {
			both++
		}
		t.Run(spec.Name, func(t *testing.T) { rfSame(t, g, id) })
	}
	t.Logf("%d second faces cast, %d with targets on the first face too", cast, both)
	if cast < 40 {
		t.Errorf("only %d second faces cast", cast)
	}
}

// Wear // Tear on an enchantment, and fused, resolve after a restart.
func TestWearTearResolvesAfterARestart(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params game.CastSpellParams
		slots  []string
	}{
		{"wear", game.CastSpellParams{}, []string{"A Artifact"}},
		{"tear", game.CastSpellParams{Face: 1}, []string{"A Enchantment"}},
		{"fused", game.CastSpellParams{Fuse: true}, []string{"A Artifact", "A Enchantment"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := rfTable(t)
			me, foe := g.Seats[0], g.Seats[1]
			id := rfSplit(me, rfWearTear, "Wear", "Tear", "Instant", "Fuse (You may cast one or both halves of this card from your hand.)")
			var targets []uuid.UUID
			tc.params.TargetsStamped = true
			for i, name := range tc.slots {
				for _, c := range g.Battlefield.Cards {
					if c.Name == name && c.Controller == foe.ID {
						tc.params.Targets = append(tc.params.Targets, game.TargetRef{Kind: game.TargetCard, ID: c.InstanceID, Slot: i})
						targets = append(targets, c.InstanceID)
					}
				}
			}
			if err := g.CastSpell(me.ID, id, tc.params); err != nil {
				t.Fatal(err)
			}
			r := rfSame(t, g, id)
			effectstest.PassPriorityAroundTable(t, r)
			if rfFizzled(r) {
				t.Error("countered with no legal targets")
			}
			for _, id := range targets {
				if effectstest.FindBattlefieldCardForTest(r, id) != nil {
					t.Error("the target is still on the battlefield")
				}
			}
		})
	}
}

// Revenge targets an opponent, Revival a card in a graveyard; a copy of
// Revenge keeps the clause too, and every card on the stack keeps its
// object epoch.
func TestRevengeAndItsCopyResolveAfterARestart(t *testing.T) {
	g := rfTable(t)
	me, foe := g.Seats[0], g.Seats[1]
	id := rfSplit(me, rfRevivalRevenge, "Revival", "Revenge", "Sorcery", "")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Face: 1,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: foe.ID}}}); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(id, me.ID, false, nil); err != nil {
			t.Fatal(err)
		}
	})
	if len(g.Stack.Cards) != 2 {
		t.Fatalf("%d spells on the stack, want the spell and its copy", len(g.Stack.Cards))
	}
	for i := range g.Stack.Cards {
		g.Stack.Cards[i].ObjectEpoch += 40 + i
	}
	r := g
	for _, c := range g.Stack.Cards {
		r = rfSame(t, g, c.InstanceID)
	}
	for i, c := range g.Stack.Cards {
		if got := r.Stack.Cards[i]; got.InstanceID != c.InstanceID || got.ObjectEpoch != c.ObjectEpoch {
			t.Errorf("stack card %d: epoch %d, want %d", i, got.ObjectEpoch, c.ObjectEpoch)
		}
	}
	mine, theirs := me.Life, foe.Life
	effectstest.PassPriorityAroundTable(t, r)
	if rfFizzled(r) {
		t.Error("countered with no legal targets")
	}
	if r.Seats[0].Life != mine*4 || r.Seats[1].Life != theirs/4 {
		t.Errorf("life %d and %d, want %d and %d", r.Seats[0].Life, r.Seats[1].Life, mine*4, theirs/4)
	}
}

// Ertai's Meddling puts the exiled spell back from its saved record, with
// no restart at all: Tear still wants an enchantment.
func TestTearDelayedByErtaisMeddlingKeepsItsClause(t *testing.T) {
	g := rfTable(t)
	me, foe := g.Seats[0], g.Seats[1]
	tear := rfSplit(me, rfWearTear, "Wear", "Tear", "Instant", "")
	var target uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "A Enchantment" && c.Controller == foe.ID {
			target = c.InstanceID
		}
	}
	if err := g.CastSpell(me.ID, tear, game.CastSpellParams{Face: 1, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Fatal(err)
	}
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.CastXSpell(t, g, "Ertai's Meddling", "Instant", "609c529a-b3b3-46d5-b9d0-ae0117507d6e", "{X}{U}", 1, effectstest.CardRefs(tear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if rfFizzled(g) || effectstest.FindBattlefieldCardForTest(g, target) != nil {
		t.Errorf("Tear came back without its own clause (fizzled %v)", rfFizzled(g))
	}
}

// rfRestart is a server restart: the restore point through JSON and back.
func rfRestart(t *testing.T, g *game.Game) *game.Game {
	t.Helper()
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var s game.GameSnapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	r, err := s.RestoreStrict()
	if err != nil {
		t.Fatal(err)
	}
	return r
}
