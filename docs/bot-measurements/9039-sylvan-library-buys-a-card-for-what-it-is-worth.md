# Sylvan Library buys a card for what it is worth (#9039, S75)

`Config.PriceSylvanKeep` (`heuristic/sylvan_keep.go`; the bot page is
[sacrifices.md](../bot/sacrifices.md), beside Sylvan Library's pick). It made
no difference to the win rate. It removes a price that was plainly wrong.

## The window

look10's audit (round 11, R161b): with room in the hand, Sylvan Library's
"pay 4 life to keep it?" scored 1 plus the `LifePayoff` proxy (1.40 for 4) less
`LifeCostValue` at the bot's life. Above `DangerLife` every card was worth its
4 life, a Forest the same as Avenger of Zendikar.

With the switch on the keep is worth half the card's `handKeepValue` (the card
put back is the next draw, so the life buys it a turn early), against
`LifeCostValue` scaled by `start / life`: 4 of 20 costs twice 4 of 40. The
answer is the decline's 0.5 plus the keep less that price.

`TestSylvanLibraryKeepsByTheCard`: on six Forests at 20 life the bot puts back a
Mind Stone and a Llanowar Elves and buys an Avenger it can cast this turn; at
40 it buys the Mind Stone and the Avenger. With the switch off it buys every
one at 20. `TestSylvanLibraryKeepFallsBackWithoutTheCard`: a prompt that names
no card in hand keeps the flat answer.

## The Sylvan Library table

Four heuristic seats of one policy, mono-green-stompy (the curated deck that
runs Sylvan Library), mono-white-weenie, boros-voltron and wubrg-dragons,
seeds 1010000–1010007, `--lockstep --rotate`, decision logs:

| policy | asked | paid | life paid |
|---|---:|---:|---:|
| on | 16 | 8 | 32 |
| off (`heuristic-without:PriceSylvanKeep`) | 12 | 10 | 40 |

Off, the bot paid for a Forest at 16, 16 and 12 life. On, it bought one
Forest at 16, for a land drop it had open, and put seven back at 16 and at 6.
It still bought Mind Stone at 32, Arbor Elf at 24 and Birds of Paradise at 20,
over the decline by 0.40, 0.13 and 0.02. Two of the eight games ended on
another turn.

## Head to head

`boteval strength --baseline heuristic-without:PriceSylvanKeep`:

| tables | seeds | games | on | off | share | 95% CI | Elo | pairs won both (on/off) |
|---|---|---:|---:|---:|---:|---|---:|---|
| curated (3 tables) | 1000–1047 | 288 | 144 | 144 | 50.0% | 44.3–55.7 | +0 (−40 to +40) | 0 / 0, 144 split |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 1010000–1010047 | 96 | 47 | 49 | 49.0% | 39.2–58.8 | −7 (−76 to +62) | 0 / 1, 47 split |

Only one of the twelve curated decks runs Sylvan Library, so the curated run
almost never reaches the window.

## Against the pin and the suite

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`), on this branch
and on develop `c0f503768`: the same winner on the same turn in all 24 games
(14 of 24, 58.3%, 95% CI 38.8–75.5, on both). The strength suite is 2768 of
2959 on both, with 0 new misses.

## Verdict

On. It is neutral in games, and it stops 4 life going on a card worth less
than the life: a land past the turn's drops at 16, a Mind Stone at 20.
