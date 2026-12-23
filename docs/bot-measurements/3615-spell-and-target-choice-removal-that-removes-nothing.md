# Spell and target choice: removal that removes nothing (#3615, S75)

A fifth baseline-and-diagnose pass, on the curated decks and aimed at
which spell the bot casts and at what: removal targets, counters, wipes,
tutors. The dump and the three tables are the second pass's. All runs:
develop `7f9090ce8`, four seats, `--rotate --lockstep --block-grace 0`,
turn budget 60, 2026-12-13 UTC. No game stalled, drew or hit the turn
budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1011 on
each table (36 games, 12 seat-games per deck): every deck within its
interval of where it was, 36 of 144 wins both times; mean turns 10.67
and 11.56, stranded own turns 16 of 1286 (1.2%) and 24 of 1383 (1.7%),
plan misses 20 of 350 and 23 of 384. The sample is small; the head to
heads below are the measurement.

Decision logs of 12 baseline games (seeds 1000–1003 on each table) were
read for every cast at an opposing permanent (68 of them), every
counter, wipe and tutor:

1. **Removal at an indestructible permanent.** Six casts, all at
   Purphoros, God of the Forge: Krosan Grip three times, Feed the Swarm
   twice, Withering Torment once, each a card for nothing. The wire says
   a spell removes, not how, so every opposing permanent was priced as
   removed. `PriceWastedTargets` (`wasted_targets.go`, kept).
2. **One permanent picked twice.** Mystic Confluence returned the same
   creature with two or three of its modes in four casts (a 2/2 three
   times at +14.44; a 17/17 Managorger Hydra three times at +82). Each
   later pick was priced as another removal, and the all-bounce cast
   kept the mana-value proxy a cast with a draw mode does not get. Same
   switch (kept).
3. **Removal on top of the bot's own removal.** Anguished Unmaking, then
   Doom Blade, then Beast Within at one Thunderfoot Baloth, each while
   the one before was on the stack: `PriceStackDoom` read only declared
   damage and exiles. `PriceStackRemoval` (`stack_doom.go`, kept).
4. **Tutors priced at the card they cost.** `TutorWeight` was 1.00, so
   Diabolic Tutor priced at +0.10 and Dig Through Time at nothing; the
   baseline cast Diabolic Tutor in none of the 6 seat-games it was
   offered in, and Dig Through Time in 2 of 6. `TutorWeight` 1.50
   (kept).
5. **Premium removal at small early targets** (measured, dropped). 19 of
   the 68 casts went at a creature of power and toughness 2 or less, 13
   of them on turns 1–4: Swords to Plowshares at a turn-1 Birds of
   Paradise, Path to Exile at a 2/2 Bird token. Charging plain removal
   2.0 for the later target it gives up moved when removal was cast,
   not whether (114 casts each side on table B), and lost 68 to 76.

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table named:

| Change | Tables, seeds | Games | Wins on / off (of seat-games) | Direct measure |
|---|---|---:|---|---|
| `PriceWastedTargets` (kept) | A, C; 2000–2023 and 3000–3023 | 192 | 100 / 92 of 384: 26.0% (21.9–30.7) vs 24.0% (20.0–28.5) | in 12 logged games (seeds 1000–1003, all seats one build): picks of an indestructible permanent 6 → 0, a permanent picked twice 4 → 0 |
| `PriceStackRemoval` (kept) | B; 2000–2023 | 48 | 23 / 25 of 96: 24.0% (16.5–33.4) vs 26.0% (18.3–35.6) | same logs: removal at a permanent pending removal already targets 2 → 0 |
| `TutorWeight` 1.50 (kept) | A, C; 2000–2023, and C 3000–3023 | 144 | 76 / 68 of 288: 26.4% (21.6–31.8) vs 23.6% (19.1–28.8) | tutor casts 32 vs 21; Dig Through Time cast in 7 of the 7 seat-games it was offered in vs 3 of 7 (C, 3000–3023) |
| removal hold 2.0 (dropped) | A, B, C; 2000–2023 | 144 | 68 / 76 of 288: 23.6% (19.1–28.8) vs 26.4% (21.6–31.8) | removal casts on table B 114 vs 114 |

The first `PriceWastedTargets` runs (seeds 2000–2023) left a repeated
pick a third of the proxy for each repeat; the logs then showed
Confluence still returning one creature twice over drawing a card, so
the final version drops the whole proxy. Its batches went 25 / 23 four
times. None of the kept changes beats noise on its own; each removes
waste you can count at no measurable cost, the bar passes 1–4 used. The
removal hold was removed rather than shipped off.
`heuristic-nowastedtargets`, `heuristic-nostackremoval` and
`heuristic-tutorweight1` seat today's heuristic with one change off.

Leads not fixed: Council's Judgment declares no purpose and was cast in
none of the 4 seat-games it was offered in; Fact or Fiction declares
only `value`, so it is priced by its mana value; Damnation was cast into
two creatures on turn 6 with the caster's board empty; and a commander's
removal price is capped at its tax and a turn of its power, so Swords to
Plowshares went at Courser of Kruphix over a 4/4 voltron Aurelia.
Reports and decision logs stayed on the cloud machine.
