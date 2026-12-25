# First strikers in the trample bound (#6729, S75)

`trampleBound`, the lower bound on what a swing with tramplers puts
through a seat's best blocks, credited every first-strike blocker facing
a trampler without first strike with the trampler's whole power,
because first strikers can kill it before it deals damage. It did so
even when they could not: Danitha and Thalia, 2 first-strike damage
each, were each credited with a 7/7, and a swing that put 19 through a
seat on 12 read as 9. With `Config.FirstStrikeTeam` (on, `trample.go`),
a first striker holds a trampler in full only when the first strikers
able to block it can kill it together (their power reaches its
toughness, or one has deathtouch, and it is not indestructible).
Otherwise each absorbs its toughness like any blocker (CR 510.1c-d,
702.19b). The race's free-block bound keeps the old rule.
`BaselineConfig()` turns it off; `heuristic-nofirststriketeam` seats
today's heuristic without it. The measurement is in
[the measurement](../bot-measurements/6729-first-strikers-in-the-trample-bound.md).
