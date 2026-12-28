package testsex

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// facedown_faults_cards_test.go — face-down permanents against cards that
// move them, take their abilities or end the game around them.

// fdFaultCast casts a real catalog card at one card and resolves it.
func fdFaultCast(t *testing.T, g *game.Game, name, typeLine string, target uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, name, typeLine, entryFilterOracle(t, name),
		[]game.TargetRef{{Kind: game.TargetCard, ID: target}})
	effectstest.PassPriorityAroundTable(t, g)
}

// fdFaultZone is the zone holding the one card of that name.
func fdFaultZone(g *game.Game, name string) game.ZoneKind {
	zones := []*game.Zone{g.Battlefield, g.Exile, g.Stack}
	for _, p := range g.Seats {
		zones = append(zones, p.Graveyard, p.Hand, p.Library)
	}
	for _, z := range zones {
		for _, c := range z.Cards {
			if c.Name == name {
				return z.Kind
			}
		}
	}
	return ""
}

// CR 304.4, CR 307.4: a manifested instant or sorcery that would come back
// to the battlefield remains in the zone it was put into. A manifested
// permanent card comes back face up.
func TestAManifestedInstantOrSorceryDoesNotComeBack(t *testing.T) {
	for _, tc := range []struct {
		typeLine      string
		blink, revive game.ZoneKind
	}{
		{"Instant", game.ZoneExile, game.ZoneGraveyard},
		{"Sorcery", game.ZoneExile, game.ZoneGraveyard},
		{"Artifact", game.ZoneBattlefield, game.ZoneBattlefield},
	} {
		hidden := game.Card{Name: "Hidden Card", TypeLine: tc.typeLine, ManaCost: "{U}"}

		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		fdFaultCast(t, g, "Cloudshift", "Instant", effectstest.ManifestTop(t, g, me, hidden))
		if got := fdFaultZone(g, hidden.Name); got != tc.blink {
			t.Errorf("Cloudshift on a manifested %s left it in %q, want %q", tc.typeLine, got, tc.blink)
		}

		g = effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me = g.Seats[g.Turn.ActiveSeat]
		id := effectstest.ManifestTop(t, g, me, hidden)
		fdFaultCast(t, g, "Supernatural Stamina", "Instant", id)
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(id); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if got := fdFaultZone(g, hidden.Name); got != tc.revive {
			t.Errorf("Supernatural Stamina on a manifested %s left it in %q, want %q", tc.typeLine, got, tc.revive)
		}
	}
}

// CR 701.58a, CR 613.1f: a cloaked creature's ward {2} is an ability like
// any other. An effect that takes all its abilities takes the ward, and a
// trigger an Aura gives it is there beside the ward.
func TestACloakedCreaturesWardIsOneAbilityAmongOthers(t *testing.T) {
	for _, tc := range []struct {
		aura string
		want []string
	}{
		{"", []string{"Ward {2}"}},
		{"Darksteel Mutation", nil},
		{"Kenrith's Transformation", nil},
		{"Sixth Sense", []string{"Ward {2}", "Sixth Sense — you may draw a card"}},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		var id uuid.UUID
		g.WithWriteLock(func() {
			me.Library.Cards[len(me.Library.Cards)-1].TypeLine = "Creature — Bear"
			var err error
			if id, err = g.CloakForEffect(me.ID); err != nil {
				t.Fatal(err)
			}
		})
		if tc.aura != "" {
			effectstest.PushAuraOnLand(t, g, me.ID, tc.aura, entryFilterOracle(t, tc.aura), id)
		}
		g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok {
			t.Fatal("no cloaked creature")
		}
		var got []string
		for _, trig := range game.TriggersForCard(c) {
			got = append(got, trig.Key)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("with %q the cloaked creature's triggers are %q, want %q", tc.aura, got, tc.want)
		}
	}
}

// CR 701.40b: a manifested creature card with no mana cost can't be turned
// face up for it. One that costs {0} can.
func TestAManifestedCreatureWithNoManaCostStaysFaceDown(t *testing.T) {
	for _, tc := range []struct {
		card game.Card
		up   bool
	}{
		{game.Card{Name: "Dryad Arbor", TypeLine: "Land Creature — Forest Dryad", Power: 1, Toughness: 1}, false},
		{game.Card{Name: "Ornithopter", TypeLine: "Artifact Creature — Thopter", ManaCost: "{0}", Toughness: 2}, true},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		id := effectstest.ManifestTop(t, g, me, tc.card)
		err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true})
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok || (err == nil) != tc.up || c.FaceDown == tc.up {
			t.Errorf("turning up a manifested %s: err %v, still face down %v, want up %v", tc.card.Name, err, c.FaceDown, tc.up)
		}
	}
}

// fdFaultLogNames reports whether the log a spectator reads has a line
// that names the card.
func fdFaultLogNames(g *game.Game, name string) bool {
	for _, e := range protocol.ViewOfGameFor(g, protocol.SpectatorViewerID).Log {
		if strings.Contains(e.Text, name) {
			return true
		}
	}
	return false
}

// CR 708.9: a player who leaves reveals the face-down permanents they own,
// whoever controls them, and nobody else's.
func TestALeaversFaceDownPermanentIsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.ManifestTop(t, g, opp, game.Card{Name: "Hidden Angel", TypeLine: "Creature — Angel", ManaCost: "{4}{W}"})
	mine := effectstest.ManifestTop(t, g, me, game.Card{Name: "Hidden Demon", TypeLine: "Creature — Demon", ManaCost: "{4}{B}"})
	fdFaultCast(t, g, "Act of Treason", "Sorcery", theirs)
	if err := g.Concede(opp.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := effectstest.BattlefieldCard(g, theirs); ok {
		t.Fatal("the leaver's creature stayed")
	}
	if !fdFaultLogNames(g, "Hidden Angel") {
		t.Error("the leaver's face-down creature was not revealed")
	}
	if fdFaultLogNames(g, "Hidden Demon") || fdLookView(t, g, g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)].ID.String(), mine).FaceVisible {
		t.Error("another player's face-down creature was revealed too")
	}
}

// CR 708.9: a face-down spell is revealed when its owner leaves.
func TestALeaversFaceDownSpellIsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	spell := effectstest.HandCardFull(me, "Aerie Bowmasters", "Creature — Dog Archer", "{2}{G}{G}", effectstest.AerieBowmastersOracle, []string{"G"})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{AlternativeCost: "megamorph"}); err != nil {
		t.Fatal(err)
	}
	if fdFaultLogNames(g, "Aerie Bowmasters") {
		t.Fatal("the spell was named as it was cast")
	}
	if err := g.Concede(me.ID); err != nil {
		t.Fatal(err)
	}
	if !fdFaultLogNames(g, "Aerie Bowmasters") {
		t.Error("the leaver's face-down spell was not revealed")
	}
}

// CR 708.9: every face-down permanent is revealed as the game ends.
func TestFaceDownPermanentsAreRevealedAsTheGameEnds(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	stays := effectstest.ManifestTop(t, g, me, effectstest.BearCard())
	for _, p := range g.Seats {
		if p.ID != me.ID {
			if err := g.Concede(p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if g.State != game.StateEnded {
		t.Fatalf("the game is %s", g.State)
	}
	if !fdLookView(t, g, protocol.SpectatorViewerID, stays).FaceVisible {
		t.Error("a face-down creature is still hidden after the game")
	}
}

// CR 708.2, CR 707.2: ward {2} is one of the characteristics a cloaked
// creature has, so a copy of it has ward too, and so has a copy of that
// copy. A manifested creature has no ward to copy.
func TestACopyOfACloakedCreatureHasWard(t *testing.T) {
	for _, cloaked := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		var from uuid.UUID
		if cloaked {
			g.WithWriteLock(func() {
				var err error
				if from, err = g.CloakForEffect(me.ID); err != nil {
					t.Fatal(err)
				}
			})
		} else {
			from = effectstest.ManifestTop(t, g, me, game.Card{Name: "Hidden Card", TypeLine: "Artifact"})
		}
		want := 0
		if cloaked {
			want = 1
		}
		for _, what := range []string{"copy", "copy of the copy"} {
			seen := map[uuid.UUID]bool{}
			for _, c := range g.Battlefield.Cards {
				seen[c.InstanceID] = true
			}
			fdFaultCast(t, g, "Quasiduplicate", "Sorcery", from)
			from = uuid.Nil
			for _, c := range g.Battlefield.Cards {
				if !seen[c.InstanceID] {
					from = c.InstanceID
				}
			}
			c, ok := effectstest.BattlefieldCard(g, from)
			if !ok {
				t.Fatalf("cloaked %v: no %s", cloaked, what)
			}
			if c.FaceDown || c.Name != "" || c.Power != 2 || c.Toughness != 2 {
				t.Errorf("cloaked %v: the %s is %q %d/%d, face down %v; want a nameless face-up 2/2",
					cloaked, what, c.Name, c.Power, c.Toughness, c.FaceDown)
			}
			if got := len(game.TriggersForCard(c)); got != want {
				t.Errorf("cloaked %v: the %s has %d triggered abilities, want %d", cloaked, what, got, want)
			}
		}
		if !cloaked {
			continue
		}
		// An opponent who can't pay loses the spell.
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		bolt := effectstest.HandCardFull(opp, "Lightning Bolt", "Instant", "", entryFilterOracle(t, "Lightning Bolt"), []string{"R"})
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
		if err := g.CastSpell(opp.ID, bolt, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: from}}}); err != nil {
			t.Fatal(err)
		}
		if n := len(g.Stack.Cards); n == 0 {
			t.Fatal("no Lightning Bolt on the stack")
		}
		wards := 0
		for _, it := range g.StackMeta {
			if it.SourceCardID == from {
				wards++
			}
		}
		if wards != 1 {
			t.Errorf("%d ward triggers on the stack for the copy, want 1", wards)
		}
	}
}
