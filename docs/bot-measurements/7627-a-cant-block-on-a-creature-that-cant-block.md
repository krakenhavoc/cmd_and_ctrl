# #7627: a "can't block" on a creature that can't block (bot170, S75)

## What changed

`Config.CantBlockNeedsBlocker` (`server/internal/aiseat/heuristic/cant_block_idle.go`,
one check in `temporaryHarmValue`; off = `heuristic-without:CantBlockNeedsBlocker`).
With `PriceCantBlock` off (it ships off, #4977), a declared "target creature
can't block this turn" with no -N/-N was priced as removal of its pick,
whatever the pick was. With the switch on it is worth nothing when the pick is
tapped (CR 509.1a), already can't block, or this turn's blockers are declared
or its combat is over (CR 509.1). A -N/-N that kills is still removal, and with
`PriceCantBlock` on `cant_block.go` prices the pick first, as before.

judged52's Duct Crawler windows, `judged-99c88904-1027-s3` (+16.89 on an
already-tapped Custodi Soulbinders) and `judged-eb72e924-965-s3` (+9.03 on a
tapped Gravewaker), passed in the suite only because the bot held the
activation for a later window at the same price. With the switch on, every
tapped pick is priced below passing (−0.30, the activation's cost).

## Games

No curated, wide or precon deck holds a bare can't-block row (55 catalog cards
declare one; none is in `internal/decks` or a `precondeck_*`), so the head to
head uses the synthetic `cantblock-battle` deck (four Daring Discovery, four
Untimely Malfunction).

| table | seeds | games | switch on wins | share | Wilson 95% |
|---|---|---:|---:|---:|---|
| 4 × `cantblock-battle`, on,on,off,off and off,off,on,on | 8170000–031, both seatings | 64 | 35 | 54.7% | 42.6–66.3% |

`--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`. Pairs
(the same deal in both seatings): on won both 7, off won both 4, split 21.
0 stalls, 0 draws. Within noise.

From the decision logs, casts of Daring Discovery or Untimely Malfunction at
creatures:

| | casts | picks | picks already tapped | casts whose every pick was tapped |
|---|---:|---:|---:|---:|
| on | 261 | 578 | 107 (18.5%) | 0 |
| off | 260 | 600 | 179 (29.8%) | 15 |

The tapped picks left with the switch on are Daring Discovery's free extra
picks beside an untapped one; they cost nothing.

## Strength

`boteval strength --seeds 4` (curated, `work/s82-cards` dump with its 35
`reversible_card` printings flattened), against the pin `7f9090ce8b6f`: 15 of 24
(62.5%, 42.7–78.8%), Elo +89, pairs 5 / 2 / 5 split, 0 stalls. Develop
`ed5de6668` played all 24 games with the same winner on the same turn. Suite:
2711 of 2908 on both, 0 new misses.

## Kept because

It removes a clearly wrong decision (mana spent on a restriction that cannot
change a block) with no regression in games or the suite. The games cannot
show a strength gain: the curated tables never offer the row.

## Left on #7627

- Aetherstorm Roc's attack trigger tapping an already-tapped Valgavoth: its
  targets are built when it triggers (`TargetsFrom`), and ADR 0126's
  2026-10-08 amendment refuses a target purpose on such a row, so it can't
  declare `Taps` without a new seam.
- Puppet Master's goad-and-can't-block at a tapped Hazel: the pick is a goad,
  which is worth the same tapped or not; heads up, that is #7627's goad pricing.
- An untapped pick at a seat the bot isn't attacking is still priced as
  removal with `PriceCantBlock` off (#4977's open question).
