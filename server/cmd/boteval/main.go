// Command boteval is the bot evaluation harness: the tools that
// measure what the AI bot seat actually does, as opposed to what ADR
// 0033 says it should.
//
// It is a separate binary rather than a test because the interesting
// runs need things CI does not have — a model endpoint, a Scryfall
// dump, minutes of wall clock — and because their output is a report
// somebody reads, not a pass/fail.
//
//	boteval probe   one real request in the funnel's exact shape,
//	                against a configured endpoint, with the transport
//	                facts printed: prompt tokens vs the client-side
//	                estimate, finish_reason, whether a reasoning field
//	                came back, whether the reply parsed.
//
//	boteval suite   the labelled position suite: run a policy over every
//	                labelled window and report agreement, harvest new
//	                candidate windows out of decision logs, or render one
//	                position as the exact prompt a model would see.
//
//	boteval strength  today's heuristic against the one pinned at
//	                pinned.Commit: win share, Elo and their intervals over
//	                the curated tables, and the strength suite's pass
//	                rate by area for both (#3615).
//
//	boteval arena   N headless bot-vs-bot games, with win rates and
//	                Wilson intervals, the funnel's own counters and
//	                the decision-latency tails, written out as a
//	                report block and a machine-readable summary.
//
// Build it with `make -C server build-boteval`.
//
// # Why cmd/ may do what internal/aiseat may not
//
// This package imports internal/game, which every policy package
// under aiseat/ is forbidden to (ADR 0033 §3, enforced by
// TestPolicyPackagesDoNotImportGame). That is not a loophole: the ban
// is on POLICIES, because a policy holding the authoritative state
// could read an opponent's hand. This binary is a harness — it builds
// a game, plays it, and hands each policy nothing but the filtered
// aiseat.Input the runner would.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "probe", "arena", "suite":
		if note := contextTokensNote(); note != "" {
			fmt.Fprintln(os.Stderr, note)
		}
	}
	switch cmd := os.Args[1]; cmd {
	case "probe":
		os.Exit(runProbe(os.Args[2:]))
	case "arena":
		os.Exit(runArena(os.Args[2:]))
	case "suite":
		os.Exit(runSuite(os.Args[2:]))
	case "strength":
		os.Exit(runStrength(os.Args[2:]))
	case "pressure":
		os.Exit(runPressure(os.Args[2:]))
	case "tally":
		os.Exit(runTally(os.Args[2:]))
	case "redecide":
		os.Exit(runRedecide(os.Args[2:]))
	case "-h", "--help", "help":
		usage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "boteval: unknown subcommand %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `boteval — the AI bot seat's evaluation harness

usage: boteval <subcommand> [flags]

subcommands:
  probe   send ONE request in the funnel's exact shape to the configured
          model endpoint and print what came back: prompt/completion
          tokens, finish_reason, whether a reasoning field was present,
          whether the reply parsed as an index, and wall time.

          boteval probe [--endpoint URL] [--model ID] [--max-tokens N] [--think]
                        [--temperature T] [--deck mono-red-aggro]
                        [--dump path/to/default-cards.json]

          Env fallbacks: CMDCTRL_OPENAI_ENDPOINT, CMDCTRL_OPENAI_API_KEY,
          CMDCTRL_BOT_MODEL, CMDCTRL_BOT_THINK, CMDCTRL_BOT_MAX_TOKENS,
          CMDCTRL_BOT_TEMPERATURE, CMDCTRL_SCRYFALL_DUMP.

  arena   play N bot-vs-bot games headlessly and report who won, how
          the funnel behaved and how long decisions took. Stalls are
          reported, not fatal.

          boteval arena --seats heuristic,heuristic [--decks a,b]
                        [--names a,b]
                        [--games N] [--seed N] [--rotate] [--lockstep]
                        [--turn-budget N] [--wall 30m] [--stall 0]
                        [--max-think 20s] [--think] [--max-tokens N]
                        [--temperature T]
                        [--model ID] [--frontier-model ID]
                        [--endpoint URL] [--out DIR] [--decision-log]
                        [--decision-log-mode escalated|all|model]
                        [--replays] [--dump path] [--note text]
                        [--md] [--json]

          A model tier with no endpoint is REFUSED, not downgraded: a
          seat that quietly plays the heuristic under a model tier's
          name would corrupt the measurement rather than break it.

          Env fallbacks: CMDCTRL_OPENAI_ENDPOINT, CMDCTRL_OPENAI_API_KEY,
          CMDCTRL_BOT_MODEL, CMDCTRL_BOT_FRONTIER_MODEL,
          CMDCTRL_BOT_MAX_THINK, CMDCTRL_BOT_THINK, CMDCTRL_BOT_MAX_TOKENS,
          CMDCTRL_BOT_TEMPERATURE, CMDCTRL_SCRYFALL_DUMP.

  suite   the labelled position suite: run a policy over it, harvest
          candidate windows out of decision logs, render one position as
          the prompt a model would see.

          boteval suite run     [--dir DIR] [--policy heuristic|heuristic-pinned|assisted|strong]
                                [--think] [--max-tokens N] [--temperature T]
                                [--note text]
          boteval suite harvest --from 'dir/*.decisions.jsonl' --to inbox/
          boteval suite render  --pos path/to/position.json

  strength  today's heuristic against the heuristic pinned at a named
          commit (internal/aiseat/pinned): win share, Elo and their 95%
          intervals over the curated tables, every deal played twice
          with the chairs swapped; then the strength suite's pass rate
          by area for both. Exits 1 on a significant regression
          (with --fail-elo N, only one at least N Elo deep).

          boteval strength [--tables curated|wide|precon|all|synthetic|'a,b,c,d;e,f,g,h']
                           [--seeds 24] [--seed 1000] [--parallel N]
                           [--turn-budget 60] [--dump path] [--suite DIR]
                           [--baseline heuristic-pinned] [--no-games] [--no-suite]
                           [--fail-elo N] [--out DIR] [--json]

  pressure  sum the per-seat pressure records of games played with
          'boteval arena --pressure' (#8030): attackers, damage, life
          loss, removal and targeting aimed at each seat, how often it
          led each threat read, whether the leader's harm follows its
          lead, and the rounds three seats all attacked one seat.

          boteval pressure [--watch 0] [--name label] [--json] games.jsonl...

  tally     sum the games-played tally (#8662): every arena and strength
          run that plays a game adds one file to
          docs/bot-measurements/games-tally/ (skip with --no-tally or
          CMDCTRL_GAMES_TALLY=off). pressure plays none and adds none.

          boteval tally [--dir DIR] [--md] [--json] [--backfill [--write]]

  redecide  decide one logged window of a heuristic seat again, with
          the seat's history (#10096): its earlier logged windows are
          fed through one policy first, so the per-game memory (the
          library clock, the turn's holds) is the game's. Prints the
          window's ranking and decision, and every fed window that
          decided differently from the log. Needs a log written with
          --decision-log-mode escalated or all.

          boteval redecide --log <game>.decisions.jsonl --seq S [--seat N] [--top 15]
`)
}
