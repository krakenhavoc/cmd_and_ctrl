package game

import (
	"slices"
	"testing"
)

func TestKeywordOfTextReadsAKeywordAbilitysOpening(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"Ward {2}", "ward"},
		{"Ward—Pay 3 life.", "ward"},
		{"Crew 3", "crew"},
		{"Equip {1}", "equip"},
		{"Equip Knight {1}", "equip"},
		{"Level up {1}{W}", "level up"},
		{"Bushido 1 (When this creature blocks or becomes blocked, it gets +1/+1 until end of turn.)", "bushido"},
		{"Exhaust — {2}{U}: Draw two cards.", "exhaust"},
		{"Living weapon", "living weapon"},
		{"Champion a Faerie", "champion"},
		{"Totem armor", "umbra armor"},
		{"{T}: Add {G}.", ""},
		{"Flying creatures you control get +1/+1.", ""},
		{"Enchanted creature gets +2/+2.", ""},
		{"Wardens of the Realm", ""},
	} {
		if got := KeywordOfText(c.text); got != c.want {
			t.Errorf("KeywordOfText(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestRowKeywordsFromMarksFlagsAndLabels(t *testing.T) {
	d := &CardDef{
		Activated: []ActivatedAbilityShape{
			{Label: "Crew 2"},
			{Label: "{T}: Draw a card."},
			{Label: "Reattach it.", Equip: true},
			{Label: "{1}: Hmm.", Keyword: "max speed"},
		},
		Triggered: []TriggeredAbility{
			{Key: "Hexbane Tortoise — ward {2}"},
			{Key: "Fading — remove a fade counter from it"},
			{Key: "X — sacrifice it unless you exile a creature", KeywordRow: "champion"},
			{Key: "Wayward Angel — sacrifice a creature"},
		},
		Static: []StaticAbility{{Label: "Gets +1/+1."}, {
			Keyword: "max speed", Layer: Layer7PT, SubLayer: SubLayer7C_Modify,
			AppliesTo: func(*Card, *Game, *Card) bool { return true },
			Apply:     func(*Characteristic, *Card, *Game, *Card) {},
		}},
		Replacements: []ReplacementEffect{{RowLabel: "Bloodthirst 2: enters with two +1/+1 counters."}},
	}
	want := []string{"crew", "equip", "max speed", "ward", "fading", "champion", "bloodthirst"}
	if got := RowKeywordsOf(d); !slices.Equal(got, want) {
		t.Fatalf("RowKeywordsOf = %v, want %v", got, want)
	}
	rows := KeywordRowsDef(d, "max speed", "Max speed.")
	if len(rows.Activated) != 1 || len(rows.Static) != 1 || len(rows.Triggered) != 0 || rows.GrantText != "Max speed." {
		t.Errorf("KeywordRowsDef(max speed) = %d activated, %d static, %d triggered", len(rows.Activated), len(rows.Static), len(rows.Triggered))
	}
	// A replacement is the recipient's own: carried as a granted one.
	if r := KeywordRowsDef(d, "bloodthirst", ""); len(r.GrantedReplacements) != 1 || len(r.Replacements) != 0 {
		t.Errorf("bloodthirst rows: %d granted replacements, %d replacements", len(r.GrantedReplacements), len(r.Replacements))
	}
	if r := KeywordRowsDef(nil, "kicker", "Kicker."); r == nil || r.GrantText != "Kicker." {
		t.Error("a keyword with no rows must still be a definition with its text")
	}
}

func TestKeywordPartKeyRoundTrips(t *testing.T) {
	part := KeywordPartKey("Ward", "abc#1|grant:x")
	name, lender, ok := KeywordPartLender(part)
	if !ok || name != "ward" || lender != "abc#1" {
		t.Fatalf("KeywordPartLender(%q) = %q %q %v", part, name, lender, ok)
	}
	if GrantKey(part) != part {
		t.Error("a keyword part must keep its grant prefix")
	}
	if _, _, ok := KeywordPartLender("grant:keyword:"); ok {
		t.Error("a part with no name is not a keyword part")
	}
	if p := KeywordPartKey("kicker", ""); p != KeywordPartPrefix+"kicker@" {
		t.Errorf("name-only part = %q", p)
	}
}

func TestKeywordListCoversScryfallsFamilyNames(t *testing.T) {
	var b keywordListBuilder
	b.token("plainswalk")
	b.token("protection from red")
	b.token("protection from blue")
	b.names([]string{"Landwalk", "Plainswalk", "Protection", "Kicker", "Scry", "Landfall"})
	var names, ids []string
	for _, k := range b.out {
		names = append(names, k.Name)
		ids = append(ids, k.ID)
	}
	if want := []string{"plainswalk", "protection", "protection", "kicker"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
	if want := []string{"plainswalk", "protection", "protection#2", "kicker"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}
