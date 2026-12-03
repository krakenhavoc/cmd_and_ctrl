package game

import "testing"

// augment_test.go — S7-09's pure pieces (augment.go). The cards drive the
// whole seam through the engine in cards/effects/tests/s82m.

func TestAugmentPartKeyRoundTrips(t *testing.T) {
	part := AugmentPartKey("aug-oracle|grant:x", "host-oracle")
	if part != "grant:augment:aug-oracle@host-oracle" {
		t.Fatalf("part %q", part)
	}
	a, h, ok := AugmentPartLender(part)
	if !ok || a != "aug-oracle" || h != "host-oracle" {
		t.Fatalf("lender %q %q %v", a, h, ok)
	}
	if AugmentPartKey("", "h") != "" || AugmentPartKey("a", "") != "" {
		t.Error("an empty side makes no part")
	}
	if _, _, ok := AugmentPartLender("grant:augment:onlyone"); ok {
		t.Error("a part with no host is not an augment part")
	}
}

func TestAugmentedValuesCombineTheTwoCards(t *testing.T) {
	host := PrintedValues{Name: "Dirty Rat", TypeLine: "Host Creature — Rat", ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 1, Toughness: 1, OracleID: "rat"}
	aug := PrintedValues{Name: "Humming-", TypeLine: "Creature — Bird", Colors: []string{"W"}, Power: 2, Toughness: 3, Keywords: []string{"flying"}}
	v := augmentedValues(host, aug, "grant:augment:hum@rat")
	if v.Name != "Humming-Dirty Rat" || v.Power != 3 || v.Toughness != 4 || v.ManaCost != "{1}{B}" || v.OracleID != "rat" {
		t.Errorf("combined: %+v", v)
	}
	if v.TypeLine != "Creature — Rat Bird" {
		t.Errorf("type line %q: Host gone, both creature types", v.TypeLine)
	}
	if len(v.Colors) != 2 || len(v.Keywords) != 1 || len(v.GrantedAbilities) != 1 {
		t.Errorf("colors %v keywords %v parts %v", v.Colors, v.Keywords, v.GrantedAbilities)
	}
	sup, types, _ := ParseTypeLine("Host Artifact Creature — Angel")
	if len(sup) != 1 || sup[0] != HostSupertype || len(types) != 2 {
		t.Errorf("Host is a supertype: %v %v", sup, types)
	}
}

func TestAugmentPartDefCompletesTheHostRow(t *testing.T) {
	hostRow := TriggeredAbility{Watches: []EventKind{EventETB}, Key: "Rat — target opponent discards a card", HostEffect: true,
		Effect: func(*Game, *StackItem) error { return nil }}
	host := &CardDef{Triggered: []TriggeredAbility{hostRow, {Watches: []EventKind{EventLTB}, Key: "Rat — other"}}}
	IdentifyCatalogRows("rat", host)
	aug := &CardDef{AugmentText: "Whenever a land you control enters,",
		AugmentTrigger: func(h TriggeredAbility, _ string) TriggeredAbility {
			h.Watches = []EventKind{EventDrawCard}
			return h
		}}
	key := AugmentPartKey("bat", "rat")
	d := AugmentPartDef(key, aug, host, "Bat-", "Rat", "text")
	if d == nil || len(d.Triggered) != 1 {
		t.Fatalf("one combined row: %+v", d)
	}
	r := d.Triggered[0]
	if r.HostEffect || r.Effect == nil || len(r.Watches) != 1 || r.Watches[0] != EventDrawCard || r.row.key != key {
		t.Errorf("combined row %+v", r)
	}
	if r.Key != "Bat-Rat — Whenever a land you control enters, target opponent discards a card" {
		t.Errorf("label %q", r.Key)
	}
	if AugmentPartDef(key, host, host, "", "", "") != nil {
		t.Error("a non-augment lends no augment part")
	}
	merged := &CardDef{Triggered: append([]TriggeredAbility(nil), host.Triggered...)}
	merged = dropAugmentedHostRows(merged, []string{key})
	if len(merged.Triggered) != 1 || merged.Triggered[0].Key != "Rat — other" {
		t.Errorf("the host's enters row is dropped, the rest kept: %+v", merged.Triggered)
	}
}
