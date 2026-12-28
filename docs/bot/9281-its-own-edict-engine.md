# Its own edict engine is priced by what it takes (#9281, S75)

Grave Pact, Dictate of Erebos and Butcher of Malakir make the opponents
sacrifice a creature whenever one of the bot's dies. On an opponent's side
`edictEngineCost` prices them by the creatures they take. On the bot's own side
nothing did, so Grave Pact was a flat 1.40. At seed 11410103, round 5, beside
Teysa Karlov and two more creatures, with the opponents on 6, 4 and 2, the bot
cast Read the Bones for 1.80.

With `Config.PriceOwnEdictEngines` (on, `own_edict_engine.go`), the cast adds
what the engine's first few deaths take:

| Part | How it is counted |
|---|---|
| Deaths | the bot's cheapest creatures, at most `edictDeathCap` (3), each at 0.70. The commander, a doubler such as Teysa Karlov, and the card being cast are not counted |
| Edicts per death | the rows that see that creature, once more for each extra death trigger the bot controls |
| Taken | each opponent's cheapest creatures, a token at `TokenLossShare`, each at 0.57 and divided by the opponents still in |
| Free outlet on the battlefield | also the other 0.30 of a death, when it takes more than the creature costs. One in hand adds nothing |
| Opponents' death drains | the life the victims' deaths cost the bot. If the first death would drain it out, the engine adds nothing |
| Teammate | not an opponent; what an "each other player" row takes from one is subtracted |
| A second engine | only what it takes beyond the engines already there |

0.70 and 0.57 were measured in bot games.

**In that window** Midnight Reaper and Falkenrath Noble are the two deaths, at
two edicts each. The first takes creatures worth 15.56 and the second 9.98, so
0.70 × 0.57 × 25.54 / 3 = 3.40. The victims drain about 0.72 of it back, and
Grave Pact is 1.40 + 2.68 = 4.08.

It covers the cards whose row declares the edict: those three, and Rampage of
the Valkyries, whose row now says that it sees Angels only. Martyr's Bond and
Savra, Queen of the Golgari don't declare one, and keep the flat price.

Off (`heuristic-without:PriceOwnEdictEngines`, and `BaselineConfig()`) the
engine adds nothing. Measured in
[9281-its-own-edict-engine](../bot-measurements/9281-its-own-edict-engine.md).
