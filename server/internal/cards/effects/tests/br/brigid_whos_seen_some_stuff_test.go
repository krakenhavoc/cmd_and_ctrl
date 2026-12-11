package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// brigid_whos_seen_some_stuff_test.go — Brigid, Who's Seen Some Stuff and
// thoughtweft (S82 GAP12, game/thoughtweft.go): Kithkin you control share
// their PRINTED keyword abilities, tokens and keyword rows alike; a granted
// keyword, another player's Kithkin and a non-Kithkin creature take no part.

const (
	brigidSeenOracle    = "f4bf3077-b06b-4cb8-8ff4-3adf4f9da8e9"
	brigidSeenTypeLine  = "Legendary Creature — Kithkin Archer"
	brigidSeenBattler   = "592689f2-f17c-40d6-b880-431f4b6a6b0c" // Bristlebane Battler: trample, ward {2}
	brigidSeenBattlerTL = "Creature — Kithkin Soldier"
)

func TestBrigidWhosSeenSomeStuffIsFull(t *testing.T) {
	spec, ok := effects.Lookup(brigidSeenOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("want Full with no caveats, got %v %v (registered %v)", spec.Completeness, spec.Caveats, ok)
	}
}

// brigidSeenTable is Brigid and a Kithkin flier under the first seat, a
// non-Kithkin deathtoucher beside them and an opposing Kithkin with trample.
func brigidSeenTable(t *testing.T) (g *game.Game, me, opp *game.Player, brigid, flier, bear, theirs uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	brigid = effectstest.GaPut(g, me.ID, "Brigid, Who's Seen Some Stuff", brigidSeenTypeLine, brigidSeenOracle)
	flier = effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Kithkin Flier", TypeLine: "Creature — Kithkin Soldier", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	bear = effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Deadly Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Keywords: []string{"deathtouch"}})
	theirs = effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Kithkin", TypeLine: "Creature — Kithkin Soldier", Power: 2, Toughness: 2, Keywords: []string{"trample"}})
	return g, me, opp, brigid, flier, bear, theirs
}

func TestBrigidKithkinYouControlSharePrintedKeywords(t *testing.T) {
	g, _, _, brigid, flier, bear, theirs := brigidSeenTable(t)
	for _, c := range []struct {
		id   uuid.UUID
		kw   string
		want bool
		why  string
	}{
		{flier, game.KeywordThoughtweft, true, "a Kithkin you control has thoughtweft"},
		{brigid, game.KeywordThoughtweft, true, "Brigid is a Kithkin you control"},
		{flier, "vigilance", true, "the flier has Brigid's printed vigilance"},
		{flier, game.KeywordNimble, true, "the flier has Brigid's printed nimble"},
		{brigid, "flying", true, "Brigid has the flier's printed flying"},
		{brigid, "deathtouch", false, "a non-Kithkin lends nothing"},
		{bear, game.KeywordThoughtweft, false, "a non-Kithkin has no thoughtweft"},
		{bear, "vigilance", false, "a non-Kithkin is lent nothing"},
		{theirs, game.KeywordThoughtweft, false, "another player's Kithkin is not yours"},
		{brigid, "trample", false, "another player's Kithkin lends nothing"},
		{theirs, "vigilance", false, "another player's Kithkin is lent nothing"},
	} {
		if got := effectstest.EffectiveAbilitiesContain(t, g, c.id, c.kw); got != c.want {
			t.Errorf("%s: has %s = %v, want %v", c.why, c.kw, got, c.want)
		}
	}
}

// A keyword the flier only has from a counter is not printed, so it is not
// shared (and Brigid's lent keywords are not lent back on).
func TestBrigidSharesOnlyPrintedKeywords(t *testing.T) {
	g, me, _, brigid, _, _, _ := brigidSeenTable(t)
	countered := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Menacing Kithkin", TypeLine: "Creature — Kithkin Soldier", Power: 1, Toughness: 1, Counters: map[string]int{"menace": 1}})
	if !effectstest.EffectiveAbilitiesContain(t, g, countered, "menace") {
		t.Fatal("the menace counter gave no menace")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, brigid, "menace") {
		t.Error("Brigid has menace from a counter on another Kithkin; only printed keywords are shared")
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, countered, "flying") {
		t.Error("a third Kithkin does not have the flier's printed flying")
	}
}

// Bristlebane Battler's ward is a catalog row, not a token: thoughtweft
// lends it as a unit, so an opponent's spell targeting Brigid meets ward.
func TestBrigidLendsAKeywordWrittenAsARow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	brigid := effectstest.GaPut(g, me.ID, "Brigid, Who's Seen Some Stuff", brigidSeenTypeLine, brigidSeenOracle)
	battler := effectstest.GaPut(g, me.ID, "Bristlebane Battler", brigidSeenBattlerTL, brigidSeenBattler)
	if !effectstest.EffectiveAbilitiesContain(t, g, battler, game.KeywordNimble) {
		t.Fatal("the Battler does not have Brigid's nimble")
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	blade := effectstest.CastAtWardedCreature(t, g, opp, brigid)
	for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, opp.ID); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Fatal("no ward payment prompt: Brigid did not get the Battler's ward")
	}
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(brigid) || !opp.Graveyard.Contains(blade) {
		t.Error("declining the lent ward must counter the spell")
	}
}

// Without Brigid nothing has thoughtweft, and nothing is shared.
func TestBrigidLeavingEndsThoughtweft(t *testing.T) {
	g, me, _, brigid, flier, _, _ := brigidSeenTable(t)
	if !effectstest.EffectiveAbilitiesContain(t, g, flier, "vigilance") {
		t.Fatal("the flier does not have vigilance while Brigid is here")
	}
	effectstest.MoveToGraveyard(t, g, me.ID, brigid)
	if effectstest.EffectiveAbilitiesContain(t, g, flier, game.KeywordThoughtweft) || effectstest.EffectiveAbilitiesContain(t, g, flier, "vigilance") {
		t.Error("the flier keeps thoughtweft or vigilance after Brigid left")
	}
}
