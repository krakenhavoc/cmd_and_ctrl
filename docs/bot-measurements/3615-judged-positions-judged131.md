# Judged positions, judged131 (#3615, S75)

20 all-heuristic **heads-up** Commander games (40 life) on develop
`9c5cdc3a5` (roll-up 150). judged127–129 played four-seat and team tables;
this round is two-player only. Every table ran `--seats heuristic,heuristic
--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--pressure --decision-log --decision-log-mode all --no-tally`,
`GOMAXPROCS=1`, with decks from the `work/s82-cards` dump (its 35
`reversible_card` printings flattened to their front face). No earlier
round used seeds 1311xxxx or 1312xxxx. There were 0 stalls, 0 rejected
moves and 0 fallbacks, and every game was decided.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| H1 | 13110100–103 | esper-control 3, mono-red-aggro 1 | 9–12 |
| H2 | 13110200–203 | azorius-counters 4, selesnya-tokens 0 | 8–10 |
| H3 | 13110300–303 | mardu-vampires 4, golgari-reanimator 0 | 5–9 |
| H4 | 13110400–403 | m3c-eldrazi-incursion 2, otc-quick-draw 2 | 8–21 |
| H5 | 13110500–503 | lcc-veloci-ramp-tor 2, dsc-endless-punishment 2 | 7–13 |

## The suite on develop

`boteval strength --no-games` on develop `9c5cdc3a5`: **2815 / 3003, 0 new
misses** (188 known). With this round's two positions, develop is
2815 / 3005 with 2 new misses (both new positions). The branch passes both:
**2817 / 3005, 0 new misses**.

## The random sample: 80 decisions, 2 clear misses

`sample.py` (seeded 131) drew 4 windows per game from rounds 4–12 where the
deciding seat had at least two real moves (not passes or mana). Each window
was judged against the board, the deciding seat's hand and the priced
candidates.

| table | windows | clear misses | marginal |
|---|---|---|---|
| H1 | 16 | 1 (seed 13110100 seq 214: the Grasp hold, then Y'shtola taps its only black; evidence added to #6770) | 0 |
| H2 | 16 | 1 (seed 13110203 seq 499: the counter-wary bait at 14 life, #10016) | 1 (seq 358, Faerie Mastermind traded for a Spider token) |
| H3 | 16 | 0 | 0 |
| H4 | 16 | 0 | 0 |
| H5 | 16 | 0 | 1 (seed 13110503 seq 334, Topography Tracker into a double block) |
| **all** | **80** | **2 (Wilson 0.7–8.7%)** | 2 |

judged129's four-seat sample was 0 of 72 (0–5.1%). The intervals overlap.

## The scans

Targeted scans over every game: passes with castable spells, attacks,
blocks, removal and targeting, discards and choices, and the last two
rounds of each game.

| issue | position | outcome |
|---|---|---|
| **#10005** (tier 1) Bronzebeak Foragers' each-opponent exile let Valgavoth's 2-life ward counter it | seed 13110503, round 7, seq 421: 16 life, Valgavoth (6/6 flier) at 15 commander damage, decline 0.50 over pay −1.74. The next swing made 21 | **fixed**, `Config.WardPaysForEntersExile` |
| **#10007** (tier 2) Generous Gift held past the only window a tapped Dragonlord Ojutai can be targeted in | seed 13110200, round 6, seqs 301–314: Gift at Ojutai 1.38, pass 0, "hold for an opponent's turn". Ojutai untapped, took Lightning Greaves, won | **fixed**, `Config.UntapHexproofReleasesHold` |
| **#10014** (tier 2) two Inversion Behemoth switches at one Behemoth cancel | seed 13110400, rounds 5–7, seqs 217/218, 287/288, 383/384 | filed |
| **#10015** (tier 2) crack-back ignores commander damage short of lethal | seed 13110401, rounds 13–15, seqs 706, 760, 809: Ulalek swings for 2, Stella hits back for 4, commander damage 5 → 17 | filed |
| **#10016** (tier 2) counter play-around baits at 14 life facing 22 power | seed 13110203, round 9, seq 488 | filed |
| #6770 (open) a hold loses its mana to the turn plan | seed 13110100, round 5, seqs 214–216 | evidence added |

**Looked at, not filed:**
- **Seed 13110100, round 9 (seqs 433–440).** Infernal Grasp held while Purphoros triggers resolved with Torbran out. Grasp's own 2 life cancels Torbran's +2 on one trigger, so the hold cost nothing; it was cast at Torbran when the attack came.
- **Ojutai picks at H2 (seed 13110201 seqs 181 and 212, seed 13110202 seq 255).** Stroke of Midnight, Ugin's −3 and Path to Exile went at other creatures while Ojutai was tapped. Those are target prices in the pricing files bot311 holds this round.
- **Seed 13110302, round 8, seq 424.** Meteor Golem at Edgar Markov (recast with haste the same turn) over Avenger of Zendikar at 3 life. The Avenger line survives one more turn at best; marginal.
- **Edicts and death tokens (seed 13110301 seq 324).** Will of the Abzan took Elenda's Hierophant, which left 9 tokens; that cause is #8527.
- **H1 seed 13110101 seq 256/266.** Farewell's artifact-and-enchantment mode and an attack into Torbran's blocks. Each is a pricing-file call (`sweepValue`, the amplifier in combat), left for the lane that holds them.
- **Seed 13110300.** Mardu won on round 5 from 28 life: Bloodletter of Aclazotz doubles every point, and no block changed it.

## #10005: Bronzebeak Foragers and a ward

`WardPaysForHarm` (`ward_agrees.go`, #9414) prices a ward's confirm by the
pick's worth when the bot's own enters trigger answers the warded permanent,
but read only `enters_removes_creature` and `enters_destroys`. Bronzebeak
Foragers declares `enters_exiles_each_opponent` (#7986). With
`Config.WardPaysForEntersExile` (`ward_enters_exile.go`) its trigger is an
answer at any opposing nonland permanent. The last life is still refused.
Strength position `judged-e83877b3-421-s1`.

## #10007: a pick whose hexproof comes back at its untap

`HoldInstantRemoval` waits for the next opponent's turn, which starts with
the pick's controller's untap step. `Config.UntapHexproofReleasesHold`
(`hold_untap_hexproof.go`) releases the hold on the bot's own turn when a
pick is tapped, its controller takes the next turn, and a static row grants
it hexproof or shroud "as long as it's untapped" (Dragonlord Ojutai,
Paradise Druid). `KeepBestPick` (`held_pick.go`) then leaves the cast at
that pick: the card's held picks can still be answered later, and this one
can't. Without that, judged27's `judged-7ee8ed43-1859-s0` moved Path to
Exile from the tapped Ojutai to High Fae Trickster, a new miss; with it the
position passes. Strength position `judged-028c34d3-301-s0`.

## Measurements

| measurement | develop `9c5cdc3a5` | branch |
|---|---|---|
| strength suite | 2815 / 3003, 0 new (2815 / 3005 with this round's 2 positions) | **2817 / 3005, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | the same 24 games (winners, decks and turns) |
| head to head `heuristic` vs `heuristic-without:WardPaysForEntersExile`, H5's decks, seeds 13120000–031, both seatings | | 32 / 64, 50.0% (38.1–61.9%), 0 / 0 / 32 split |
| head to head `heuristic` vs `heuristic-without:UntapHexproofReleasesHold`, H2's decks, seeds 13120100–131, both seatings | | 33 / 64, 51.6% (39.6–63.4%), on 1 / off 0 / 31 split |
| replay of H5 (13110500–503) | veloci 2, endless 2 | veloci 3, endless 1: seed 13110503 flips; the ward is paid in rounds 7, 8 and 12 |
| replay of H2 (13110200–203) | azorius 4 | azorius 4: Gift goes at Ojutai in round 6 of seed 13110200, Path at Ojutai in round 5 of seed 13110202 (which lasts 10 rounds, not 8) |

**Games: 276 in all.** The 20 judged games, 64 head-to-head games for the
ward switch, 2 × 64 for the hold switch (run before and after the
`held_pick.go` guard; the table shows the second run, and the first was
the same 33 / 64), 2 × 8 replays and 2 × 24 strength games. All arena runs
used `--no-tally`.
