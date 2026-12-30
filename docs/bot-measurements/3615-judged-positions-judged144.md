# Judged positions, judged144 (#3615, S75)

judged144 played 20 all-heuristic **four-seat** Commander games (free for all) on
develop `27e34fd38` (roll-up 174). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally` with
`GOMAXPROCS=1`. The decks came from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face, the 2,411
art-series rows dropped and the 27 doubled `X // X` names cut. No earlier round
used seeds 1441xxxx, and judged139, judged141 and judged142 didn't seat any of
these four lineups.

There were 0 stalls, 0 rejected moves and 0 fallbacks. Every game ended with one
seat left (one seat lost to an empty library, 14410304), and every decision log
is complete.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (curated and a precon) | 14410100–104 | mardu-vampires 2, mono-green-stompy 1, dimir-ninjas 1, otc-quick-draw 1 | 7–15 |
| T2 (precons) | 14410200–204 | mkc-deep-clue-sea 2, dsc-jump-scare 2, m3c-eldrazi-incursion 1, blc-peace-offering 0 | 8–19 |
| T3 (mixed) | 14410300–304 | orzhov-aristocrats 3, group-hug 1, otc-desert-bloom 1, lcc-explorers-of-the-deep 0 | 10–18 |
| T4 (mixed) | 14410400–404 | wubrg-dragons 2, azorius-counters 2, m3c-creative-energy 1, mkc-revenant-recon 0 | 10–18 |

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 144 drew 3 windows per game from rounds 5–9. In each one the
deciding seat had a priced move above 0 other than passing or floating mana, or
it made a move other than a pass. Each window was judged against the board, the
hand and the candidates the heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 0 |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 0 |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 0 |

The windows covered held instants and flash creatures (Swords to Plowshares,
Path to Exile, Chaos Warp, Deadly Rollick, Reality Shift, Generous Gift, Go for
the Throat, Wan Shi Tong, Faerie Mastermind), a drain aimed at the seat closest
to dead, commander zone choices, Rhystic Study and Rashmi's free casts, an
explore order, a trigger order, Kynaios and Tiro's land, Satya's token count,
and land drops.

## The scans

- **Stalls and refused moves.** None.
- **Large one-turn deaths.** The eliminations where a seat lost 16 or more in
  one turn: seeds 14410101, 14410102, 14410103 (two), 14410200, 14410204,
  14410302, 14410304 and 14410401.
  - **Not a miss.** 14410401, round 7: wubrg-dragons went from 31 to −6 under
    four Razorfield Rippers. Its lands made no red, so Chaos Warp, Korvold and
    Tiamat in hand could not be cast.
  - **Not a miss.** 14410102, round 7: mardu-vampires' Damnation was countered,
    and Craterhoof Behemoth swung the next turn.
  - **Not a miss.** 14410304, round 10: orzhov-aristocrats blocked with six
    creatures against trampling attackers worth about 40. It could not survive
    any block.
  - **Not misses.** 14410101 and 14410200: three opponents swung at the same
    seat, and it had no blockers or answers in hand.
  - **Marginal.** 14410103, round 7, seq 1166: otc-quick-draw on 24 sent both
    untapped creatures at Kaito ("needed at home −0.16, −0.28"). Then
    mardu-vampires swung for exactly 22 (Edgar Markov's attack counters and
    Skullclamp) after Twilight Prophet's drain. The crack-back read about 21
    against 24, so the error was a few points. Not filed.
- **Passes at a priced move** in each eliminated seat's last two rounds, in its
  own main phase and in the turn that killed it. Most held an instant or a flash
  creature for an opponent's turn. That's where this round's miss is.
  - **#10200** (new, fixed, below): seed 14410202, round 9, seq 1713.
  - **Not a miss.** 14410400, round 14: wubrg-dragons on 1 life flashed in
    Shimmer Myr to block the Pest. Beledros Witherbloom flies, so it was dead
    either way.
- **Marginal (decking).** 14410304: otc-desert-bloom drew 9 with Rishkar's
  Expertise while group-hug had Folio of Fancies (each opponent mills cards
  equal to its hand size), and it lost to an empty library in round 18. Not
  filed.

## #10200: a creature land animated with the mana held for Selfless Squire

Seed 14410202 (`dsc-jump-scare, blc-peace-offering, m3c-eldrazi-incursion,
mkc-deep-clue-sea` in chair order), round 9, heuristic0's turn. heuristic3
(mkc-deep-clue-sea) is on **7 life**, with 4 untapped mana and **Selfless
Squire** in hand. Through its own turn it held that mana for the Squire (seq
1653 and 1669: "hold up: 4 mana for Selfless Squire (+7.52)").

heuristic0 swung six creatures at it. In the declare attackers step (seq 1713)
the bot activated **Hostile Desert** ({2}, exile a land card from your graveyard:
it becomes a 3/4) at +19.95, "animate the land to block lethal damage". That
left 2 mana, so the Squire could not be cast. It chumped with Hostile Desert,
Psychosis Crawler and its commander Morska, took 6 to 1 life, and was eliminated
the next round.

`Config.PriceLandAnimation`'s opponent-turn rule (`land_animate.go`, #8352)
prices the animation at `shieldLethalSave` when the damage through the bot's
blockers kills it and one more blocker does not. It never asked what else the
mana was held for. Selfless Squire is a held flash shield (#7116,
`commander_shield.go`): once blocks are known it is credited with the same
`shieldLethalSave`, and it prevents all of the damage.

The fix is `land_animate_shield.go`. In that window the animation is priced at
0 when its mana would leave too little for a held flash shield (`flashShield`:
flash and `ShieldsController`) that the bot can cast now. If the mana pays for
both, the price is unchanged. There's no new switch, because the `config_*` files
belong to another lane this round. The rule sits under the existing
`PriceLandAnimation` and `HoldCommanderShields`.

Tests, `land_animate_shield_test.go`:

- `TestALandIsNotAnimatedWithTheHeldShieldsMana`: on 7 life with a 1/1 at home
  and 10 power coming, with Mutavault and three lands (4 mana) and Selfless
  Squire in hand. Develop animates Mutavault (+20.00). The branch doesn't, and
  after blocks it casts the Squire. With no Squire in hand it still animates the
  land.
- `TestALandIsAnimatedWhenTheShieldStaysPaid`: with a land more, the bot answers
  the swing with the land or the Squire.

### Measurements

| measurement | develop `27e34fd38` | `judged144-1` |
|---|---|---|
| replay of seed 14410202 (T2 seeds 14410200–202) | the same game as the round's: heuristic3 animates Hostile Desert at seq 1713, falls to 1, and dsc-jump-scare wins in round 15 | the same up to seq 1713. There heuristic3 casts Selfless Squire, which prevents the whole swing and takes 14 +1/+1 counters. It blocks to trade, not to chump, stays on 7, and is eliminated in round 12. blc-peace-offering wins. Seeds 14410200 and 14410201 play the same on both builds |
| paired games, table A: this round's T2 lineup, seeds 14420000–015 | blc-peace-offering 10, dsc-jump-scare 4, mkc-deep-clue-sea 2 | **the same 16 games**: same winners, same decision counts |
| paired games, table B: `mkc-deep-clue-sea, mkc-blame-game, mkc-deadly-disguise, selesnya-tokens` (the three precons with Selfless Squire), seeds 14420100–115 | selesnya-tokens 7, mkc-blame-game 5, mkc-deadly-disguise 4, mkc-deep-clue-sea 0 | **the same 16 games**: same winners, same decision counts, 0 rejected and 0 stalls on both |
| strength suite (`boteval strength --no-games`) | 2852 / 3038, 0 new misses (186 known) | **2852 / 3038, 0 new misses**, the same rows |

The window is rare: it needs a held flash shield, a creature land, and a
lethal swing that the land alone would stop. So paired games can't show a
change in strength. The fix is kept because it removes a clearly wrong decision
that cost the seat 6 life and three creatures, and nothing measured got worse.

## Against judged139, judged141 and judged142

| | judged139 | judged141 | judged142 | judged144 |
|---|---|---|---|---|
| games | 20 four-seat, `02bf55c8a` | 20 four-seat, `fdafc6e3e` | 20 four-seat, `6a22a272c` | 20 four-seat, `27e34fd38` |
| random sample | 60 windows, 0 clear (0–6.0%), 1 marginal | 60 windows, 0 clear (0–6.0%) | 60 windows, 0 clear (0–6.0%), 1 marginal | **60 windows, 0 clear (0–6.0%)**, 0 marginal |
| targeted scans | 1 wrong window, 0.05 a game | 1 wrong window, 0.05 a game | 1 wrong window, 1 cause, 0.05 a game | **1 wrong window, 1 cause, 0.05 a game** (2 marginal) |

The four-seat miss rate is the same as in the last three four-seat rounds, on
new tables. Unlike judged142's, this miss isn't a missing card declaration. Two
seams each priced the same mana as the lethal save, and the weaker one acted
first.

Games in all: 20 judged, 2 × 3 replays, 2 × 16 paired on table A and 2 × 16 on
table B, for 90. Every run used `--no-tally`.
