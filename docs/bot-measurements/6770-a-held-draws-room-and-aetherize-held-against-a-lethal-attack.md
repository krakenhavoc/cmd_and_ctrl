# A held draw's room, and Aetherize held against a lethal attack (#6770, S75)

Two switches, both on in `DefaultConfig` and off in `BaselineConfig`.

`Config.EndStepDrawRoom` (`draw_value.go`). `PriceDrawRoom` prices a card
drawn past the hand the bot can hold through its next cleanup at a
quarter of a card. In the bot's own main phase that cleanup was this
turn's, so a draw instant held for the end step before the bot's turn
(#6593) was priced as if its cards were discarded tonight. They are not:
drawn in that end step, they are in hand through the bot's whole next
turn. While a held draw is priced (`HoldUpMana`'s draw hold and
`drawLadder`), the cards played before the next cleanup are now one per
three mana sources (the land drop and that turn's spells, less the card
its draw step adds), never fewer than the two of any opponent's turn.
`HoldUpMana`'s draw hold now also weighs the smaller X values
`drawLadder` prices (`drawRungs`): without them a richer hold priced only
at the largest X outbid every development beside it. Pinned by
`TestEndStepDrawIsPricedThroughTheNextTurn` (on ten lands and a hand of
two, Pull from Tomorrow is held for 8 instead of a 3/3 and Pull for 5)
and `TestEndStepDrawRoomStillDevelopsBesideAFullHand`. The arena seats the
switch off as `heuristic-noeotdrawroom`.

`Config.HoldAttackBounce` (`attack_bounce_hold.go`). `holdCards` knew
draws, held removal, shields and counterspells, not an attackers-only
sweep: Aetherize declares no `survive`, `protect` or `prevent`, and
answers nothing in the bot's own main phase, so the turn plan spent its
mana (C 11000: Thought Vessel at the leftover bar, then 25 damage from an
Elemental swarm). It is now a hold card while an opponent can attack for
the bot's life (the reach the shield's hold reads), at the shield's
lethal chance and save. Against a board that cannot kill the bot it is
none. Pinned by `TestAetherizeIsHeldAgainstALethalAttack`. The arena
seats the switch off as `heuristic-noattackbouncehold`.

The branch was first queued as `feat/bot-r11-holds3-1` and returned: it
conflicted with #7012's `Config.EndStepDrawEdge` in `holdup.go`. Carried
onto develop `2908e671d` as `feat/bot-r11-instant5-1`, the two prices are
combined as one reason: a held draw's value is the larger of its
end-step room price and the edge over its plain price (`endStepEdge`),
not their sum. Summed, `judged-0dcc07de-1350-s3` turned into a new miss
(Pull from Tomorrow X=5 held for 7 of 8 mana, +3.90, over Read the Bones
then Divination, +3.00, with Mana Drain in hand); with the larger of the
two it passes again.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2908e671d` plus this change, 2026-12-21
UTC. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups. Head to head runs seat two chairs of each.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noeotdrawroom`: curated table A, M1, M4, M7, M8 (the draw-instant decks) | 81000–81005 | 60 | 30 / 30, 50.0% (37.7–62.3), Elo +0 | 0 current, 0 baseline, 30 split |
| head to head against `heuristic-noattackbouncehold`: curated tables C and A, M4, M8 (the Aetherize decks) | 82000–82005 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 current, 0 baseline, 24 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 current, 6 pinned, 12 split |
| the same deals, develop `2908e671d` | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 current, 6 pinned, 12 split |
| strength suite | | 1036 positions | 901, as develop (no new miss); the pin 455 | |

Against the pin every game has develop's winner; two M7 games ended on
another turn. Both windows are rare and the games cannot tell; the
switches are kept for the clearly wrong decisions they remove
(`TestEndStepDrawIsPricedThroughTheNextTurn`,
`TestAetherizeIsHeldAgainstALethalAttack`), with no regression in games
or the suite.
