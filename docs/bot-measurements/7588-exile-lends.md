# An exile that lends abilities (#7588)

Hazel's Brewmaster exiles up to one card from a graveyard and gives every
Food its controller controls the exiled creature card's activated abilities.
Its trigger declared nothing, so the bot read the pick as recursion and
exiled its own Kopala, Warden of Waves, over an opponent's Walking Ballista
(judged-26a109ca-808-s0). The Brewmaster and five other cards now declare
`exiles` and `exile_lends`, and `Config.PriceExileLends` (on by default)
adds what the pick's activated abilities are worth on the permanents that
gain them. [bot.md](../bot.md) has the rule.

The declaration and the switch do separate work. With the switch off, the
declared `exiles` alone already prices the bot's own card as a cost and an
opponent's as graveyard hate; the switch then picks the Ballista among the
opponents' cards.

`boteval strength --baseline heuristic-without:PriceExileLends --seeds 16`
on the window's own table (m3c-eldrazi-incursion, lcc-ahoy-mateys,
blc-squirreled-away, dsc-endless-punishment), seeds 1000–1015, both
seatings, lockstep:

| Games | Switch on | Switch off | Share | Wilson 95% |
|---|---|---|---|---|
| 32 | 16 | 16 | 50.0% | 33.6–66.4% |

No game stalled. All 16 pairs split, so the switch decided no deal: these
games show no harm and cannot show a gain. Both sides read the new
declaration, so they do not measure it either. How often a Brewmaster
trigger came up was not counted.

The strength suite passes 2,135 of 2,549 positions with no new miss. No count
was taken before the change. The judged position itself is on no branch, so it is
not in the suite; `heuristic/exile_lends_test.go` holds its board by hand and
`aiseat/exile_lends_bot_test.go` plays it with the real cards. The frozen
positions that show a Brewmaster were not refreshed with the declaration.
