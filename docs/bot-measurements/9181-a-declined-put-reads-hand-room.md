# A put's "if you don't, draw" reads the room in hand (#9181, S75)

`Config.DeclineDrawsReadRoom` (`heuristic/decline_draw_room.go`; the switch is in
`config_cards.go`; off = `heuristic-without:DeclineDrawsReadRoom`). On in
`DefaultConfig`, off in `BaselineConfig`. It needs `PriceDeclineDraws`.

Hakbal of the Surging Soul: "you may put a land card from your hand onto the
battlefield. If you don't, draw a card." The draw was worth a whole card at any hand
size. A card past the hand's room is now worth a quarter of one, as for other draws
(`drawOverflowShare`). With no maximum hand size there is always room.

On the bot's own turn with a main phase to come, the room counts one more play only
if the bot can make it: a land drop with a land in hand, or a card its mana pays for.
`drawRoom` always counts one. That test is #8136's, now shared as `playLeftThisTurn`.

## The issue's windows

lcc precon table, both games replayed with the switch on.

| seed | turn | hand | before | now | cleanup before | cleanup now |
|---|---:|---:|---|---|---|---|
| 9300202 | 7 | 10 | draw, 2.45 to 1.62 | Forest | an Island and 3 Forests | an Island and a Forest |
| 9300202 | 6 | 8 | draw, 3.72 to 2.52 | draw, 2.82 to 2.52 | Steelbane Hydra | Steelbane Hydra |
| 9300201 | 7 | 7 | draw, 2.79 to 2.48 | Temple of Mystery | 2 Islands | none |

The middle row is not a mistake. The land drop was still unused and there was one land
in hand, so the bot drew, played that land anyway, and discarded its worst card. The
other two are fixed.

The issue also asked whether a put from an overfull hand pays the price of keeping the
card. It doesn't: `putGain` is added to the hand's worth, and a land put is not taken
off it. Nothing changed there.

## Suite and games

2769 / 2960 with the switch on and off, 0 new misses. The 48 games are
[with #9174's](9174-lands-as-copies-of-a-legend.md#suite-and-games), both switches
together: 25 / 48, no difference. They can't show a gain.
