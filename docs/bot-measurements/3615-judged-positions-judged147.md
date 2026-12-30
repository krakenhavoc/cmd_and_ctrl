# Judged positions, judged147 (#3615, S75)

40 all-heuristic **heads-up** games on develop `bdc73eec2` (roll-up 176):
24 Commander games (40 life) and 16 **Oathbreaker** games
(`--format oathbreaker --starting-life 20`). Every table ran
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--decision-log --decision-log-mode all --decision-log-max-mib -1
--no-tally`, with `--pressure` at the Commander tables, `GOMAXPROCS=1`,
and decks from the `work/s82-cards` dump (its 35 `reversible_card`
printings flattened to their front face, its 2,411 art-series rows dropped
and its 27 doubled `X // X` names cut). No earlier round used seeds
1471xxxx, and no Commander pairing repeats judged131's, 135's, 137's,
140's, 143's or 145's. The Oathbreaker pairings are new beside judged143's
(Liliana–Elspeth, Garruk–Tezzeret). There were 0 stalls, 0 rejected moves
and 0 fallbacks, and every game was decided.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| H1 | 14710100–105 | lcc-explorers-of-the-deep 5, otc-quick-draw 1 | 7–10 |
| H2 | 14710200–205 | m3c-graveyard-overdrive 3, dsc-endless-punishment 3 | 7–11 |
| H3 | 14710300–305 | mkc-revenant-recon 4, lcc-ahoy-mateys 2 | 8–17 |
| H4 | 14710400–405 | m3c-creative-energy 4, blc-family-matters 2 | 7–11 |
| O1 | 14710500–503 | Chandra (Bolt) 3, Liliana (Grasp) 1 | 7 |
| O2 | 14710600–603 | Elspeth (Swords) 3, Garruk (Overrun) 1 | 6–8 |
| O3 | 14710700–703 | Kenrith (partners) 4, Tezzeret (Counterspell) 0 | 6–10 |
| O4 | 14710800–803 | Garruk (Overrun) 3, Chandra (Bolt) 1 | 6–8 |

## The random sample: 80 decisions, 0 clear misses

A seeded sample (seed 147) drew 2 windows per game from rounds 4–12 where
the deciding seat had at least two distinct real moves (not passes or
mana). Each was judged against the board, the deciding seat's hand and
command zone, and the priced candidates. 40 of the 80 picked the top-priced
move; the other 40 (mostly instants held for an opponent's turn) were
read in full.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| Commander | 48 | 0 | 0–7.4% |
| Oathbreaker | 32 | 0 | 0–10.7% |
| **all** | **80** | **0** | **0–4.6%** |

judged145's sample was 0 of 72 (0–5.1%), judged143's 0 of 96 (0–3.8%)
and judged140's 1 of 80 (0.2–6.7%). All the intervals overlap. One
marginal window: seed 14710102 (H1), round 8, seq 416, heuristic1 on 5
life cast Smoldering Stagecoach (+1.90) over Abrade at Stonybrook Banneret
(+8.80). Abrade is an instant and stayed held for the opponent's turn.

## The scans

1. The losing seat's last three rounds: every window where the pick sat
   more than 3 below the window's top price, and passes with a real move
   priced above 2 (176 windows, nearly all instants held for an opponent's
   turn).
2. The losing seat's hand and command zone at its last window, beside the
   best cast it was offered in its last two rounds, for removal that never
   went.

| issue | position | outcome |
|---|---|---|
| **#10217** (new, tier 2): two burn spells that kill a creature together are each priced as chip damage | Seed 14710803 (O4), round 5, seq 178. heuristic1 (Chandra) on 16 life, 4 untapped lands, Wild Slash (2) and Incinerate (3) in hand and the signature Lightning Bolt (3) in the command zone, across from a fresh Kalonian Hydra 4/4 (trample, doubles its counters when it attacks). It cast Hellrider (+4.00) over Bolt at the Hydra (+1.30) and Wild Slash at it (−1.20). The Hydra attacked as an 8/8 and next round as a 16/16, and the seat died from 11 with both burn spells in hand | **fixed** (`feat/bot-r11-judged147-1`) |

That's 1 wrong window in 40 games, **0.03 a game**: 0 in 24 Commander
games and 1 in 16 Oathbreaker games. judged145 had 0.15 (20 games, with a
new activation scan), judged143 0.08 and judged140 0.10. With 40 games
that is level with them.

**Looked at, not filed:**
- **Seed 14710402 (H4), rounds 7–8.** On 1 life, blc-family-matters held
  Resculpt and Riot Control (+9.38) over Calamity of Cinders (+7.84). Riot
  Control stopped the next lethal swing, and Calamity wiped the board the
  turn after. Not a miss.
- **Seed 14710600 (O2), round 8.** Garruk on 4 sacrificed Thrashing
  Brontodon to destroy Glorious Anthem and attacked Elspeth. Archangel of
  Thune with Elspeth's +3/+3 and flying was lethal next turn whatever it
  did. Not a miss.
- **Seed 14710802 (O4), round 7.** Garruk Wildspeaker in the command zone
  ({6}{G}{G} after two casts) wasn't offered. Six Forests and Arbor Elf
  make 7, and the Forest that would have made 8 came from Beast
  Whisperer's draw after Sakura-Tribe Elder. Not a miss.
- **Seeds 14710501 and 14710502 (O1).** Go for the Throat was held across
  a round in both. In 501 the threat was Chandra, a planeswalker it can't
  target. In 502 it waited while Witty Roastmaster's pings took the seat
  from 16 to 11, then went at the Roastmaster in the next declare-attackers
  step. Marginal.
- **Seed 14710101 (H1), round 6.** Smirking Spelljacker was held for an
  opponent's spell while the merfolk swing took the seat from 26 to 5.
  Nothing else in hand would have changed that. Marginal.

## The fix

`burn_pair_kill.go`, called in `holdUp` (`holdup.go`) under the existing
`ReleaseMarkedKills` (#6771). In a duel, in the bot's own main phase with
an empty stack, the rule looks for two casts of different cards, each with
one pick at the same opposing creature and a declared fixed damage there,
where neither kills the creature alone and both do together (marked
damage counts, and protection or indestructible means no kill). The mana
available must pay both, one after the other. The kill's price
(`damageCardValue` with both amounts), less the best the second spell
could do elsewhere, must beat the line the decision starts by more than
the bar. When all that holds, the spell with the larger damage is cast
first. Its damage is then marked, so the second spell's pick is priced as
a kill, and `ReleaseMarkedKills` casts it at once.

**Duel only.** A first version also fired at a table of four, and the
suite caught it. `judged-ab63eb92-611-s1` (four seats, 34 life, round 4)
holds Lightning Bolt and Chain Lightning over a 5/6 Voracious Hydra to
cast Arcane Signet, and that version spent both on the Hydra. At a
multiplayer table, two cards for one creature are two cards fewer against
the other opponents.

The fix adds no Config field (`config_*` is the pricing lane's). For the
head to head, a local measurement-only field (`ZZBurnPair`, never
committed) gated the rule and was seated as
`heuristic-without:ZZBurnPair`.

## Measurements

The judged games ran on develop `bdc73eec2`. The fix was built and
measured on develop `be6df27ea` (roll-up 177).

**The suite** (`TestStrengthSuite`, 3047 positions with this round's one):

| | develop `be6df27ea` | `judged147-1` |
|---|---|---|
| all | 2859 / 3047, **1 new miss** (this round's position) | **2860 / 3047, 0 new misses** |
| judged | 2432 / 2620 | 2433 / 2620 |

The position's window has Chandra's +1 on offer. The branch takes it first
("before the cast" of the two-spell kill, and it costs no mana), so the
position accepts it beside the three burn casts. `TestBurnPairPosition10217`
takes Chandra's abilities out of the window and checks that the burn
itself goes, and that Hellrider goes with `ReleaseMarkedKills` off.

**Head to head**: the change against the measurement-only switch off. Each
deal was played in both seatings on the same seeds, lockstep,
`--oracle-text`, turn budget 40.

| table | seeds | games | with the change | share (Wilson 95%) |
|---|---|---|---|---|
| A: Chandra / Garruk (Oathbreaker) | 14720100–115 | 32 | 15 | 46.9% (30.9–63.6%) |
| B: Chandra / Liliana (Oathbreaker) | 14720200–215 | 32 | 17 | 53.1% (36.4–69.1%) |
| C: Chandra / Elspeth (Oathbreaker) | 14720300–315 | 32 | 16 | 50.0% (33.6–66.4%) |
| D: Kenrith / Tezzeret (Oathbreaker) | 14720400–415 | 32 | 17 | 53.1% (36.4–69.1%) |
| E: otc-quick-draw / lcc-explorers-of-the-deep | 14720500–515 | 32 | 16 | 50.0% (33.6–66.4%) |
| **all** | | **160** | **81** | **50.6% (43.0–58.3%)** |

The same policy won both seatings of a deal 3 times (with the change 2,
without 1), and 77 deals split, with 0 stalls. That's noise, as expected
of a rule that fires rarely. Replaying O4 on the branch with decision logs,
it fired in one of the 4 games, at the judged window. In 14710803 Chandra's
+1 went first, then Incinerate at the Hydra, then Bolt finished it.
The game went 11 rounds instead of 6 and left Garruk's deck on 4 life,
though Garruk still won.

**Strength against the pin** (`boteval strength --tables curated --seeds 4`,
24 games, the same deals):

| | develop `be6df27ea` | `judged147-1` |
|---|---|---|
| wins | 16 / 24, 66.7% (46.7–82.0%), Elo +120 (−23 to +264) | 16 / 24, 66.7% (46.7–82.0%), Elo +120 (−23 to +264) |

The 24 games are the same on both builds, with the same winners and turn
counts (pairs: current 4, pin 0, split 8). The curated tables seat four,
and the rule fires only once a game is down to two players.

**Tests**: `TestTwoBurnSpellsKillWhatNeitherKillsAlone`,
`TestTheSecondBurnSpellFinishesTheKill` (fixed boards) and
`TestBurnPairPosition10217` (the position) pass with `-count=20`.
