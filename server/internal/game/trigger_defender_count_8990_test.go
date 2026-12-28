package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_defender_count_8990_test.go — #8990: the read of a token step
// counted off its controller's creatures with defender (Wingmantle
// Chaplain's Birds).

func (f condFixture) push8990(p *Player, keywords ...string) uuid.UUID {
	id := uuid.New()
	f.g.Battlefield.PushTop(Card{InstanceID: id, Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4,
		Keywords: keywords, Owner: p.ID, Controller: p.ID})
	return id
}

func birdsPerDefender() FootprintStep {
	return FootprintStep{Kind: FootprintCreateToken, AmountFromDefendersYouControl: true,
		TokenTypeLine: "Token Creature — Bird", TokenNonland: true, TokenKeywords: []string{"flying"},
		TokenPower: 1, TokenPowerKnown: true, TokenUntapped: true}
}

func TestADefenderCountReadsMyDefendersAndWhatCouldJoinThem(t *testing.T) {
	f := newCondFixture(t)
	wall := f.push8990(f.me, "defender")
	bear := f.push8990(f.me)
	theirs := f.push8990(f.opp, "defender")
	count := f.targeting(t, birdsPerDefender())
	if !count.reads[wall] || count.reads[bear] || count.reads[theirs] {
		t.Fatalf("reads: my defender %v, my other creature %v, an opponent's defender %v; want true, false, false",
			count.reads[wall], count.reads[bear], count.reads[theirs])
	}
	thopter := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact Creature — Thopter", TokenNonland: true,
		TokenKeywords: []string{"flying"}, TokenPower: 1, TokenPowerKnown: true, TokenUntapped: true}
	plant := thopter
	plant.TokenTypeLine, plant.TokenKeywords, plant.TokenPower = "Token Creature — Plant", []string{"defender"}, 0
	for _, c := range []struct {
		name string
		with triggerAccess
		want TriggerOrderReason
	}{
		{"a Thopter with flying", f.targeting(t, thopter), ""},
		{"another count of defenders", f.targeting(t, birdsPerDefender()), ""},
		{"a draw", f.targeting(t, drawOne), ""},
		{"a gain", f.targeting(t, gainOne), ""},
		{"a counter on my other creature", f.targeting(t, FootprintStep{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne}, bear), ""},
		{"a Plant with defender", f.targeting(t, plant), TriggerOrderReasonReactor},
		{"a destroy of my other creature", f.targeting(t, FootprintStep{Kind: FootprintDestroyTargets}, bear), TriggerOrderReasonReactor},
		{"a counter on my defender", f.targeting(t, FootprintStep{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne}, wall), TriggerOrderReasonObjectTie},
		{"a manifest", f.targeting(t, FootprintStep{Kind: FootprintManifest, N: 1}), TriggerOrderReasonReactor},
	} {
		if r := f.conflict(count, c.with); r != c.want {
			t.Errorf("beside %s: %q, want %q", c.name, r, c.want)
		}
	}
}

func TestADefenderCountAsksWhileAStaticCouldGrantDefender(t *testing.T) {
	f := newCondFixture(t)
	f.push8990(f.me, "defender")
	count := f.targeting(t, birdsPerDefender())
	thopter := f.targeting(t, FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact Creature — Thopter",
		TokenNonland: true, TokenKeywords: []string{"flying"}, TokenPower: 1, TokenPowerKnown: true, TokenUntapped: true})
	if r := f.conflict(count, thopter); r != "" {
		t.Fatalf("with no static: %q, want none", r)
	}
	for _, c := range []struct {
		name   string
		static StaticAbility
		asks   bool
	}{
		{"a haste grant", StaticAbility{Layer: Layer6Ability, GrantsKeywords: []string{"haste"}}, false},
		{"an anthem", StaticAbility{Layer: Layer7PT}, false},
		{"a defender grant", StaticAbility{Layer: Layer6Ability, GrantsKeywords: []string{"defender"}}, true},
		{"an undeclared layer-6 static", StaticAbility{Layer: Layer6Ability}, true},
		{"a type change", StaticAbility{Layer: Layer4Type}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			key := "test-8990-" + c.name
			withCatalogDefs(t, map[string]*CardDef{key: {Static: []StaticAbility{c.static}}})
			id := uuid.New()
			f.g.Battlefield.PushTop(Card{InstanceID: id, Name: key, OracleID: key, TypeLine: "Enchantment", Owner: f.opp.ID, Controller: f.opp.ID})
			defer func() { _, _ = f.g.Battlefield.Remove(id) }()
			if got := f.conflict(count, thopter) != ""; got != c.asks {
				t.Errorf("asks %v, want %v", got, c.asks)
			}
		})
	}
}

// An entry filter that names a keyword sees a token only if its template
// has it, and a card whatever it is (EntryWatch.Keyword).
func TestAKeywordEntryWatchReadsTheTokensTemplate(t *testing.T) {
	me := uuid.New()
	w := EntryWatch{Creature: true, YourControl: true, Keyword: "defender"}
	for _, c := range []struct {
		name  string
		entry footprintEntry
		sees  bool
	}{
		{"a Bird with flying", footprintEntry{controller: me, nonland: true, typeLine: "Token Creature — Bird", token: true, keywordsKnown: true, keywords: []string{"flying"}}, false},
		{"a Plant with defender", footprintEntry{controller: me, nonland: true, typeLine: "Token Creature — Plant", token: true, keywordsKnown: true, keywords: []string{"defender"}}, true},
		{"a token whose keywords aren't known", footprintEntry{controller: me, nonland: true, typeLine: "Token Creature — Bird", token: true}, true},
		{"a card", footprintEntry{controller: me, nonland: true}, true},
	} {
		if got := (batchEntries{entries: []footprintEntry{c.entry}}).mayMatch(me, w, boardTypeChange{}, false, false); got != c.sees {
			t.Errorf("%s: sees %v, want %v", c.name, got, c.sees)
		}
	}
}
