# A kill a lifelink blocker can't touch (#10020, S75)

`lethalPush` asks whether everything the bot could still send kills a seat.
Since #6727 (`lifelink_blocks.go`) the answer is net of what the seat's lifelink
blockers gain by blocking. That gain needs an attacker the blocker can block, so
one such attacker in the swing can undo a kill the rest make alone.

In look25's seed 2525203 (curated table 3, round 8) izzet-spellslinger had seven
1/1 flying Bird Illusions, two flying Drakes and Talrand, who doesn't fly. A seat
was on 4, with one 1/1 flying Thopter and a Wurmcoil Engine. With Talrand in the
swing, Wurmcoil blocks him and gains 6, so the 9 that gets past the Thopter read
as 3. The bot sent 5 power at a seat on 35 instead.

With `Config.PushStarvesLifelink` (`lifelink_starve.go`), a push that doesn't
kill is asked again without the undeclared attackers that one of the seat's
lifelink blockers could block. If that kills, the seat is pushed, and those
attackers aren't sent at it (`feedsStarvedKill`). They can still attack
elsewhere or stay home. Attackers already declared stay in the count. Replayed,
the bot sends seven fliers at the seat on 4, keeps Talrand home, and the seat
dies a round sooner.

`BaselineConfig()` turns it off, and `heuristic-without:PushStarvesLifelink`
seats today's heuristic without it in the arena.
