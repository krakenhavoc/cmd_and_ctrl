package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_04_test.go — S82 seam S11-04, batch k004 (#6479): Brushstroke
// Paintermage and Greater Morphling, played through the engine from their
// catalog rows.

const (
	seam1104Brushstroke = "b5a2a995-ccbc-4c5d-a055-cbe2497f7740"
	seam1104Morphling   = "772bcee1-ab91-4fd6-afb1-1125620c74a8"
	seam1104Drawn       = "712590a9-71ac-4a82-b9de-b256bf42a3be" // Drawn Together
)

type seam1104Sets map[string]string

func (f seam1104Sets) CanonicalSet(q string) (string, string, bool) {
	q = strings.ToLower(strings.TrimSpace(q))
	for code, name := range f {
		if q == code || q == strings.ToLower(name) || q == strings.ToLower(game.SetChoiceLabel(code, name)) {
			return code, name, true
		}
	}
	return "", "", false
}

func (f seam1104Sets) SearchSets(q string, limit int) []string {
	var out []string
	for code, name := range f {
		if strings.Contains(strings.ToLower(name), strings.ToLower(q)) && len(out) < limit {
			out = append(out, game.SetChoiceLabel(code, name))
		}
	}
	return out
}

func seam1104InstallSets(t *testing.T) {
	t.Helper()
	prev := game.Sets
	game.Sets = seam1104Sets{"war": "War of the Spark", "unh": "Unhinged", "mom": "March of the Machine"}
	t.Cleanup(func() { game.Sets = prev })
}

func seam1104Card(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var out game.Card
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out, found = c, true
			}
		}
	})
	if !found {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return out
}

func TestSeam1104CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{seam1104Brushstroke: "Brushstroke Paintermage", seam1104Morphling: "Greater Morphling"} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) > 0 {
			t.Errorf("%s: completeness %v, caveats %q", name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestBrushstrokePaintermageRecreditsTheTargetUntilEndOfTurn(t *testing.T) {
	effectstest.InstallArtists(t, "Rebecca Guay", "Mark Tedin")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	painter := oldB728Permanent(g, me.ID, "Brushstroke Paintermage", "Creature — Human Wizard", seam1104Brushstroke, 2, 3)
	bear := effectstest.PushArtCreature(g, opp.ID, "Tedin Bear", "Mark Tedin", 2, 2)

	// Drawn Together, naming Rebecca Guay, pumps only her creatures.
	effectstest.CastCatalogSpell(t, g, "Drawn Together", "Enchantment", seam1104Drawn, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, me.ID, "Rebecca Guay")
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Fatalf("the Tedin bear is pumped before the change: power %d", p)
	}

	if err := oldB728ActivateStrict(t, g, me, painter, 0, "", game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The artist is closed: a name the database does not credit is refused.
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil || c.WordVocabulary != game.WordVocabularyArtist {
		t.Fatalf("no artist prompt: %+v", c)
	}
	if err := g.ResolveWordChoice(c.ID, me.ID, "Nobody At All"); err == nil {
		t.Error("an artist the database does not credit was taken")
	}
	effectstest.AnswerWord(t, g, me.ID, "rebecca guay")

	got := seam1104Card(t, g, bear)
	if !game.ArtBy(&got, "Rebecca Guay") || game.ArtBy(&got, "Mark Tedin") {
		t.Errorf("artists = %v, want Rebecca Guay only", game.ArtistsOf(&got))
	}
	// Every reader sees the new credit: the anthem now pumps it.
	if p, th := effectstest.EffectivePTOf(t, g, bear); p != 4 || th != 4 {
		t.Errorf("the re-credited bear is %d/%d, want 4/4", p, th)
	}
	// It is a {T} ability: a second activation this turn is refused.
	if err := oldB728ActivateStrict(t, g, me, painter, 0, "", game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err == nil {
		t.Error("a tapped Paintermage activated again")
	}

	// Until end of turn.
	effectstest.EndTurn(t, g)
	got = seam1104Card(t, g, bear)
	if !game.ArtBy(&got, "Mark Tedin") || game.ArtBy(&got, "Rebecca Guay") {
		t.Errorf("after the turn: artists = %v, want Mark Tedin", game.ArtistsOf(&got))
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("after the turn the bear has power %d, want 2", p)
	}
}

func TestBrushstrokePaintermageNeedsAPermanentTarget(t *testing.T) {
	effectstest.InstallArtists(t, "Rebecca Guay")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	painter := oldB728Permanent(g, me.ID, "Brushstroke Paintermage", "Creature — Human Wizard", seam1104Brushstroke, 2, 3)
	if err := oldB728ActivateStrict(t, g, me, painter, 0, "", game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
	}); err == nil {
		t.Error("a player was taken as the target permanent")
	}
}

func seam1104Morph(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	m := oldB728Permanent(g, me.ID, "Greater Morphling", "Creature — Shapeshifter", seam1104Morphling, 5, 5)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == m {
				g.Battlefield.Cards[i].Printed = &game.PrintedFacts{Artist: "Greg Staples", SetCode: "unh", SetName: "Unhinged", Rarity: "rare"}
			}
		}
	})
	return g, me, m
}

func seam1104Activate(t *testing.T, g *game.Game, me *game.Player, m uuid.UUID, idx int) {
	t.Helper()
	if err := oldB728ActivateStrict(t, g, me, m, idx, "{C}{C}", game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("ability %d: %v", idx, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestGreaterMorphlingGainsEachOfItsThirteen(t *testing.T) {
	plain := map[int]string{0: "banding", 2: "double strike", 3: "fear", 4: "flying", 5: "first strike", 6: "haste", 10: "rampage 1", 11: "shadow", 12: "trample"}
	for idx, kw := range plain {
		g, me, m := seam1104Morph(t)
		seam1104Activate(t, g, me, m, 0)
		effectstest.AnswerOptionPick(t, g, me.ID, idx)
		if !effectstest.HasEffectiveKeyword(t, g, m, kw) {
			t.Errorf("option %d: no %s", idx, kw)
		}
		effectstest.EndTurn(t, g)
		if effectstest.HasEffectiveKeyword(t, g, m, kw) {
			t.Errorf("option %d: %s outlived the turn", idx, kw)
		}
	}
}

func TestGreaterMorphlingGainsALandwalkOfYourChoice(t *testing.T) {
	g, me, m := seam1104Morph(t)
	seam1104Activate(t, g, me, m, 0)
	effectstest.AnswerOptionPick(t, g, me.ID, 7)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("no landwalk choice")
	}
	tokens := game.LandwalkTokens()
	if len(c.PickOptions) != len(tokens) {
		t.Fatalf("%d landwalk options, want %d", len(c.PickOptions), len(tokens))
	}
	pick := -1
	for i, o := range c.PickOptions {
		if o.Label == "basic landwalk" {
			pick = i
		}
	}
	if pick < 0 {
		t.Fatal("basic landwalk is not offered")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, pick)
	if !effectstest.HasEffectiveKeyword(t, g, m, "basic landwalk") {
		t.Error("no basic landwalk")
	}
}

func TestGreaterMorphlingGainsProtectionFromAColorOfYourChoice(t *testing.T) {
	g, me, m := seam1104Morph(t)
	seam1104Activate(t, g, me, m, 0)
	effectstest.AnswerOptionPick(t, g, me.ID, 8)
	effectstest.AnswerColor(t, g, me.ID, "R")
	if !effectstest.HasEffectiveKeyword(t, g, m, "protection from red") {
		t.Error("no protection from red")
	}
}

func TestGreaterMorphlingGainsBushidoAndProvokeAsAbilities(t *testing.T) {
	for _, tc := range []struct {
		idx int
		key string
	}{{1, "greater-morphling/bushido-1"}, {9, "greater-morphling/provoke"}} {
		g, me, m := seam1104Morph(t)
		seam1104Activate(t, g, me, m, 0)
		effectstest.AnswerOptionPick(t, g, me.ID, tc.idx)
		got := effectstest.LayeredCard(t, g, m)
		keys := got.Effective().GrantedAbilities
		has := false
		for _, k := range keys {
			has = has || strings.HasSuffix(k.Key, tc.key)
		}
		if !has {
			t.Errorf("option %d: no %s grant (have %v)", tc.idx, tc.key, keys)
		}
		effectstest.EndTurn(t, g)
		if keys := effectstest.LayeredCard(t, g, m).Effective().GrantedAbilities; len(keys) != 0 {
			t.Errorf("option %d: the grant outlived the turn: %v", tc.idx, keys)
		}
	}
}

func TestGreaterMorphlingBushidoPumpsWhenItBlocks(t *testing.T) {
	g, me, m := seam1104Morph(t)
	opp := g.Seats[1]
	seam1104Activate(t, g, me, m, 0)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	other := effectstest.B12Creature(g, opp.ID, "Other", "Creature — Bear", 2, 2)
	effectstest.WoeS2Block(g, me.ID, m, other)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.EffectivePTOf(t, g, m); p != 6 || th != 6 {
		t.Errorf("a blocking Morphling with bushido 1 is %d/%d, want 6/6", p, th)
	}
}

func TestGreaterMorphlingColorsTypePumpAndUntap(t *testing.T) {
	g, me, m := seam1104Morph(t)
	seam1104Activate(t, g, me, m, 1)
	effectstest.AnswerColor(t, g, me.ID, "WB")
	if got := strings.Join(effectstest.EffectiveColors(t, g, m), ""); got != "WB" && got != "BW" {
		t.Errorf("colors = %q, want white and black", got)
	}
	seam1104Activate(t, g, me, m, 2)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	if got := effectstest.EffectiveSubtypes(t, g, m); len(got) != 1 || got[0] != "Elf" {
		t.Errorf("types = %v, want Elf", got)
	}
	seam1104Activate(t, g, me, m, 5)
	effectstest.AnswerConfirmFor(t, g, me, true)
	if p, th := effectstest.EffectivePTOf(t, g, m); p != 7 || th != 3 {
		t.Errorf("after +2/-2: %d/%d, want 7/3", p, th)
	}
	seam1104Activate(t, g, me, m, 5)
	effectstest.AnswerConfirmFor(t, g, me, false)
	if p, th := effectstest.EffectivePTOf(t, g, m); p != 5 || th != 5 {
		t.Errorf("after -2/+2: %d/%d, want 5/5", p, th)
	}
	effectstest.TapForTest(t, g, m)
	seam1104Activate(t, g, me, m, 6)
	if effectstest.LayeredCard(t, g, m).Tapped {
		t.Error("{2}: Untap did not untap it")
	}
	effectstest.EndTurn(t, g)
	if got := effectstest.EffectiveColors(t, g, m); len(got) != 0 {
		t.Errorf("colors after the turn = %v, want its printed ones (none on this test card)", got)
	}
}

func TestGreaterMorphlingChangesItsExpansionSymbolAndArtist(t *testing.T) {
	seam1104InstallSets(t)
	effectstest.InstallArtists(t, "Rebecca Guay", "Greg Staples")
	g, me, m := seam1104Morph(t)

	seam1104Activate(t, g, me, m, 3)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil || c.WordVocabulary != game.WordVocabularySet {
		t.Fatalf("no set prompt: %+v", c)
	}
	if err := g.ResolveWordChoice(c.ID, me.ID, "Not A Set"); err == nil {
		t.Error("a set the database does not know was taken")
	}
	effectstest.AnswerWord(t, g, me.ID, "war")
	got := seam1104Card(t, g, m)
	if !got.PrintedInSet("war") || got.PrintedInSet("unh") || got.Facts().SetName != "War of the Spark" {
		t.Errorf("set = %+v, want War of the Spark", got.Facts())
	}

	seam1104Activate(t, g, me, m, 4)
	effectstest.AnswerWord(t, g, me.ID, "Rebecca Guay")
	got = seam1104Card(t, g, m)
	if !game.ArtBy(&got, "Rebecca Guay") || game.ArtBy(&got, "Greg Staples") {
		t.Errorf("artists = %v", game.ArtistsOf(&got))
	}
	if !got.PrintedInSet("war") {
		t.Error("the artist change undid the symbol change")
	}

	effectstest.EndTurn(t, g)
	got = seam1104Card(t, g, m)
	if !got.PrintedInSet("unh") || !game.ArtBy(&got, "Greg Staples") {
		t.Errorf("after the turn: set %q, artists %v", got.Facts().SetCode, game.ArtistsOf(&got))
	}
}

func TestGreaterMorphlingCannotPayWithOneMana(t *testing.T) {
	g, me, m := seam1104Morph(t)
	if err := oldB728ActivateStrict(t, g, me, m, 6, "{C}", game.ActivateAbilityParams{}); err == nil {
		t.Error("{2}: Untap activated with one mana")
	}
}
