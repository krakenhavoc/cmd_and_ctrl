package docsguard_test

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// botGuideFile is docs/bot.md relative to this package.
const botGuideFile = "../../../docs/bot.md"

// botGuideSections are the `## ` headings docs/bot.md may have. A new part of
// the guide to a bot seat is added here; how the heuristic decides something is
// a file in docs/bot/.
var botGuideSections = []string{
	"Adding a bot",
	"The four tiers",
	"How the heuristic prices a card",
	"How the heuristic plans a turn",
	"The curated decks",
	"Improvisation, and why an undo is free",
	"Show bot reasoning",
	"Decision log",
	"Per-game model spend (#735)",
	"Measuring the bot",
	"Cashing an edge two turns out (#1409)",
	"Engineering notes",
	"The entries",
}

// botTopicSections hold only their opening text: every `### ` they had is a
// file in docs/bot/.
var botTopicSections = []string{
	"How the heuristic prices a card",
	"How the heuristic plans a turn",
	"Cashing an edge two turns out (#1409)",
	"The entries",
}

// TestBotMDHoldsNoEntries is #8235's guard: docs/bot.md had grown past 1 MB
// because every bot branch wrote its entry there, where any two conflicted.
func TestBotMDHoldsNoEntries(t *testing.T) {
	data, err := os.ReadFile(botGuideFile)
	if err != nil {
		t.Fatalf("read %s: %v", botGuideFile, err)
	}
	section, fenced := "", false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		if fenced {
			continue
		}
		if title, ok := strings.CutPrefix(line, "## "); ok {
			section = strings.TrimSpace(title)
			if !slices.Contains(botGuideSections, section) {
				t.Errorf("docs/bot.md has the section %q: an entry goes in its own file in docs/bot/ (see its README.md)", section)
			}
		}
		if title, ok := strings.CutPrefix(line, "### "); ok && slices.Contains(botTopicSections, section) {
			t.Errorf("docs/bot.md has the entry %q under %q: it goes in its own file in docs/bot/ (see its README.md)", title, section)
		}
	}
}
