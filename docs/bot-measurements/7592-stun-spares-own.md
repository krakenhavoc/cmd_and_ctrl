# A stun spares the bot's own creature (#7592, S75)

**Change.** `Config.StunSparesOwn` (`stun_picks.go`). A stun-only pick of
the bot's own trigger (Fear of Sleep Paralysis's eerie trigger) prices its
own creature as a loss, `ownStunShare` (0.5) of its value: it is tapped and
misses its next untap, and the bot's own stun lock never keeps it there.
Before, the own creature fell through to the plain target price, +0.40,
above an opposing creature already stunned. "Up to one target" offers the
bot no empty answer, so with nothing opposing left to stun the pick is now
an opposing creature already locked, where the stun does nothing. Off:
`heuristic-without:StunSparesOwn` and `BaselineConfig`.

**Found by** data55: 96 all-heuristic precon games on develop `a5a6f1cf6`,
seeds 7700000 + 100·t + g (t = 0–11, g = 0–7), lockstep, `GOMAXPROCS=1`,
decision logs. On 7700200 (table 2: `dsc-miracle-worker, lcc-blood-rites,
mkc-deadly-disguise, otc-grand-larceny`), turn 10, the third enchantment
of the turn stunned the bot's own commander, Aminatou, Veil Piercer, with
Timothar, Clavileño and Champion of Dusk already locked. It was 1 of 35
stun-lock picks in the 96 games.

All runs: four seats, `--rotate --lockstep --block-grace 0`, turn budget
60, `GOMAXPROCS=1` per game, decks from the `work/s82-cards` dump with its
`reversible_card` printings flattened. Wilson 95% intervals over decided
games.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:StunSparesOwn`, both seatings, tables 2, 4 and 9 (each holds `dsc-miracle-worker`) | 7702000 + 100·t + 0…15 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 0 / 0 / 48: every deal's winner is the same deck in both seatings, 47 of 48 on the same turn |
| data55's table 2 replayed, develop then the branch | 7700200–7700207 | 8 | every game the same winner on the same turn; 7700200 T10's third stun goes to Champion of Dusk, already locked, not Aminatou |
| `boteval strength --seeds 8` against the pin (curated) | 1000–1007 | 48 | develop and the branch identical: 25 / 48, 52.1% (38.3–65.5), Elo +14, pairs 5 / 4 / 15, all 48 the same winner on the same turn |

**Strength suite:** 2092 / 2549 on develop and the branch (pin 767), no new
miss.

**Kept** because it removes a clearly wrong decision and changes nothing
else measured. The window is rare: the games cannot show a win-rate
effect. `TestAStunUnderTheLockSparesTheBotsOwnCreature` is the 7700200
board and fails with the switch off.
