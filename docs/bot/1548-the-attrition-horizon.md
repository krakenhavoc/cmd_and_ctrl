# The attrition horizon (#1548)

Gang blocks take away a lot of two-turn kills. The full seed-1409
Wurm-edge mirror (two Wurms, six Ogres, five Bears and a 3/3 commander
against one Wurm and the rest the same, both players on 6) has none
left: whatever the bot sends, a gang-blocking defender holds the two
turns to 2 damage. When no race exists, `heuristic/attrition.go` plays
the race's own model forward. An exchange is acceptable when the
crack-back on the turn in between is less than the bot's life, it makes
progress the defender cannot trade away (damage that connects however
it blocks, or a creature of theirs that stays dead; a commander goes
back to the command zone, so trading into one is not progress), no
more of the bot's creatures die than the defender's (a commander of the
bot's that it casts again does not count: [A commander trade on the
horizon](2474-a-commander-trade-on-the-horizon.md)), and the bot's
creatures are still worth more than the defender's afterwards. After
an acceptable exchange the board is rebuilt, with both sides untapped
and the defender's creatures home to block, and asked again: a lethal
all-in or a two-turn race ends the line, otherwise one more exchange,
up to three. The bot sends the first exchange of the line that ends in
a race soonest ([Which swing the race
sends](2400-which-swing-the-race-sends.md)), and keeps everything else
home, exactly as a race does:
`attack: attrition — 1 of mine for 1 of theirs and 0 sure now, a race
within 1 exchange(s); crack-back 0 < my 6`. In the Wurm mirror that is
one Wurm into theirs. Nothing is remembered between decisions, and the
search stops after 100 swings evaluated per decision.
