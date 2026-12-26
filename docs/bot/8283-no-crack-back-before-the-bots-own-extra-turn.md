# No crack-back before the bot's own extra turn (#8283, S75)

The crack-back (#6608) is every opponent's swing before the bot untaps.
On the bot's own turn, when the next turn is its own too (an extra turn
from Temporal Manipulation, Time Stretch or Capture of Jingzhou, read off
`turn.next_seat`), no opponent takes a turn before that untap step, so
`Config.ExtraTurnSkipsCrackBack` (`extra_turn_crack.go`) reads the
crack-back as empty: `keepValue` charges an attacker nothing and the flat
`AttackReserve` keeps nobody home. In `crack_back_test.go`'s board
(judged-703686f5-1213-s3 cut down) the bot on 2 life kept its two fliers
home before its extra turn, though seat 2's fliers could swing only after
both had untapped. An opponent's extra turn next keeps the crack-back. A
replacement skip of the bot's turn (Trouble in Pairs, Ugin's Nexus) is
decided as the turn begins, so the bot reads the turn as queued.
`BaselineConfig()` turns it off; `heuristic-without:ExtraTurnSkipsCrackBack`
seats today's heuristic without it.
