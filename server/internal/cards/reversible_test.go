package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// #8282 / ADR 0034: a card whose only printing in the dump is a
// reversible_card of one ordinary card is read from face 0; a dump with
// an ordinary printing resolves exactly as before.

const procOracle = "7246d45b-2185-4cdd-981b-5419b7d52bce"

func procFace(art string) string {
	return `{"object":"card_face","oracle_id":"` + procOracle + `","layout":"normal","name":"Anointed Procession",` +
		`"mana_cost":"{3}{W}","type_line":"Enchantment","oracle_text":"If an effect would create one or more tokens under your control, it creates twice that many of those tokens instead.",` +
		`"colors":["W"],"illustration_id":"` + art + `","image_uris":{"normal":"https://example.test/` + art + `.jpg"}}`
}

var (
	procReversible = `{"id":"` + pid(21) + `","name":"Anointed Procession // Anointed Procession","layout":"reversible_card","set":"sld","set_type":"box",` +
		`"collector_number":"1511","lang":"en","oracle_id":null,"mana_cost":null,"type_line":null,"color_identity":["W"],"legalities":{"commander":"legal"},` +
		`"card_faces":[` + procFace("a") + `,` + procFace("b") + `]}`
	procOrdinary = `{"id":"` + pid(22) + `","oracle_id":"` + procOracle + `","name":"Anointed Procession","layout":"normal","set":"akh","set_type":"expansion",` +
		`"collector_number":"2","lang":"en","mana_cost":"{3}{W}","type_line":"Enchantment","color_identity":["W"],"legalities":{"commander":"legal"}}`
	// An omen on a reversible: Scryfall repeats the creature's text on
	// both faces, so face 0 is not the whole card.
	omenReversible = `{"id":"` + pid(23) + `","name":"Bloomvine Regent // Claim Territory // Bloomvine Regent","layout":"reversible_card","set":"tdm","set_type":"expansion",` +
		`"collector_number":"381","lang":"en","oracle_id":null,"card_faces":[` +
		`{"oracle_id":"da1e019c-2ffb-412d-90d7-f2e5e5c44c4b","layout":"adventure","name":"Bloomvine Regent","mana_cost":"{3}{G}{G}","type_line":"Creature — Dragon","oracle_text":"Flying"},` +
		`{"oracle_id":"da1e019c-2ffb-412d-90d7-f2e5e5c44c4b","layout":"adventure","name":"Claim Territory","mana_cost":"{2}{G}","type_line":"Sorcery — Omen","oracle_text":"Flying"}]}`
	tokenReversible = `{"id":"` + pid(24) + `","name":"Mechtitan // Mechtitan","layout":"reversible_card","set":"sld","set_type":"box","collector_number":"9","lang":"en","oracle_id":null,"card_faces":[` +
		`{"oracle_id":"33333333-3333-3333-3333-333333333333","layout":"token","name":"Mechtitan","mana_cost":"","type_line":"Token Legendary Artifact Creature — Construct","oracle_text":""},` +
		`{"oracle_id":"33333333-3333-3333-3333-333333333333","layout":"token","name":"Mechtitan","mana_cost":"","type_line":"Token Legendary Artifact Creature — Construct","oracle_text":""}]}`
)

func loadRecords(t *testing.T, records ...string) *Index {
	t.Helper()
	path := filepath.Join(t.TempDir(), "default-cards.json")
	if err := os.WriteFile(path, []byte("["+strings.Join(records, ",")+"]"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return idx
}

func TestSoleReversiblePrintingReadsAsItsCard(t *testing.T) {
	idx := loadRecords(t, procReversible)
	oracle := uuid.MustParse(procOracle)
	c, ok := idx.FindByName("Anointed Procession")
	if !ok || c.OracleID != oracle {
		t.Fatalf("FindByName = %v, oracle %s; want %s", ok, c.OracleID, procOracle)
	}
	if c.Name != "Anointed Procession" || c.Layout != "normal" || c.TypeLine != "Enchantment" ||
		c.ManaCost != "{3}{W}" || !strings.Contains(c.OracleText, "twice that many") || len(c.CardFaces) != 0 {
		t.Errorf("read as %+v; want face 0's card, cost and text", c)
	}
	if c.ID != uuid.MustParse(pid(21)) || c.SetCode != "sld" || c.Legalities["commander"] != "legal" {
		t.Errorf("printing data lost: id %s set %q legalities %v", c.ID, c.SetCode, c.Legalities)
	}
	if c.ImageURIs["normal"] != "https://example.test/a.jpg" {
		t.Errorf("image %q, want face 0's", c.ImageURIs["normal"])
	}
	if !c.Playable() {
		t.Error("the card reads as unplayable")
	}
	if got, ok := idx.FindByOracleID(oracle); !ok || got.ID != c.ID {
		t.Errorf("FindByOracleID = %v %s; want the reversible's printing", ok, got.ID)
	}
	if got, ok := idx.Get(c.ID); !ok || got.OracleID != oracle {
		t.Errorf("Get(%s) = %v oracle %s; want the card", c.ID, ok, got.OracleID)
	}
}

func TestReversibleStaysAPlaceholderBesideAnOrdinaryPrinting(t *testing.T) {
	for _, order := range [][]string{{procReversible, procOrdinary}, {procOrdinary, procReversible}} {
		idx := loadRecords(t, order...)
		c, ok := idx.FindByName("Anointed Procession")
		if !ok || c.ID != uuid.MustParse(pid(22)) {
			t.Errorf("FindByName = %v %s; want the ordinary printing", ok, c.ID)
		}
		if got, _ := idx.FindByOracleID(uuid.MustParse(procOracle)); got.ID != uuid.MustParse(pid(22)) {
			t.Errorf("FindByOracleID = %s; want the ordinary printing", got.ID)
		}
		if got, ok := idx.Get(uuid.MustParse(pid(21))); !ok || got.Layout != "reversible_card" || got.Playable() {
			t.Errorf("the reversible record changed beside an ordinary printing: %v %+v", ok, got)
		}
	}
}

func TestReversibleOfAnOmenOrATokenStaysAPlaceholder(t *testing.T) {
	idx := loadRecords(t, omenReversible, tokenReversible)
	for _, name := range []string{"Bloomvine Regent", "Mechtitan"} {
		if c, ok := idx.FindByName(name); ok && (c.Playable() || c.OracleID != uuid.Nil) {
			t.Errorf("%s read as a card: %+v", name, c)
		}
	}
}
