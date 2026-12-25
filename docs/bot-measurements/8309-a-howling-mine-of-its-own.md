# A Howling Mine of its own (#8309, bot135)

`Config.PriceSharedDrawCasts` (`shared_draw_casts.go`; off =
`heuristic-without:PriceSharedDrawCasts`) charges the bot's own cast of a
`DrawStepDraws` permanent the cards it gives each live opponent over
`engineTurns` turns, as gifts, less what the bot's draw punishers take from
them. The entry is
[`../bot/8309-a-howling-mine-of-its-own-feeds-three-opponents.md`](../bot/8309-a-howling-mine-of-its-own-feeds-three-opponents.md).

**Found in** 32 all-heuristic four-seat games on develop `f7b774095`, seeds
13500000 + 100·t + 0…7, lockstep, rotation, `--block-grace 0`, turn budget 40,
40 life, `--oracle-text`, `GOMAXPROCS=1`, decision log `all`, four tables aimed
at symmetric effects: `group-hug, esper-control, izzet-spellslinger,
mono-black-aristocrats` / `mono-blue-artifacts, mkc-deep-clue-sea,
mono-white-weenie, orzhov-aristocrats` / `group-hug, dimir-ninjas, simic-ramp,
boros-voltron` / `lcc-veloci-ramp-tor, mono-black-aristocrats, lcc-blood-rites,
esper-control`. 0 stalls, 0 draws. Howling Mine was cast 9 times, Kami of the
Crescent Moon 4, Dictate of Kruphix 4 and Rites of Flourishing 3, each at the
bare permanent price. In seed 13500100 the Morska seat cast Howling Mine on turn 2
(+0.60) with three opponents at 40.

| measure | develop `f7b774095` | branch |
|---|---|---|
| head to head vs `heuristic-without:PriceSharedDrawCasts` (`boteval strength --current heuristic --baseline heuristic-without:PriceSharedDrawCasts`), `group-hug, mkc-deep-clue-sea, esper-control, simic-ramp` and `group-hug, mkc-deep-clue-sea, orzhov-aristocrats, izzet-spellslinger`, seeds 13510000–007, both seatings, lockstep, rotation, turn budget 40, `GOMAXPROCS=2` | — | 15 / 31 decided, 48.4% (32.0–65.2), Elo −11. Deals won by the same side in both seatings: 0 for the change, 0 for develop, 15 split, 1 with a draw (seed 13510003 swapped, a wall-clock stall at turn 17 with other jobs sharing the CPU) |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24 decided, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split | identical game by game (24 of 24) |
| strength suite | 2665 / 2870 | 2666 / 2871 (+`judged-0748cdbe-246-s1`), 0 new misses |

Kept because it removes a clearly wrong decision with no regression: a turn-2
Howling Mine with no payoff gives three opponents a card a turn for the bot's
one. The games can't show a win-rate change. Only the group-hug and Morska decks
carry these cards, the group-hug seat rarely wins either way (1 of 32), and the
curated tables carry none of them.
