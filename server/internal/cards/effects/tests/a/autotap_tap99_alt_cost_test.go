package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// autotap_tap99_alt_cost_test.go — tap99: the auto-tapper beside
// alternative costs (CR 118.9). The held-card tests are guards: a held card
// that is free (Fierce Guardianship with a commander out, Force of Will with
// a blue card to exile) or cheaper by evoke must not cost a held Bolt its
// Mountain, in any order the lands were played.

func tap99Board(t *testing.T, commanderOut bool, lands ...string) (*game.Game, *game.Player, map[string][]uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", []string{"U", "R", "W", "B", "G"})
	if commanderOut {
		g.WithWriteLock(func() {
			id := effectstest.FreeSpellPermanent(g, me.ID, "Board Commander", "Legendary Creature — Elemental")
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].IsCommander = true
				}
			}
		})
	}
	ids := map[string][]uuid.UUID{}
	for _, name := range lands {
		ids[name] = append(ids[name], effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false))
	}
	return g, me, ids
}

func tap99Tapped(g *game.Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if c, ok := effectstest.AangCardOnBF(g, id); ok && c.Tapped {
			n++
		}
	}
	return n
}

// A held card that is free (Fierce Guardianship with a commander
// out, Force of Will with a blue card to pitch) is not a reason to keep
// its printed colour over a held Bolt's.
func TestTap99HeldFreeCardDoesNotKeepItsPrintedColour(t *testing.T) {
	for _, order := range [][]string{{"Island", "Mountain"}, {"Mountain", "Island"}} {
		for _, free := range []string{"Fierce Guardianship", "Force of Will"} {
			t.Run(free+"/"+order[0], func(t *testing.T) {
				g, me, ids := tap99Board(t, true, order...)
				effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
				switch free {
				case "Fierce Guardianship":
					effectstest.HandCardFull(me, free, "Instant", "{2}{U}", effectstest.FierceGuardianshipOracle, []string{"U"})
				case "Force of Will":
					effectstest.HandCardFull(me, free, "Instant", "{3}{U}{U}", effectstest.ForceOfWillOracle, []string{"U"})
					effectstest.HandCardFull(me, "Pitch Fodder", "Creature — Leviathan", "{6}{U}{U}", "", []string{"U"})
				}
				spell := effectstest.HandSpell(me, "Probe Rock", "Artifact", "{1}")
				if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
					t.Fatalf("cast: %v", err)
				}
				if tap99Tapped(g, ids["Mountain"]) != 0 {
					t.Errorf("the Mountain paid {1}: the held Bolt is left uncastable while %s is free", free)
				}
			})
		}
	}
}

// A held Mulldrifter is castable for its evoke {2}{U}; with a
// printed {4}{U} out of reach, the payment should still keep the evoke.
func TestTap99HeldEvokeKept(t *testing.T) {
	g, me, ids := tap99Board(t, false, "Island", "Mountain", "Mountain", "Mountain")
	effectstest.HandCardFull(me, "Mulldrifter", "Creature — Elemental", "{4}{U}", effectstest.MulldrifterOracle, []string{"U"})
	spell := effectstest.HandSpell(me, "Probe Rock", "Artifact", "{1}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if tap99Tapped(g, ids["Island"]) != 0 {
		t.Error("the Island paid {1}: the held Mulldrifter's evoke {2}{U} is lost")
	}
}

// The claimed cost is what the auto-tapper pays (CR 118.9), and the stack
// says which cost it was in the card's words: the item carries the offer's
// clause, and so does the wire. Before tap99 the stack chip printed the
// wire key, which for a granted offer reads "granted-cost".
func TestTap99AutoTapPaysTheClaimedCostAndTheStackNamesIt(t *testing.T) {
	cases := []struct {
		name, card, typ, cost, oracle, key, label string
		islands, wantTapped                       int
	}{
		{"evoke", "Mulldrifter", "Creature — Elemental", "{4}{U}", effectstest.MulldrifterOracle, "evoke", "Evoke {2}{U}", 5, 3},
		{"overload", "Cyclonic Rift", "Instant", "{1}{U}", effectstest.CyclonicRiftOracle, "overload", "Overload {6}{U}", 8, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lands := make([]string, tc.islands)
			for i := range lands {
				lands[i] = "Island"
			}
			g, me, ids := tap99Board(t, false, lands...)
			card := effectstest.HandCardFull(me, tc.card, tc.typ, tc.cost, tc.oracle, []string{"U"})
			if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AutoTap: true, AlternativeCost: tc.key}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			if n := tap99Tapped(g, ids["Island"]); n != tc.wantTapped {
				t.Errorf("tapped %d Islands, want %d", n, tc.wantTapped)
			}
			item := g.StackItemForEffect(card)
			if item == nil || item.AltCost != tc.key || item.AltCostLabel != tc.label {
				t.Fatalf("stack item = %+v, want alt cost %q labelled %q", item, tc.key, tc.label)
			}
			v := protocol.ViewOfGameFor(g, me.ID.String())
			found := false
			for _, si := range v.StackItems {
				if si.SourceCardID == card.String() {
					found = true
					if si.AltCost != tc.key || si.AltCostLabel != tc.label {
						t.Errorf("wire item alt_cost %q label %q, want %q %q", si.AltCost, si.AltCostLabel, tc.key, tc.label)
					}
				}
			}
			if !found {
				t.Error("the spell is not on the wire's stack")
			}
		})
	}
}

// An ordinary cast carries no label.
func TestTap99PrintedCastHasNoAltCostLabel(t *testing.T) {
	g, me, _ := tap99Board(t, false, "Island", "Island", "Island", "Island", "Island")
	card := effectstest.HandCardFull(me, "Mulldrifter", "Creature — Elemental", "{4}{U}", effectstest.MulldrifterOracle, []string{"U"})
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if item := g.StackItemForEffect(card); item == nil || item.AltCost != "" || item.AltCostLabel != "" {
		t.Errorf("printed cast item = %+v, want no alternative cost", item)
	}
}

func tap99Perms(a []string) [][]string {
	if len(a) <= 1 {
		return [][]string{append([]string(nil), a...)}
	}
	var out [][]string
	seen := map[string]bool{}
	for i := range a {
		rest := append(append([]string(nil), a[:i]...), a[i+1:]...)
		for _, p := range tap99Perms(rest) {
			q := append([]string{a[i]}, p...)
			k := ""
			for _, s := range q {
				k += s + ","
			}
			if !seen[k] {
				seen[k] = true
				out = append(out, q)
			}
		}
	}
	return out
}

func TestTap99HeldEvokeBesideTwoBolts(t *testing.T) {
	for _, order := range tap99Perms([]string{"Island", "Island", "Mountain", "Mountain", "Swamp"}) {
		g, me, ids := tap99Board(t, false, order...)
		effectstest.HandCardFull(me, "Mulldrifter", "Creature — Elemental", "{4}{U}", effectstest.MulldrifterOracle, []string{"U"})
		effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
		effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
		spell := effectstest.HandSpell(me, "Probe Rock", "Artifact", "{2}")
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		if tap99Tapped(g, ids["Island"]) == 2 || tap99Tapped(g, ids["Mountain"]) > 0 {
			t.Errorf("%v: Islands %d, Mountains %d, Swamp %d tapped", order, tap99Tapped(g, ids["Island"]), tap99Tapped(g, ids["Mountain"]), tap99Tapped(g, ids["Swamp"]))
		}
	}
}

func TestTap99HeldFreeGuardianshipBesideBoltAndSwords(t *testing.T) {
	for _, order := range tap99Perms([]string{"Island", "Island", "Mountain", "Plains"}) {
		g, me, ids := tap99Board(t, true, order...)
		effectstest.HandCardFull(me, "Fierce Guardianship", "Instant", "{2}{U}", effectstest.FierceGuardianshipOracle, []string{"U"})
		effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
		effectstest.HandCardFull(me, "Swords to Plowshares", "Instant", "{W}", "", []string{"W"})
		spell := effectstest.HandSpell(me, "Probe Rock", "Artifact", "{1}")
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		if tap99Tapped(g, ids["Island"]) == 0 {
			t.Errorf("%v: Islands %d, Mountain %d, Plains %d tapped", order, tap99Tapped(g, ids["Island"]), tap99Tapped(g, ids["Mountain"]), tap99Tapped(g, ids["Plains"]))
		}
	}
}

func TestTap99HeldFreeGuardianshipFourColours(t *testing.T) {
	bad := 0
	perms := tap99Perms([]string{"Island", "Mountain", "Plains", "Swamp"})
	for _, order := range perms {
		g, me, ids := tap99Board(t, true, order...)
		effectstest.HandCardFull(me, "Fierce Guardianship", "Instant", "{2}{U}", effectstest.FierceGuardianshipOracle, []string{"U"})
		effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
		effectstest.HandCardFull(me, "Swords to Plowshares", "Instant", "{W}", "", []string{"W"})
		effectstest.HandCardFull(me, "Duress", "Sorcery", "{B}", "", []string{"B"})
		spell := effectstest.HandSpell(me, "Probe Rock", "Artifact", "{1}")
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		if tap99Tapped(g, ids["Island"]) == 0 {
			bad++
			t.Logf("%v: Island %d, Mountain %d, Plains %d, Swamp %d", order, tap99Tapped(g, ids["Island"]), tap99Tapped(g, ids["Mountain"]), tap99Tapped(g, ids["Plains"]), tap99Tapped(g, ids["Swamp"]))
		}
	}
	if bad > 0 {
		t.Errorf("%d of %d orders kept the Island for a free Fierce Guardianship and stranded a held card", bad, len(perms))
	}
}
