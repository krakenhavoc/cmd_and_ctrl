# Judged positions, judged142 (#3615, S75)

judged142 played 20 all-heuristic **four-seat** Commander games (free for all) on
develop `6a22a272c` (roll-up 170). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally` with
`GOMAXPROCS=1`. The decks came from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and the art-series
rows dropped. No earlier round used seeds 1421xxxx. judged139 and judged141
didn't seat any of these four lineups.

There were 0 stalls, 0 rejected moves and 0 fallbacks. Every game ended with one
seat left, and every decision log is complete.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (curated) | 14210100–104 | izzet-spellslinger 2, gruul-counters 1, mono-red-aggro 1, simic-ramp 1 | 6–10 |
| T2 (precons) | 14210200–204 | otc-most-wanted 3, m3c-tricky-terrain 1, mkc-blame-game 1, blc-family-matters 0 | 11–19 |
| T3 (mixed) | 14210300–304 | mono-black-aristocrats 2, selesnya-tokens 2, mono-blue-artifacts 1, jund-landfall 0 | 9–12 |
| T4 (mixed) | 14210400–404 | esper-control 3, dsc-death-toll 2, mono-white-weenie 0, lcc-veloci-ramp-tor 0 | 14–20 |

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 142 drew 3 windows per game from rounds 5–9. In each one the
deciding seat had a priced move above 0 other than passing or floating mana, or
it made a move other than a pass. Each window was judged against the board, the
hand and the candidates the heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 1 (seed 14210100, round 7, seq 1354: simic-ramp on 22 cast Oracle of Mul Daya for a plan with Sporemound (+14.18). Wurmcoil Engine (+9.51) would have been a lifelinking blocker. The seat lost the game) |
| T2 | 15 | 0 | 0 |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 0 |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 1 |

The windows covered held instants (Swords to Plowshares, Path to Exile, Beast
Within, Cyclonic Rift, Generous Gift, Nature's Claim, Infernal Grasp, Despark),
draw spells held for the end step (Fact or Fiction, Dig Through Time, Sphinx's
Revelation, Return of the Wildspeaker), Arcane Bombardment's free casts, a goad
target, a drain win through Viscera Seer, Toxic Deluge's X, Grave Pact trigger
order, discards to hand size, fetches and land drops.

## The scans

- **Stalls and refused moves.** None.
- **Passes at a priced move** in the last two rounds of each eliminated seat
  (60 seats): a pass that left a move priced at 1.0 or more. Most held an
  instant for an opponent's turn or waited for the main phase. I read each one
  through to the seat's elimination.
- **Large one-turn deaths.** The eliminations where a seat lost 16 or more in one
  turn (seeds 14210102, 14210300, 14210400). That's where this round's miss is.
  - **#10170** (new, fixed, below): seed 14210300, round 8, seq 1641.
  - **Not a miss.** Seed 14210400, round 7: mono-white-weenie cast Elesh Norn,
    Grand Cenobite, and the -2/-2 killed lcc-veloci-ramp-tor's blockers before an
    all-in swing from 27. That seat had no instant to answer it with.
  - **Not a miss.** Seed 14210101, round 6: simic-ramp on 1 life cast Pongify
    in its own main phase as part of a three-card plan. It died to a Shock the
    next turn, which nothing in its hand stops.
  - **Not a miss.** Seed 14210200, round 8: Swords to Plowshares was held at
    Avenger of Zendikar (+30.38) through the bot's own turn and cast in the next
    upkeep.
  - **Marginal.** Seeds 14210202 (round 7) and 14210204 (round 9): Evacuation
    was cast in the bot's own main phase, "it stops the attack that kills me
    next". The opponents recast their creatures with summoning sickness, so it
    did stop the attacks. Cast in the attacker's combat it would also have
    cost that opponent its mana. Not filed.

## #10170: Ezuri's Predation cast into Blood Artist and Syr Konrad

Seed 14210300 (`mono-black-aristocrats, mono-blue-artifacts, selesnya-tokens,
jund-landfall` in chair order), round 8, seq 1641. heuristic2 (selesnya-tokens)
is on **20 life** in its own main phase. heuristic0 has **Blood Artist** and
**Syr Konrad, the Grim** beside Pitiless Plunderer. heuristic1 has nine creatures
(Wurmcoil Engine, Ob Nixilis, Sai and three Thopters among them), and heuristic3
has an animated 10/10 land. heuristic2 cast **Ezuri's Predation** (+3.60, "cast
spell"). Thirteen Beasts fought thirteen creatures, and about fourteen creatures
died at once. Each death set off Blood Artist at the seat closest to dead
(heuristic2) and Syr Konrad at each opponent. heuristic2 went from 20 to 0 on its
own spell and was eliminated.

`Config.PriceSweepDrains` (#6712, `sweep_drains.go`) charges a sweep the life
that opponents' death drains take from the bot. It refuses a sweep when that
loss is the bot's whole life. It reads only a declared sweep, though, and Ezuri's
Predation declared no `Purpose`. The card view carried none, so the heuristic
priced it as a generic spell and never saw the deaths.

The fix is on the card. Ezuri's Predation now declares an opponents-only damage
sweep of 4 (`Sweep{Matches: creatures, How: damage, Amount: 4, OpponentsOnly:
true}`), since each Beast deals 4 to the creature it fights. The Beasts that a
creature with 4 or more power kills back also die, and that declaration leaves
them out, so the drain loss the bot reads is a lower bound. In this window it
reads 19 of the 20 life (Blood Artist 10, Konrad 9), and the price of that loss
is enough to refuse the cast. Modelling the fight itself would need a new sweep
field, which is out of scope. No heuristic code changed.

Tests:

- `batch10_test.go`, `TestB10EzurisPredationDeclaresItsSweep`: the catalog row's
  declaration.
- `predation_drains_test.go`: at 20 life, with Blood Artist and Konrad and eight
  Thopters across the table, the cast is refused. With `PriceSweepDrains` off,
  or with vanilla creatures in place of the two drains, it is cast.
- Strength position `judged-86ab2be0-1641-s2`: the game's view, with the
  declaration the server now sends on the card in hand. Reject the cast. Because
  the view carries the declaration, develop's heuristic passes it as well. It
  pins the reading, not the catalog row.

### Measurements

| measurement | develop `6a22a272c` | `judged142-1` |
|---|---|---|
| strength suite (`boteval strength --no-games`) | 2842 / 3029, 0 new misses (187 known), with this round's position in. Rebased onto develop `8f5809f9a` (roll-up 171): 2843 / 3030, 0 new misses | **2842 / 3029, 0 new misses**, and **2843 / 3030, 0 new misses** on roll-up 171. The position passes on both, as its view carries the declaration |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120 | **the same 24 results** (no curated deck holds the card) |
| paired games: the same 32 seeded deals on each build, `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`. Wide table D (`selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires`, seeds 14220000–015) and this round's T3 (seeds 14220100–115) | selesnya-tokens won 7 / 32, 21.9% (11.0–38.8%) | selesnya-tokens won **9 / 32, 28.1% (15.6–45.4%)**. 25 of 32 deals played the same, 7 changed: the winner moved to selesnya-tokens in 2, from azorius-counters to mardu-vampires in 1, and 4 kept their winner. 0 stalls on either build |
| replay of seed 14210300 | heuristic2 casts Ezuri's Predation at seq 1641 and is eliminated on its own spell in round 8 | The game is the same up to seq 1641. There heuristic2 activates Trostani instead, survives round 8, and is eliminated in round 10. jund-landfall wins in round 10, not mono-blue-artifacts in round 12 |

The paired run can't separate a switch by seat. The fix is in the catalog, which
every seat reads, so both builds played the same deals instead. The change is
within noise. It is kept because it removes a clearly wrong decision, a cast
that killed the bot, and nothing measured got worse.

## Against judged139 and judged140

| | judged139 | judged140 | judged142 |
|---|---|---|---|
| games | 20 four-seat, develop `02bf55c8a` | 20 heads-up, develop `02bf55c8a` | 20 four-seat, develop `6a22a272c` |
| random sample | 60 windows, 0 clear (0–6.0%), 1 marginal | 80 windows, 1 clear (0.2–6.7%) | **60 windows, 0 clear (0–6.0%)**, 1 marginal |
| targeted scans | 1 wrong window, 1 cause, 0.05 a game | 2 wrong windows, 2 causes, 0.10 a game | **1 wrong window, 1 cause, 0.05 a game** |

The four-seat miss rate is the same as judged139's, on new tables, and all the
intervals overlap with judged140's heads-up round. As in judged139, the one miss
cost its seat the game. This time the cause is a missing card declaration, not a
heuristic rule.

Games in all: 20 judged, 2 replays of seed 14210300 (one per build, plus a
first replay at `GOMAXPROCS=2`), 2 × 32 paired and 2 × 24 against the pin, for 135.
Every arena and strength run used `--no-tally`.
