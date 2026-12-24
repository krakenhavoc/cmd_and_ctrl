# The curated decks: utility creatures and the commander's card (#3615, S75)

A second baseline-and-diagnose pass, on the twelve curated decks this
time, dealt from a Scryfall dump committed on a work branch (its 35
`reversible_card` printings, Anointed Procession among them, were
flattened to their front face first, or `mono-white-weenie` would not
resolve). The tables are the nightly's: A is mono-red-aggro,
simic-ramp, esper-control and mono-black-aristocrats; B is
mono-green-stompy, mono-white-weenie, boros-voltron and wubrg-dragons;
C is mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats and
gruul-counters. All runs: develop `c5c7d3917`, four seats, `--rotate
--lockstep --block-grace 0`, turn budget 60, 2026-12-12 UTC. No game
stalled, drew or hit the turn budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after | Stranded own turns before | after |
|---|---|---|---|---|
| mono-red-aggro | 24, 50.0% (36.4–63.6) | 23, 47.9% (34.5–61.7) | 13 of 484 (2.7%) | 13 of 484 (2.7%) |
| simic-ramp | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) | 6 of 441 (1.4%) | 6 of 441 (1.4%) |
| esper-control | 9, 18.8% (10.2–31.9) | 9, 18.8% (10.2–31.9) | 14 of 452 (3.1%) | 14 of 452 (3.1%) |
| mono-black-aristocrats | 8, 16.7% (8.7–29.6) | 9, 18.8% (10.2–31.9) | 19 of 439 (4.3%) | 13 of 439 (3.0%) |
| mono-green-stompy | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) | 0 of 402 | 0 of 401 |
| mono-white-weenie | 18, 37.5% (25.2–51.6) | 19, 39.6% (27.0–53.7) | 6 of 417 (1.4%) | 6 of 418 (1.4%) |
| boros-voltron | 17, 35.4% (23.4–49.6) | 16, 33.3% (21.7–47.5) | 4 of 388 (1.0%) | 4 of 388 (1.0%) |
| wubrg-dragons | 6, 12.5% (5.9–24.7) | 6, 12.5% (5.9–24.7) | 5 of 365 (1.4%) | 5 of 365 (1.4%) |
| mono-blue-artifacts | 8, 16.7% (8.7–29.6) | 4, 8.3% (3.3–19.6) | 28 of 453 (6.2%) | 8 of 440 (1.8%) |
| izzet-spellslinger | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) | 38 of 491 (7.7%) | 14 of 488 (2.9%) |
| orzhov-aristocrats | 16, 33.3% (21.7–47.5) | 21, 43.8% (30.7–57.7) | 45 of 518 (8.7%) | 22 of 520 (4.2%) |
| gruul-counters | 14, 29.2% (18.2–43.2) | 13, 27.1% (16.6–41.0) | 6 of 514 (1.2%) | 3 of 501 (0.6%) |
| all | 144 of 576 | 144 of 576 | 184 of 5364 (3.4%) | 108 of 5337 (2.0%) |

With every seat on one policy the deck win rates move only against each
other, so the table measures the decks and the waste, not the policy.
The other columns barely move: mean turns 11.01 and 10.99, idle own
turns 17.0% and 16.7%, missed land drops on turns 2–4 189 of 1728
(10.9%) both times, 0.28 mulligans per keep, plan misses 106 of 1581
and 101 of 1568.

Decision logs of 24 games (seeds 1000–1007 on each table) and the
baseline's Cards section were read for the costliest repeated mistakes:

1. **Engines priced as bodies.** A creature cast was priced by its body
   plus a little per ability row, less the card it spends, while a
   noncreature permanent was priced by its mana value. Blood Artist
   (0/1) came to −0.25 and Grave Pact to +1.40. Blood Artist,
   Thermo-Alchemist, Master of Etherium, Electrostatic Field and
   Phyrexian Metamorph were offered in 67 seat-games of the baseline and
   cast in none; in the logs they are the cards most often left in hand
   when the bot passed its own postcombat main phase with the mana.
   `PriceUtilityBodies` (`utility_body.go`, kept).
2. **The commander outbid by its own deck.** The commander was offered in
   238 of the bot's own main-phase turns and cast in 118; 65 of the
   misses were the second or later turn in a row. Adeline waited from
   turn 5 to turn 11 in one game, priced at 1.96 against two- and
   three-mana creatures. A command-zone cast was charged the card in
   hand it does not spend, which cancelled most of `CommanderBonus`.
   Not charging it was measured and dropped (below).
3. Checked and left alone: all 139 "chump to survive" blocks were made
   at 2 to 9 life, and the 16 wipes cast were aimed at opponents'
   boards (2 to 47 of their creatures, at most 7 of the bot's own).

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table (so each policy plays each deck in
every chair):

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `PriceUtilityBodies` (kept) | 2000–2023 | 144 | 72 / 72 of 288: 25.0% (20.4–30.3) each | the five cards cast in 19 of 31 seat-games offered vs 0 of 28; stranded own turns 34 of 2649 (1.3%) vs 70 of 2639 (2.7%) |
| no card charged for a command-zone cast (dropped) | 2000–2023, 3000–3023, 4000–4023 | 432 | 222 / 210 of 864: 25.7% (22.9–28.7) vs 24.3% (21.6–27.3) | commander casts 851 vs 795 over the first 288 games |

The command-zone change won its first two batches (77 / 67, 80 / 64)
and lost the third (65 / 79), so it was removed rather than shipped
off. `heuristic-noutilitybodies` seats today's heuristic with the floor
off. Leads not measured: Diabolic Tutor is priced at +0.10, below the
pass bar, and was cast in 6 of the 25 seat-games it was offered in; and
Dig Through Time and Fact or Fiction were cast in 8 of 27 and 16 of 30.
Reports and decision logs stayed on the cloud machine.
