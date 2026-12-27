package gamestally

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// FileCount is one write-up's largest game count and the text it was
// read from.
type FileCount struct {
	File  string
	Games int
	From  string
}

// backfillSkip are the files in docs/bot-measurements that are not
// write-ups of games.
var backfillSkip = map[string]bool{"README.md": true, "moved.md": true, "games-tally.md": true}

var (
	// "240 all-heuristic four-seat games", "1,152 games": a count, up
	// to three describing words, then the plural. A singular "game"
	// after a number is a seed's name ("the 1000 game"), not a count.
	countGames = regexp.MustCompile(`(?i)\b(\d{1,3}(?:,\d{3})+|\d+)((?:\s+[a-z][a-z-]*){0,3})\s+games\b`)
	// "an earlier 48-game run".
	countHyphen = regexp.MustCompile(`(?i)\b(\d{1,3}(?:,\d{3})+|\d+)-game\b`)
	// A result: "15 / 24 (62.5%", "29 / 48, 60.4%", "won 144 of 288,
	// 50.0%". A bare "20 of 971 (2.1%" or an unspaced "112/5391 (2.1%" counts decisions.
	countResult = regexp.MustCompile(`(?i)(?:\b\d+\s+/\s+|\bwon\s+\d+\s+of\s+)(\d{1,3}(?:,\d{3})+|\d+)\s*[,(]\s*\d+(?:\.\d+)?%`)
)

// countStop are words that, between a number and "games", mean the
// number counts something else: "17 rounds and 24 games", "9 of the
// games", "seed 3 in their games".
var countStop = map[string]bool{
	"in": true, "of": true, "and": true, "or": true, "the": true, "a": true, "an": true,
	"round": true, "rounds": true, "turn": true, "turns": true, "to": true, "from": true,
	"per": true, "across": true, "out": true, "with": true, "at": true, "on": true,
	"for": true, "than": true, "by": true, "each": true, "every": true, "those": true,
	"these": true, "its": true, "their": true, "that": true, "which": true, "seed": true,
	"seeds": true, "deal": true, "deals": true, "won": true, "lost": true, "both": true,
}

// LargestGameCount reads the largest number of games one write-up
// names, 0 when it names none. It is an estimate of what the write-up
// played: a page that reports several runs counts only its biggest,
// and a page that cites another's games may count them again.
func LargestGameCount(text string) (int, string) {
	best, from := 0, ""
	take := func(num, src string) {
		n, err := strconv.Atoi(strings.ReplaceAll(num, ",", ""))
		if err == nil && n > best {
			best, from = n, strings.Join(strings.Fields(src), " ")
		}
	}
	for _, m := range countGames.FindAllStringSubmatch(text, -1) {
		stopped := false
		for _, w := range strings.Fields(m[2]) {
			if countStop[strings.ToLower(w)] {
				stopped = true
				break
			}
		}
		if !stopped {
			take(m[1], m[0])
		}
	}
	for _, m := range countHyphen.FindAllStringSubmatch(text, -1) {
		take(m[1], m[0])
	}
	for _, line := range strings.Split(text, "\n") {
		// A suite count ("2755 / 2951") is positions, not games.
		low := strings.ToLower(line)
		if strings.Contains(low, "suite") || strings.Contains(low, "judged") || strings.Contains(low, "position") {
			continue
		}
		for _, m := range countResult.FindAllStringSubmatch(line, -1) {
			take(m[1], m[0])
		}
	}
	return best, from
}

// Backfill reads every write-up in dir (docs/bot-measurements) and
// returns each one's largest game count, sorted by file name.
func Backfill(dir string) ([]FileCount, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var out []FileCount
	for _, name := range names {
		base := filepath.Base(name)
		if backfillSkip[base] {
			continue
		}
		blob, err := os.ReadFile(name) // #nosec G304 -- a write-up in the repo
		if err != nil {
			return nil, err
		}
		n, from := LargestGameCount(string(blob))
		out = append(out, FileCount{File: base, Games: n, From: from})
	}
	return out, nil
}
