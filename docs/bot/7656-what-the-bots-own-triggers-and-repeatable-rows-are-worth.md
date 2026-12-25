# What the bot's own triggers and repeatable rows are worth (#7656, S75)

Two switches, both off in `BaselineConfig()`; `heuristic-without:<Switch>`
seats today's heuristic without one.

- `Config.DeclinePutForSpareDrop` (`put_spare_drop.go`). "You may put a land.
  If you don't, draw a card" (Hakbal) is declined for the card while this
  turn's land drops still play every land in hand.
- `Config.TokenRowsPayLife` (`token_row_life.go`). A row that declares
  `makes_blocker` says what its life buys, so the life is a cost and not the
  `LifePayoff` proxy, as #7117 has it for a declared draw. Trading Post's Goat
  had outbid cracking a Blood by the 0.35 its 1 life was credited.

Yuma, Proud Protector's land sacrifice (`judged-d5120688-2031-s0`) is still a
miss: the view gives its token trigger's effect but not that a Desert sets it
off, and no purpose field says so.
