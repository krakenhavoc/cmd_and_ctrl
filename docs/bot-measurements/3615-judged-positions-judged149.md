# Judged positions, judged149 (#3615, S75)

40 all-heuristic games on develop `426d4d1e4` (roll-up 179): 24 **heads-up**
Commander games (40 life) and 16 **Two-Headed Giant** games. Every table ran
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--pressure --decision-log --decision-log-mode all --decision-log-max-mib -1
--no-tally`, with `--two-headed-giant` at the team tables, `GOMAXPROCS=1`,
and decks from the `work/s82-cards` dump. The dump's 35 `reversible_card`
printings were flattened to their front face, its 2,411 art-series rows
dropped and its doubled `X // X` names cut. No earlier round used seeds
1491xxxx, and no heads-up pairing repeats judged143's, 145's or 147's.
There were 0 stalls, 0 rejected moves and 0 fallbacks across 28,774
decisions, nothing was dropped from the decision logs, and every game was
decided.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| H1 | 14910100–103 | otc-grand-larceny 4, m3c-eldrazi-incursion 0 | 4–7 |
| H2 | 14910200–203 | dsc-jump-scare 2, lcc-blood-rites 2 | 4–7 |
| H3 | 14910300–303 | blc-peace-offering 2, mkc-deadly-disguise 2 | 4–6 |
| H4 | 14910400–403 | dsc-death-toll 4, otc-desert-bloom 0 | 4–5 |
| H5 | 14910500–503 | lcc-veloci-ramp-tor 3, mkc-revenant-recon 1 | 3–8 |
| H6 | 14910600–603 | m3c-tricky-terrain 2, blc-squirreled-away 2 | 4–8 |
| T1 (2HG) | 14910700–703 | dsc-miracle-worker + otc-quick-draw 2, mkc-blame-game + lcc-explorers-of-the-deep 2 | 4–6 |
| T2 (2HG) | 14910800–803 | dsc-endless-punishment + otc-most-wanted 3, m3c-creative-energy + blc-animated-army 1 | 3–4 |
| T3 (2HG) | 14910900–903 | m3c-graveyard-overdrive + blc-family-matters 4, mkc-deep-clue-sea + lcc-ahoy-mateys 0 | 3–5 |
| T4 (2HG) | 14911000–003 | mardu-vampires + jund-landfall 3, selesnya-tokens + golgari-reanimator 1 | 3–5 |

## The random sample: 68 decisions, 0 clear misses

A seeded sample (seed 149) drew 2 windows per game from rounds 4–12 where
the deciding seat had at least two distinct real moves (not passes or
mana). Five 2HG games ended by round 3 and gave none. Each window was
judged against the board, the deciding seat's hand and command zone, and
the priced candidates.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| heads-up | 46 | 0 | 0–7.7% |
| Two-Headed Giant | 22 | 0 | 0–14.9% |
| **all** | **68** | **0** | **0–5.3%** |

judged147's sample was 0 of 80 (0–4.6%), judged145's 0 of 72 (0–5.1%) and
judged143's 0 of 96 (0–3.8%). All the intervals overlap.

## The scans

1. The losing seat's or team's last three rounds: every window where the
   pick sat more than 3 below the window's top price, and passes with a
   real move priced above 2. That was 132 windows, nearly all instants held
   for an opponent's turn, read with upkeep and draw-step waits folded.
2. Every card the losing side held as removal in those rounds, traced to
   whether it was ever cast.

| issue | position | outcome |
|---|---|---|
| **#10228** (new, tier 2): an untargeted held removal is no hold card, so a held instant wipe keeps no mana in the bot's own main phase | Seed 14910802 (T2), turn 6, seq 637. heuristic0 (blc-animated-army; team on 18, 6 of 7 lands untapped) held Starstorm for X=4 (+13.84), which kills all six of the opponents' creatures. It equipped Basilisk Collar onto Bello (+0.90) and cast Starstorm for X=2 (+2.09) that combat, which killed two. The team lost the next round | **fixed** (`feat/bot-r11-judged149-1`) |
| #10212 (open, judged146): held removal stranded under a cheaper tap-out | Seed 14910700 (T1), turn 7, seqs 687–692. heuristic0 (dsc-miracle-worker; team on 4) chose "two turns: Orzhov Signet → Stroke of Midnight now", then held Stroke (+10.44 at Hakbal of the Surging Soul) and cast Aminatou from the command zone (+6.25). The team died that round with Stroke and Path to Exile in hand. The gap (4.19) is below `feat/bot-r11-judged146-1`'s 5.0 margin | another window, posted on #10212 |

That's 2 wrong windows from 2 causes in 40 games, **0.05 a game**: 0 in 24
heads-up games and 2 in 16 2HG games. judged147 had 0.03 and judged146
0.08. With 40 games that is level with them.

**Looked at, not filed:**
- **Seed 14910100 (H1), turn 7, seq 298.** At 32 life, m3c-eldrazi-incursion
  cast Swords to Plowshares at the attacking commander Gonti (+2.88) over
  Bismuth Mindrender at home (+6.11). That is `BestPickInCombat`'s rule
  working as designed: the held best is worth less than twice the attacker
  plus its damage (judged16). Marginal.
- **Seed 14910801 (T2), turn 6, seq 661.** otc-most-wanted held Starstorm
  for X=4 (+19.94) in its team's main phase while Kaervek's trigger on the
  stack killed its Trailtracker Scout. After that it could no longer pay for
  Starstorm. Casting it in response would have kept the wipe, but that is
  one window. Marginal.
- **Seed 14910500 (H5), turn 6, seq 297.** On 11 life, mkc-revenant-recon
  held Deadly Tempest (+15.59) for the second main phase so its creatures
  attack the tapped-out board first. It wiped after combat. Not a miss.
- **Seed 14911001 (T4), turns 9–10.** golgari-reanimator held Putrefy at
  Bloodthirsty Conqueror (+12.43) through its team's turns and then spent
  the mana on Myr Battlesphere and Will of the Abzan's plan (+10.05). The
  team lost from 20 to −51 to a 74-life board, which Putrefy would not
  have changed. Not filed. It is #10212's shape, at a gap below the margin.

## The fix

`held_wipe_hold.go` and one branch in `holdCards` (`holdup.go`). Under the
existing `HoldRemovalMana`, a held removal cast that targets nothing is a
sure hold card at `holdRemovalShare` of its price, with no pick. Of an X
wipe that is the best-priced X on offer. `holdUp` then weighs the turn's
line against keeping that mana open, as it already did for targeted held
removal. Before, only a cast with a target pick (`removalHoldPick`,
`removalHoldPicks`) made a hold card. A wipe made none, so `holdUp` kept
every decision, and #7084's `takeSpendsHeld` guards that mana only at
instant speed.

There is no Config field, because `config_*` is the pricing lane's (bot351).
For the head to head, a local measurement-only field (`ZZWipeHold`, never
committed) gated the branch and was seated as
`heuristic-without:ZZWipeHold`.

## Measurements

**The suite** (`boteval strength --no-games`, 3050 positions with this
round's two):

| | develop `426d4d1e4` | `judged149-1` |
|---|---|---|
| all | 2862 / 3050, **1 new miss** (`judged-152296ea-637-s0`) | **2863 / 3050, 0 new misses** |
| judged | 2435 / 2623 | 2436 / 2623 |

`judged-152296ea-632-s0` is the guard, five windows earlier. There, seven
untapped lands mean Skullclamp ({1}) still leaves the six mana that X=4
needs. Both builds pass it: develop casts Skullclamp, and the branch keeps
all seven for the X=5 on offer. The Collar is rejected in both positions.

**Head to head**: two seats with the change against two without, each deal
in both seatings (two runs with the seats swapped, same seeds), lockstep,
`--oracle-text`, turn budget 40.

| table | seeds | games | with the change | share (Wilson 95%) |
|---|---|---|---|---|
| A (2HG): m3c-creative-energy + blc-animated-army / dsc-endless-punishment + otc-most-wanted | 14920100–115 | 32 | 16 | 50.0% (33.6–66.4%) |
| B (2HG): dsc-miracle-worker + otc-quick-draw / mkc-blame-game + lcc-explorers-of-the-deep | 14920200–215 | 32 | 16 | 50.0% (33.6–66.4%) |
| C: blc-animated-army / mkc-deep-clue-sea | 14920300–315 | 32 | 16 | 50.0% (33.6–66.4%) |
| D: m3c-eldrazi-incursion / dsc-jump-scare | 14920400–415 | 32 | 16 | 50.0% (33.6–66.4%) |
| **all** | | **128** | **64** | **50.0% (41.5–58.5%)** |

All 64 deals split: no deal was won by the same policy in both seatings,
and there were 0 stalls. That's noise, as expected of a rule that fires
only with an instant wipe in hand. Replaying T2 on the branch with decision
logs, seed 14910802 changes at the judged window. heuristic0 keeps its seven
mana ("hold up: 7 mana for Starstorm (+3.40) over cast permanent (+1.10)")
and casts Starstorm for X=5 in that combat, killing all six of the
opponents' creatures. The game goes 10 turns instead of 7, though the team
still loses.

**Strength against the pin** (`boteval strength --tables curated --seeds 4`,
24 games, the same deals):

| | develop `426d4d1e4` | `judged149-1` |
|---|---|---|
| wins | 16 / 24, 66.7% (46.7–82.0%), Elo +120 (−23 to +264) | 16 / 24, 66.7% (46.7–82.0%), Elo +120 (−23 to +264) |

On both builds the pairs were current 4, pin 0, split 8.

**Tests**: `TestUntargetedRemovalIsAWipeHold` (heuristic, fixed values) and
`TestHeldWipeKeepsItsManaPosition10228` (suite, both positions; with
`HoldRemovalMana` off it equips the Collar, as the logged game did) pass
with `-count=20`. The suite test fails on develop.
