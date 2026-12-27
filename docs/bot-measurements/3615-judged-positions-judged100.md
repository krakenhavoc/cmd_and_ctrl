# Judged positions, judged100 (#3615, S75)

24 all-heuristic four-seat games on develop `46216f990` (roll-up 121). They
were judged on the bot's **openings**: every mulligan and London mulligan
bottom pick, the land and ramp sequence of each seat's first turns, and the
turn each commander was first cast. Table *t* (1–3) played 8 games at seeds
10000000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all --oracle-text`, turn budget 40,
`GOMAXPROCS=1`). No earlier round used 1000xxxx. Decks came from the
`work/s82-cards` dump, with its `reversible_card` printings flattened to
their front face, its art-series rows dropped and its doubled `X // X` names
cut. Ramp-heavy decks were picked on purpose. There were 0 stalls and 0
draws, and games ran 7 to 17 rounds, median 11.

| table | decks |
|---|---|
| T1 | simic-ramp, lcc-veloci-ramp-tor, otc-desert-bloom, mono-green-stompy |
| T2 | jund-landfall, m3c-tricky-terrain, blc-family-matters, wubrg-dragons |
| T3 | mono-blue-artifacts, dsc-death-toll, mkc-deep-clue-sea, gruul-counters |

## The scans

- **Mulligans.** I read all 122 opening decisions. There were 96 keeps:
  33 with three lands, 32 with two, 20 with four, 9 with five, and 2 out of
  mulligans. There were 22 mulligans: 13 one-land hands, 6 hands with no
  land that makes mana, and 3 two-land sevens with nothing castable by 2
  mana, all three on the free mulligan. No keep had fewer than two lands.
  Every two-land seven could cast a spell by its third land, which is the
  measured default of `KeepTwoLandsNeedRamp` (off). One six-card keep is
  arguable, and I filed nothing for it. In 10000102, seat 3
  (lcc-veloci-ramp-tor) kept Rootbound Crag and Spectator Seating beside
  Zacama, two four-drops, March of the Canonized and Redemption Choir, so
  the hand had no play before its fourth land. The next mulligan would
  have gone to five.
- **London mulligan bottoms.** The free mulligan leaves a keep nothing to
  bottom, so the only bottom picks were the 2 keeps that owed two cards,
  each with its order prompt. **Both picks were offered 12 of their 21
  answers**, the walk's first 12 in hand order. One of them is the miss
  below, **#8590**. In the other, 10000205 seat 3, every offered pair held
  Steelburr Champion, the hand's first card. The pair it chose, Steelburr
  Champion and Riot Control, kept two lands, Arcane Signet, Owlin
  Spiralmancer and Prismari Command, which is a fair keep.
- **Land drops.** I checked every drop in rounds 1–5 with a script. None was
  missed with a land in hand.
- **Ramp and first plays.** I read every main phase in rounds 1–4 that passed
  with a cast on offer (37). Each one held removal or a counter, was
  #8348's ramp-or-hold question (Assassin's Trophy held over Nature's Lore
  on turn 2 in 10000201, and over Deadly Dispute in 10000200), or had only
  an X spell for X=1 left. The rocks and land searches I read went out on
  curve: Arcane Signet before Nature's Lore on turn 2, Cultivate before
  Tatyova when Rampaging Baloths followed it, and Peregrine Drake untapping
  five lands for Baloths.
- **First commander casts.** 78 of 96 seats cast their commander in rounds
  1–7. 72 of them did it in the first round the cast was offered. The 6
  later casts were each a bigger play in the same mana: Hydroid Krasis for
  X=3, then Rampaging Baloths, before Tatyova (10000104); Cultivate before
  Tatyova (10000107); Wolfbriar Elemental, kicked twice, before Goreclaw
  (10000100); Shifting Ceratops before Pantlaza (10000104); Peregrine
  Drake into Baloths before Tatyova (10000102); and Courser of Kruphix,
  Dryad of the Ilysian Grove, then Avenger of Zendikar before Lord
  Windgrace (10000204). None is a clear miss.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-27635127-8-s2` | mulligan bottom | 10000101, T1, opening (lcc-veloci-ramp-tor) | #8590 (fixed) |

- **#8590:** after three mulligans (the first free) the seat owed two of
  Forest, Forest, Plains, Topography Tracker ({2}{G}), Ranging Raptors
  ({2}{G}), Ripjaw Raptor ({2}{G}{G}) and Hulking Raptor ({2}{G}{G}). It put
  both three-drops on the bottom, so the keep had no play until a fourth
  land came. There were two causes:
  - The move list held only pairs with the hand's first or second card. The
    keep a player picks, three lands, a three-drop and Hulking Raptor (which
    makes {G}{G} every turn), was offered only with Ranging Raptors.
  - `openingKeepValue` rated Ripjaw + Hulking (16.14) over Hulking + Ranging
    (15.98). A bottom pick that puts no land on the bottom takes no
    discount, and neither four-drop can be cast with three lands.

  `Config.OpeningBottomPlays` (`opening_bottom_plays.go`) takes 1.25 off a
  keep of lands and spells when its own lands cast none of its spells.
  `Config.EveryOpeningBottom` (`legal.Options.EveryOpeningBottom`,
  `legal/opening_bottom.go`) offers a bot every answer to the pick, up to
  C(7,3) = 35. A caller with no bot hook is offered what it was before.

## Measured

Branch `feat/bot-r11-judged100-1`, #8590. The head to head was two seats with
both switches on against two with both off
(`heuristic-without:OpeningBottomPlays+EveryOpeningBottom`). Each deal was
played in both seatings, with the round's settings and no decision log.

| measurement | result |
|---|---|
| `judged-27635127-8-s2` | passes: bottom Topography Tracker and Ripjaw Raptor. With `OpeningBottomPlays` off it bottoms both three-drops, as on develop (`TestOpeningBottomKeepsAPlay8590`) |
| `TestOpeningBottomKeepsAPlayForItsLands` (the hand, all 21 pairs) | on: three lands, a three-drop and a four-drop. Off: both three-drops |
| `TestEveryOpeningBottomOffersEveryPair` | on: all 21 pairs for two cards and all 35 triples for three. Off, or with no `OrderTargets`: the walk's 12 |
| `TestOpeningBottomKeepsTheTalismanOverASevenDrop` | its off check now turns `OpeningBottomPlays` off too. The new cost alone already keeps the Talisman |
| head to head, T1 (seeds 10010100–115) and T2 (10010200–215) | on 32 / 64, 50.0% (Wilson 38.1–61.9). Won both seatings: on 0, off 0. The same chairs won both seatings on all 32 deals, 31 of them on the same turn. The odd one is 10010104 (10 rounds, then 9). 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24 decided (58.3%, 38.8–75.5), Elo +58. Identical to develop `46216f990` game for game (24 of 24) |
| strength suite | 2742 / 2938 on develop, 2743 / 2939 with the fix. 0 new misses. The pin passes 903 on both, and fails the new position |

The games are noise, as expected. A bottom pick came up 2 times in 96 keeps,
both of two cards, and the no-play cost applies only to a keep with no
spell its own lands can cast. The fix removes a clearly wrong keep with no
regression. `go test` passes for `legal`, `aiseat/...`, `botarena`,
`cmd/boteval` and `docsguard`. `go vet` is clean, and golangci-lint reports
0 issues on `legal`, `aiseat`, `aiseat/heuristic` and `aiseat/suite`. Local
Go 1.27.5.

- **Left alone, as my prompt says:** #8228, #7924, #7915, #8348, #8088,
  #7961, #7699, #7912, #8237, #8251, #8178, #8170, #6536, #6537 and #7358,
  and any question-labelled or claimed issue.
