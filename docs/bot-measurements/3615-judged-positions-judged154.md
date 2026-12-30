# Judged positions, judged154 (#3615, S75): variant tables

49 all-heuristic games on develop `e017c40f1` (roll-up 190): **20 Two-Headed
Giant**, **16 Oathbreaker** (four seats), **8 Star** and **5 Emperor**. Every
table ran `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--pressure --decision-log --decision-log-mode all --decision-log-max-mib -1
--no-tally`, `GOMAXPROCS=1`, with `--two-headed-giant`, `--emperor`, `--star`
or `--format oathbreaker --starting-life 20`. Decks came from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face, its 2,411 art-series rows dropped and its 27 doubled `X // X` names
cut). No earlier round used seeds 1541xxxx. There were 0 stalls, 0 rejected
moves and 0 fallbacks across 96,425 decisions, and every game was decided.

The box ran out of memory twice while four arenas, a head to head and the test
run shared it (each arena process grows to about 2.6 GB). The kernel killed S2
after 3 of its 5 games and E2 after 1 of its 4, and I stopped E3–E4 to finish
the round. So the Star and Emperor counts are short of the round's targets
(10 and 15).

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (2HG) | 15410100–103 | lcc-ahoy-mateys + otc-grand-larceny 3, m3c-eldrazi-incursion + blc-peace-offering 1 | 7–11 |
| T2 (2HG) | 15410200–203 | lcc-blood-rites + otc-desert-bloom 3, mkc-blame-game + dsc-jump-scare 1 | 7–13 |
| T3 (2HG) | 15410300–303 | blc-squirreled-away + mkc-deep-clue-sea 2, m3c-tricky-terrain + dsc-death-toll 2 | 8–15 |
| T4 (2HG) | 15410400–403 | selesnya-tokens + mardu-vampires 4, azorius-counters + jund-landfall 0 | 6–14 |
| T5 (2HG) | 15410500–503 | m3c-graveyard-overdrive + lcc-explorers-of-the-deep 3, otc-quick-draw + blc-family-matters 1 | 6–9 |
| E1 (Emperor) | 15410600–603 | otc-most-wanted + m3c-creative-energy + blc-animated-army 3, dsc-endless-punishment + mkc-revenant-recon + lcc-veloci-ramp-tor 1 | 9–11 |
| E2 (Emperor) | 15410700 | golgari-reanimator + atraxa-superfriends + group-hug 1 (one game; the run was killed) | 11 |
| S1 (Star) | 15411000–004 | dsc-death-toll 4, mkc-blame-game 3 (shared wins count for each winner) | 8–14 |
| S2 (Star) | 15411100–102 | golgari-reanimator 1, atraxa-superfriends 1, mardu-vampires 1 (three games; the run was killed) | 11–16 |
| O1 (Oathbreaker) | 15411200–203 | Chandra 2, Elspeth 1, Liliana 1 | 5–14 |
| O2 (Oathbreaker) | 15411300–303 | Elspeth 4 | 9 |
| O3 (Oathbreaker) | 15411400–403 | Liliana 2, Kenrith 1, Tezzeret 1 | 8–15 |
| O4 (Oathbreaker) | 15411500–503 | Chandra 1, Garruk 1, Liliana 1, Tezzeret 1 | 8–11 |

## The scans

There was no random sample this round. These are targeted scans only.

1. **Losing seats' last three rounds**: every window where the pick sat more
   than 3 below the window's top price, and passes with a real move priced
   above 2. Deduplicated by seat, turn, pick and top move.
2. **Same card, cheaper target**: every applied targeted cast or activation
   with a sibling (the same card at another target) priced more than 2 above it.
3. **Team and Star fire**: the arena's teammate-fire line at 2HG and Emperor,
   and at Star every applied attack at an ally. Each was split by whether the
   ally was racing (one of its own enemies out, ADR 0252 §6) and by the reason
   the attack was made. Targeted removal at an ally's permanents was checked the
   same way.

**Team play (2HG and Emperor) had no wrong window.** Teammate fire was 0
attacks and 4 removals at a teammate in 20 2HG games. All 4 were untargeted
(board wipes), with 0 damage from a teammate's sources. The 5 Emperor games
had 0 attacks and 0 removals at a teammate. A teammate's sources dealt 4
damage and 2 other life loss there, all from effects that hit every player.

**Star had one cause, in 11 windows.** In S1 the report counts 195 attacks at
enemies and 47 at allies. 34 of the 47 were at a racing ally, which ADR 0252
§6 allows. 11 of the other 13 were attacks a requirement owed (`owed: …
(at the seat it does most against)`), mostly goad from mkc-blame-game. The
removals at allies were at racing allies, or untargeted. S2's 3 games had no
attack at an ally of convenience.

| issue | position | outcome |
|---|---|---|
| **#10294** (new, tier 2): an owed (goaded) attack at a Star table goes at an ally of convenience while an enemy is a legal seat | `judged-133d2e82-1074-s2`. Seed 15411002 (S1), turn 5, seq 1074. m3c-eldrazi-incursion in chair 2 had Ulalek, Fused Atrocity (2/5), goaded by seat 0. The legal seats were ally seat 1 (nothing untapped), ally seat 3, and enemy seat 4 (a 3/3 Beast and a 2/2 untapped). It went at seat 1. The same cause shows up at 15411002 seq 1075, 1341, 1495, 3512 and 3693, 15411000 seq 2305 and 2306, 15411001 seq 1173 and 1449, and 15411004 seq 2549 | **fixed**, `judged154-1` |

**Looked at, not filed:**

- **Seed 15410101 (T1, 2HG), turn 9, seq 1041.** On 11 shared life,
  otc-grand-larceny planned "Infernal Grasp → Mari" with Grasp at Angelic
  Aberration (+9.24), not at Spawnbed Protector (+11.42). The Aberration is a
  4/4 flier, and the team's only flier was Nighthawk Scavenger. Arguable.
- **Seed 15411302 (O2), turn 8, seq 1165.** At begin combat, Elspeth exiled an
  untapped Beast token with Swords (+5.00) rather than the tapped Rampaging
  Baloths (+11.54), then swung the opponent from 20 to 1 and won. That clears
  a blocker. Not a miss.
- **Seed 15410202 (T2, 2HG), turn 13, seq 2032.** In the declare blockers
  step, Anguished Unmaking went at Zimone (+5.05), which was in combat, over
  Summon: Ixion (+7.96). Arguable.
- **Seed 15411202 (O1), turn 5, seq 896.** Lightning Bolt from the command
  zone killed one 2-life opponent rather than the other (+1.60 against +30.65).
  Both were kills. Not a miss.

That makes 11 wrong windows from 1 cause in 49 games, all at Star. Without
Star, it is 0 in 41 2HG, Emperor and Oathbreaker games.

## The fix

`star_owed_attack.go`, called from `owedAttack` (`attack_open_seat.go`).
`starChipSpared` (#10183) gives the allies of convenience that the voluntary
attack rule leaves alone, with the aggression rotation's pick left open.
`owedAttack` now prices the owed attacks at every other seat first. It goes at
a spared ally only when the requirement allows no other seat, since an owed
attack has no pass to fall back on. Off a Star table the set is empty, and
nothing changes. The fix adds no Config field (`config_*` belongs to the
pricing lane). It rides `StarAware` and `StarAllyChipAttacks`, which
`starChipSpared` already reads. For the head to head, a local
measurement-only field (`ZZOwedStarSpares`, never committed) gated the rule,
seated as `heuristic-without:ZZOwedStarSpares`.

## Measurements

The judged games and the fix ran on develop `e017c40f1` (roll-up 190).

**The suite** (`TestStrengthSuite`, 3068 positions with this round's one):

| | without the fix | `judged154-1` |
|---|---|---|
| all | 2881 / 3068, **1 new miss** (`judged-133d2e82-1074-s2`) | not yet measured on a quiet box (see below) |

The position accepts either owed attack at the enemy (Ulalek or Eternal
Witness) and rejects all four at the allies. The branch's first suite run
(position accepting Ulalek only) passed. A second, under heavy load (480 s
against 252 s), picked Witness at the enemy, which the widened position now
accepts. That run also missed `judged-91ede471-944-s0`, a four-seat land drop
that this change cannot reach. It reads as load-sensitive, and it needs a
rerun on a quiet box before READY.

**Head to head**: the change against the measurement-only switch off, at
Star tables. Seats ran H,N,H,N,H and then N,H,N,H,N on the same seeds and
decks, `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--star`. Table A was S1's decks (seeds 15420100–). Table B was mkc-blame-game,
dimir-ninjas, selesnya-tokens, otc-most-wanted and lcc-veloci-ramp-tor (seeds
15420200–). The runs were planned at 10 games per seating. The box's memory
limit killed table B's runs, and I stopped table A at 4 games to finish the
round. Only deals played in both seatings are counted:

| table | deals × seatings | seat-wins with the change | without | share with (Wilson 95%) |
|---|---|---|---|---|
| A | 4 × 2 | 6 | 6 | 50.0% |
| B | 2 × 2 | 2 | 2 | 50.0% |
| **all** | **6 × 2 = 12 games** | **8** | **8** | **50.0% (28.0–72.0%)** |

No deal was won by the same policy in both seatings. Every winner followed
its deck and chair. This is far too few games to show a gain, and there is
no sign of a regression. The fix rests on a clearly wrong decision, pinned
by the position and the tests.

**Tests**: `TestStarOwedAttackGoesAtAnEnemyNotAnAllyOfConvenience` fails
without the fix and passes with it. It also checks that the case still shows
with `StarAllyChipAttacks` off. `TestStarOwedAttackAtAnAllyWhenNoEnemyIsLegal`
and `TestStarOwedAttackMayGoAtARacingAlly` are guards. All three use fixed
boards, with no randomness.
