# Smart auto-pass measurement (#4734 slice 8, S75)

`boteval arena --autopass` measures smart auto-pass (ADR 0009's amendment of
2026-10-30). Every priority window any seat is given, which is a window a
human in that chair would see, goes through the browser's rule at the default
settings twice: once with the server's `answers_now`, and once with it
stripped (the rule before the amendment). Both verdicts sit beside what the
bot did in that window. The report's **Smart auto-pass** section counts
windows, auto-passes and stops, before and after. It also gives:

- false stops: a stop where the bot took no response, leaving out the seat's
  own main phases;
- missed answers: a pass where the bot took one;
- removed stops the bot acted on. ADR 0009's acceptance bar is zero;
- threat-lens misses: a pass while an opponent's item targeted the seat or
  its permanent, or while the seat was in a declare step of a combat it was
  part of, with a response held.

Each of these is broken down by window kind. Lists give the cards that held
the false stops and the moves the bot took in the missed windows.
`summary.json` carries the same numbers under `autopass`.

```sh
cd server && go build -o /tmp/boteval ./cmd/boteval
/tmp/boteval arena --seats heuristic,heuristic,heuristic,heuristic \
  --decks answers-battle,tricks-battle,xpumps-battle,cantblock-battle \
  --games 32 --seed 4734000 --rotate --lockstep --block-grace 0 \
  --autopass --out ../data/arena-4734
```

**Oracle text (#7942).** The live server answers `game.OracleRulesText`
from its card database; the arena does not, unless `--oracle-text` is
passed with `--dump`. Without it, every reading of a spell's Oracle text
sees nothing and keeps its stop: the target on you (#7334), a harmless
goad or "can't block" (#7357), a removal indestructible can't stop
(#7396) and a protect row that covers only permanents (#7540). Pass it to
measure those readings as a player meets them. The text also feeds the
engine (`game.RulesTextOf`), so it can change games: compare only runs
with the same setting, and say which in the report.

A four-seat game on the synthetic decks takes about 11 s alone, or 20 s with
three runs in parallel on four cores. With a Scryfall dump, the curated decks
are the closer match to a real table (`--decks mono-white-weenie,...`). The
rule is `mcpseat.ReadSmartPass`, the seat's port of `autopassDecision.ts`; the
harness keeps no copy of it. `TestAutopassReadsTheSharedFixture` (botarena)
holds the harness to `internal/legal/testdata/smart_pass_agreement.json`, the
fixture the browser's `smartPassAgreement.test.ts` and mcpseat's
`smart_test.go` are held to. When the browser's rule changes, the fixture and
the seat change with it, and the measurement follows.

The 2026-12-11 run covered 96 games, three lineups of synthetic decks and
166,320 windows. Smart auto-pass stopped in 11.3% of windows, against 13.1%
before the amendment. Outside the seats' own main phases it stopped 3,366
times, against 6,292 before. Of the 2,926 stops the amendment removed, the bot
acted in one (Expedite's cantrip). The full numbers and what they say are in
[smart-autopass-arena-4734.md](../smart-autopass-arena-4734.md).
