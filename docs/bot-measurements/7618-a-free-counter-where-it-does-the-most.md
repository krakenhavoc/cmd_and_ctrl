# A free +1/+1 counter where it does the most (#7618, S75)

`Config.PriceCounterHosts` (`counter_hosts.go`, [bot.md](../bot.md)) prices a
trigger's +1/+1 counter pick, and an own_permanents gift of counters, by what the
counters add to each of the bot's creatures. The issue's six judged positions, on
develop `922a94544` plus the change:

| position | why it missed | now |
|---|---|---|
| `judged-d09313f1-1825-s1` | a gift priced every creature the same, so Stella Lee, the first listed | passes: the 7/7 flying Shark |
| `judged-ee4b6db0-987-s0` | the "fight" in Fight Rigging's name read as removal, so Zimone, the first listed | passes: Fear of Sleep Paralysis. #7380's power check already fixed a live view |
| `judged-e950a20d-1124-s1` | as `d09313f1`: a 1/1 Squirrel, the first listed | still listed: Hazel, the bot's commander. The frozen view lacks the `tokens_counted` Mycoloth now declares; stamped with it, Mycoloth |
| `judged-0d62238d-1811-s2` | "then return a creature card" read as moving the pick, so Jegantha, the first listed | still listed: the frozen view lacks the `Beneficial` Betor's clause now declares; stamped with it, Dragonlord Dromoka |
| `judged-5faebc87-1510-s3` | the biggest body, whatever a counter sets off | still listed: the frozen view lacks the `counters_on_self` Exemplar of Light now declares; stamped with it, Exemplar of Light |
| `judged-7ad67a21-1842-s0` | the frozen view lacks the `Beneficial` #7431 declared | still listed. `beneficial-pick-7ad67a21-1842-s0`, the same window with it, already passed |

`counter_hosts_test.go` holds the three stamped windows. Betor's is fixed by the
declaration alone, with the switch on or off.

Strength suite: 2161 of 2635 before, 2163 after, no new miss. On 21 other
positions the counter moves between two creatures the label accepts. In three of
them (`help-opp-d78e9f78-*`) it leaves Mycoloth, whose frozen view has no
declaration either.

An earlier version also added the whole of this turn's extra attack, as
`attach_host.go` does for an equip. It was dropped: it missed
`judged-f31497d1-1313-s0`, where one attack by Courser of Kruphix outranked growing
Ob Nixilis for good.

No games were played for this change alone. Games for the batch it landed in are
in [7615](7615-five-judged-groups-in-games.md).
