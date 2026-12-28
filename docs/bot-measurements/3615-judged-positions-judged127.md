# Judged positions, judged127 (#3615, S75)

16 all-heuristic four-seat Commander games on develop `3bcdf3764` (roll-up
146), judged on **creature and go-wide tables**: the four Bloomburrow
precons, and a tokens, voltron, outlaws and pirates table. Every table ran
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text --pressure
--decision-log --decision-log-mode all`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1271xxxx or 1272xxxx. There were 0
stalls and 0 draws.

| table | seeds | decks (wins) |
|---|---|---|
| T1 | 12710100–107 | blc-animated-army 0, blc-family-matters 2, blc-peace-offering 3, blc-squirreled-away 3 |
| T2 | 12710200–207 | selesnya-tokens 4, boros-voltron 4, otc-most-wanted 0, lcc-ahoy-mateys 0 |

## The suite on develop

`boteval strength --no-games` on develop `3bcdf3764`: **2804 / 2994, 0 new
misses** (190 known). judged126's last numbers, on develop `e67487443`, were
2804 / 2993 with 0 new misses. One position was added between the two and it
is a known miss, so the suite has not regressed.

## The scans

- **Cleanup discards.** I read all 15 discards to hand size. At seed
  12710102 on turn 2, the `blc-squirreled-away` seat had one Swamp out and one
  in hand. It discarded Mind Stone, its bridge to four mana, and kept Mycoloth
  and Grothama, both three mana away: **#9952** (filed and fixed,
  `feat/bot-r11-judged127-1`). At its turn-10 cleanup the same seat was stuck
  on three lands and discarded Wolfwillow Haven. That Aura's mana isn't on
  the wire, so no discard rule can see it as ramp. It is noted on #9952 and
  not fixed.
- **Removal released in combat.** At seed 12710200, turn 7, the
  `boros-voltron` seat was at 48 life with two blockers home. It spent Swords
  to Plowshares on a 3/3 Master of the Pearl Trident attacking it. That pick
  was priced +3.74. Aetherborn Marauder (+6.91) and Drana (+6.85) were held.
  The chip-attack bar is `PassThreshold`, and the hit was priced 0.36:
  **#9955** (filed, not claimed). The same window's Amphin Mutineer reads its
  enters trigger as a hit trigger, which is #9030, already filed.
- **Chump blocks.** I read all 40 "chump to survive" blocks. The one at the
  highest life was a Rapid Augmenter in front of a 32/32 trampling Kalonian
  Hydra at 37. The attack killed the bot whatever it blocked. Nothing to
  file.
- **Token copies.** Hazel of the Rootbloom's end-step copy took a Squirrel
  whenever one was out, then an Ape over a Rat and a Wolf over Food or
  Treasure. The prices don't model the second Squirrel copy, but no pick
  went wrong.
- **Lethal lines and all-in attacks.** There were 217 "all-in for the kill"
  declarations and 9 lethal lines (Lightning Greaves onto a fresh Elvish
  Mystic, Boros Charm for exactly 4, Akroma's Will). Every line I followed
  killed its target that turn.
- **Wipes.** I checked all 11 wipes. Oversimplify at seed 12710102 (+0.10,
  leftover mana) turned the caster's 19 power into a 19/19 Fractal and the
  board leader's 33 into a 33/33. It is marginal, and the caster won the game. Nothing to file.

## #9952: the fix and its measurement

`Config.DiscardRockReach` (`heuristic/discard_rock_reach.go`). A rock that
`wantedRockKeep` already wants (#8224) now keeps at least half of what its
mana adds to the other nonland cards in hand. That credit is read the way
`landKeepValue` reads a land: each card's keep with the rock's mana added to
the sources, less its keep without. The flat floor stays as the minimum. The
judged position is in the suite as `judged-d4d55dc5-182-s1`, and passes.

| measurement | develop `3bcdf3764` | branch |
|---|---|---|
| the judged position `judged-d4d55dc5-182-s1` | Mind Stone (miss) | Mycoloth (pass) |
| strength suite | 2804 / 2995, 1 new miss (this position) | **2805 / 2995, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5%), Elo +58 | 14 / 24, 58.3% (38.8–75.5%), Elo +58 |

**Head to head:** `heuristic` ×2 against `heuristic-without:DiscardRockReach`
×2. Every deal was played in both seatings (chairs on/off/on/off, then
off/on/off/on), seeds 12720000–011, 12720100–111, 12720200–211 and
12720300–311. The tables were T1's four Bloomburrow decks and the three
curated tables. Settings: lockstep, `--block-grace 0`, turn budget 40,
`--oracle-text`.

| | games | on wins | share | Wilson 95% | same side won both seatings |
|---|---|---|---|---|---|
| switch on vs off | 96 | 48 | 50.0% | 40.2–59.8% | on 0, off 0 (48 split) |

Every deal was won by the same chair whichever policy sat in it, so the switch
decided no game here. **Replayed windows:** I re-decided all 23 discard
windows in the 16 judged games with the switch on and off. One changed, the
judged one: Mycoloth instead of Mind Stone. The switch only fires when a wanted
rock is in a hand short of mana at a discard. It removes a clearly wrong
discard, and there is no regression in games or in the suite.
