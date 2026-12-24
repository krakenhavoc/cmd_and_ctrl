package main

import (
	"io"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7942: --oracle-text is off by default, asks for the dump's index, and
// installs the index's Oracle text as game.OracleRulesText.
func TestArenaOracleTextFlag(t *testing.T) {
	off, err := parseArenaFlags([]string{"--seats", "heuristic,heuristic"}, io.Discard)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if off.oracleText || off.needsIndex {
		t.Errorf("without --oracle-text: oracleText %v, needsIndex %v; want both false on synthetic decks", off.oracleText, off.needsIndex)
	}
	on, err := parseArenaFlags([]string{"--seats", "heuristic,heuristic", "--oracle-text"}, io.Discard)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !on.oracleText || !on.needsIndex {
		t.Errorf("with --oracle-text: oracleText %v, needsIndex %v; want both true", on.oracleText, on.needsIndex)
	}

	prev := game.OracleRulesText
	t.Cleanup(func() { game.OracleRulesText = prev })
	oracle := uuid.New()
	idx := cards.NewIndex()
	idx.Put(cards.Card{ID: uuid.New(), OracleID: oracle, Name: "Daring Discovery", TypeLine: "Sorcery", Layout: "normal",
		OracleText: "Up to three target creatures can't block this turn.\nDiscover 4."})
	installOracleText(idx)
	if game.OracleRulesText == nil {
		t.Fatal("installOracleText left game.OracleRulesText nil")
	}
	text, ok := game.OracleRulesText(oracle.String())
	if !ok || text != "Up to three target creatures can't block this turn.\nDiscover 4." {
		t.Errorf("OracleRulesText = %q, %v", text, ok)
	}
}
