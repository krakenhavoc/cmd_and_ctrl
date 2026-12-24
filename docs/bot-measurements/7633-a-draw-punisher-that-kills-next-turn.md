# A draw punisher that kills next turn (#7633, S75)

`Config.PriceLethalDrawPunisher` (`draw_punisher_lethal.go`; off =
`heuristic-without:PriceLethalDrawPunisher`) prices an opposing permanent that
makes the bot lose life for each card it draws by how many turns of the
library clock kill the bot.

`judged-ec295ae8-2363-s3` (4 life, Scrawling Crawler across the table, removal
aimed at a Bird) **stays a known miss**. Its frozen view predates the
Crawler's `drawer_loses_life`, and one window has no draw history.
`TestPongifyTakesTheCrawlerThatKills7633` stamps the Crawler's row and shows
the policy an earlier turn with four more cards in the library. Four is the
judge's count, not recorded history. Stamped, removal at the Crawler goes from
0.66 with the switch off to 9.18 with it on, past the Bird's 5.28, and is
played first. At three cards a turn or fewer, short of the bot's 4 life, the Bird is
the pick with the switch on too.

The suite is unchanged: 2172 of 2637 with the switch on or off (the pin 787),
and no position's move differs. 29 positions have an opposing declared
punisher.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| against `heuristic-without:PriceLethalDrawPunisher` | dsc-endless-punishment, blc-peace-offering, mkc-deep-clue-sea, group-hug (each plays a punisher) | 1000–1011 | 24 | 13 / 11, 54.2% (35.1–72.1), Elo +29 | 1 / 0, 11 split |
| the same | the first two curated tables | 1000–1003 | 16 | 8 / 8 | 0 / 0, 8 split |
| the same | the third curated table | 1000–1003 | 8 | 4 / 4 | 0 / 0, 4 split |

The two curated rows are one run in two parts: the first stopped at the third
table because the card dump lacked some of its cards.

What the games can't show: no curated deck plays a declared draw punisher, so
those 24 games never reach the switch. On the punisher table one deal of 12
(seed 1001) ended differently between its seatings; the other 11 split with
the same last turn, so the switch rarely changes play. The result is noise,
not evidence of a gain. The change is kept for the wrong removal target it
fixes, with no regression in the suite.
