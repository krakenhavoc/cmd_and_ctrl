package docsguard_test

import (
	"os"
	"testing"
)

// agentsFile is AGENTS.md relative to this package.
const agentsFile = "../../../AGENTS.md"

// agentsMaxBytes caps AGENTS.md at 15 KB. Every agent reads the file on
// every session, so the rules stay in it and the reference (commands,
// environment variables, endpoints, test knobs) goes to docs/ with a link.
const agentsMaxBytes = 15_000

// TestAgentsMDStaysSlim is #3351's guard: AGENTS.md is rules and links,
// not a reference manual. If it grows past the cap, move the new material
// to the docs/ file it belongs to and link it from AGENTS.md §3 or §5.
func TestAgentsMDStaysSlim(t *testing.T) {
	info, err := os.Stat(agentsFile)
	if err != nil {
		t.Fatalf("stat %s: %v", agentsFile, err)
	}
	if info.Size() > agentsMaxBytes {
		t.Errorf("AGENTS.md is %d bytes, over the %d-byte cap: move reference material to docs/ and link it from AGENTS.md", info.Size(), agentsMaxBytes)
	}
}

// botTestingFile is docs/bot-testing.md relative to this package.
const botTestingFile = "../../../docs/bot-testing.md"

// botTestingMaxBytes caps docs/bot-testing.md a little above the 36 KB it
// was cut to in #7515.
const botTestingMaxBytes = 40_000

// TestBotTestingMDStaysSlim is #7515's guard: docs/bot-testing.md is the
// bot's commands, gates and test knobs. It had grown past 1 MB because
// every measurement was added to its end, where any two bot branches
// conflicted. A measurement is a file in docs/bot-measurements/.
func TestBotTestingMDStaysSlim(t *testing.T) {
	info, err := os.Stat(botTestingFile)
	if err != nil {
		t.Fatalf("stat %s: %v", botTestingFile, err)
	}
	if info.Size() > botTestingMaxBytes {
		t.Errorf("docs/bot-testing.md is %d bytes, over the %d-byte cap: a measurement goes in its own file in docs/bot-measurements/ (see its README.md)", info.Size(), botTestingMaxBytes)
	}
}
