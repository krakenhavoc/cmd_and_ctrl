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
		{"a keyword static row whose keyword is not printed", &CardDef{Static: []StaticAbility{paStatic(), {Keywords: []string{"trample"}}}},
			"Flying\nOther creatures you control get +1/+1."},
		{"a keyword triggered row whose keyword is not printed", &CardDef{Triggered: []TriggeredAbility{{Keyword: "flanking"}}, Static: []StaticAbility{paStatic()}},
			"Flying\nOther creatures you control get +1/+1."},
		{"two activated rows of one cost on two paragraphs", &CardDef{Activated: []ActivatedAbilityShape{{Label: "{1}: x"}, {Label: "{1}: y"}}},
			"{1}: Draw a card.\n{1}: Scry 1."},
		{"a hint beside a slot outside the five", &CardDef{Triggered: []TriggeredAbility{paTrig()}, XMatters: true, CantBeCountered: true},
			"This spell can't be countered.\nWhen this creature enters, draw a card."},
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

func TestPrintedAbilitiesReadsActivatedLabelsAndKeywordRows(t *testing.T) {
	d := &CardDef{
		Triggered: []TriggeredAbility{{Keyword: "flanking"}, paTrig()},
		Activated: []ActivatedAbilityShape{
			{Label: "{2}{B}: Regenerate Bog Thing."},
			{Label: "{1}, {T}: Draw a card, then discard a card."},
			{Label: "Swampcycling {2}", Cycling: true},
			{Label: "Islandcycling {2}", Cycling: true},
			{Label: "Specialize"},
		},
		Static:   []StaticAbility{{Keywords: []string{"exploit"}}, paStatic()},
		XMatters: true,
	}
	text := "Flanking (Whenever a creature without flanking blocks this creature, it gets -1/-1.)\n" +
		"Exploit\n" +
		"Creatures you control get +1/+0.\n" +
		"When this creature enters, choose one —\n\u2022 Draw a card.\n\u2022 Scry 2.\n" +
		"{2}{B}: Regenerate this creature.\n" +
		"{1}, {T}: Draw a card, then discard a card.\n" +
		"Islandcycling {2}, swampcycling {2}\n" +
		"Specialize {2}"
	got, ok := PrintedAbilitiesOf(d, text)
	if !ok {
		t.Fatal("the grouping is forced by the labels and keywords and was not derived")
	}
	want := []PrintedAbilityRows{
		{},
		{Static: []int{0}},
		{Static: []int{1}},
		{Triggered: []int{1}},
		{Activated: []int{0}},
		{Activated: []int{1}},
		{Activated: []int{2, 3}},
		{Activated: []int{4}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d abilities %+v, want %d", len(got), got, len(want))
	}
	if got[0].Keyword != "flanking" {
		t.Errorf("ability 0 = %+v, want the flanking token", got[0])
	}
	for i := 1; i < len(want); i++ {
		if got[i].Keyword != "" || !paRowsEqual(got[i].Rows, want[i]) {
			t.Errorf("ability %d = %+v, want rows %+v", i, got[i], want[i])
		}
	}
	if got[3].Text != "When this creature enters, choose one \u2014\n\u2022 Draw a card.\n\u2022 Scry 2." {
		t.Errorf("the modal ability's text is %q, want its bullets with it", got[3].Text)
	}
}

func TestPrintedAbilityParagraphsJoinsBulletsTablesAndLevelBands(t *testing.T) {
	text := "When this creature enters, roll a d20.\n1\u20149 | Draw a card.\n20 | Draw two cards.\n" +
		"Level up {2}\nLEVEL 1-3\n2/3\nFlying\nLEVEL 4+\n4/5\nFlying, trample\n"
	got := PrintedAbilityParagraphs(text)
	want := []string{
		"When this creature enters, roll a d20.\n1\u20149 | Draw a card.\n20 | Draw two cards.",
		"Level up {2}",
		"LEVEL 1-3\n2/3\nFlying",
		"LEVEL 4+\n4/5\nFlying, trample",
	}
	if !slices.Equal(got, want) {
		t.Errorf("paragraphs = %q, want %q", got, want)
	}
	if c := PrintedParagraphClass("I, II \u2014 Draw a card."); c != "triggered" {
		t.Errorf("a chapter ability is %q, want triggered", c)
	}
}

func TestPrintedAbilitiesUsesDeclaredSlots(t *testing.T) {
	d := &CardDef{
		Triggered:       []TriggeredAbility{paTrig()},
		CantBeCountered: true,
		BlockRules:      []BlockRule{{}, {}},
		PrintedAbilityRows: []PrintedAbilityRows{
			{Slots: []string{"CantBeCountered"}},
			{Slots: []string{"BlockRules~1"}},
			{Triggered: []int{0}},
		},
	}
	text := "This spell can't be countered.\nThis creature can't block.\nWhen this creature enters, draw a card."
	got, ok := PrintedAbilitiesOf(d, text)
	if !ok || len(got) != 3 || !slices.Equal(got[1].Rows.Slots, []string{"BlockRules~1"}) {
		t.Fatalf("got %+v %v, want the declared slots", got, ok)
	}
	for name, rows := range map[string][]PrintedAbilityRows{
		"an empty entry":          {{Slots: []string{"CantBeCountered"}}, {}, {Triggered: []int{0}}},
		"a zero slot":             {{Slots: []string{"CantBeCountered"}}, {Slots: []string{"FlashIf"}}, {Triggered: []int{0}}},
		"an element out of range": {{Slots: []string{"CantBeCountered"}}, {Slots: []string{"BlockRules~2"}}, {Triggered: []int{0}}},
		"no rows beside a row":    {{Slots: []string{"CantBeCountered"}}, {NoRows: true, Slots: []string{"BlockRules"}}, {Triggered: []int{0}}},
		"a row slot by name":      {{Slots: []string{"CantBeCountered"}}, {Slots: []string{"Triggered"}}, {Triggered: []int{0}}},
		"an element of a bool":    {{Slots: []string{"CantBeCountered~0"}}, {Slots: []string{"BlockRules"}}, {Triggered: []int{0}}},
	} {
		bad := *d
		bad.PrintedAbilityRows = rows
		if got, ok := PrintedAbilitiesOf(&bad, text); ok {
			t.Errorf("%s: got %+v, want no grouping", name, got)
		}
	}
	part := PrintedAbilityPart("lender", PrintedAbilityRows{Slots: []string{"BlockRules~1", "CantBeCountered"}})
	if part != PrintedAbilityPartPrefix+"fBlockRules~1.fCantBeCountered:lender" {
		t.Fatalf("part = %q", part)
	}
	_, rows, ok := PrintedAbilityPartLender(part)
	if !ok || !slices.Equal(rows.Slots, []string{"BlockRules~1", "CantBeCountered"}) {
		t.Fatalf("read back %+v %v", rows, ok)
	}
	pd := PrintedAbilityPartDef(d, rows, "t")
	if pd == nil || len(pd.BlockRules) != 1 || !pd.CantBeCountered || len(pd.Triggered) != 0 {
		t.Errorf("part def = %+v, want one block rule and can't be countered only", pd)
	}
	if PrintedAbilityPartDef(d, PrintedAbilityRows{Slots: []string{"FlashIf"}}, "") != nil {
		t.Error("a slot the lender does not fill resolved")
	}
	// One slot may implement two paragraphs.
	shared := *d
	shared.PrintedAbilityRows = []PrintedAbilityRows{{Slots: []string{"CantBeCountered"}}, {Slots: []string{"BlockRules", "CantBeCountered"}}, {Triggered: []int{0}}}
	if _, ok := PrintedAbilitiesOf(&shared, text); !ok {
		t.Error("a slot named by two paragraphs was refused")
	}
}

func TestPrintedAbilitiesNoRowsEntryLendsTextAlone(t *testing.T) {
	d := &CardDef{
		Triggered:          []TriggeredAbility{paTrig()},
		PrintedAbilityRows: []PrintedAbilityRows{{Triggered: []int{0}}, {NoRows: true}},
	}
	text := "When this creature enters, draw a card.\nChoose a Background (You can have a Background as a second commander.)"
	got, ok := PrintedAbilitiesOf(d, text)
	if !ok || len(got) != 2 || !got[1].Rows.NoRows {
		t.Fatalf("got %+v %v, want the background paragraph as a NoRows ability", got, ok)
	}
	spec, ok := FormatPrintedAbilityRows(d.PrintedAbilityRows)
	if !ok || spec != "t0 | x" {
		t.Fatalf("spec = %q %v", spec, ok)
	}
	back, ok := ParsePrintedAbilityRows(spec)
	if !ok || len(back) != 2 || !back[1].NoRows || !paRowsEqual(back[0], PrintedAbilityRows{Triggered: []int{0}}) {
		t.Fatalf("parsed %+v %v", back, ok)
	}
	part := PrintedAbilityPart("lender", got[1].Rows)
	if part != PrintedAbilityPartPrefix+"x:lender" {
		t.Fatalf("part = %q", part)
	}
	_, rows, ok := PrintedAbilityPartLender(part)
	pd := PrintedAbilityPartDef(d, rows, "Choose a Background")
	if !ok || pd == nil || len(pd.Triggered) != 0 || pd.GrantText != "Choose a Background" {
		t.Errorf("part def = %+v, want the text alone", pd)
	}
	shared := &CardDef{
		Triggered:          []TriggeredAbility{paTrig()},
		PrintedAbilityRows: []PrintedAbilityRows{{Triggered: []int{0}}, {Triggered: []int{0}, Shared: true}},
	}
	exploit := "Exploit\nWhen this creature exploits a creature, draw a card."
	if _, ok := PrintedAbilitiesOf(shared, exploit); !ok {
		t.Error("a Shared entry naming another entry's row was refused")
	}
	if spec, _ := FormatPrintedAbilityRows(shared.PrintedAbilityRows); spec != "t0 | t0.u" {
		t.Errorf("shared spec = %q", spec)
	}
	if back, ok := ParsePrintedAbilityRows("t0 | t0.u"); !ok || !back[1].Shared || back[0].Shared {
		t.Errorf("parsed %+v %v", back, ok)
	}
	shared.PrintedAbilityRows[1].Shared = false
	if _, ok := PrintedAbilitiesOf(shared, exploit); ok {
		t.Error("a row named twice without Shared was accepted")
	}
	for _, bad := range []string{"x.t0", "t0.x", "xx", "", "u", "x.u"} {
		if _, ok := ParsePrintedAbilityRows(bad); ok {
			t.Errorf("%q parsed as a grouping", bad)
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
