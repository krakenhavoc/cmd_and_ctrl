# The swing that kills goes before development (#6724, S75)

Two turn-order rules around a kill (bot.md
[The swing that kills goes before development](../bot.md#the-swing-that-kills-goes-before-development-6724-s75)).
`Config.DevelopAfterKill` keeps a cast that adds nothing to the kill for
the second main phase when the swing already kills a seat (A 5022 sw:
Dryad, Oracle and Circuitous Route after Craterhoof). `Config.LandBeforeKill`
plays the turn's untapped land drop before a kill line's cast. Strength
suite: `judged-1e740b5f-1581-s0`, `judged-3472ab9b-1034-s0` and
`judged-d76071dc-1665-s3` leave `known-misses.txt`, and no position is
lost. `finisher-lethal-090ce76b-1530-s2` now also accepts the Forest
before Craterhoof, which only adds mana. A first draft that deferred any
non-kill cast missed `judged-7e6d0215-1326-s1` (The Ur-Dragon from the
command zone, whose rows the view does not show),
`judged-f7c3a541-1604-s1` (Malakir Bloodwitch's undeclared drain) and the
gated `do-not-sacrifice-the-commander`; the rule now leaves those alone.
`TestKillTurnOrder` fails with either switch off.

Measured on develop `2908e671d`, 2026-12-21 UTC, the mixed tables M1–M8
of #6850, seeds 63000–63007, decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened, lockstep, rotation, Wilson
95% intervals, no stalls:

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-nokillorder` | 128 | 65 / 63, 50.8% (42.2–59.3), Elo +5 | 1 / 0, 63 split |
| against the pin, this change | 128 | 86 / 42, 67.2% (58.7–74.7), Elo +124 | 26 / 4 |
| against the pin, develop | 128 | 86 / 42, 67.2% (58.7–74.7), Elo +124 | 26 / 4 |
| strength suite | 1036 positions | 904 (develop 901), the pin 455 | |

Against the pin every game has develop's winner; 5 end on another turn.
