# Smart auto-pass in the arena (#4734 slice 8)

ADR 0009's [amendment of 2026-10-30](decisions/0009-smart-priority-autopass.md#amendment-of-2026-10-30-4734-a-held-answer-stops-you-only-when-it-can-answer-now)
says smart auto-pass stops for an answer you hold only when the server's
`answers_now` says it can answer what is happening. Slice 8 asks for an arena
measurement of that rule. This is the first one. To run it again, see
[bot-testing.md](bot-testing.md#smart-auto-pass-measurement-4734-slice-8-s75).

## How it was measured

- Base: `develop` at `672db9b66` plus this branch's harness. The harness
  changes no rule.
- 96 four-seat games, 384 seat-games: three deck lineups of 32 games each.
  Every seat was `heuristic`. The runs used lockstep, rotation, no block grace
  and the default 60-turn budget. All 96 games ended with a winner and none
  stalled.
  - A: `answers-battle`, `tricks-battle`, `xpumps-battle`, `cantblock-battle`,
    seeds 4734000–4734031.
  - B: `tricks-battle`, `haste-battle`, `answers-battle`, `ghast-battle`,
    seeds 4734100–4734131.
  - C: `exert-battle`, `thopter-battle`, `tricks-battle`, `answers-battle`,
    seeds 4734200–4734231.
- Synthetic decks only. The issue asked for the curated decks, but the machine
  that ran this could not reach Scryfall for a dump. Every lineup holds standing
  answers like those in the original report: Selfless Spirit (a free
  sacrifice outlet), Basalt Gargoyle and Kessig Wolf Run (pumps), Mother of
  Runes, and the instants Center Soul, Tyvar's Stand, Brute Force,
  Dismember, Lightning Bolt and Expedite.
- Wall clock: about 13 minutes, with the three lineups running in parallel on
  4 cores (about 20 s per game).

Each priority window a seat was given, which is a window a human in that
chair would have seen, went through smart auto-pass at the default settings
twice. The first pass used `answers_now` as the server sent it. The second
stripped it, which gives the rule as it was before the amendment. The rule is
`mcpseat.ReadSmartPass`: the seat's port of `autopassDecision.ts`, held to the
shared agreement fixture by mcpseat's own tests, by the browser's tests, and
by a botarena test.

"Useful" is read through two lenses:

- **The bot lens** asks whether the heuristic seat took a response in that
  window.
  - A **false stop** is a stop where it took none. The seat's own main phases
    are left out, since they stop by design.
  - A **missed answer** is a pass where it took one.
- **The threat lens** does not read `answers_now`. A **threat miss** is a pass
  in which the seat held a response (by the old classification) while an
  opponent's item targeted it or its permanent, or while it was in a declare
  step of a combat it was part of.

## Results

96 games (384 seat-games), 166320 priority windows (1732 per game, 433 per seat-game). Auto-passed 147502 (88.7%), stopped 18818 (11.3%); before the amendment 21744 (13.1%).

Outside the seat's own main phases: 150868 windows, 3366 stops (2.2%), 147502 auto-passes. False stops 3089 (91.8% of those stops; 1996 held by a matched answer). Missed answers 371 (0.3% of auto-passes). Threat-lens possible misses 448.

The amendment removed 2926 stops; the bot responded in 1 of them. It added 0.

| Window | Windows | Auto-passed | Stopped | Stopped before | False stops (matched) | Bot responded | Missed | Removed, bot responded | Threat misses |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| stack: opponent's spell | 11534 | 10963 (95.0%) | 571 (5.0%) | 1162 | 492 (128) | 79 | 0 | 0 | 0 |
| opp precombat_main | 11188 | 11188 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 105 | 105 | 0 | 0 |
| opp draw | 10996 | 10996 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| opp upkeep | 10996 | 10996 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| opp begin_combat | 10988 | 10988 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| opp declare_attackers | 10987 | 10338 (94.1%) | 649 (5.9%) | 1207 | 649 (550) | 0 | 0 | 0 | 0 |
| own precombat_main | 10984 | 0 (0.0%) | 10984 (100.0%) | 10984 | 0 (0) | 0 | 0 | 0 | 0 |
| opp end | 10893 | 10394 (95.4%) | 499 (4.6%) | 1009 | 386 (0) | 114 | 1 | 1 | 0 |
| opp end_combat | 10713 | 10713 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| opp postcombat_main | 10710 | 10710 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| opp declare_blockers | 6377 | 5992 (94.0%) | 385 (6.0%) | 1221 | 369 (259) | 16 | 0 | 0 | 276 |
| stack: own items | 6221 | 6221 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 206 | 206 | 0 | 51 |
| opp combat_damage | 6078 | 6078 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 2 | 2 | 0 | 0 |
| own postcombat_main | 4468 | 0 (0.0%) | 4468 (100.0%) | 4468 | 0 (0) | 0 | 0 | 0 | 0 |
| own end | 4296 | 4296 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| own upkeep | 4265 | 4265 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 56 | 56 | 0 | 0 |
| own draw | 4209 | 4209 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| own begin_combat | 4208 | 4208 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| own end_combat | 4116 | 4116 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 0 | 0 | 0 | 0 |
| stack: opponent's ability | 3462 | 3261 (94.2%) | 201 (5.8%) | 508 | 191 (113) | 10 | 0 | 0 | 1 |
| own declare_attackers | 3418 | 2914 (85.3%) | 504 (14.7%) | 504 | 460 (448) | 44 | 0 | 0 | 0 |
| own declare_blockers | 2592 | 2062 (79.6%) | 530 (20.4%) | 650 | 529 (487) | 1 | 0 | 0 | 120 |
| own combat_damage | 2485 | 2485 (100.0%) | 0 (0.0%) | 0 | 0 (0) | 1 | 1 | 0 | 0 |
| stack: own spell over an opponent's | 105 | 93 (88.6%) | 12 (11.4%) | 16 | 2 (2) | 10 | 0 | 0 | 0 |
| stack: own ability over an opponent's | 31 | 16 (51.6%) | 15 (48.4%) | 15 | 11 (9) | 4 | 0 | 0 | 0 |

Moves holding a false stop (a window counts once per card):

- Selfless Spirit: activate (answers_now true): 1035
- Basalt Gargoyle: activate (answers_now true): 533
- Lightning Bolt: cast (answers_now none): 516
- Center Soul: cast (answers_now true): 309
- Goblin Sharpshooter: activate (answers_now none): 305
- Frostwielder: activate (answers_now none): 185
- Tyvar's Stand: cast (answers_now true): 149
- Brute Force: cast (answers_now true): 97
- Dismember: cast (answers_now none): 77
- Hangarback Walker: activate (answers_now true): 36
- Hanweir Battlements: activate (answers_now none): 33
- Mother of Runes: activate (answers_now true): 26
- Expedite: cast (answers_now true): 21
- Burnished Hart: activate (answers_now none): 16
- Rogue's Passage: activate (answers_now none): 14
- Kessig Wolf Run: activate (answers_now true): 6
- Fervent Paincaster: activate (answers_now none): 5

Moves the bot took in a missed window:

- Lightning Bolt: cast (answers_now none): 205
- Fervent Paincaster: activate (answers_now none): 49
- Mother of Runes: activate (answers_now true): 41
- Dismember: cast (answers_now none): 26
- Goblin Sharpshooter: activate (answers_now none): 23
- Frostwielder: activate (answers_now none): 12
- Brute Force: cast (answers_now true): 5
- Hanweir Battlements: activate (answers_now none): 3
- Rogue's Passage: activate (answers_now none): 3
- Untimely Malfunction: cast (answers_now none): 1
- Brute Force: cast (answers_now false): 1
- Expedite: cast (answers_now false): 1
- Expedite: cast (answers_now true): 1

Moves the bot took in a stop the amendment removed:

- Expedite: cast (answers_now false): 1

Threat-lens possible misses by window:

- opp declare_blockers: 276
- own declare_blockers: 120
- stack: own items: 51
- stack: opponent's ability: 1

## What it says

- **The acceptance bar nearly holds.** The amendment removed 2,926 stops,
  13% of the 21,744 the old rule made. Outside the seats' own main phases,
  stops fell from 6,292 to 3,366. The bot took a response in exactly one
  removed stop: an Expedite cast at an opponent's end step, for its
  cantrip draw. Expedite declares only `combat_grant`, so the server says it
  answers nothing outside combat. Whether a grant with a cantrip should keep
  the end-step stop that #2877 keeps for a value instant is an owner question,
  not a clear bug. It happened once in 96 games, so it is reported here and
  left unchanged.
- **The missed answers were missed before the amendment too.** Every missed
  answer but that Expedite came from a window the old rule also passed:
  - 206 were a response to the seat's own stack, which #323's
    `autoPassOwnStack` passes on purpose.
  - 105 were removal or a pinger used in an opponent's precombat main phase.
  - 56 were pinger activations in the seat's own upkeep.

  None is a regression, and none is a bug in `answers_now`.
- **Most false stops are the owner's combat table working as written.**
  1,996 of the 3,089 false stops were held by a matched answer, and 1,744 of
  those were in declare attackers or declare blockers. The ADR's table matches
  `survive`, `pump` and `protect` there whenever "you or yours is attacked, or
  you attacked". Selfless Spirit (1,035 windows) and Basalt Gargoyle (533) held
  most of them. The heuristic never responded in an opponent's
  declare-attackers step (0 of 649 stops), and it used 44 of 504 stops in its
  own. So the largest pool of stops the bot does not use is the
  declare-attackers row of that table, before blocks are known. Narrowing it
  would change an owner decision, so this measurement records it and does not
  act on it.
- **Most of the rest come from moves with no verdict.** These keep today's
  class, as the ADR intends. Lightning Bolt and Dismember declare `remove`,
  and Q1 keeps their windows: 593 false stops. Goblin Sharpshooter,
  Frostwielder and Fervent Paincaster are targeted pinger rows that declare
  nothing (slice 7's optional rows): 495.
- **The threat-lens misses are blocks the server does not count as a
  threat.** 396 of the 448 were in declare blockers, with attackers unblocked.
  There the amendment matches `survive` and `pump` only for a creature that
  blocks or is blocked. That is the owner's table, not a missed window.
- **The amendment added no stops.** Rule 7's new clause (a matched answer in
  an opponent's upkeep or the first-strike damage step) never fired. None of
  these decks has a `restrict` row like Ranger-Captain of Eos, so this run
  could not exercise it.

No fix was made. The run found no clear false-stop or missed-answer bug in
`answers_now` or in the client rule. Its two open questions, the cantrip
grant and the declare-attackers row, are owner calls.
