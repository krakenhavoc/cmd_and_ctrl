# Spiteful Visions prices the life it takes (#8373, S75)

`Config.PriceSharedDrawPunishers` (`shared_draw_punishers.go`, one call in
`shared_draw_casts.go`'s `sharedDrawCastValue`; off =
`heuristic-without:PriceSharedDrawPunishers`). On in `DefaultConfig`, off in
`BaselineConfig`. The field is in `config_life.go`, after
`PriceOwnDrawPunishers`. No new declaration and no ADR.

**What changes.** Spiteful Visions declares `draw_step_draws: 1` and an
`opponent_draw` row with `drawer_loses_life: 1, drawer_any_player: true`.
#8309's shared-draw cast price charged each opponent's extra card as a gift.
It added a card's own punisher row only when that row spares its controller,
so Visions was priced as a Howling Mine: **−1.60** in all 28 of its main-phase
windows in bot146's Endless Punishment games (develop `f517d34bb`, seeds
1461000–1461007), and it was never cast. With the switch on, each live
opponent's draws over `engineTurns` (2) turns, two a turn (the draw step's own
card and the extra), lose 1 life each, up to that opponent's life, at
`DamageToOpponent`. The bot's own four life is charged once on
`LifeCostValue`'s curve. At 32 life against three opponents the cast is now
**+1.52**. At 6 life the term is a cost, so the card is held.

**The position.** `judged-4c6964af-1223-s2`: turn 7, at 32 life against seats
on 6, 36 and 53, with Spiteful Visions the only thing left to cast. On, the
bot casts it; off, it passes (`shared_draw_punishers_internal_test.go`).

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:PriceSharedDrawPunishers`, two seats each, both seatings, `boteval strength --tables "dsc-endless-punishment,lcc-blood-rites,mardu-vampires,dsc-death-toll;dsc-endless-punishment,golgari-reanimator,atraxa-superfriends,blc-peace-offering" --seeds 16 --seed 1464000 --turn-budget 40` | 64 | 32 | 50.0% (38.1–61.9%), Elo +0 | 0 / 32 | — |
| `boteval strength --tables precon --seeds 4` vs the pin `7f9090ce8b6f`, branch | 48 | 32 | 66.7% (52.5–78.3%), Elo +120 | 12 (10 / 2) / 12 | 2688 / 2894 |
| the same, develop `f517d34bb` | 48 | 32 | 66.7% (52.5–78.3%), Elo +120 | 12 (10 / 2) / 12 | 2688 / 2894 |

The branch and develop strength runs are identical game for game (48 of 48,
same winners, same turns). Both suite counts were taken over the same position
directory, which held neither branch's new position; the new one passes on the
branch (`TestSpitefulVisionsIsCastAtAFourSeatTable`). In the replay of the
audit's eight games (`boteval arena`, seeds 1461000–1461007) the price moved
from −1.60 to +1.52 in every window, and Visions was cast once (game
`85a5423a`, turn 5). Every game ended on the turn it ended on develop.

**What the games can't show.** One card in one precon declares a
`drawer_any_player` row, and it is drawn in few games. The head to head
changed no deal's outcome. The change is kept because it removes a clearly
wrong price (a punisher read as a gift) and is noise in games. Valgavoth's
"whenever an opponent loses life for the first time during each of their
turns" declares no payoff for the life Visions takes on each opponent's draw
step, so that synergy is still unpriced.
