# One price for a land, wherever it is picked or given up (#7612, S75)

`Config.PriceLandWorth` ([bot.md](../bot.md#one-price-for-a-land-wherever-it-is-picked-or-given-up-7612-s75))
reads what a land is worth to the bot the same way at a search, a look at the
top cards, a hideaway and a sacrifice. The server also says more about a
searched land: which card a reveal land asks for, what a Reflecting Pool or a
Cactus Preserve would add, and whether a row's condition fails now.

**Suite.** 2173 to 2182 of 2639, no new miss. Eight of the nine new passes need
the switch. `judged-69a7f8ae-611-s0` (Cactus Preserve) passes on the option's
`produces_now` alone, with the switch on or off. Two frozen views gained a
field the catalog now sends: that one, and Foreboding Ruins'
`land_entry_reveals_land_types` in `judged-b07b72d9-545-s2`.

`judged-d5724ea9-1251-s2` stays a miss, because its label does not hold up. It
says Urza's Mine completes Tron for about five mana a turn. A Forest with
everything counters is already a Mine, so Urza's Tower and the Power Plant
already make their full mana, and the Mine adds {C}{C}. Simic Growth Chamber
adds {G}{U}, and the land it returns is the turn's land drop, with no other
land in hand. The two are about equal.

**Games.** Head to head against `heuristic-without:PriceLandWorth`, on three
tables whose decks hold these cards:

```
boteval strength --no-suite --current heuristic --baseline heuristic-without:PriceLandWorth \
  --tables "m3c-tricky-terrain,m3c-eldrazi-incursion,m3c-graveyard-overdrive,otc-desert-bloom;mkc-deadly-disguise,blc-animated-army,wubrg-dragons,m3c-eldrazi-incursion;m3c-tricky-terrain,otc-desert-bloom,mkc-deadly-disguise,m3c-graveyard-overdrive" \
  --seed 7612000 --seeds 8
```

| table | games | with | without |
|---|---:|---:|---:|
| tricky-terrain, eldrazi-incursion, graveyard-overdrive, desert-bloom | 16 | 8 | 8 |
| deadly-disguise, animated-army, wubrg-dragons, eldrazi-incursion | 16 | 10 | 6 |
| tricky-terrain, desert-bloom, deadly-disguise, graveyard-overdrive | 16 | 8 | 8 |
| all | 48 | 26 | 22 |

26 of 48, 54.2% (40.3 to 67.4), no stalls. Of the 24 deals, 22 split and the
switch won both seatings of the other two.

**How often it fires.** Four more games on the first table (`boteval arena`,
seed 7612500, lockstep, every decision logged) were asked again with the switch
off: 6 of 5350 decisions change, all of them basic lands picked by Cultivate or
an opponent's Path to Exile, or a land returned to Simic Growth Chamber.

So the games show no regression and cannot show a gain: the switch changes one
or two land picks a game. It is kept for the decisions it corrects.
