# Judged positions (#3615, S75)

By the end of round 3 the strength suite was saturated: today's heuristic
passed 226 of 243, and the 17 misses were frozen views older than a fix.
Win rates stay noisy even on fixed deals, because two policies' games
branch at their first different move. Judged positions measure the bot
the other way, one decision at a time: would a strong Commander player
make this move?

**How they are made.** Play all-heuristic games with decision logs, sample
non-trivial windows across seven areas, and have an expert judge each one
**blind**. The judge sees the board, the seat's own hand, the stack, the
attack targets and commander damage, and every legal move except the
mana taps. The judge never sees the heuristic's pick or its scores. The
judge writes down the best move, or every move that is equally good, with
a one-line reason. A window is dropped as **trivial** when only one move
is sensible, and as **ambiguous** when strong players would reasonably
disagree. Only after that are both policies asked the judged windows,
which are ordinary labelled positions, with `boteval suite run --policy
heuristic|heuristic-pinned`.

The first set, 2026-12-14 UTC: 42 four-seat games on develop `d5faa85a8`,
14 on each curated table (seeds 9500–9513, 9600–9613, 9700–9713,
`--rotate --lockstep`, no stalls). 335 windows were sampled and judged by
five blind judging passes, then every disagreement with the heuristic was
reviewed again against its window. 46 were trivial and 116 arguable (12
of them dropped at that review, mostly move-order questions such as land
before spell), which left **173 judged windows**. Wilson 95% intervals:

| area | judged | heuristic | heuristic-pinned |
|---|---:|---|---|
| attack | 31 | 25 (81%, 64–91) | 25 (81%, 64–91) |
| block | 26 | 22 (85%, 66–94) | 22 (85%, 66–94) |
| cast / sequencing | 30 | 24 (80%, 63–90) | 23 (77%, 59–88) |
| targeting | 24 | 18 (75%, 55–88) | 13 (54%, 35–72) |
| instant speed / response | 20 | 19 (95%, 76–99) | 15 (75%, 53–89) |
| choices | 20 | 18 (90%, 70–97) | 18 (90%, 70–97) |
| multiplayer politics | 22 | 13 (59%, 39–77) | 13 (59%, 39–77) |
| **all** | **173** | **139 (80%, 74–86)** | **129 (75%, 68–80)** |

The S75 passes since the pin show up in targeting and instant-speed play
(+5 and +4 windows) and nowhere else. The weakest area is the choice of
whom to attack. The 34 clear disagreements fall into five clusters, each
filed with its windows:

- #6608: attacks with the creatures it needs as blockers next turn (5).
- #6609: attacks into a seat that blocks for free while another seat is
  open (7; across the 42 games, 338 of 1,650 attack declarations went at a
  seat with an untapped creature while another legal seat had none).
- #6610: misses kills that take two or more cards: burn with cast
  triggers, drains, double strike, an extra attacker (6).
- #6611: declines blocks where a token or Doomed Traveler trades up (3).
- #6612: All That Glitters declares no `AuraBenefit`, so every one of
  its 4 casts went on an opponent's creature (2 judged).

**In the suite.** The 34 disagreements, the 11 windows the pin misses
and today's heuristic gets right, and one window both get right from each
area (7) are strength-suite positions in the area `judged`:
`judged-<game>-<seq>-s<seat>.json.gz`. Their second tag is the sampled
area and their third the mistake class the judge named. The note is the
judge's reason. Each disagreement also rejects the move the heuristic
made, and is listed in `known-misses.txt`. None is gated: a judged
position is an expert's call, and a strong player can argue the
reasoning. If a fix makes one pass, delete its known-miss line. If a
label turns out wrong, fix or delete the position.

**The help-opp re-capture.** The 17 `help-opp-*` positions (#6572) froze
a `pick_target` prompt from before #6590 added `pick_target.beneficial`.
All three sources, Bristly Bill, Ivy Lane Denizen and Duskshell Crawler,
declare `effects.Beneficial` on that target, so a live view of the same
prompt carries `beneficial: true`. The flag is now set in those 17 frozen
views. The suite's position files are not snapshot fixtures (#522), and
the change is additive. All 17 pass, and their known-miss lines are gone.

With both changes the suite is 309 positions: today's heuristic passes
275 (all 34 misses are the judged ones), and the pin passes 214.

**Strength on the same commit.** `boteval strength --seeds 64` against
the pin (384 games, seeds 1000–1063, `--parallel 3`, 38m31s, no stalls)
on develop `d5faa85a8`, which includes round 3's PRs #6599–#6605:

| run | games | current / pinned wins | current share (95% CI) | Elo (95% CI) |
|---|---:|---|---|---|
| round 3, develop `ad5fc7925` (#3615) | 384 | 198 / 185 | 51.7% (46.7–56.7) | +12 (−23 to +47) |
| **develop `d5faa85a8`** | **384** | **212 / 172** | **55.2% (50.2–60.1)** | **+36 (+1 to +71)** |

By table, Elo +5 (A), +44 (B), +60 (C). The two seatings of one deal make
a paired sign test that ignores the deals the deck or the chair decided.
The same policy won both seatings in 74 deals, 47 for today's heuristic
and 27 for the pin. A two-sided binomial test against 50% gives p = 0.027.
This is the first run whose interval clears 50%. Round 3's interval did
not, on the same deals with round 3's PRs not yet merged.

**Doing it again.** The sampler and the judging sheets were one-off
scripts over `boteval arena --decision-log --decision-log-mode all`
output. A sheet is the board text of `boteval suite render`, without the
rule-based-fallback marker, the mana taps or the decklist block, plus the
attack targets and commander damage that the board text leaves out.
Render with `--deck` set to the seat's own deck. Without it the plan line
names a default deck, which the first set's judges noticed and ignored.
Sample at least twice the windows you want to keep. About half were
trivial or arguable.

## The second set (round 5, 2026-12-15 UTC)

The same method, on develop `45c7c1bab` (after round 4's #6616–#6623),
with new deals: 42 four-seat games, 14 on each curated table (seeds
9800–9813, 9900–9913, 10000–10013, `--rotate --lockstep`, no stalls).
305 windows were sampled, at most two per game and area. Ten blind
judging passes saw the sheet described below, with the oracle text of
every visible card added. A window was dropped when two of its moves
shared a label, because a label matcher cannot tell them apart. A window
whose accepted moves covered the whole list was counted as trivial. A
second reviewer then re-derived each of the 34 disagreements with the
bot's move shown, and dropped 14 as arguable. That left **167 judged
windows** (40 trivial, 98 arguable). Wilson 95% intervals, next to the
first set:

| area | judged | heuristic | heuristic-pinned | first set: heuristic | first set: pinned |
|---|---:|---|---|---|---|
| attack | 33 | 31 (94%, 80–98) | 27 (82%, 66–91) | 25/31 (81%, 64–91) | 25/31 (81%) |
| block | 19 | 17 (89%, 69–97) | 16 (84%, 62–94) | 22/26 (85%, 66–94) | 22/26 (85%) |
| cast / sequencing | 36 | 31 (86%, 71–94) | 29 (81%, 65–90) | 24/30 (80%, 63–90) | 23/30 (77%) |
| targeting | 32 | 28 (88%, 72–95) | 25 (78%, 61–89) | 18/24 (75%, 55–88) | 13/24 (54%) |
| instant speed / response | 14 | 13 (93%, 69–99) | 12 (86%, 60–96) | 19/20 (95%, 76–99) | 15/20 (75%) |
| choices | 12 | 10 (83%, 55–95) | 8 (67%, 39–86) | 18/20 (90%, 70–97) | 18/20 (90%) |
| multiplayer politics | 21 | 17 (81%, 60–92) | 14 (67%, 45–83) | 13/22 (59%, 39–77) | 13/22 (59%) |
| **all** | **167** | **147 (88%, 82–92)** | **131 (78%, 72–84)** | **139/173 (80%, 74–86)** | **129/173 (75%)** |

The sets are different windows, so the columns are two samples, not a
before and after. Politics, the first set's weakest area, moved most
(59% to 81%), after #6609's open-seat preference. The 20 disagreements
cluster as land-drop order (4, #6625), removal spent where it removes
little (4, #6626), kills that need a death drain or a cast trigger (3,
commented on #6610), and an attack at a seat with blockers while
another is open (2, commented on #6609). Seven are single windows.

**In the suite.** 44 more `judged` positions: the 20 disagreements, with
the bot's move as a reject and a line in `known-misses.txt` naming the
issue, the 17 windows only the pin misses, and one agreement per area.
The suite is 354 positions: today's heuristic passes 319 (all 35 misses
are judged and known), and the pin passes 222.

**Strength on the same commit.** `boteval strength --seeds 64`, 384
games, seeds 1000–1063, `--parallel 4`, 42m41s, no stalls:

| run | games | current / pinned wins | current share (95% CI) | Elo (95% CI) |
|---|---:|---|---|---|
| develop `d5faa85a8` (first set) | 384 | 212 / 172 | 55.2% (50.2–60.1) | +36 (+1 to +71) |
| **develop `45c7c1bab`** | **384** | **204 / 180** | **53.1% (48.1–58.1)** | **+22 (−13 to +57)** |

By table: A 62 / 66 (−11), B 65 / 63 (+5), C 77 / 51 (+72). The same
policy won both seatings of a deal in 70 deals, 41 for today's
heuristic and 29 for the pin: two-sided binomial p = 0.19. The judged
agreement rose, but the games cannot tell this commit from the first
set's.
