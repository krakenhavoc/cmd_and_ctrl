# A mill that decks an opponent, and a sweep that hits each opponent (#7655, S75)

Two judged windows turned on an effect the bot could not read. Both cards
declare it now ([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md),
amendment of 2026-12-24).

- `judged-51f47ea7-3285-s1`: Folio of Fancies' "each opponent mills cards
  equal to the number of cards in their hand", in the bot's own upkeep, with
  an opponent on 21 cards in hand and 18 in library. The row was priced flat
  and held for the main phase. `Config.PriceDeckingMills` adds `LethalBonus`
  for an opponent whose whole library a mill takes, and nothing for any
  other mill; `Config.DeckingMillBeforeMain` lets that activation go before
  the main phase.
- `judged-207ddd13-1306-s2`: Chandra's Ignition with an 8/8 flier, against
  an opponent on 14. `Config.PriceSweepOpponentDamage` prices the damage to
  each opponent as declared damage, counts it in the kill search, and lets
  the spared creature attack afterwards. The bot now casts the Ignition. It
  cast Blood Pact at the same opponent before, a kill with less to spare.

No weight was added or changed.

**Both frozen positions stay known misses.** Their views predate the
declarations. With each stamped in memory, as the server sends it now, the
bot makes the judged play, and doesn't with the switch off
(`TestFolioPosition7655WithTheMillStamped`,
`TestChandrasIgnitionPosition7655WithTheSweepStamped`).

| measurement | before | after |
|---|---|---|
| strength suite, positions as captured | 2392 of 2751, 359 known misses | the same, and the same choice in every miss |

## Head to head

Measured together with #7654's switches: 192 games, 95 / 97, 49.5%
(42.5–56.5), no difference detectable. The table and its limits are in
[7654-three-declarations.md](7654-three-declarations.md#head-to-head). Only
dsc-endless-punishment holds Chandra's Ignition, and no deck holds a card with
a decking mill.

## Nevinyrral's Disk (`judged-2c44be2b-1374-s0`), not changed

The window was reproduced by replaying seed 7990203's table on
`f3af525c1`, and the price matches the report, +1.84. The bot loses 40.1
points of permanents, seat 1 loses 34.8 and seat 2 loses 17.9. `ScoreEval`
subtracts the opponents' mean and half of the strongest one, so the
opponents' losses count 26.4 for the mean and 16.7 for the strongest: 43.0
against 40.1. The card is declared `partial`, which halves every loss.
Without the halving the price is +2.96, so that is not the cause.

Nothing is misread: this is how `ScoreEval` weighs a table, and a sweep that
takes as much from the leader's strongest rival as from the leader comes out
ahead. It has no term for being the player who is winning. Changing that
moves every sweep, so it needs its own design and measurement.
