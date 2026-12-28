package game

import (
	"testing"

	"github.com/google/uuid"
)

// rule_statics_footprint_test.go — #8440: what in a batch could start or stop
// a "players can't gain life" or a player's hexproof that the board check
// reads past. The catalog batches are in cards/effects/tests/to.

const (
	t8440Gain = "8440-cant-gain"
	t8440Hex  = "8440-hexproof"
)

func t8440Self(target *Card, _ *Game, source *Card) bool {
	return target.InstanceID == source.InstanceID
}

func t8440Defs() map[string]*CardDef {
	static := func(st StaticAbility) *CardDef { return &CardDef{Static: []StaticAbility{st}} }
	return map[string]*CardDef{
		t8440Gain:   {CantGainLife: []CantGainLifeStatic{{Whose: CantGainLifeEveryone}}},
		t8440Hex:    {PlayerKeywords: []string{KeywordHexproof}},
		"removes":   static(StaticAbility{Layer: Layer6Ability, RemovesAbilities: true}),
		"control":   static(StaticAbility{Layer: Layer2Control}),
		"types":     static(StaticAbility{Layer: Layer4Type}),
		"subtypes":  static(StaticAbility{Layer: Layer4Type, SubtypesOnly: true}),
		"keyword":   static(StaticAbility{Layer: Layer6Ability}),
		"pt":        static(StaticAbility{Layer: Layer7PT, SubLayer: SubLayer7C_Modify}),
		"pt life":   static(StaticAbility{Layer: Layer7PT, SubLayer: SubLayer7C_Modify, DependsOnLifeTotal: true}),
		"pt hand":   static(StaticAbility{Layer: Layer7PT, SubLayer: SubLayer7C_Modify, DependsOnHandSize: true}),
		"pt self":   static(StaticAbility{Layer: Layer7PT, SubLayer: SubLayer7C_Modify, SelfOnly: true, AppliesTo: t8440Self}),
		"pt fixed":  static(StaticAbility{Layer: Layer7PT, SubLayer: SubLayer7C_Modify, FixedPT: true}),
		"anthem +1": static(StaticAbility{Layer: Layer7PT, SubLayer: SubLayer7C_Modify, Anthem: &AnthemPump{Power: 1, Toughness: 1}}),
	}
}

// t8440Fixture is newCondFixture at a table of four, so a player can lose
// without ending the game.
func t8440Fixture(t *testing.T) condFixture {
	t.Helper()
	g := newFourPlayerActiveGame(t)
	f := condFixture{g: g, me: g.Seats[0], opp: g.Seats[1], src: uuid.New()}
	g.Battlefield.PushTop(Card{InstanceID: f.src, Name: "Condition Source", TypeLine: "Creature — Test",
		Power: 2, Toughness: 2, Owner: f.me.ID, Controller: f.me.ID})
	return f
}

func TestWhatCouldStartOrStopARuleMidBatch8440(t *testing.T) {
	stubRowDefs(t, t8440Defs())
	gain := FootprintStep{Kind: FootprintGainLife, N: 1}
	drain := FootprintStep{Kind: FootprintLoseLifeEachOpponent, N: 1}
	counter := FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}
	token := t8817Token("Creature — Soldier", false)
	type board struct {
		f    condFixture
		rule *Card
	}
	push := func(b board, key string) uuid.UUID {
		id := pushBattlefieldForTest(b.f.g, b.f.opp.ID, key, "Enchantment", key)
		b.rule = findBattlefieldCard(b.f.g, b.rule.InstanceID)
		return id
	}
	with := func(key string) func(board) { return func(b board) { push(b, key) } }
	damaged := func(n int, key string) func(board) {
		return func(b board) {
			b.rule.DamageMarked = n
			if key != "" {
				push(b, key)
			}
		}
	}
	for _, c := range []struct {
		name  string
		line  string
		setup func(board)
		steps []FootprintStep
		out   func(board) uuid.UUID
		asks  bool
	}{
		{name: "nothing touches it", steps: []FootprintStep{gain, drain, counter, token}},
		{name: "no item reads it", steps: []FootprintStep{drain, counter, token}, setup: with("removes")},
		{name: "its controller can lose the game", steps: []FootprintStep{gain, drain}, out: func(b board) uuid.UUID { return b.f.opp.ID }, asks: true},
		{name: "another player can, with nothing that reaches it", steps: []FootprintStep{gain, drain}, out: func(b board) uuid.UUID { return b.f.g.Seats[2].ID }},
		{name: "another player can, and a static sizes it", steps: []FootprintStep{gain, drain}, setup: with("pt"), out: func(b board) uuid.UUID { return b.f.g.Seats[2].ID }, asks: true},
		{name: "it belongs to a player who can", steps: []FootprintStep{gain, drain}, out: func(b board) uuid.UUID { return b.f.g.Seats[2].ID },
			setup: func(b board) { b.rule.Owner = b.f.g.Seats[2].ID }, asks: true},
		{name: "ability removal, life only", steps: []FootprintStep{gain, drain}, setup: with("removes")},
		{name: "ability removal", steps: []FootprintStep{gain, counter}, setup: with("removes"), asks: true},
		{name: "a control static", steps: []FootprintStep{gain, token}, setup: with("control"), asks: true},
		{name: "a type static", steps: []FootprintStep{gain, token}, setup: with("types"), asks: true},
		{name: "a subtype static", steps: []FootprintStep{gain, token}, setup: with("subtypes")},
		{name: "a keyword static", steps: []FootprintStep{gain, token}, setup: with("keyword")},
		{name: "a power and toughness static", steps: []FootprintStep{gain, token}, setup: with("pt"), asks: true},
		{name: "a power and toughness static, on an enchantment", line: "Enchantment", steps: []FootprintStep{gain, token}, setup: with("pt")},
		{name: "a power and toughness static, life only", steps: []FootprintStep{gain, drain}, setup: with("pt")},
		{name: "one that reads a life total", steps: []FootprintStep{gain, drain}, setup: with("pt life"), asks: true},
		{name: "one that reads a hand, beside a draw", steps: []FootprintStep{gain, drawOne}, setup: with("pt hand"), asks: true},
		{name: "one that reads no hand, beside a draw", steps: []FootprintStep{gain, drawOne}, setup: with("pt")},
		{name: "one on its own source", steps: []FootprintStep{gain, token}, setup: with("pt self")},
		{name: "a bonus attached elsewhere", steps: []FootprintStep{gain, token}, setup: with("pt fixed")},
		{name: "an anthem it can live without", steps: []FootprintStep{gain, token}, setup: with("anthem +1")},
		{name: "an anthem that keeps it alive", steps: []FootprintStep{gain, token}, setup: damaged(2, "anthem +1"), asks: true},
		{name: "lethal damage it survives", steps: []FootprintStep{gain, token}, setup: damaged(3, ""), asks: true},
		{name: "lethal damage it survives, life only", steps: []FootprintStep{gain, drain}, setup: damaged(3, "")},
		{name: "an Aura on it", steps: []FootprintStep{gain, token}, setup: func(b board) {
			id := push(b, "keyword")
			findBattlefieldCard(b.f.g, id).AttachedTo = TargetRef{Kind: TargetCard, ID: b.rule.InstanceID}
		}, asks: true},
		{name: "it is on a permanent", line: "Enchantment — Aura", steps: []FootprintStep{gain, token}, setup: func(b board) {
			b.rule.AttachedTo = TargetRef{Kind: TargetCard, ID: b.f.src}
		}, asks: true},
		{name: "it is on a player", line: "Enchantment — Aura Curse", steps: []FootprintStep{gain, token}, setup: func(b board) {
			b.rule.AttachedTo = TargetRef{Kind: TargetPlayer, ID: b.f.me.ID}
		}},
		{name: "it is on a player who can lose the game", line: "Enchantment — Aura Curse", steps: []FootprintStep{gain, drain}, setup: func(b board) {
			b.rule.AttachedTo = TargetRef{Kind: TargetPlayer, ID: b.f.g.Seats[2].ID}
		}, out: func(b board) uuid.UUID { return b.f.g.Seats[2].ID }, asks: true},
		{name: "stolen for as long as", steps: []FootprintStep{gain, token}, setup: func(b board) {
			b.f.g.ScopedEffects = append(b.f.g.ScopedEffects, ScopedEffect{Affected: []AffectedObject{{ID: b.rule.InstanceID}},
				Mods: []Mod{{Kind: ModSetController}}, Duration: Duration{Kind: ForAsLongAs}})
		}, asks: true},
		{name: "stolen for good", steps: []FootprintStep{gain, token}, setup: func(b board) {
			b.f.g.ScopedEffects = append(b.f.g.ScopedEffects, ScopedEffect{Affected: []AffectedObject{{ID: b.rule.InstanceID}},
				Mods: []Mod{{Kind: ModSetController}}, Duration: Duration{Kind: Indefinite}})
		}},
		{name: "a world permanent beside an entry", line: "World Enchantment", steps: []FootprintStep{gain, token}, asks: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := board{f: t8440Fixture(t)}
			line := c.line
			if line == "" {
				line = "Creature — Dinosaur"
			}
			id := pushBattlefieldForTest(b.f.g, b.f.opp.ID, "Rule", line, t8440Gain)
			b.rule = findBattlefieldCard(b.f.g, id)
			b.rule.Power, b.rule.Toughness = 3, 3
			if c.setup != nil {
				c.setup(b)
			}
			var accs []triggerAccess
			for _, s := range c.steps {
				accs = append(accs, b.f.mustAccess(t, s))
			}
			out := map[uuid.UUID]bool{}
			if c.out != nil {
				out[c.out(b)] = true
			}
			if card, may := b.f.g.ruleStaticConflictLocked(accs, out); may != c.asks {
				t.Errorf("may change %v (%s), want %v", may, card, c.asks)
			}
		})
	}
}

// An item that changes the source always asks, whatever else is in the batch:
// destroying, exiling, bouncing, a counter, a pump.
func TestAnItemThatChangesTheRulesSourceAlwaysAsks8440(t *testing.T) {
	stubRowDefs(t, t8440Defs())
	for _, key := range []string{t8440Gain, t8440Hex} {
		for _, s := range []FootprintStep{
			{Kind: FootprintDestroyTargets}, {Kind: FootprintExileTargets}, {Kind: FootprintReturnToHandTargets},
			{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne}, {Kind: FootprintGrantTargets},
		} {
			f := t8440Fixture(t)
			id := pushBattlefieldForTest(f.g, f.opp.ID, "Rule", "Creature — Dinosaur", key)
			findBattlefieldCard(f.g, id).Toughness = 3
			a := newTriggerAccess(f.me.ID)
			if !f.g.addFootprintStepLocked(&a, f.item(), s, []uuid.UUID{id}) {
				t.Fatalf("the check refused %+v", s)
			}
			if _, may := f.g.ruleStaticConflictLocked([]triggerAccess{a, f.mustAccess(t, gainOne)}, nil); !may {
				t.Errorf("%s on %s: no conflict", s.Kind, key)
			}
		}
	}
}

// A source that has lost its abilities can get them back partway: the rule
// starts, rather than stops.
func TestASilencedRuleCanStartMidBatch8440(t *testing.T) {
	stubRowDefs(t, t8440Defs())
	f := t8440Fixture(t)
	id := pushBattlefieldForTest(f.g, f.opp.ID, "Rule", "Creature — Dinosaur", t8440Gain)
	pushBattlefieldForTest(f.g, f.opp.ID, "removes", "Enchantment", "removes")
	c := findBattlefieldCard(f.g, id)
	c.Toughness = 3
	c.effective = &Characteristic{AbilitiesRemoved: true, Types: []string{"Creature"}, Toughness: 3, PTDefined: true}
	if d := catalogDef(catalogAbilityKeyOf(c)); d != nil && len(d.CantGainLife) > 0 {
		t.Fatal("the fixture's source still has its rule")
	}
	counter := f.mustAccess(t, FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne})
	drain := f.mustAccess(t, FootprintStep{Kind: FootprintLoseLifeEachOpponent, N: 1})
	gain := f.mustAccess(t, gainOne)
	if _, may := f.g.ruleStaticConflictLocked([]triggerAccess{gain, counter}, nil); !may {
		t.Error("a silenced source beside a change to the board: no conflict")
	}
	if _, may := f.g.ruleStaticConflictLocked([]triggerAccess{gain, drain}, nil); may {
		t.Error("a silenced source beside life changes alone: a conflict")
	}
}

// Hexproof matters only to an item with a player for its target, and a scheme
// goes only with its player.
func TestAPlayersHexproofIsReadOnlyByATargetedPlayer8440(t *testing.T) {
	stubRowDefs(t, t8440Defs())
	f := t8440Fixture(t)
	f.opp.Emblems.PushTop(Card{InstanceID: uuid.New(), Name: "Scheme", TypeLine: "Ongoing Scheme", OracleID: t8440Hex, Owner: f.opp.ID, Controller: f.opp.ID})
	gain, aimed := f.mustAccess(t, gainOne), f.mustAccess(t, gainOne)
	aimed.playerReads[f.opp.ID] = true
	out := map[uuid.UUID]bool{f.opp.ID: true}
	for _, c := range []struct {
		name string
		accs []triggerAccess
		out  map[uuid.UUID]bool
		want bool
	}{
		{"targeted, and it stays", []triggerAccess{gain, aimed}, nil, false},
		{"targeted, and its player can lose the game", []triggerAccess{gain, aimed}, out, true},
		{"no player targeted", []triggerAccess{gain, gain}, out, false},
	} {
		if _, may := f.g.ruleStaticConflictLocked(c.accs, c.out); may != c.want {
			t.Errorf("%s: %v, want %v", c.name, may, c.want)
		}
	}
}

// Only the two rules are read past, only where they are read from, and never
// a permanent's other rules.
func TestTheBoardCheckReadsPastTwoRulesOnly8440(t *testing.T) {
	gain := []CantGainLifeStatic{{Whose: CantGainLifeOpponents}}
	for _, c := range []struct {
		name string
		def  CardDef
		line string // in the emblem zone when set
		want bool   // opaque
	}{
		{"can't gain life", CardDef{CantGainLife: gain}, "", false},
		{"hexproof", CardDef{PlayerKeywords: []string{KeywordHexproof}}, "", false},
		{"both", CardDef{CantGainLife: gain, PlayerKeywords: []string{KeywordHexproof}}, "", false},
		{"can't gain life, and damage can't be prevented", CardDef{CantGainLife: gain, DamageCantBePrevented: []UnpreventableDamageStatic{{Scope: UnpreventableAll}}}, "", true},
		{"can't gain life, and can't draw", CardDef{CantGainLife: gain, DrawLimits: []DrawLimitStatic{{}}}, "", true},
		{"shroud", CardDef{PlayerKeywords: []string{KeywordShroud}}, "", true},
		{"hexproof and a protection", CardDef{PlayerKeywords: []string{KeywordHexproof, "protection from red"}}, "", true},
		{"hexproof with a condition", CardDef{PlayerKeywordsIf: []PlayerKeywordIf{{Keyword: KeywordHexproof}}}, "", true},
		{"an ongoing scheme's hexproof", CardDef{PlayerKeywords: []string{KeywordHexproof}}, "Ongoing Scheme", false},
		{"another scheme's hexproof", CardDef{PlayerKeywords: []string{KeywordHexproof}}, "Scheme", true},
		{"a scheme's can't gain life", CardDef{CantGainLife: gain}, "Ongoing Scheme", true},
	} {
		stubRowDefs(t, map[string]*CardDef{"probe": &c.def})
		f := t8440Fixture(t)
		if c.line == "" {
			pushBattlefieldForTest(f.g, f.opp.ID, "Probe", "Enchantment", "probe")
		} else {
			f.opp.Emblems.PushTop(Card{InstanceID: uuid.New(), Name: "Probe", TypeLine: c.line, OracleID: "probe", Owner: f.opp.ID, Controller: f.opp.ID})
		}
		if _, opaque := f.g.triggerOrderBoardOpaqueLocked(nil); opaque != c.want {
			t.Errorf("%s: opaque %v, want %v", c.name, opaque, c.want)
		}
	}
}
