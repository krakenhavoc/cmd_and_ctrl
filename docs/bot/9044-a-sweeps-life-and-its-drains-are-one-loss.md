# A sweep's life and its drains are one loss (#9044, S75)

Toxic Deluge's X is paid in life
([#6711](6711-a-sweep-whose-x-is-paid-in-life.md)), and the creatures it kills can
drain the bot too (Cruel Celebrant). The bot priced the X from its full life, and
the drains from its full life again. Life costs more the lower the bot goes, so
two parts priced apart come to less than the whole.

On 18 life the bot cast the Deluge for 9, and the deaths drained 6 more. That took
it to 3. It charged 2.0 for the life, and the whole costs 11.6. The 9 was for one
5/9, which the Putrefy in its hand could kill. An X and drains that kill the bot
only together were not refused either.

With `Config.JoinSweepLifeLoss` (on, `sweep_life_joined.go`) a sweep that costs
life, and whose deaths take more, is charged for the whole loss once. The life it
costs is an X paid in life, or life in the move's declared cost. What the deaths
take is the opponents' declared drains and the bot's own declared losses (Life
Insurance). If the whole leaves the bot below `LifeFloor`, the move is refused. A
sweep that costs no life keeps its price, and so does one whose deaths take none.
An activated sweep that costs life is read the same way, for the drains.

The recorded window, with only the bot's life changed (22 totals tried):

| Life | Before | With the switch |
|---|---|---|
| 8 to 15 | Putrefy at the 5/9 | Putrefy at the 5/9 |
| 16 to 21 | Deluge for 9 | Putrefy at the 5/9 |
| 22 to 40 | Deluge for 9 | Deluge for 9 |

A second switch was built for the same window and dropped. It compared the chosen
X with a smaller X and a removal spell from hand for each creature the smaller X
no longer reached. With the joined loss on, it changed no choice in the recorded
window at any of the life totals tried, and none in the strength suite. Only a
board made for its tests showed a difference.

`BaselineConfig()` turns the switch off, and `heuristic-without:JoinSweepLifeLoss`
prices each part from the bot's full life again.
