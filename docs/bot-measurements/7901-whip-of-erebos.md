# Whip of Erebos is cast, and whips for the turn (#7901, S75)

**The cause.** Whip of Erebos's activated row ("{2}{B}{B}, {T}: Return target
creature card from your graveyard to the battlefield. It gains haste. Exile it
at the beginning of the next end step…") declared no purpose, and the cast of a
permanent reads none of its activated rows. So the heuristic priced Whip as a
four-mana enchantment that does nothing: bot66 saw +1.70 on all 13 offers and no
cast (#7899's games, seeds 6600407 and 6600102), with Noxious Gearhulk and
Stitcher's Supplier in the graveyard. #7566's `rowsReanimate` didn't count a
Whip on the battlefield either.

**The change.**

- The row declares `effects.ReanimatesForTurn(0)`: `TargetPurpose.Reanimates`
  with the new additive `ReanimatesForTurn` (`reanimates_for_turn` on the wire),
  refused without `Reanimates`. `rowsReanimate`, `hand_from_graveyard`'s
  `returned_by` (#7242) and every other reader of `reanimates` now see Whip.
- A static row's keyword grants ride the wire on the card wherever it is
  (`AbilityRow.GrantsKeywords`, `ability_rows[i].grants_keywords`, a pointer so
  `AbilityRowView` stays comparable). Before, only `keyword_grants` on a
  battlefield permanent said it.
- `Config.PriceReanimatingEngines` (`reanimate_engine.go`):
  - the activation's pick is priced as unearth is (`graveyard_return.go`): the
    attack its haste makes this turn, its enters effect and enters removal, and
    with `ReturnsPayEnters` the bot's creature-enter payoffs, in place of
    `returnedCardValue`'s permanent;
  - the cast of a permanent with a declared reanimating activated row adds half
    (`reanimateEngineShare`) of the best creature card in the bot's graveyard,
    nothing when there is none;
  - and each static keyword grant adds the keyword's table value
    (`keywordTable`, times the `Keyword` weight) for each of the bot's creatures
    without it: Whip's team lifelink.

`BaselineConfig()` turns it off; `heuristic-without:PriceReanimatingEngines`
seats today's heuristic without it. `heuristic/reanimate_engine_test.go`: Whip
is cast over a vanilla 3/3 with Noxious Gearhulk in the graveyard (the 3/3 with
the switch off), its cast counts the graveyard and the lifelink, and after
combat a vanilla Craw Wurm is not whipped (it is with the switch off) while
before combat it is.

## Measured

All games on develop `5bcac2861` and the branch on it, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, cards from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened. Head to head: two
chairs with the switch, two without, both seatings, 16 deals per table.

| table (decks by chair) | seeds | switch on won | share | Wilson 95% | deal pairs (on both / off both / split) |
|---|---|---:|---:|---|---|
| mono-black-aristocrats, golgari-reanimator, m3c-graveyard-overdrive, dsc-death-toll (bot66's) | 7901100–115 | 16 / 32 | 50.0% | 33.6–66.4 | 0 / 0 / 16 |
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 7901200–215 | 16 / 32 | 50.0% | 33.6–66.4 | 0 / 0 / 16 |
| golgari-reanimator, jund-landfall, atraxa-superfriends, dimir-ninjas | 7901300–315 | 16 / 32 | 50.0% | 33.6–66.4 | 2 / 2 / 12 |
| **all** | | **48 / 96** | **50.0%** | **40.2–59.8** | **2 / 2 / 44** |

0 stalls. Whip, from the arena's card counts (golgari-reanimator only):

| policy | games Whip was offered | cast offers | cast in | whip offers | whips taken |
|---|---:|---:|---:|---:|---:|
| switch on | 13 | 70 | 11 games | 21 | 4 |
| switch off | 12 | 104 | 8 games | 12 | 6 |

With the switch Whip is cast in more of the games it is drawn in, after fewer
offers, and its return is used less often for a body that does nothing. A
decision-logged replay of the second table (seat A, seeds 7901200–210) shows the
price: on seed 7901210's turn 13, with Massacre Wurm, Wurmcoil Engine and three
more creature cards in the graveyard, the Whip cast was +6.43 beside Zombify on
Massacre Wurm (+12.17), and the plan cast both; with no creature card in its
owner's graveyard and no creature out (seed 7901204, turn 9) it stayed +1.70.

`boteval strength --seeds 4 --parallel 1` (curated) against the pin: develop and
the branch are identical, 15 / 24 decided (62.5%, 42.7–78.8), Elo +89, pairs
7 / 5, 0 stalls. The suite is 2400 / 2751 on both (pin 821), with the same
misses and 0 new ones.

**Kept** because it removes a clearly wrong price (Whip never cast with a
reanimation target in the graveyard, and its return priced as a permanent that
is exiled that night), shown by the unit tests and the card counts, with no
change in the head to head or the suite. One deck plays Whip, so 96 games are
far too few to see a win-rate change.
