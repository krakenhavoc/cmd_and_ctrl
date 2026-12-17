package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oracle_text_test.go — #6752: a run that loads a dump installs the
// printed-text source the live server installs, so an arena seat's view
// carries each ability's printed text (StackItemView.AbilityText), as a
// live seat's does.
func TestLoadIndexInstallsThePrintedTextSource(t *testing.T) {
	const (
		oracle = "9242cd3e-1a71-4700-8182-9c1005616033"
		text   = "Whenever a creature you control enters, this enchantment deals 1 damage to each opponent."
	)
	dump := filepath.Join(t.TempDir(), "dump.json")
	if err := os.WriteFile(dump, []byte(`[{"object":"card","id":"5b7a7fb4-6f56-4f58-9d61-7d3c9b1c2b10","oracle_id":"`+oracle+
		`","name":"Impact Tremors","layout":"normal","mana_cost":"{1}{R}","cmc":2,"type_line":"Enchantment","oracle_text":"`+text+
		`","colors":["R"],"color_identity":["R"],"legalities":{"commander":"legal"},"set":"dtk","collector_number":"140","lang":"en"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { oracletext.SetSource(nil) })
	if loadIndex(io.Discard, dump) == nil {
		t.Fatal("the dump did not load")
	}
	ref := game.AbilityRef{Key: oracle, Slot: game.AbilitySlotTriggered, Ref: "own:0", Name: "Impact Tremors — 1 damage to each opponent"}
	if got := oracletext.AbilityText(ref); got != text {
		t.Errorf("ability text = %q, want %q", got, text)
	}
}
