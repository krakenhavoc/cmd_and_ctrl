# A race still sends a free attacker that is no reserve (#7413, S75)

`Config.RaceSendsFreeExtras` (`race_free_extra.go`). A committed race or
attrition plan declares its swing and then keeps every other creature
home: they are the reserve its crack-back check counted on. A creature
that can't block, or that has vigilance, is no part of that reserve. When
no creature at the defending seat can block it either (`freeAttack`), the
bot still attacks with it after the swing: at the plan's target first,
then at the seat with the least life. A blockable creature still stays
home.

In #3615 judged40 (`judged-3062907e-1217-s3`) an attrition plan had sent
Gisa, Glorious Resurrector and Glamer Spinners, and Phoenix of Ash (decayed
by Gisa, so it can't block) stayed home with no flier across the table.
With the switch on it attacks for 2. #7413's second window, a race made
only of a goaded Bird that keeps Rendmaw and Bolg home at a seat on 3
life, is not this switch's. `BaselineConfig()` turns it off, and
`heuristic-racekeepsextras` seats today's heuristic without it.
