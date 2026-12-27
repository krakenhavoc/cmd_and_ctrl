package testsi

import (
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// keyword_blind_test.go — #8089, #8488. The trigger-order check reads past
// a static that declares StaticAbility.KeywordBlind and a target clause
// that declares TargetSpec.KeywordBlind when a batch grants keywords. A
// wrong declaration would let a batch go unasked where the order shows, so
// every declaration in the catalog is held to it here.

// kwProbeWords is what the probe gives every permanent, or takes from it:
// the keywords a described grant may give.
var kwProbeWords = []string{"flying", "reach", "menace", "vigilance", "trample", "first strike", "double strike", "haste"}

// kwProbeBoard is a table with a creature of many types on both sides,
// artifacts and lands, the permanent under test attached to one of mine.
func kwProbeBoard(t *testing.T, name, oracle string) (g *game.Game, src uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src = effectstest.PushCatalogPermanent(g, me.ID, name, "Legendary Artifact Creature — Equipment", oracle, false)
	host := effectstest.PushCatalogPermanent(g, me.ID, "Probe Host", "Legendary Artifact Creature — Golem Human Elf Goblin Zombie", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Probe Ox", "Creature — Ox", "", false)
	effectstest.PushToken(g, me.ID, game.Card{Name: "Everything", TypeLine: "Token Artifact Creature — Shapeshifter", Keywords: []string{"changeling"}, Power: 1, Toughness: 1})
	effectstest.PushCatalogPermanent(g, opp.ID, "Probe Host", "Creature — Golem Elf Goblin Zombie", "", false)
	effectstest.PushToken(g, opp.ID, game.Card{Name: "Everything", TypeLine: "Token Artifact Creature — Shapeshifter", Keywords: []string{"changeling"}, Power: 1, Toughness: 1})
	effectstest.PushLands(g, me.ID, 2)
	effectstest.AttachForTest(t, g, src, host)
	return g, src
}

// kwProbeGive gives every permanent every probe keyword until end of turn.
func kwProbeGive(t *testing.T, g *game.Game, src uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		source, _ := g.LookupCardForEffect(src)
		item := game.NewTriggeredItem(&source, "probe")
		all := func(*game.Game, uuid.UUID, game.Card) bool { return true }
		if err := (effects.GrantKeywordUntilEOT{Match: all, Keywords: kwProbeWords, Label: "probe"}).Apply(effects.NewContext(g, item)); err != nil {
			t.Fatal(err)
		}
	})
}

// kwStaticReads is what st does to each object it applies to: the
// characteristic it leaves behind from a bare one.
func kwStaticReads(g *game.Game, src uuid.UUID, st game.StaticAbility) map[uuid.UUID]game.Characteristic {
	out := map[uuid.UUID]game.Characteristic{}
	g.ReadSnapshot(func() {})
	g.WithWriteLock(func() {
		var source *game.Card
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == src {
				source = &g.Battlefield.Cards[i]
			}
		}
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if st.AppliesTo(c, g, source) {
				var ch game.Characteristic
				st.Apply(&ch, c, g, source)
				out[c.InstanceID] = ch
			}
		}
	})
	return out
}

// kwStaticProblems reports what st changes when every permanent has every
// probe keyword, and whether it touches a keyword already there.
func kwStaticProblems(t *testing.T, name, oracle string, st game.StaticAbility) (problems []string, applied bool) {
	t.Helper()
	if st.AppliesTo == nil || st.Apply == nil {
		return []string{"it has no AppliesTo or Apply"}, false
	}
	if st.RemovesAbilities || st.ReadsAbilities || st.CantGainAbilities {
		problems = append(problems, "it reads or removes abilities by its own fields")
	}
	g, src := kwProbeBoard(t, name, oracle)
	before := kwStaticReads(g, src, st)
	kwProbeGive(t, g, src)
	after := kwStaticReads(g, src, st)
	if !reflect.DeepEqual(before, after) {
		problems = append(problems, "it applies to other objects, or gives them something else, once they have keywords")
	}
	// It may add a keyword; it may not take one or answer to one.
	g.WithWriteLock(func() {
		c := &g.Battlefield.Cards[0]
		var bare, full game.Characteristic
		full.Abilities = slices.Clone(kwProbeWords)
		st.Apply(&bare, c, g, c)
		st.Apply(&full, c, g, c)
		for _, k := range kwProbeWords {
			if !slices.Contains(full.Abilities, k) {
				problems = append(problems, "it takes "+k+" away")
			}
		}
		for _, k := range full.Abilities {
			if !slices.Contains(kwProbeWords, k) && !slices.Contains(bare.Abilities, k) {
				problems = append(problems, "it gives "+k+" only to an object with keywords")
			}
		}
		bare.Abilities, full.Abilities = nil, nil
		if !reflect.DeepEqual(bare, full) {
			problems = append(problems, "it gives something else to an object with keywords")
		}
	})
	return problems, len(before) > 0
}

func TestKeywordBlindStaticsReadNoKeyword(t *testing.T) {
	declared, applied := 0, 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.KeywordBlind {
				continue
			}
			declared++
			problems, did := kwStaticProblems(t, spec.Name, spec.OracleID, st)
			if did {
				applied++
			}
			for _, p := range problems {
				t.Errorf("%s static %d (%q) declares KeywordBlind, but %s", spec.Name, i, st.Label, p)
			}
		}
	}
	// Every lord and Equipment built on the shared constructors.
	if declared < 100 || applied < 50 {
		t.Errorf("%d KeywordBlind declarations found and %d applied to something: the test has lost sight of the catalog", declared, applied)
	}
}

// A card file that swaps a constructor's closure loses the declaration.
func TestANarrowedLordIsNotKeywordBlind(t *testing.T) {
	narrow := effects.TribalAnthem(effects.TribeFilter{YoursOnly: true}, 1, 1)
	whole := narrow
	narrow.AppliesTo = func(target *game.Card, _ *game.Game, _ *game.Card) bool { return game.HasKeyword(target, "flying") }
	swapped := whole
	swapped.Apply = func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Power++ }
	d := &game.CardDef{Static: []game.StaticAbility{whole, narrow, swapped}}
	effects.FileDef("test-8089-narrowed", d)
	defer effects.ForgetDef("test-8089-narrowed")
	for i, want := range []bool{true, false, false} {
		if got := effects.Defs["test-8089-narrowed"].Static[i].KeywordBlind; got != want {
			t.Errorf("static %d: KeywordBlind %v, want %v", i, got, want)
		}
	}
}

// The guard above is only as good as what it catches.
func TestAWrongKeywordBlindDeclarationIsCaught(t *testing.T) {
	const splicer = "194166ad-0179-42a3-86b9-ba7f322ec576"
	golem := effects.TribeFilter{Tribes: []string{"Golem"}, YoursOnly: true}
	if p, applied := kwStaticProblems(t, "Blade Splicer", splicer, effects.TribalKeywordGrant(golem, "first strike")); len(p) != 0 || !applied {
		t.Fatalf("Blade Splicer's own grant is refused: %v (applied %v)", p, applied)
	}
	fliers := effects.TribalAnthem(golem, 1, 1)
	fliers.AppliesTo = func(target *game.Card, _ *game.Game, _ *game.Card) bool { return game.HasKeyword(target, "flying") }
	counts := effects.TribalAnthem(golem, 1, 1)
	counts.Apply = func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
		for i := range g.Battlefield.Cards {
			if game.HasKeyword(&g.Battlefield.Cards[i], "vigilance") {
				c.Power++
			}
		}
	}
	upgrades := effects.TribalKeywordGrant(golem, "first strike")
	upgrades.Apply = func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
		if slices.Contains(c.Abilities, "first strike") {
			c.Abilities = append(c.Abilities, "deathtouch")
		}
	}
	grounds := effects.TribalKeywordGrant(golem, "first strike")
	grounds.Apply = func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
		c.Abilities = slices.DeleteFunc(slices.Clone(c.Abilities), func(k string) bool { return k == "flying" })
	}
	for name, st := range map[string]game.StaticAbility{"creatures with flying": fliers, "a count of vigilance": counts,
		"first strike to deathtouch": upgrades, "loses flying": grounds} {
		if p, _ := kwStaticProblems(t, "Blade Splicer", splicer, st); len(p) == 0 {
			t.Errorf("%s: a static that reads keywords passes the probe", name)
		}
	}
}

// kwClauseReads reports a clause whose answer about some permanent changes
// when every permanent has every probe keyword.
func kwClauseReads(t *testing.T, name, oracle string, spec *game.TargetSpec) bool {
	t.Helper()
	g, src := kwProbeBoard(t, name, oracle)
	read := func() map[uuid.UUID]bool {
		out := map[uuid.UUID]bool{}
		g.ReadSnapshot(func() {
			for _, c := range g.Battlefield.Cards {
				out[c.InstanceID] = spec.CardOK == nil || spec.CardOK(g, g.Seats[0].ID, c, game.ZoneBattlefield)
			}
		})
		return out
	}
	before := read()
	kwProbeGive(t, g, src)
	return !reflect.DeepEqual(before, read())
}

func TestKeywordBlindClausesReadNoKeyword(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for _, r := range d.Triggered {
			if r.Targets == nil || !r.Targets.KeywordBlind {
				continue
			}
			declared++
			if kwClauseReads(t, spec.Name, spec.OracleID, r.Targets) {
				t.Errorf("%s: %q declares KeywordBlind and reads a keyword", spec.Name, r.Targets.Label)
			}
		}
	}
	if declared < 50 {
		t.Errorf("%d KeywordBlind clauses found, want at least 50: the test has lost sight of the catalog", declared)
	}
	if effects.TargetCreature("target creature without flying", effects.WithoutKeyword("flying")).KeywordBlind {
		t.Error(`"target creature without flying" declares KeywordBlind`)
	}
	if !kwClauseReads(t, "Probe", "", effects.TargetCreature("target creature without flying", effects.WithoutKeyword("flying"))) {
		t.Error("the probe does not catch a clause that reads flying")
	}
}
