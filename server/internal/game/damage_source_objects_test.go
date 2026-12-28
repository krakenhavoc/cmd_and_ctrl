package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// damage_source_objects_test.go — #9707: the sources of damage CR 609.7a
// lets a player choose that are not in the card index.

// referredBy puts a triggered ability of `source` on the stack.
func referredBy(g *Game, controller, source uuid.UUID) {
	g.WithWriteLock(func() {
		if g.StackMeta == nil {
			g.StackMeta = map[uuid.UUID]*StackItem{}
		}
		id := uuid.New()
		g.StackMeta[id] = &StackItem{ID: id, Kind: StackItemTriggered, Controller: controller, SourceCardID: source}
	})
}

// ceasedToken makes a red token, destroys it and lets it cease to exist
// (CR 704.5d).
func ceasedToken(t *testing.T, g *Game, owner *Player) uuid.UUID {
	t.Helper()
	id := pushColouredCreature(g, owner, "Devil", []string{"R"})
	findBattlefieldCard(g, id).TypeLine = "Token Creature — Devil"
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	g.WithWriteLock(func() {
		if g.findCardZoneLocked(id) != nil {
			t.Fatal("setup: the token is still in a zone")
		}
	})
	return id
}

func sourceCandidates(g *Game, controller uuid.UUID, qs ...PermanentQuery) (out []uuid.UUID) {
	g.WithWriteLock(func() { out = g.damageSourceCandidatesLocked(qs, controller) })
	return out
}

// "a face-up object in the command zone": the emblem and the cards that
// share its container are offered, a face-down hidden agenda is not, even
// when something on the stack refers to it, and nothing can look it up.
func TestFaceUpCommandObjectsAreDamageSources(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	push := func(name, line string, down bool) uuid.UUID {
		c := NewCard(name, opp.ID)
		c.TypeLine, c.FaceDown = line, down
		opp.Emblems.PushTop(c)
		return c.InstanceID
	}
	up := []uuid.UUID{
		push("Chandra emblem", "", false),
		push("Power Play", "Conspiracy", false),
		push("All in Good Time", "Scheme", false),
	}
	agenda := push("Double Stroke", "Conspiracy", true)
	referredBy(g, opp.ID, agenda)

	all := sourceCandidates(g, uuid.Nil)
	for _, id := range up {
		if !slices.Contains(all, id) {
			t.Errorf("candidates miss %v", id)
		}
	}
	if slices.Contains(all, agenda) {
		t.Error("a face-down conspiracy is offered")
	}
	if theirs := sourceCandidates(g, opp.ID); !slices.Contains(theirs, up[0]) {
		t.Error("an emblem is not a source its owner controls (CR 114.2)")
	}
	if mine := sourceCandidates(g, me.ID); slices.Contains(mine, up[0]) {
		t.Error("an opponent's emblem is a source I control")
	}
	// CR 114.3: an emblem has no colour.
	if reds := sourceCandidates(g, uuid.Nil, PermanentQuery{Colors: []string{"R"}}); slices.Contains(reds, up[0]) {
		t.Error("an emblem is a red source")
	}
	g.WithWriteLock(func() {
		if ref, zone, ok := g.DamageSourceRefLocked(up[0]); !ok || zone != ZoneCommand || ref.ID != up[0] {
			t.Errorf("emblem ref %+v %v %v", ref, zone, ok)
		}
		if _, _, ok := g.DamageSourceRefLocked(agenda); ok {
			t.Error("a face-down conspiracy can be pinned as a source")
		}
		if c, ok := g.DamageSourceObjectLocked(agenda); ok {
			t.Errorf("a face-down conspiracy is named: %q", c.Name)
		}
	})
}

// A token that has ceased to exist is a source while something refers to
// it, judged by the colour and controller it last had.
func TestACeasedTokenIsADamageSourceWhileReferredTo(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	devil := ceasedToken(t, g, opp)
	if slices.Contains(sourceCandidates(g, uuid.Nil), devil) {
		t.Error("offered with nothing referring to it")
	}
	referredBy(g, opp.ID, devil)
	for name, tc := range map[string]struct {
		got  []uuid.UUID
		want bool
	}{
		"any":            {sourceCandidates(g, uuid.Nil), true},
		"red":            {sourceCandidates(g, uuid.Nil, PermanentQuery{Colors: []string{"R"}}), true},
		"blue":           {sourceCandidates(g, uuid.Nil, PermanentQuery{Colors: []string{"U"}}), false},
		"opp controlled": {sourceCandidates(g, opp.ID), true},
		"I control":      {sourceCandidates(g, me.ID), false},
	} {
		if slices.Contains(tc.got, devil) != tc.want {
			t.Errorf("%s: offered %v, want %v", name, !tc.want, tc.want)
		}
	}
	g.WithWriteLock(func() {
		c, ok := g.DamageSourceObjectLocked(devil)
		if !ok || c.Name != "Devil" || c.Controller != opp.ID || !slices.Equal(c.Colors, []string{"R"}) || c.Power != 2 {
			t.Errorf("shown as %+v (%v), want the red 2/2 Devil", c, ok)
		}
		for _, p := range g.Seats {
			if !c.IsKnownTo(p.ID) {
				t.Errorf("%s can't see it", p.Name)
			}
		}
	})
}

// CR 708.2: a permanent that was face down as it last existed has no name
// to give.
func TestAVanishedFaceDownPermanentIsNotNamed(t *testing.T) {
	under := printedValuesOf(Card{Name: "Exalted Angel", TypeLine: "Creature — Angel"})
	c := vanishedPermanentCard(uuid.New(), PermanentInfo{Characteristic: Characteristic{Types: []string{"Creature"}}, Copiable: &under, Power: 2, Toughness: 2})
	if c.Name != "A face-down permanent" || c.TypeLine != "Creature" || c.OracleID != "" {
		t.Errorf("shown as %q, %q, %q", c.Name, c.TypeLine, c.OracleID)
	}
}

// A shield on a source outside the card index stops its damage, after a
// restore too, and no other source's.
func TestAShieldFromASourceInNoZoneStopsItsDamage(t *testing.T) {
	for _, kind := range []string{"emblem", "token"} {
		t.Run(kind, func(t *testing.T) {
			g := newActiveGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			other := pushColouredCreature(g, opp, "Other", []string{"R"})
			var src uuid.UUID
			if kind == "token" {
				src = ceasedToken(t, g, opp)
			} else {
				c := NewCard("Chandra emblem", opp.ID)
				c.TypeLine = ""
				opp.Emblems.PushTop(c)
				src = c.InstanceID
			}
			refractionTrap(t, g, me, src, 3)
			r := strictRestore(t, g)
			start := lifeOf(r, me.ID)
			r.WithWriteLock(func() {
				for _, id := range []uuid.UUID{other, src} {
					if err := r.DealDamageToPlayerForEffect(id, me.ID, 3); err != nil {
						t.Fatal(err)
					}
				}
			})
			if got := lifeOf(r, me.ID); got != start-3 {
				t.Errorf("life %d, want %d: only the chosen source's 3 is prevented", got, start-3)
			}
		})
	}
}
