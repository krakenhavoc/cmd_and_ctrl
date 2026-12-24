# #7959: "Target player draws X" is aimed at the bot

**Change.** Blue Sun's Zenith, Braingeyser (and Dirgur Focusmage's Braingeyser) and
Here Comes a New Hero! declare the new `TargetPurpose.DrawsIsX` on their player
target (`draws_is_x` on the wire). Under `Config.PriceTargetDrawsX`
(`target_draws_x.go`) the entry reads as `draws` of the move's X, so `giftsValue`
prices it as it prices Sign in Blood's draw. Off
(`heuristic-without:PriceTargetDrawsX`), no amount reads the entry and the target
is priced as an undeclared one, as before.

**The games.** No curated or precon deck holds these cards, so the head to head uses
the local audit list from #7959 (`otc-quick-draw` with 19 cards swapped for wheels,
X spells and sinks, Blue Sun's Zenith among them; not committed), one copy per
policy. Two seats each, both seatings, rotation, lockstep, `--block-grace 0`, turn
budget 40, `GOMAXPROCS=1`, cards from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, develop `b06535122`:

| table | seeds | games | switch on wins | share (Wilson 95%) | deal pairs (on both / off both / split) |
|---|---|---:|---:|---|---|
| audit-wheels, group-hug, azorius-counters, audit-wheels | 7959000–007 | 16 | 8 | 50.0% (28.0–72.0) | 1 / 1 / 6 |
| audit-wheels, otc-quick-draw, mkc-deep-clue-sea, audit-wheels | 7959100–107 | 16 | 8 | 50.0% (28.0–72.0) | 1 / 1 / 6 |
| **all** | | 32 | 16 | 50.0% (33.6–66.4) | 2 / 2 / 12 |

The decision it changes: the switch-on seats cast Blue Sun's Zenith 23 times, all at
themselves; the switch-off seats 26 times, all at an opponent.

**Strength**, `boteval strength --seeds 4` (curated) against the pin, develop
`b06535122` against this change: identical, game for game. 16 / 24 (66.7%,
46.7–82.0%), Elo +120, pairs 6 same (current 5, baseline 1) / 6 split. Suite 2490 /
2756 on both (pin 825), 0 new misses. No curated deck holds these cards, so the
games can't differ.

**Kept:** it removes a clearly wrong decision (handing an opponent X cards) with no
regression in the games.

**What the games can't show:** with one copy of the card per policy and 32 games, a
win-rate change this size is far inside the interval.
