# #7960: Fireball's X is shared among its targets

**Change.** Fireball declares `TargetPurpose{DamageIsX, DamageDividedEvenly}`
(`damage_divided_evenly` on the wire). Under `Config.PriceEvenSplitDamage`
(`even_split_damage.go`) each pick takes X divided by the number of picks for its
clause, rounded down, and is priced as declared damage (by whether it kills); a cast
whose share is 0, or that names no target, is declined. Lethal search reads the same
share. Off (`heuristic-without:PriceEvenSplitDamage`), the entry is hidden and every
pick is priced as an undeclared one, as before.

**The games.** No curated or precon deck holds Fireball, so the head to head uses the
local audit list from #7960 (`otc-quick-draw` with 19 cards swapped, Fireball among
them; not committed), one copy per policy. Two seats each, both seatings, rotation,
lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, cards from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened, develop
`b06535122`:

| table | seeds | games | switch on wins | share (Wilson 95%) | deal pairs (on both / off both / split) |
|---|---|---:|---:|---|---|
| audit-wheels, group-hug, azorius-counters, audit-wheels | 7960000–007 | 16 | 9 | 56.2% (33.2–76.9) | 1 / 0 / 7 |
| audit-wheels, otc-quick-draw, mkc-deep-clue-sea, audit-wheels | 7960100–107 | 16 | 8 | 50.0% (28.0–72.0) | 0 / 0 / 8 |
| **all** | | 32 | 17 | 53.1% (36.4–69.1) | 1 / 0 / 15 |

The decisions it changes: the switch-off seats cast Fireball 15 times. Two were
splits whose share was 0 or 1: X=3 at nine targets (T8, 0 each) and X=8 at five targets (T12, 1 each). The switch-on seats cast it 9 times,
every one at a single target. A first cut
still cast a zero-target Fireball at X=2 for the flat +0.60. It is now declined, and
the table above is from the second build.

**Strength**, `boteval strength --seeds 4` (curated) against the pin, develop
`b06535122` against this change: identical, game for game. 16 / 24 (66.7%,
46.7–82.0%), Elo +120, pairs 6 same (current 5, baseline 1) / 6 split. Suite 2490 /
2756 on both (pin 825), 0 new misses. No curated deck holds Fireball, so the games
can't differ.

**Kept:** it removes a clearly wrong decision (a Fireball that deals nothing, or far
less than one aimed at a single target) with no regression in the games.

**What the games can't show:** with one copy of the card per policy and 32 games, a
win-rate change this size is far inside the interval.
