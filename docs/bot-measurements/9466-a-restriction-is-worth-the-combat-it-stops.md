# "Can't attack or block" is worth the combat it stops (#9466, S75)

2026-12-28 UTC, develop `0b5e98ee3` plus #9467's and #9465's commits and this change.
Switch: `Config.RestrictRowStopsCombat` (`heuristic/restrict_rows.go`, in
`config_answers.go`; off = `heuristic-without:RestrictRowStopsCombat`). On in
`DefaultConfig`, off in `BaselineConfig`.

Card data: a partial dump (one printing of each arena deck's card, its tokens and the
basics). With it the issue's seed 13571000 plays a different game, so
**its turn 8 board did not come up.** The tests model that board from the issue's text.

## Cause

As the issue says: `temporaryHarmValue` reads a harm with no amount as removal. Two uses
came up in the replay, both at Kinjalli's Sunwing, a 2/3 flier and the only creature that
could block the bot's fliers:

| turn 12 window | off | on |
|---|---:|---:|
| the bot's first main phase | **+6.42**, used | +3.80, below casting Geode Rager (+5.05) |
| the same at Ayara, a ground creature | +5.22 | -0.50 |
| its controller's upkeep | **+6.12**, used | +1.27, below a ping at that player (+3.60) |

With the switch on the row was used once in that seed's four games: at the Sunwing, in the
bot's main phase.

No new attack plan was needed. The attack a pick opens (`cant_block.go`) and the price of
an attacker kept home (`tap_targets.go`) were already there.

## Tests

`restrict_rows_test.go`:

- `TestEndbringerRestrictsNobodyItDoesNotFight`: turns 8, 9 and 10 of the issue's table,
  modelled, and the bot's upkeep. With the switch off the turn 8 board activates it; with
  it on every one passes.
- `TestEndbringerStopsABlockThatMatters`: a blocker before a kill; not once tapped.
- `TestEndbringerCountsTheBlockerItAlreadyStops`: the second of two blockers.
- `TestEndbringerStopsAnAttackBeforeItIsDeclared`: the active player's attacker; not a
  tapped, defending or just-cast one, and not once attackers are declared.
- `TestEndbringerStopsTheActiveTeamsAttack`: Two-Headed Giant.

`TestASecondCopysRestrictionIsNotRestacked` (#8376) now runs with this switch off. Its
second pick was worth something only at the removal price: its board opens no attack.

## Strength suite

`strength --no-games`, 2968 positions: 2778 on and off, the same positions. There is no
new one: the recorded windows' old picks are defensible, so they can't be labelled wrong.

With all three switches (#9467, #9465, #9466) on 2778, off 2776.

**Head to head**, the six switches of #9463, #9465, #9466, #9467, #9468 and #9470 on
against all six off, partial card dump, seeds 9463000–9463023, 0 stalls:

| table | games | switches on | 95% CI |
|---|---:|---:|---|
| `blc-peace-offering`, `m3c-tricky-terrain`, `m3c-eldrazi-incursion`, `otc-quick-draw` | 48 | 25 (52.1%) | 38.3%–65.5% |
| `mkc-deadly-disguise`, `mkc-blame-game`, `lcc-blood-rites`, `lcc-veloci-ramp-tor` | 48 | 24 (50.0%) | 36.4%–63.6% |
| both | 96 | 49 (51.0%) | 41.2%–60.8% |

No difference detected. In 45 of the 48 deals the same chair won both seatings, so the
switches rarely decided a game, and how often each one fired was not counted.
