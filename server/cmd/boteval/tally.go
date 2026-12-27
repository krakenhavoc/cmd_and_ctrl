package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestally"
)

// tallyFlags are the two switches every game-playing subcommand takes
// (#8662): --no-tally skips the run's line, --tally-dir writes it
// somewhere other than the repository's docs/bot-measurements/games-tally.
type tallyFlags struct {
	skip bool
	dir  string
}

func (t *tallyFlags) register(fs *flag.FlagSet) {
	fs.BoolVar(&t.skip, "no-tally", false, "don't add this run's games to docs/bot-measurements/games-tally/ (also: "+gamestally.EnvSwitch+"=off)")
	fs.StringVar(&t.dir, "tally-dir", "", "games tally directory (default: docs/bot-measurements/games-tally above the working directory)")
}

// record writes the run's tally file and says where, or why it wrote
// none. A failure to record is reported, never fatal: the games were
// played and their own report stands.
func (t tallyFlags) record(w io.Writer, cmd string, entries ...gamestally.Entry) {
	path, why, err := gamestally.Record(t.dir, t.skip, entries...)
	switch {
	case err != nil:
		say(w, "boteval %s: games tally: %v\n", cmd, err)
	case path != "":
		say(w, "games tally: %s\n", path)
	case why != "no games played":
		say(w, "games tally: %s\n", why)
	}
}

// tallyRev is "branch@sha" for the checkout the working directory is
// in, falling back to the binary's stamped revision and then "unknown".
func tallyRev() string {
	git := func(args ...string) string {
		out, err := exec.Command("git", args...).Output() // #nosec G204 -- fixed arguments
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	if sha := git("rev-parse", "--short=12", "HEAD"); sha != "" {
		branch := git("rev-parse", "--abbrev-ref", "HEAD")
		if branch == "" || branch == "HEAD" {
			return sha
		}
		return branch + "@" + sha
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 12 {
				return s.Value[:12]
			}
		}
	}
	return "unknown"
}

func runTally(args []string) int {
	fs := flag.NewFlagSet("tally", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dir := fs.String("dir", "", "games tally directory (default: docs/bot-measurements/games-tally above the working directory)")
	writeMD := fs.Bool("md", false, "rewrite the total in games-tally.md beside the directory")
	asJSON := fs.Bool("json", false, "print the totals as JSON")
	backfill := fs.Bool("backfill", false, "read the largest game count of each write-up in docs/bot-measurements and print them")
	write := fs.Bool("write", false, "with --backfill: record their sum as one estimated line (refused when the tally already holds one)")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *dir == "" {
		wd, _ := os.Getwd()
		if *dir = gamestally.FindDir(wd); *dir == "" {
			fmt.Fprintln(os.Stderr, "boteval tally: no docs/bot-measurements above the working directory: pass --dir")
			return 2
		}
	}
	if *backfill {
		return runBackfill(*dir, *write)
	}
	entries, err := gamestally.Read(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
		return 1
	}
	t := gamestally.Sum(entries)
	if *asJSON {
		blob, _ := json.MarshalIndent(t, "", "  ")
		fmt.Println(string(blob))
	} else {
		fmt.Print(t.Text())
	}
	if *writeMD {
		md := filepath.Join(filepath.Dir(*dir), "games-tally.md")
		blob, err := os.ReadFile(md) // #nosec G304 -- the repo's tally page
		if err != nil {
			fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
			return 1
		}
		out, err := gamestally.RewriteMarkdown(string(blob), t, time.Now())
		if err != nil {
			fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
			return 1
		}
		if err := os.WriteFile(md, []byte(out), 0o644); err != nil { // #nosec G306 -- a docs page
			fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
			return 1
		}
		fmt.Fprintf(os.Stderr, "rewrote %s\n", md)
	}
	return 0
}

func runBackfill(dir string, write bool) int {
	counts, err := gamestally.Backfill(filepath.Dir(dir))
	if err != nil {
		fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
		return 1
	}
	sum, named := 0, 0
	for _, c := range counts {
		if c.Games > 0 {
			named++
			fmt.Printf("%6d  %s  (%q)\n", c.Games, c.File, c.From)
		}
		sum += c.Games
	}
	fmt.Printf("backfill estimate: %s games, the largest count in each of %d write-ups (%d name none)\n",
		gamestally.Thousands(sum), named, len(counts)-named)
	if !write {
		return 0
	}
	entries, err := gamestally.Read(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
		return 1
	}
	for _, e := range entries {
		if e.Tool == "backfill" {
			fmt.Fprintln(os.Stderr, "boteval tally: the tally already holds a backfill line; remove its file first to redo it")
			return 1
		}
	}
	path, err := gamestally.Append(dir, gamestally.Entry{
		Date:     time.Now(),
		Tool:     "backfill",
		Rev:      tallyRev(),
		Table:    "mixed",
		Games:    sum,
		Estimate: true,
		Note:     fmt.Sprintf("the largest game count named in each of %d docs/bot-measurements write-ups (%d name none)", named, len(counts)-named),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "boteval tally: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "games tally: %s\n", path)
	return 0
}
