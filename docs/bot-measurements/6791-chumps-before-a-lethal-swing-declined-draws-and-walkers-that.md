# Chumps before a lethal swing, declined draws and walkers that land removal (#6791, #6764, #6715, S75)

Three owner decisions of 2026-12-22, each head to head against its own
arena variant with `boteval strength --no-suite --seeds 6`: two tables, both
seatings of each deal, lockstep, rotation, turn budget 60, no stalls. The
decks come from a local Scryfall dump. The tables were picked to hold the
cards each switch reads.

| switch (variant) | seeds | games | today's heuristic won | deals won both seatings |
|---|---|---:|---|---|
| `BlockDeadEitherWay` (`heuristic-lostkeepscards`) | 679100–679105 | 24 | 11, 45.8% (27.9–64.9) | 0 / 1, 11 split |
| `PriceDeclineDraws` (`heuristic-declinedrawsfree`) | 679100–679105 | 24 | 15, 62.5% (42.7–78.8) | 3 / 0, 9 split |
| `PriceLandingAbility` (`heuristic-walkerlandsflat`) | 671700–671705 | 24 | 12, 50.0% (31.4–68.6) | 0 / 0, 12 split |

- Tables for the first two: lcc-explorers-of-the-deep, lcc-ahoy-mateys,
  lcc-blood-rites, lcc-veloci-ramp-tor; and group-hug, dsc-jump-scare,
  blc-squirreled-away, selesnya-tokens.
- Tables for the third: atraxa-superfriends, selesnya-tokens,
  blc-family-matters, m3c-eldrazi-incursion; and dsc-jump-scare,
  dsc-endless-punishment, blc-squirreled-away, m3c-tricky-terrain.

24 games show only a large difference, and none of the three shows one. The
switches are kept for the decisions they correct, which their unit tests
and positions pin.
