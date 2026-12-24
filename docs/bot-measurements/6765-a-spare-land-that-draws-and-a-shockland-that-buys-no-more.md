# A spare land that draws, and a shockland that buys no more (#6765, S75)

Two judged land drops the bot missed, and what caused each:

- `judged-de3d513d-1016-s1` played a Plains over Silent Clearing with six
  lands out and no spell in hand. The land choice was the symptom: the bot
  never made a horizon land's "{1}, {T}, Sacrifice this land: Draw a card",
  priced at a card (1.20) less a whole land (1.00) in every window.
  `Config.CashSpareDrawLands` (`cash_draw_land.go`) charges a surplus land's keep
  value once the mana is spare, and plays such a land first.
- `judged-f2bf9f24-564-s2` played Overgrown Tomb over a Forest when either
  made the seventh mana for Omnath, Locus of Rage. The two tied and the Tomb's
  second colour won. `Config.PainlessLandBeforeShock` (`land_shock_life.go`)
  plays the land that costs no life, and `Config.LandTwoTurnsOneMana`
  (`land_two_turns.go`) stops the two-turn rule taking the Tomb back to cast
  Lord Windgrace a turn earlier at the price of two of this turn's mana.

`cash_draw_land_test.go`, `land_shock_life_test.go` and
`suite/issue6765_spare_test.go` hold each switch on and off, and the hands
that must keep the land.

Measured on develop `639a9ca084` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, both seatings of each deal, turn budget 60, Wilson 95% intervals.
"All three off" is
`heuristic-without:CashSpareDrawLands+LandTwoTurnsOneMana+PainlessLandBeforeShock`.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against all three off: orzhov-aristocrats and izzet-spellslinger (the decks with a horizon land) with jund-landfall and mono-white-weenie, with jund-landfall and simic-ramp, and with esper-control and mono-green-stompy | 6765200–6765207 each | 48 | 23 / 25, 47.9% (34.5–61.7); pairs 1 / 2 / 21 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 10 / 3 / 11 |
| the same on develop | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; 45 of the 48 games end the same way on the same turn |
| four `heuristic` seats, the first table | 6765300–6765311 | 12 | a horizon land's draw offered in 108 windows and made in 3, each in the last main phase with nothing else to cast |

Strength suite: 2163 of 2635, against 2161 on develop, no new miss. An
earlier version let any untapped land that bought a play go before a
shockland. It lost `judged-085b122c-46-s2`, whose Temple Garden is best
played tapped on turn 1 beside a Fog and a Spore Frog, so the rule asks for
more than one mana of plays.

The games can't be told from noise either way. The windows are rare and the
switches are kept for the decisions they fix, not for a measured gain.
