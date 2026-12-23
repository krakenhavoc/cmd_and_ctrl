# Currency Converter converts the exiled card (#6764, S75)

judged22's `judged-edc8a9d9-2098-s0` (mkc-revenant-recon, seed 195809,
round 10): Currency Converter's "{T}: Put a card exiled with this
artifact into its owner's graveyard" was activated, then asked which of
Millikin, an Island and Drowned Catacomb to put away, and the bot chose
nothing, as it did 12 times of 12 in round 12. The prompt declared no
destination, so every answer had choose_cards' flat price and the
enumerator's first offer won. **The change** is in [bot.md](../bot.md): the
prompt declares `graveyard_for_token`, and `Config.PriceConvertPicks`
(`convert_pick.go`) prices each pick by its token, a land card's Treasure
or any other card's 2/2 Rogue. `TestCurrencyConverterMakesTheRogue`
fails with the switch off; the Converter's engine test checks the
declaration. The known-miss line is removed and the frozen view carries
the new `choose_destination`.

Measured on `feat/bot-r11-older3-1` (develop `6d270a474`, roll-up 31,
plus judged22-1 and the Oblivion Sower change), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-convertflat` | the four Currency Converter precons (mkc-revenant-recon, otc-most-wanted, mkc-deep-clue-sea, lcc-ahoy-mateys) | 260000–260023 | 48 | 25 / 22, 1 draw: 53.2% (39.2–66.7), Elo +22 | 2 / 0, 22 split |
| `boteval strength --seeds 4` against the pin, with it | curated | 262000–262003 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 1 / 1, 10 split |
| the same, without it | curated | 262000–262003 | 24 | 12 / 12, the same 24 games | 1 / 1, 10 split |
| strength suite | | | 1,514 positions | 1294 with it, 1293 without; the pin 538; no new miss | |

The head to head is noise: the Converter's third ability is one window in
a game, and the curated decks hold no Converter. The change is kept
because it removes a clearly wrong decision (an activation paid for and
then wasted) with no regression in games or the suite.

## Elenda's growth in a block (blocks3-2, #7141)

t13w07 (seed 142305, round 12, seat 1, jund-landfall): Evolution Sage
(3/2) blocked a Soldier token. The token's death put two +1/+1 counters on
the attacking Elenda, the Dusk Rose under Teysa Karlov. The Sage could
instead have killed Elenda while she was 1/1 and lived. Elenda's "another
creature dies" row declared nothing. It now declares a `death_payoff` with
`source_counters` 1, and `Config.BlockSourceGrowth` (`block_growth.go`,
off = `heuristic-nosourcegrowth`) charges the block for that growth. The
hand-built position is `blocks3-elenda-growth-s0`. With the switch off,
the Sage takes the Soldier.

The first idea was to price Elenda's dies row by the tokens it declares
(one 1/1 at power 1) and not by a flat card. Alone, that did not move
the block: a 1/1 Elenda's kill was still worth less than the token's.
With the growth read, it was not needed, so it was dropped.

The same settings as blocks3-1 apply. The dump has `s82-cards.json` merged
in.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-nosourcegrowth` | orzhov-aristocrats (the only arena deck with Elenda), mono-black-aristocrats, selesnya-tokens, dsc-death-toll; orzhov-aristocrats, mardu-vampires, lcc-blood-rites, gruul-counters | 173000–173015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with blocks3-1 and this | curated | 172000–172007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104 | 9 / 2, 13 split |
| strength suite | | | 1,452 positions | 1251 / 1452 (blocks3-1's 1250 / 1451 plus the new position); the pin 529; no new miss | |

All 48 games against the pin had the same winner as develop `6d270a474`,
46 of them on the same turn. The frozen views holding Elenda were captured
before her rows carried any purpose, under older labels, so they are left
as they are.
