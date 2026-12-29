# Judged positions, judged143 (#3615, S75)

24 all-heuristic **heads-up** games on develop `6a22a272c` (roll-up 170): 16
Commander games (40 life) and 8 Oathbreaker games (`--format oathbreaker
--starting-life 20`). judged140 was the last heads-up round. Every table ran
`--seats heuristic,heuristic --rotate --lockstep --block-grace 0 --turn-budget
40 --oracle-text --decision-log --decision-log-mode all --decision-log-max-mib
-1 --no-tally`, with `--pressure` at the Commander tables, `GOMAXPROCS=1`, and
decks from the `work/s82-cards` dump. No earlier round used seeds 1431xxxx,
and no Commander pairing repeats judged131's, judged135's, judged137's or
judged140's. There were 0 stalls, 0 rejected moves and 0 fallbacks, nothing
was dropped from the decision logs, and every game was decided.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| H1 | 14310100–103 | mkc-blame-game 2, blc-squirreled-away 2 | 8–10 |
| H2 | 14310200–203 | otc-grand-larceny 2, dimir-ninjas 2 | 12–18 |
| H3 | 14310300–303 | m3c-tricky-terrain 2, lcc-blood-rites 2 | 12–19 |
| H4 | 14310400–403 | selesnya-tokens 2, dsc-death-toll 2 | 8–15 |
| O1 | 14310500–503 | oathbreaker-liliana-grasp 2, oathbreaker-elspeth-swords 2 | 7–9 |
| O2 | 14310600–603 | oathbreaker-garruk-overrun 4, oathbreaker-tezzeret-counterspell 0 | 6–9 |

## The suite

`boteval strength --no-games`, with this round's two positions in: develop
`6a22a272c` is **2841 / 3030 with 2 new misses** (the two positions; 187
known). The branch is **2843 / 3030, 0 new misses**.

## The random sample: 96 decisions, 0 clear misses

A seeded sample (seed 143) drew 4 windows per game from rounds 4–12 where the
deciding seat had at least two distinct real moves (not passes or mana). Each
window was judged against the board, the deciding seat's hand and the priced
candidates.

| table | windows | clear misses | marginal |
|---|---|---|---|
| H1 | 16 | 0 | 0 |
| H2 | 16 | 0 | 0 |
| H3 | 16 | 0 | 0 |
| H4 | 16 | 0 | 0 |
| O1 | 16 | 0 | 1 (14310502 seq 300: Glorious Anthem, then Usher of the Fallen, over Swords to Plowshares at Plaguecrafter, +4.18, and Fateful Absence at the opponent's Oathbreaker Liliana, +2.40; the seat lost in round 9) |
| O2 | 16 | 0 | 0 |
| **all** | **96** | **0 (Wilson 0–3.8%)** | 1 |

The heads-up Commander part alone is 0 of 64 (0–5.7%). judged140's heads-up
sample was 1 of 80 (0.2–6.7%) and judged137's 0 of 80 (0–4.6%). judged139 and
judged141 (four-seat) were 0 of 60 each (0–6.0%). All the intervals overlap.

## The scans

Targeted scans over every game: the losing seat's last three rounds (every
window where the pick sat more than 3 below the window's top price, and passes
with a priced move above 2), removal held across a turn, and the
Oathbreaker games' signature-spell holds.

| issue | position | outcome |
|---|---|---|
| **#10171** (new) a goad Aura heads-up priced as removal of its host | seed 14310101, round 6, seq 245: heuristic1 (mkc-blame-game, 35 life) cast Martial Impetus (+1/+1, goaded) on the only opponent's 10/8 Grothama, All-Devouring at +17.78, over Unexplained Absence exiling it (+13.60), and tapped out with Puppet Master. Grothama hit it for 11 the next turn; the seat lost in round 10 | **fixed**, `Config.HeadsUpGoadAuraIsGift` (`feat/bot-r11-judged143-1`) |
| **#10179** (new) Oathbreaker: tapped out under the opponent's signature lethal line | seed 14310600, round 9, seq 437: heuristic0 (Tezzeret, 11 life, its Counterspell locked) cast Hangarback Walker for X=3 (+4.06) with every source, holding Swan Song ({U}). Garruk's Overrun sat in the command zone with Garruk on the battlefield; next turn it was the lethal line (23 to spare) and the bot had no mana to answer it. In seed 14310603 the same deck held Swan Song and countered Overrun (+41.72) | **filed**, not fixed |

That's 2 wrong windows from 2 causes in 24 games, **0.08 a game**: 0.06 at
the 16 Commander games and 0.13 at the 8 Oathbreaker ones. judged140 was 0.10
(heads-up, 20 games), and judged139 and judged141 were 0.05 each (four-seat,
20 games).

**Looked at, not filed:**
- **Seed 14310403, round 8.** selesnya-tokens, on four lands at 9 life against
  Moldgraf Monstrosity, Carrion Grub and Demolisher Spawn, cast Nature's Claim
  at Rendmaw (blocking its Bird) rather than at Demolisher Spawn (+11.90). Its
  board couldn't survive the next swing either way. Not a miss.
- **Seed 14310501, rounds 3–4.** Go for the Throat held at Adeline across the
  bot's own turn, cast at Adeline as she attacked. Not a miss.
- **Seed 14310202, rounds 13–15.** dimir-ninjas, on 6 life and less, held
  Infernal Grasp at Gonti (+3.37 to +5.38) and cast it at Gonti in round 15.
  The opponent's board killed the seat in round 16 either way. Not a miss.
- **Seed 14310402, rounds 10–13.** selesnya-tokens held Secure the Wastes
  (X=5–6, +4.02 to +5.06) and never cast it. Each round its own main phase
  spent the mana on a bigger play: Flowering of the White Tree (+13.20),
  Trostani, Elspeth, Sun's Champion, Avenger of Zendikar. Not a miss.
- **Oathbreaker.** In 8 games the signature spells went at the board's best
  creature or answer: Swords to Plowshares at Plaguecrafter and Mirkwood Bats,
  Infernal Grasp at Lyra, Counterspell at Naturalize, and Overrun as the kill
  line. O2's Tezzeret lost all four games to Garruk. Apart from 14310600
  (#10179), I looked at each game's Overrun turn. In 14310601 and 14310602 the
  bot's only legal move with Overrun on the stack was to pass: it had no
  castable answer. In 14310603 it countered Overrun three times (Swan Song in
  round 6, then its signature Counterspell in rounds 7 and 8), and Garruk's
  board killed it in round 8 anyway.

## The fix

The Impetus cycle (Martial, Coercive, Shiny, Psychic, Predatory, Ghoulish,
Parasitic, Incriminating Impetus, Acquired Mutation) declares no
`Purpose.Aura`, so at an opponent's creature moves.go priced the Aura through
`targetsValue`, as removal of it. At four seats that is still a fair play: the
goaded creature attacks somebody else. Heads-up the creature attacks the bot.

`Config.HeadsUpGoadAuraIsGift` (`goad_aura_heads_up.go`, read in
`helpful_cast_pick.go`'s `helpfulCastDelta`): heads-up, a goad-and-pump Aura
that declares no purpose, at the only opponent's creature, is priced by its
goad. When none of the bot's creatures holds the attack (bot132's
`holdsAttack`) it is a gift, priced as judged52's pumps at another player's
creature are. When one does, the pick is worth what the goad stops
(`goadPickValue`, the price a goad row's pick gets). Four seats and team
tables are unchanged.

A first version priced only the unheld case. On its replay of seed 14310101
the Aura moved to Jolrael, a 1/2 that Nelly Borca holds, still at Jolrael's
removal price (a +9.40 plan with Puppet Master), and the bot tapped out again
under Grothama; the seat still lost in round 10. That window is the second
position, `judged-f8fcccb3-246-s1`.

## Measurements

The games and the suite ran on develop `6a22a272c`. The branch was then
rebased onto develop `8f5809f9a` (roll-up 171), where the full `go test ./...`
passed with it on top (101 packages ok).

| measurement | develop `6a22a272c` | `judged143-1` |
|---|---|---|
| strength suite | 2841 / 3030 (2 new misses: the branch's positions) | **2843 / 3030, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against the pin | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | **the same 24 games** (winners, seatings and turns) |
| head to head: `heuristic` vs `heuristic-without:HeadsUpGoadAuraIsGift`, heads-up, mkc-blame-game against mkc-blame-game, blc-squirreled-away, selesnya-tokens and otc-most-wanted (seeds 14320000–015, 100–115, 200–215, 300–315), every deal in both seatings, `--lockstep --block-grace 0 --turn-budget 40 --oracle-text` | | **65 / 128, 50.8% (42.2–59.3%)**: on 2, off 1, 61 split; 0 stalls |
| replay of seed 14310101 | mkc-blame-game loses in round 10 | Unexplained Absence exiles Grothama as it attacks in round 7; mkc-blame-game **wins** in round 9 |

The first version's head to head on the same deals was 66 / 128 (51.6%,
43.0–60.0%): on 2, off 0, 62 split. Its pin run was the same 16 / 24.

**Games: 356 in all.** That's the 24 judged games, 2 × 128 head-to-head
games (the kept version and the first), 4 replay games (seeds 14310100–101
on each version), and 3 × 24 strength games against the pin (develop and
both versions). The arena runs used `--no-tally`, and the strength
runs' tally rows are not committed.
