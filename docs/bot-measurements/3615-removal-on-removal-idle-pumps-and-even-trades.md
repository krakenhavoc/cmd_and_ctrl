# Removal on removal, idle pumps and even trades (#3615, S75)

A baseline-and-diagnose pass over the heuristic, on the synthetic decks
because the cloud machine had no Scryfall dump. All runs used develop at
`672db9b66`, four seats, `--rotate --lockstep`, turn budget 60, on
2026-12-11 UTC. No game stalled or hit the turn budget.

Baseline, all four seats `heuristic`:

| Run | Games | Mean turns | Stranded own turns | Missed land drops, turns 2–4 | Mulligans per keep | Plan misses |
|---|---:|---:|---:|---:|---:|---:|
| battle deck, seeds 1000–1063 | 64 | 15.8 | 25 of 3257 (0.8%) | 75 of 768 (9.8%) | 0.20 | 0 of 550 |
| tricks, thopter, haste and answers battle decks, seeds 1000–1063 | 64 | 12 (p50) | 130 of 2697 (4.8%) | 63 of 768 (8.2%) | 0.23 | 1 of 376 |

The deck win rates in the second run were 25.0%, 26.6%, 18.8% and
29.7% (answers, haste, thopter, tricks), each within the others'
intervals. Decision logs of 15 battle-deck games (seeds 1000–1002 and
1100–1111) and four mixed-deck games (1000–1003) were scanned for the
costliest repeated mistakes. Land drops, mana use and burn at a player
in reach of it were clean: no postcombat pass left a land drop on
offer, and the one lethal Lightning Bolt not cast at once was held for
the main phase. Three patterns were not:

1. **Removal on top of removal.** 16 of 110 targeted casts in the
   twelve logged games went at a creature that Bolts already on the
   stack killed (8 Bears, 5 Drakes, and 3 Bears with two Bolts already
   pending), 7 of them on top of the caster's own Bolt. A second seat
   is offered the same target, priced the same, while the first Bolt is
   still on the stack. `PriceStackDoom` (`stack_doom.go`) prices it at
   nothing, and counts damage on its way toward a damage pick's kill.
2. **A toughness pump with nothing to stop.** Basalt Gargoyle's {R}:
   +0/+1 was activated 33 times in the four mixed games, every time on
   an empty stack outside combat, 28 of them in the bot's own
   postcombat main phase, at the flat `ActivateBase`. `PriceIdlePumps`
   (`idle_pump.go`) holds it unless its source is in combat with damage
   to come or the stack threatens it.
3. **Attacks into an even trade.** An attack the bot itself labels
   "blocked at a loss" was blocked and died in 61 of 64 cases, and 62 of
   69 such attacks traded with the blocker: a Bear into a Bear, a Drake
   into a Drake. `attackValue` priced it as the damage less the
   defender's gain, +0.36 for a Bear, though a blocked attacker deals
   no damage, and the focus bonus came on top. Pricing the blocked
   attack by the block alone was measured and dropped (below).

Head to head, two seats of each policy, the change on against the same
build with it off:

| Change | Deck, seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `PriceStackDoom` (kept) | battle, 2000–2095 and 3000–3095 | 192 | 101 / 91 of 384: 26.3% (22.1–30.9) vs 23.7% (19.7–28.2) | removal at a creature the stack already kills: 0 of 162 vs 26 of 149 targeted casts (16 games each, seeds 1100–1115, all four seats on one policy) |
| `PriceIdlePumps` (kept) | answers ×4, 2000–2095 | 96 | 47 / 49 of 192: 24.5% (18.9–31.0) vs 25.5% (19.9–32.1) | Gargoyle pumps: 46 in 22 seat-games vs 790 in 128; stranded own turns 2.9% vs 3.0% |
| blocked attacks priced by the block (dropped) | battle, 2000–2095, 3000–3095, 4000–4025 and 5000–5034 | 253 | 124 / 129 of 506: 24.5% (21.0–28.4) vs 25.5% (21.9–29.5) | mean turns 16.1, against 15.7–15.9 in the other runs |

A fourth experiment, weighting an opponent's missing life three times
as heavily in the attack focus (`Weights.ThreatLifeRev` 0.30, to finish
the seat closest to elimination), went 94 / 98 over the battle deck's
seeds 2000–2095 and 3000–3095 and was dropped without a commit.

The same baselines rerun on the branch, and the branch against
develop's prices on the answers deck:

| Run | Games | Result |
|---|---:|---|
| battle deck ×4, seeds 1000–1063 | 64 | mean 15.8 turns (15.8 before); stranded own turns 32 of 3288, 1.0% (0.8%); missed land drops 9.8% (9.8%); Bolts cast 594 (591) |
| mixed decks, seeds 1000–1063 | 64 | mean 12.8 turns (12.8); stranded 4.7% (4.8%); missed land drops 8.3% (8.2%); Gargoyle pumps 8 (300) |
| answers ×4, branch vs both prices off, seeds 6000–6095 | 96 | 44 / 52 of 192 seat-games, 22.9% (17.5–29.4) vs 27.1% (21.3–33.8); Gargoyle pumps 68 vs 774; Bolts cast 463 vs 486 |

Two seats of one policy share a game, so the intervals are
conservative. Neither kept change moves the win rate beyond noise; each
removes the waste it targets without costing anything measurable, which
is the bar this pass kept them on. The even-trade change won the first
96 games (53 / 43) and lost the rest, so the code was removed rather
than shipped off. `heuristic-nostackdoom` and `heuristic-noidlepumps`
seat today's heuristic with one of the two off. Two leads were left
unmeasured: chump-blocking a 7/7 trampler with a 2/2 at 8 to 16 life,
which saves two damage for a card (about 1.7 a game in the logs), and
the answers deck's commander, never cast in 24 of its 63 games
because a Gargoyle or a Drake outbid it in every main phase. Reports and
decision logs stayed on the cloud machine.
