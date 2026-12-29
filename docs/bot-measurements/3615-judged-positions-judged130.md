# Judged positions, judged130 (#3615, S75)

20 all-heuristic four-seat Commander games (free for all) and 8 Two-Headed
Giant games on develop `9c5cdc3a5` (roll-up 150). Mid-game decisions (rounds
5–9) were sampled at random and judged against the best play, then four
targeted scans were run over every game. Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --decision-log
--decision-log-mode all --no-tally` (`--pressure` at the four-seat tables,
`--two-headed-giant` at the 2HG ones), `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1301xxxx.

| table | seeds | decks (games won) |
|---|---|---|
| T1 (wide) | 13010100–107 | golgari-reanimator 3, mardu-vampires 3, selesnya-tokens 1, azorius-counters 0, **1 stall** (seed 13010100) |
| T2 (Thunder Junction precons) | 13010200–205 | otc-desert-bloom 2, otc-grand-larceny 2, otc-quick-draw 1, otc-most-wanted 1 |
| T3 (Duskmourn precons) | 13010300–305 | dsc-death-toll 4, dsc-jump-scare 1, dsc-miracle-worker 1, dsc-endless-punishment 0 |
| H1 (2HG, curated table 1) | 13010400–403 | mono-red-aggro + simic-ramp 2, esper-control + mono-black-aristocrats 2 |
| H2 (2HG, Ixalan precons) | 13010500–503 | lcc-blood-rites + lcc-explorers-of-the-deep 3, lcc-ahoy-mateys + lcc-veloci-ramp-tor 1 |

T1 and T2 hit `decisionlog.DefaultMaxBytesPerGame` (256 MiB) late in their
longest games (652 and 1,142 records dropped), so a few final rounds have no
log. The sample and the scans only read what was logged.

## The random sample: 47 decisions, 0 clear misses

`sample.py` drew windows from rounds 5–9 where the deciding seat had at
least two real moves (not passes or mana): 2 per four-seat game and 1 per
2HG game, seeded 130. One 2HG game ended before round 5, so 47 windows.
Each window was judged against the board, the hand and the candidates the
heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 16 | 0 | 1 (seed 13010105, round 7: mardu-vampires cast Elenda, the Dusk Rose over Olivia's Wrath; the Wrath at X=3 kills only two small creatures, so this is close) |
| T2 | 12 | 0 | 0 |
| T3 | 12 | 0 | 0 |
| H1, H2 | 7 | 0 | 0 |
| **all** | **47** | **0 (Wilson 0–7.6%)** | 1 |

The windows covered held instants (Swords to Plowshares, Infernal Grasp,
Stroke of Midnight, Resculpt, Generous Gift), flash creatures held for the end
step, explore and look picks, trigger orders, Walking Ballista pings, blocks
and attacks.

## The scans

- **Stalls and refused moves.** One stall and one cause, at seed 13010100, round
  13 (T1). heuristic0 cast **Pest Infestation** with X=2 at Arasta of the
  Endless Web and Phyrexian Arena. heuristic3 answered with **Deflecting Swat**.
  The retarget prompt offered six new targets and the engine refused all six
  with `game: invalid parameter`. The bot sent Beastmaster Ascension three
  times and then left the window open. **#10009**, fixed on
  `feat/bot-r11-judged130-1`. No other game had a refused move.
- **Wipes on the stack while a protection spell was offered** (Heroic
  Intervention, Teferi's Protection and the like). There was 1 window: seed
  13010104, round 9, Olivia's Wrath against golgari-reanimator holding Heroic
  Intervention. Passing was right, because indestructible doesn't save a
  creature from −X/−X.
- **Own second main phase passed with a castable spell** (141 turns). Most were
  held instants, or flash cards held for the end step. I opened the rest:
  - Dragonlord Ojutai was kept in the command zone because an opponent's
    Elspeth, Sun's Champion was ready to sweep it. That's right.
  - Dread Return's flashback was passed each time it would have sacrificed
    three larger creatures. That's right.
  - At seed 13010305, rounds 12–14, dsc-death-toll priced Rampant Growth at
    +0.10 with a dozen lands out and didn't cast it. That's marginal.
  - Glittering Stockpile was never cast in 3 of 4 Thunder Junction decks. That's
    already #9294, in the autotap lane.
- **Cleanup discards** (20 turns). There were no clear misses. At seed 13010101,
  round 4, azorius-counters discarded Path to Exile with 4 lands and Austere Command in hand. That's marginal.
- **The last block before each elimination** (20 seats). Every seat that took
  no blocks was at 20 life or more, so combat didn't kill a seat that a block
  could have saved.
- **2HG teammate fire.** There were 0 attacks at a teammate, and 6 removals that
  reached a teammate, none of them targeted (sweepers). That's 8 damage and 2
  life loss from a teammate's sources, all from symmetric effects.

## Against judged129

| | judged129 | judged130 |
|---|---|---|
| games | 24 four-seat | 20 four-seat + 8 2HG |
| random sample | 72 windows, 0 clear (0–5.1%) | 47 windows, 0 clear (0–7.6%) |
| targeted scans | 4 wrong windows, 3 causes, 0.17 a game | 1 wrong window (a stall), 1 cause, 0.04 a game |

About the same. The heuristic's everyday choices still hold up. This round's
one miss was a rules-engine bug rather than a pricing one, and a bot seat
had no safe answer to fall back on.

## #10009: an X-counted spell retargeted

- **The engine.** `itemAnnouncedClauses` bound the item's X bounds but never
  ran `resolveStepCountsFromX`. So "up to X target artifacts and/or
  enchantments" (`CountFromX`, `UpToX`) kept its printed 1/1, and the shared
  count check refused the item's own two targets at any retarget or copy
  re-target. It now counts the clause by the item's announced X, as the cast
  walk does.
- **The fallback.** "Leave the target unchanged" was on offer but not marked
  `AlwaysLegal`, so after 3 refused picks the runner's `forcedAnswer` had
  nothing to take. It's marked now wherever `ResolveRetarget` accepts an empty
  answer unconditionally (plain, pinned and change-all prompts). It's not
  marked on the relation walk, whose decline re-checks the rest of the list.

Tests: `internal/game/retarget_x_count_test.go` (every offered alternative
is accepted for "up to X" and "exactly X", and a retarget can't add a third
target) and `internal/legal/retarget_decline_test.go` (the decline is
`AlwaysLegal` on the plain and change-all prompts, not on the relation walk,
and a mandatory change offers nothing marked). Seed 13010100 now plays
through: heuristic won at round 15, with no refused move.

| measurement | develop `9c5cdc3a5` | branch |
|---|---|---|
| seed 13010100, T1 | stalled at round 13 (6 refused picks) | plays through, won at round 15 |
| strength suite | 2815 / 3003, 0 new misses | 2815 / 3003, 0 new misses |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | the same 24 games |

No head to head was played: the fix is in the engine and the move
enumerator, not in a heuristic switch, and it changes only games where an
X-counted spell is retargeted or a retarget pick is refused. Neither came
up in the 24 strength games. No strength position was added, because the
miss was a refused move, not a choice the heuristic priced.

## Games

**78 games**: the 28 judged games, 2 replays of seed 13010100 (develop, to
capture the stall, and the branch), and two 24-game strength runs against
the pin (develop and the branch). The arena games ran with `--no-tally`,
and the strength runs' tally files weren't committed.
