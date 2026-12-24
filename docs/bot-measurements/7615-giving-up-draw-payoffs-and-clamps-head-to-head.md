# The second round of #7615, #7617 and #7619, head to head (S75)

The eight switches of the follow-up: `ShortPaysPipsOnce`, `DiscardKeepsLastLand`
and `DeathsReadReturns` (#7615), `GiftDrawPayoffs`, `UnsupportedCasts` and
`PriceUpkeepEdicts` (#7617), and `ClampHostByGain` as reworked with
`ClampDropsSpentRows` (#7619). See [bot.md](../bot.md); the first round is
[on its own page](7615-five-judged-groups-in-games.md).

`boteval arena`, four seats, two with every switch on and two with all eight
off, lockstep, seat rotation on, turn budget 40, `work/s82-cards` dump,
2026-12-24 UTC. The build is the branch before develop's #7907 was merged in;
nothing was replayed after.

**A contestant keeps its deck.** `-rotate` moves the seats and not the decks, so
one run compares two decks as much as two policies. Each deal was therefore
played twice, with the decks swapped between the sides, and only the sum counts.

| table | seeds from | on, first decks | on, swapped | on, total | games |
|---|---:|---:|---:|---:|---:|
| `lcc-blood-rites`, `mkc-deep-clue-sea`, `dsc-endless-punishment`, `m3c-creative-energy` | 9410000 | 41 | 8 | 49 | 96 |
| `blc-animated-army`, `mono-white-weenie`, `dsc-endless-punishment`, `lcc-veloci-ramp-tor` | 9420000 | 17 | 32 | 49 | 96 |
| `blc-family-matters`, `lcc-blood-rites`, `m3c-graveyard-overdrive`, `otc-most-wanted` | 9430000 | 22 | 24 | 46 | 96 |
| all | | 80 | 64 | **144** | **288** |

No game stalled. The switches won 144 of 288, 50.0% (95% CI 48.1–51.9, on the
144 pairs). In 136 pairs the decks decided it and each side won once; of the
other eight, each side won four.

**What this shows.** No regression, and no gain: these decisions rarely settle a
game. The switches were measured together, so a small cost of one could hide
behind another. An earlier 48-game run, 24 wins each, was played without the
swap and shows nothing.
