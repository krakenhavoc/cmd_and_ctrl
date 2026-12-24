# #7831: a loyalty destroy and an enters destroy already on the stack

`Config.StackDestroyRows` (`stack_destroy_rows.go`, one check in `stackHarmTo`;
off = `heuristic-without:StackDestroyRows`). bot60, round 11.

## What changed

`PriceStackDoom` (`stack_doom.go`) read a removal spell and a trigger row that
declares removal. It did not read an activated row that declares
`destroys_target` (Ugin, the Ineffable's −3) or an enters trigger whose source
declares `enters_removes_creature` or `enters_destroys` (Lamentation, whose row
has no purpose of its own). Their pick was priced as a live permanent, and
`stack_hold.go` released held removal at it because an opponent's item targets
it. Now both count as removed, not when the pick is indestructible. A
planeswalker that died paying for its −3 is read from its graveyard rows.

## Found in

bot60's held-removal release audit: 48 all-heuristic four-seat precon games on
develop `4cb74a090` (roll-up 65), lockstep, rotation, `--block-grace 0`,
decision log `all`, turn budget 40, `work/s82-cards` dump with its 35
`reversible_card` printings flattened. Of 170 removal releases, three answered
a destroy already on the stack:

| seed | turn | on the stack | the bot cast |
|---|---|---|---|
| 600062 | T5 | seat 1's Lamentation trigger at seat 2's Atsushi | Pongify at Atsushi (3.79) |
| 600044 | T7 | seat 0's Ugin −3 at seat 2's Bronzebeak Foragers | Terminate at the Foragers (6.26) |
| 600044 | T10 | seat 0's Ugin −3 at seat 3's Valgavoth (Ugin already in the graveyard) | Pongify at Valgavoth (7.29) |

Replayed through `Decide` on tables G and H, those three windows now pass. The
other 13988 windows with a stack decide as before.

## Head to head

Two seats with the switch against two with it off, both seatings, the same
seeded deals, lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`, turn budget
40. Table G is `lcc-blood-rites, dsc-endless-punishment, otc-quick-draw,
dsc-miracle-worker` (seeds 783100–115) and table H is `m3c-creative-energy,
mkc-revenant-recon, otc-most-wanted, blc-squirreled-away` (783120–135).

| table | games | with the switch | share (Wilson 95%) |
|---|---:|---:|---|
| G | 32 | 16 | 50.0% (33.6–66.4) |
| H | 32 | 16 | 50.0% (33.6–66.4) |
| all | 64 | 32 | 50.0% (38.1–61.9) |

The switch never fired in these 64 games: no window of 24100 with a stack
decided differently. Every deal split by chair. It changes nothing but the rare
window it is for.

## Strength against the pin

`boteval strength --seeds 4` (curated, the flattened dump), develop `4cb74a090`
and this change: identical. 19 / 24 (79.2%, 59.5–90.8%), Elo +232, pairs 9 / 3 /
0 (current 8, baseline 1). Suite 2365 / 2754 on both.
