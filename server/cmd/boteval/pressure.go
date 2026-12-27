package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
)

// runPressure is `boteval pressure` (#8030): it sums the per-seat
// pressure records `boteval arena --pressure` wrote into games.jsonl.
// The watched seat is one contestant (an index into --seats); with
// --rotate it sat in every chair in turn.
func runPressure(args []string) int {
	fs := flag.NewFlagSet("pressure", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	watch := fs.Int("watch", 0, "the watched contestant: its index in the run's --seats")
	name := fs.String("name", "", "the watched seat's label in the report (default: contestant <watch>)")
	asJSON := fs.Bool("json", false, "print the summary as JSON instead of Markdown")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "boteval pressure: name one or more games.jsonl files (globs allowed)")
		return 2
	}
	var games []botarena.GameResult
	for _, pat := range fs.Args() {
		paths, err := filepath.Glob(pat)
		if err != nil || len(paths) == 0 {
			fmt.Fprintf(os.Stderr, "boteval pressure: %s: no such file\n", pat)
			return 1
		}
		for _, p := range paths {
			gs, err := readGames(p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "boteval pressure: %s: %v\n", p, err)
				return 1
			}
			games = append(games, gs...)
		}
	}
	label := *name
	if label == "" {
		label = fmt.Sprintf("contestant %d", *watch)
	}
	s := botarena.SummarizePressure(games, *watch, label)
	if s.OtherSizes > 0 {
		fmt.Fprintf(os.Stderr, "boteval pressure: skipped %d games that didn't seat four: the summary's roles are a four-seat table's (the arena report's teammate fire covers an Emperor table)\n", s.OtherSizes)
	}
	if s.Games == 0 {
		fmt.Fprintln(os.Stderr, "boteval pressure: no four-seat game carries a pressure record: play them with `boteval arena --pressure`")
		return 1
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(s); err != nil {
			return 1
		}
		return 0
	}
	fmt.Print(botarena.PressureMarkdown(s))
	return 0
}

func readGames(path string) ([]botarena.GameResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []botarena.GameResult
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<30)
	for sc.Scan() {
		var g botarena.GameResult
		if err := json.Unmarshal(sc.Bytes(), &g); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, sc.Err()
}
