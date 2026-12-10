package game

import (
	"slices"
	"testing"
)

// printed_abilities_test.go — S82 GAP12 (#6479): the printed-ability
// grouping. The derivation answers only where the text forces the
// grouping and refuses everything else; a declared grouping is checked
// against the text and the rows.

func paTrig() TriggeredAbility     { return TriggeredAbility{Key: "t"} }
func paAct() ActivatedAbilityShape { return ActivatedAbilityShape{Label: "a"} }
func paStatic() StaticAbility      { return StaticAbility{Label: "s"} }
func paRepl() ReplacementEffect    { return ReplacementEffect{} }
func paMana() ManaAbilityShape     { return ManaAbilityShape{} }
func paRowsEqual(a, b PrintedAbilityRows) bool {
	return slices.Equal(a.Triggered, b.Triggered) && slices.Equal(a.Activated, b.Activated) &&
		slices.Equal(a.Mana, b.Mana) && slices.Equal(a.Static, b.Static) && slices.Equal(a.Replacements, b.Replacements)
}

func TestPrintedAbilitiesDerivesOneParagraphOfEachClass(t *testing.T) {
	d := &CardDef{
		Triggered:     []TriggeredAbility{paTrig()},
		Activated:     []ActivatedAbilityShape{paAct()},
		ManaAbilities: []ManaAbilityShape{paMana()},
		Static:        []StaticAbility{paStatic()},
	}
	text := "Flying, protection from red and from blue\n" +
		"This creature enters with a +1/+1 counter on it and other creatures you control get +1/+1. (Reminder: it's big.)\n" +
		"Landfall — Whenever a land you control enters, draw a card.\n" +
		"{2}, {T}: Tap target creature.\n" +
		"{T}: Add {G}."
	got, ok := PrintedAbilitiesOf(d, text)
	if !ok {
		t.Fatal("the grouping is forced and was not derived")
	}
	want := []PrintedAbility{
		{Text: "Flying", Keyword: "flying"},
		{Text: "protection from red", Keyword: "protection from red"},
		{Text: "protection from blue", Keyword: "protection from blue"},
		{Text: "This creature enters with a +1/+1 counter on it and other creatures you control get +1/+1.", Rows: PrintedAbilityRows{Static: []int{0}}},
		{Text: "Landfall — Whenever a land you control enters, draw a card.", Rows: PrintedAbilityRows{Triggered: []int{0}}},
		{Text: "{2}, {T}: Tap target creature.", Rows: PrintedAbilityRows{Activated: []int{0}}},
		{Text: "{T}: Add {G}.", Rows: PrintedAbilityRows{Mana: []int{0}}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d abilities %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i].Text != want[i].Text || got[i].Keyword != want[i].Keyword || !paRowsEqual(got[i].Rows, want[i].Rows) {
			t.Errorf("ability %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestPrintedAbilitiesRefusesAGroupingTheTextDoesNotForce(t *testing.T) {
	for _, tc := range []struct {
		name string
		d    *CardDef
		text string
	}{
		{"two triggered paragraphs", &CardDef{Triggered: []TriggeredAbility{paTrig(), paTrig()}},
			"When this creature enters, draw a card.\nWhenever this creature attacks, draw a card."},
		{"two static paragraphs", &CardDef{Static: []StaticAbility{paStatic(), paStatic()}},
			"Other creatures you control get +1/+1.\nCreatures your opponents control get -1/-0."},
		{"a row no paragraph claims (a keyword's own row)", &CardDef{Activated: []ActivatedAbilityShape{paAct()}},
			"Cycling {2}"},
		{"a paragraph no row implements", &CardDef{},
			"When this creature enters, draw a card."},
		{"a static paragraph with no row", &CardDef{Triggered: []TriggeredAbility{paTrig()}},
			"This creature can't block.\nWhen this creature enters, draw a card."},
		{"a slot outside the five", &CardDef{Triggered: []TriggeredAbility{paTrig()}, CantBeCountered: true},
			"This spell can't be countered.\nWhen this creature enters, draw a card."},
		{"no definition", nil, "When this creature enters, draw a card."},
		{"a replacement beside a keyword line (it may be the keyword's)", &CardDef{Replacements: []ReplacementEffect{paRepl()}},
			"Flying\nThis creature enters with a +1/+1 counter on it."},
		{"a keyword static row", &CardDef{Static: []StaticAbility{paStatic(), {Keywords: []string{"flying"}}}},
			"Flying\nOther creatures you control get +1/+1."},
		{"two static rows beside a keyword line (one may be the keyword's)", &CardDef{Static: []StaticAbility{paStatic(), paStatic()}},
			"Ward {2}\nOther creatures you control get +1/+1."},
		{"a keyword's activated row", &CardDef{Activated: []ActivatedAbilityShape{{Cycling: true}}},
			"{2}: Draw a card."},
	} {
		if got, ok := PrintedAbilitiesOf(tc.d, tc.text); ok {
			t.Errorf("%s: derived %+v, want no grouping", tc.name, got)
		}
	}
}

func TestPrintedAbilitiesGroupsAStaticParagraphsReplacementWithItsStatics(t *testing.T) {
	d := &CardDef{Static: []StaticAbility{paStatic()}, Replacements: []ReplacementEffect{paRepl()}}
	got, ok := PrintedAbilitiesOf(d, "This creature enters with a +1/+1 counter on it and other creatures you control get +1/+1.")
	if !ok || len(got) != 1 || !paRowsEqual(got[0].Rows, PrintedAbilityRows{Static: []int{0}, Replacements: []int{0}}) {
		t.Errorf("got %+v %v, want one ability with the static and the replacement", got, ok)
	}
}

func TestPrintedAbilitiesOfAVanillaOrKeywordOnlyCardNeedNoDefinition(t *testing.T) {
	if got, ok := PrintedAbilitiesOf(nil, ""); !ok || len(got) != 0 {
		t.Errorf("vanilla: %+v %v, want no abilities", got, ok)
	}
	got, ok := PrintedAbilitiesOf(nil, "Flying, vigilance")
	if !ok || len(got) != 2 || got[0].Keyword != "flying" || got[1].Keyword != "vigilance" {
		t.Errorf("keyword-only: %+v %v, want flying and vigilance", got, ok)
	}
	// A sentence that names keywords is not a keyword line.
	if _, ok := PrintedAbilitiesOf(nil, "Flying, vigilance."); ok {
		t.Error("a sentence ending in a full stop was read as a keyword line")
	}
}

func TestPrintedAbilitiesUsesADeclaredGrouping(t *testing.T) {
	d := &CardDef{
		Triggered: []TriggeredAbility{paTrig(), paTrig()},
		Static:    []StaticAbility{paStatic()},
		PrintedAbilityRows: []PrintedAbilityRows{
			{Triggered: []int{1}},
			{Triggered: []int{0}, Static: []int{0}},
		},
	}
	text := "Whenever this creature attacks, draw a card.\nWhen this creature enters, it gets +1/+1 for as long as you control it."
	got, ok := PrintedAbilitiesOf(d, text)
	if !ok || len(got) != 2 {
		t.Fatalf("got %+v %v, want the two declared abilities", got, ok)
	}
	if !paRowsEqual(got[0].Rows, PrintedAbilityRows{Triggered: []int{1}}) || !paRowsEqual(got[1].Rows, PrintedAbilityRows{Triggered: []int{0}, Static: []int{0}}) {
		t.Errorf("got %+v, want the declared rows in printed order", got)
	}
	// A declaration that does not fit is no grouping.
	for name, rows := range map[string][]PrintedAbilityRows{
		"too few entries": {{Triggered: []int{0, 1}, Static: []int{0}}},
		"a row twice":     {{Triggered: []int{0}}, {Triggered: []int{0}, Static: []int{0}}},
		"a missing row":   {{Triggered: []int{2}}, {Triggered: []int{0}}},
	} {
		bad := *d
		bad.PrintedAbilityRows = rows
		if got, ok := PrintedAbilitiesOf(&bad, text); ok {
			t.Errorf("%s: got %+v, want no grouping", name, got)
		}
	}
}

func TestPrintedAbilityPartRoundTripsAndLendsOnlyItsRows(t *testing.T) {
	rows := PrintedAbilityRows{Triggered: []int{1}, Static: []int{0, 2}, Replacements: []int{0}}
	part := PrintedAbilityPart("lender-oracle#1|grant:other", rows)
	if part != PrintedAbilityPartPrefix+"t1.s0.s2.r0:lender-oracle#1" {
		t.Fatalf("part = %q", part)
	}
	key, back, ok := PrintedAbilityPartLender(part)
	if !ok || key != "lender-oracle#1" || !paRowsEqual(back, rows) {
		t.Fatalf("read back %q %+v %v", key, back, ok)
	}
	for _, bad := range []string{"grant:merged:x", PrintedAbilityPartPrefix + ":x", PrintedAbilityPartPrefix + "t1", PrintedAbilityPartPrefix + "q1:x", PrintedAbilityPartPrefix + "t-1:x"} {
		if _, _, ok := PrintedAbilityPartLender(bad); ok {
			t.Errorf("%q read as a printed-ability part", bad)
		}
	}
	if PrintedAbilityPart("", rows) != "" || PrintedAbilityPart("k", PrintedAbilityRows{}) != "" {
		t.Error("an empty key or no rows made a part")
	}

	lender := &CardDef{
		Triggered:    []TriggeredAbility{{Key: "first"}, {Key: "second"}},
		Activated:    []ActivatedAbilityShape{paAct()},
		Static:       []StaticAbility{{Label: "s0"}, {Label: "s1"}, {Label: "s2"}},
		Replacements: []ReplacementEffect{paRepl()},
	}
	IdentifyCatalogRows("lender-oracle#1", lender)
	d := PrintedAbilityPartDef(lender, rows, "the text")
	if d == nil || len(d.Triggered) != 1 || d.Triggered[0].Key != "second" || len(d.Activated) != 0 ||
		len(d.Static) != 2 || d.Static[0].Label != "s0" || d.Static[1].Label != "s2" ||
		len(d.Replacements) != 0 || len(d.GrantedReplacements) != 1 || d.GrantText != "the text" {
		t.Fatalf("part def = %+v, want trigger 1, statics 0 and 2, the replacement as granted", d)
	}
	// The lent trigger keeps the lender's catalog stamp (#1497).
	if d.Triggered[0].row != (catalogRowID{key: "lender-oracle#1", index: 1}) {
		t.Errorf("the lent trigger's stamp is %+v, want the lender's row 1", d.Triggered[0].row)
	}
	if PrintedAbilityPartDef(lender, PrintedAbilityRows{Triggered: []int{5}}, "") != nil {
		t.Error("a row the lender does not have resolved")
	}
}
