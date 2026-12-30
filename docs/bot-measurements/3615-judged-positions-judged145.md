# Judged positions, judged145 (#3615, S75)

20 all-heuristic games on develop `27e34fd38` (roll-up 174): 12 **heads-up**
Commander games and 8 **Two-Headed Giant** games. Every table ran
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--pressure --decision-log --decision-log-mode all --decision-log-max-mib -1
--no-tally`, with `--two-headed-giant` at the team tables, `GOMAXPROCS=1`,
and decks from the `work/s82-cards` dump. No earlier round used seeds
1451xxxx, and no heads-up pairing repeats judged131's, 135's, 137's, 140's or
143's. There were 0 stalls, 0 rejected moves and 0 fallbacks, nothing was
dropped from the decision logs, and every game was decided.

| table | seeds | decks (games won) | turns |
|---|---|---|---|
| H1 | 14510100–103 | lcc-veloci-ramp-tor 2, blc-animated-army 2 | 7–13 |
| H2 | 14510200–203 | otc-desert-bloom 3, mkc-deep-clue-sea 1 | 11–16 |
| H3 | 14510300–303 | blc-peace-offering 3, m3c-eldrazi-incursion 1 | 7–10 |
| T1 (2HG) | 14510400–403 | dsc-jump-scare + mkc-revenant-recon 3, lcc-ahoy-mateys + blc-family-matters 1 | 7–9 |
| T2 (2HG) | 14510500–503 | otc-most-wanted + m3c-creative-energy 4, dsc-miracle-worker + mkc-deadly-disguise 0 | 6–14 |

## The random sample: 72 decisions, 0 clear misses

A seeded sample (seed 145) drew up to 4 windows per game from rounds 4–12
where the deciding seat had at least two distinct real moves (not passes or
mana). Two 2HG games (14510501, 14510503) ended in round 3 and gave none.
Each window was judged against the board, the deciding seat's hand and the
priced candidates.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| heads-up | 48 | 0 | 0–7.4% |
| Two-Headed Giant | 24 | 0 | 0–13.8% |
| **all** | **72** | **0** | **0–5.1%** |

judged143's sample was 0 of 96 (0–3.8%), judged140's 1 of 80 (0.2–6.7%)
and judged137's 0 of 80 (0–4.6%). All the intervals overlap.

## The scans

The scans covered every game. They looked at the losing seat's or team's
last three rounds (every window where the pick sat more than 3 below the
window's top price, and passes with a priced move above 2), at removal held
across a turn, and at every main-phase window whose top candidate was an
activation priced more than 2 above the pick.

| issue | position | outcome |
|---|---|---|
| **#10204** (new): a mana sink priced above the whole turn plan is taken last, and the plan spends its mana | Seed 14510102, round 6, seq 596 (heads-up). lcc-veloci-ramp-tor at 1 life cast Otepec Huntmaster, then Pantlaza (plan +6.88), with the eight lands Zacama had just untapped, over Zacama's `{2}{R}` 3 damage at the opponent's commander Bello (+10.00). The ping was never made. Seed 14510101, round 3, seq 263: Bronzebeak Foragers' X=4 at the exiled Karn, the Great Creator (+6.80) lost to a +5.38 plan and was never activated | **fixed** (`feat/bot-r11-judged145-1`) |
| **#10205** (new): the hold-up search can't keep {W} open for Swords to Plowshares beside a hybrid {R/W} cast | Seed 14510501, round 3, seq 511 (2HG). mkc-deadly-disguise held Swords (+8.97 at Satya, Aetherflux Genius) "for an opponent's turn", then cast Stalking Leonin and Lifecrafter's Bestiary (+5.11) and tapped out. The team died the next turn to Satya's Pyrogoyf copy. `payMana` spends the only Plains on Boros Reckoner's hybrid symbols, so the set "Reckoner, Swords held" (8.09) is never feasible | **filed**, not fixed (planner payer vs. the auto-tapper's real behaviour) |

That's 3 wrong windows from 2 causes in 20 games, **0.15 a game**: 2 windows
in 12 heads-up games (0.17) and 1 in 8 2HG games (0.13). judged143 had 0.08
(24 heads-up games), judged140 0.10 (20 heads-up). judged120's 2HG round
filed 4 causes in 64 games. With 20 games, the rate is level with those
rounds: the extra window here comes from the activation scan, which earlier
rounds didn't run.

**Looked at, not filed:**
- **Seed 14510402 (2HG), rounds 2–4.** mkc-revenant-recon held Pile On
  through three rounds ("hold for an opponent's turn"). Its mana went to
  Confirm Suspicions in round 3, and in round 4 its teammate's Nevinyrral's
  Disk wiped the board, which left nothing to hit until Pile On was cast at
  Steelbane Hydra. Defensible.
- **Seed 14510301, round 2.** Abrade's 3 damage went at a 3/4 Jacked Rabbit,
  not at the 1/3 Pollywog Prodigy that later grew to 10/12 and won. At the
  time the Rabbit was the bigger threat (+4.25 against +2.70). Marginal.
- **Seed 14510302, rounds 3–4.** Swords to Plowshares and Path to Exile were
  held through two own main phases and cast at Luminous Broodmoth and Giada.
  Kozilek's Return was cast in the bot's own main phase. Not a miss.
- **Seed 14510101, round 3, seq 198.** Bronzebeak Foragers' X=4 (+6.80)
  against a plan of +7.77: the plan is worth more, and the fix leaves it.
- 0 attacks at a teammate in the 8 2HG games. Every chump block taken below
  the team's life had a lethal attack behind it.

## The fix

`SinkManaLast` (#4559) leaves a repeatable mana-only activation out of the
best single move and takes it after the casts. `KillSinkFirst` (#7848) lifts
that only for a sink priced at a seat kill. `sink_over_line.go`, called at
the top of `holdUp` under `KillSinkFirst`, covers the case below a kill. In
the bot's own main phase with an empty stack, when the decision is a cast or
an activation, the best sink priced above the whole line goes first. The
line is the cast, or this turn's casts of its plan, and the sink must beat
it by more than the window's bar. It goes first only when paying the line in
order, with the mana its members add (`lineLeaves`, as `holdUp` reads a
hold), leaves the sink's mana short. A sink the line leaves payable is still
the casts' leftover. The first version checked mana without the line's own
adds, and the suite caught it: `idle-rock-3be38077-1794-s0` (Arcane Signet,
whose mana still pays Syr Konrad's mill) regressed until the check used
`lineLeaves`.

The fix adds no Config field. `config_*` and `heuristic.go` are the
pricing lane's, so it reuses `KillSinkFirst`. For the head to head, a local
measurement-only field (`ZZSinkOverLine`, never committed) gated the check
and was seated as `heuristic-without:ZZSinkOverLine`.

## Measurements

The judged games ran on develop `27e34fd38`. The fix was measured on
develop `2ace90b6f` (roll-up 175), and the branch was then rebased onto
develop `bdc73eec2` (roll-up 176).

**The suite** (`TestStrengthSuite`, 3040 positions with this round's two):

| | develop `2ace90b6f` | `judged145-1` |
|---|---|---|
| all | 2852 / 3040, **2 new misses** (the two positions) | **2854 / 3040, 0 new misses** |
| judged | 2426 / 2613 | 2428 / 2613 |
| mana | 76 / 76 | 76 / 76 |

**Head to head**: two seats with the change against two without (the
measurement-only `heuristic-without:ZZSinkOverLine`). Every deal was played in
both seatings on the same seeds, lockstep, `--oracle-text`, turn budget 40.

| table | seeds | games | with the change | share (Wilson 95%) |
|---|---|---|---|---|
| A: lcc-veloci-ramp-tor / blc-animated-army | 14520100–115 | 32 | 17 | 53.1% |
| B: lcc-veloci-ramp-tor / mkc-deep-clue-sea | 14520200–215 | 32 | 16 | 50.0% |
| C: m3c-eldrazi-incursion / otc-desert-bloom | 14520300–315 | 32 | 17 | 53.1% |
| D: blc-peace-offering / dsc-endless-punishment | 14520400–415 | 32 | 16 | 50.0% |
| heads-up | | 128 | 66 | 51.6% (43.0–60.0%) |
| E: four seats (veloci-ramp-tor, creative-energy, most-wanted, animated-army) | 14520500–515 | 32 | 15 | 46.9% (30.9–63.6%) |
| **all** | | **160** | **81** | **50.6% (43.0–58.3%)** |

The same policy won both seatings of a deal 3 times (with the change 2,
without 1), and 77 deals split. That's noise, as expected of a rule that
fires rarely. Replaying H1 and T1 on the branch with decision logs, it fired
in exactly two windows of the 8 games: the two judged windows. Neither
result flipped. In 14510102 the opponent's Starstorm still wiped the board
the next turn, and 14510101 was still won.

**Strength against the pin** (`boteval strength --tables curated --seeds 8`,
48 games, the same deals):

| | develop `2ace90b6f` | `judged145-1` |
|---|---|---|
| wins | 32 / 48, 66.7% (52.5–78.3%), Elo +120 (+18 to +223) | 31 / 48, 64.6% (50.4–76.6%), Elo +104 (+3 to +206) |

45 of the 48 games are the same on both builds. Two more differ only in
turn count. The one that flipped (table 2, seed 1006, chairs swapped) gives
the same result on both builds when it is played again alone: the pin wins
at turn 10. The new rule never fires in it, so the difference is run-to-run
variance on a loaded box, not this change.

**Tests**: `TestSinkOverLineGoesFirst`, `TestSinkOverLineCheck` (fixed
positions) and `TestSinkOverLineBeforeAFixedCostCast` pass with
`-count=20`. Six earlier counterfactual tests turn off a sink fix's switch
and expect the logged play: Lazav's copy, Redemption Arc's exile,
Ishkanah's drain, Pteramander's adapt, Monstrosity X and Bristly Bill's
doubling. The new rule takes each of those sinks first by itself, which
shows it generalizes those fixes, so each test now turns `KillSinkFirst`
off as well. `go vet` is clean, and `golangci-lint --new-from-rev
origin/develop` reports 0 issues.
