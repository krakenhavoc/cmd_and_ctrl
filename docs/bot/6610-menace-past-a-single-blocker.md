# Menace past a single blocker (#6610, S75)

The combat block model (`matchBlocks`, behind every "does the swing
kill" check: the push, the kill search, the race and the crack-back)
let any one blocker stop any one attacker, menace included. A menace
attacker at a seat with one untapped blocker was not a kill, so in
`judged-2f7be6bc-1300-s2` the bot, all-in at a seat on 4, opened with a
0/1 Plant and not the menace 5/4 that kills past the lone 2/2. With
`Config.MenaceBlocks` (on), a menace attacker that fewer than two of the
defender's blockers could block goes through (CR 702.111b). Two
blockers on one menace attacker are still not charged, so the model
keeps erring toward "not lethal". `BaselineConfig()` turns it off;
`heuristic-nomenaceblocks` seats today's heuristic without it.
