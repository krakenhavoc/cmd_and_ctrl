package game

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// oracle_facts_test.go — S82 seam S8-12: facts read off a card's oracle
// text through the installed database, the die-roll and hybrid-mana
// protection qualities, and the nonland card-name prompt.

// fakeOracleFacts is an OracleFactsSource over a few texts by oracle ID.
type fakeOracleFacts struct {
	texts    map[string]string
	keywords map[string][]string
	nonland  []string
}

func (f fakeOracleFacts) OracleFacts(oracleID string, _ int) (OracleFacts, bool) {
	t, ok := f.texts[oracleID]
	if !ok {
		return OracleFacts{}, false
	}
	return OracleFactsFromText(nil, t, f.keywords[oracleID], false), true
}

func (f fakeOracleFacts) PrintedCounterKinds() []string { return []string{"+1/+1", "charge"} }

func (f fakeOracleFacts) NonlandCardName(name string) (string, bool) {
	for _, n := range f.nonland {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return n, true
		}
	}
	return "", false
}

func installOracleFacts(t *testing.T, f fakeOracleFacts) {
	t.Helper()
	prev := OracleTextFacts
	OracleTextFacts = f
	t.Cleanup(func() { OracleTextFacts = prev })
}

func TestOracleFactsFromText(t *testing.T) {
	f := OracleFactsFromText(nil, "Persist (When this creature dies, if it had no -1/-1 counters on it, return it with a -1/-1 counter on it.)\n{T}: Put a charge counter on target artifact. Put two counters on it. Each kind of counter, a first strike counter.", []string{"Persist"}, false)
	if want := []string{"-1/-1", "charge", "first strike"}; !slices.Equal(f.CounterKinds, want) {
		t.Errorf("CounterKinds = %v, want %v", f.CounterKinds, want)
	}
	if !slices.Equal(f.Keywords, []string{"persist"}) {
		t.Errorf("Keywords = %v", f.Keywords)
	}
	// Capitals outside reminder text and mana symbols: P, P, P, E.
	if f.CapitalLetters != 4 {
		t.Errorf("CapitalLetters = %d, want 4", f.CapitalLetters)
	}
	if f.MakesToken || f.RollsDie {
		t.Errorf("MakesToken %v RollsDie %v, want neither", f.MakesToken, f.RollsDie)
	}

	if !OracleFactsFromText(nil, "Investigate. (Create a Clue token. It's an artifact with ...)", nil, false).MakesToken {
		t.Error("investigate's reminder text creates a Clue token")
	}
	if !OracleFactsFromText(nil, "When this enters, create two 1/1 white Soldier creature tokens.", nil, false).MakesToken {
		t.Error("create ... tokens is a token maker")
	}
	for _, text := range []string{"Roll a d20.", "{1}: Roll a six-sided die.", "Roll the planar die.", "Whenever you roll to visit your Attractions, draw."} {
		if !OracleFactsFromText(nil, text, nil, false).RollsDie {
			t.Errorf("%q rolls a die", text)
		}
	}
	if OracleFactsFromText(nil, "Flying (This roll of dice is reminder text.)", nil, false).RollsDie {
		t.Error("reminder text is no instruction to roll")
	}
	// A face's keywords are the ones its own text names.
	if kws := OracleFactsFromText(nil, "Flying", []string{"Flying", "Landfall"}, true).Keywords; !slices.Equal(kws, []string{"flying"}) {
		t.Errorf("face keywords = %v, want [flying]", kws)
	}
	if k := OracleFactsFromText([]string{"Spell Counter"}, "Whenever a spell or ability you control counters a spell, draw. Return Spell Counter from your graveyard. Put a hit counter on it.", nil, false).CounterKinds; !slices.Equal(k, []string{"hit"}) {
		t.Errorf("verb and own name: CounterKinds = %v, want [hit]", k)
	}
	m := MergeOracleFacts(OracleFacts{CounterKinds: []string{"a1"}, CapitalLetters: 2}, OracleFacts{CounterKinds: []string{"a1", "b"}, RollsDie: true, CapitalLetters: 3})
	if !slices.Equal(m.CounterKinds, []string{"a1", "b"}) || !m.RollsDie || m.CapitalLetters != 5 {
		t.Errorf("merge = %+v", m)
	}
}

func TestManaCostHasHybrid(t *testing.T) {
	for cost, want := range map[string]bool{
		"{W/U}": true, "{2}{2/B}": true, "{C/W}": true, "{G/U/P}": true,
		"{W/P}": false, "{3}{R}{R}": false, "": false, "{X}{B}": false,
	} {
		if got := ManaCostHasHybrid(cost); got != want {
			t.Errorf("ManaCostHasHybrid(%q) = %v, want %v", cost, got, want)
		}
	}
}

func TestCardOracleFactsFollowTheOracleID(t *testing.T) {
	const roller, plain = "roller", "plain"
	installOracleFacts(t, fakeOracleFacts{texts: map[string]string{
		roller: "{T}: Roll a d6. Put a +1/+1 counter on target creature.",
		plain:  "Flying",
	}, keywords: map[string][]string{plain: {"Flying"}}})

	c := NewCard("Roller", uuid.New())
	c.OracleID = roller
	if !slices.Equal(CounterKindsReferredToBy(c), []string{"+1/+1"}) {
		t.Errorf("counter kinds = %v", CounterKindsReferredToBy(c))
	}
	// A face-down object has no text (CR 708.2a).
	c.FaceDown = true
	if len(CounterKindsReferredToBy(c)) != 0 {
		t.Error("a face-down object refers to no counter")
	}
	// A token that is no copy has no oracle ID, so no text.
	tok := NewCard("Soldier", uuid.New())
	if _, ok := CardOracleFacts(tok); ok {
		t.Error("a token with no oracle ID has no known text")
	}
	p := NewCard("Plain", uuid.New())
	p.OracleID = plain
	if got := KeywordAndAbilityWordNames(p); !slices.Equal(got, []string{"flying"}) {
		t.Errorf("keywords = %v", got)
	}
}

func TestProtectionFromDieRollsAndHybridMana(t *testing.T) {
	const roller, plain = "roller", "plain"
	installOracleFacts(t, fakeOracleFacts{texts: map[string]string{
		roller: "{1}: Roll a six-sided die.",
		plain:  "Flying",
	}})
	dice, ok := ParseProtectionQuality("protection from die rolls")
	if !ok || dice.Kind != ProtectionQualityDieRolls || dice.Kind.String() != "die_rolls" {
		t.Fatalf("die rolls = %+v %v", dice, ok)
	}
	hybrid, ok := ParseProtectionQuality("protection from hybrid mana")
	if !ok || hybrid.Kind != ProtectionQualityHybridMana || hybrid.Kind.String() != "hybrid_mana" {
		t.Fatalf("hybrid = %+v %v", hybrid, ok)
	}

	r := NewCard("Roller", uuid.New())
	r.OracleID, r.ManaCost = roller, "{2}{R}"
	p := NewCard("Plain", uuid.New())
	p.OracleID, p.ManaCost = plain, "{W/U}"
	if !dice.Matches(SourceCharacteristics(&r)) || dice.Matches(SourceCharacteristics(&p)) {
		t.Error("only the die roller is a die-roll source")
	}
	if hybrid.Matches(SourceCharacteristics(&r)) || !hybrid.Matches(SourceCharacteristics(&p)) {
		t.Error("only the hybrid-cost card is a hybrid-mana source")
	}
	// A copy of the roller (its oracle ID) rolls dice too; the departed
	// record reads its last copiable values.
	ch := lastKnownSourceCharacteristics(PermanentInfo{Copiable: &PrintedValues{OracleID: roller, ManaCost: "{G/W}"}})
	if !dice.Matches(ch) || !hybrid.Matches(ch) {
		t.Error("a departed source keeps its last text and cost")
	}
	// With no database nothing is known, and nothing matches.
	OracleTextFacts = nil
	if dice.Matches(SourceCharacteristics(&r)) {
		t.Error("an unknown text is no die-roll source")
	}
}

func TestANonlandCardNameIsCheckedAgainstTheDatabase(t *testing.T) {
	installOracleFacts(t, fakeOracleFacts{nonland: []string{"Lightning Bolt"}})
	g := newActiveGame(t)
	me := g.Seats[0]
	src := pushGateCard(g, "Mise", "Instant", "", me.ID)
	var choice uuid.UUID
	g.WithWriteLock(func() {
		choice = g.QueueCardNamePromptForEffect(CardNamePrompt{Chooser: me.ID, Source: src, Reason: "Mise", NonlandCardName: true})
	})
	_, restored := roundTrip(t, g)
	var kept bool
	restored.ReadSnapshot(func() {
		for _, c := range restored.PendingChoices {
			if c != nil && c.ID == choice {
				kept = c.NonlandCardName
			}
		}
	})
	if !kept {
		t.Error("the restored prompt no longer asks for a nonland card name")
	}
	pc := &PendingChoice{Kind: PendingChoiceCardName, NonlandCardName: true}
	if CardNameChoiceAccepts(pc, "Forest") || !CardNameChoiceAccepts(pc, "lightning bolt") {
		t.Error("CardNameChoiceAccepts must refuse a land's name and take a nonland card's")
	}
	if err := g.ResolveCardNameChoice(choice, me.ID, "Forest"); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("Forest: err = %v, want ErrInvalidParam", err)
	}
	if err := g.ResolveCardNameChoice(choice, me.ID, "lightning bolt"); err != nil {
		t.Fatal(err)
	}
	if got := g.ChosenNameOf(src); got != "Lightning Bolt" {
		t.Errorf("stored name = %q, want the database's spelling", got)
	}
}
