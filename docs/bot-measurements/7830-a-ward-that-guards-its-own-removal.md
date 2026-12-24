# #7830: a ward that guards the bot's own removal is paid for what the removal does

**Switch:** `Config.WardPaysForRemoval` (`ward_own_removal.go`). It is on in
`DefaultConfig` and off in `BaselineConfig`. Turn it off with
`heuristic-without:WardPaysForRemoval`.

**What changed.** A cast at a permanent with "Ward—Pay N life" reads the ward
as payable whenever life > N (`wardUnpayableAfter`, `CastReadsWard`). The
ward's confirm then priced the life against nothing: accept was
1 + `costValue` and decline 0.5. `costValue` is quadratic near death, so
below about ten life the bot declined, and the spell it had just cast was
countered. Now, when the ward's source is an opponent's permanent that the
bot's own spell or ability on the stack targets and declares `remove`,
accepting is worth 1 + the cost's price + what removing that permanent is
worth. That value is `cardTargetValue`, read with `PriceStackDoom` off, since
the removal on the stack is the one the ward counters. The last life is still
refused. `WardPaysToSurvive` (#7168) is asked first.

**Where it was found.** These are data68's 64 games on develop `4cb74a090`,
described in [7829](7829-a-ward-it-cannot-pay-on-an-activation-or-an-attachment.md).
Both cases were on the table `dsc-endless-punishment, lcc-explorers-of-the-deep,
m3c-graveyard-overdrive, otc-desert-bloom`:
- Seed 680408, round 7: lcc-explorers-of-the-deep, at 6 life, cast Commit at
  Valgavoth, Harrower of Souls and then declined the 2 life.
- Seed 680412, round 11: m3c-graveyard-overdrive, at 8, did the same with
  Infernal Grasp.

Both spells were countered.

## Games

The games are a head to head against the same binary with the switch off,
both seatings of every deal, lockstep and rotated. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | seeds | games | current wins | share (95% CI) | Elo | pairs (cur / base / split) |
|---|---|---:|---:|---|---:|---|
| `dsc-endless-punishment, lcc-explorers-of-the-deep, m3c-graveyard-overdrive, otc-desert-bloom` | 680400–680415 | 32 | 16 | 50.0% (33.6–66.4) | 0 | 0 / 0 / 16 |
| same table | 680500–680515 | 32 | 16 | 50.0% (33.6–66.4) | 0 | 0 / 0 / 16 |
| **all** | | 64 | 32 | 50.0% (38.1–61.9) | 0 | 0 / 0 / 32 |

The same deck won every deal on the same turn in both seatings. Replayed with
the change, seeds 680408 and 680412 pay the ward ("ward: pay it, the removal it
guards is worth more"), and Commit and Infernal Grasp resolve. The winners and
turns don't change. The confirm comes up only when a life ward guards a pick of
the bot's removal, so 64 games can't show a strength change. What the change
removes is a cast thrown away by the decision after it.

**Against the pin.** `boteval strength --seeds 8` on the curated tables, develop
and the branch: 31 / 48, 64.6% (50.4–76.6%), Elo +104, pairs 11 / 4 / 9 on both.
All 48 games had the same winner on the same turn. The suite is 2365 / 2754 on
both (pin 821), with no new miss.

**Tests.** `ward_own_removal_test.go`:
- the 680408 board at 6 life pays, and declines with the switch off;
- a spell that doesn't declare `remove` still declines;
- at 2 life, where paying is the last life, it still declines.

`TestWardPaysToSurvive` now runs with `WardPaysForRemoval` off, because it
tests `WardPaysToSurvive`'s own limits. With the new switch on, every one of
its 9-life cases pays.
