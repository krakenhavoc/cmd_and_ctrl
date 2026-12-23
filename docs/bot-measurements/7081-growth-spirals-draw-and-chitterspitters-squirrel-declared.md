# Growth Spiral's draw and Chitterspitter's Squirrel declared (#7081, S75)

Two precon rows declared nothing the heuristic prices (#3615's fourth
precon sweep, develop `4d39eb5f7`): Growth Spiral only `value`, so its
draw counted for nothing (cast in 0 of 94 windows on m3c-tricky-terrain),
and Chitterspitter's "{G}, {T}: Create a 1/1 green Squirrel creature
token." only `makes_blocker`, so #7011's token body was not read and the
row kept the flat 0.50. Both declare them now, as Ant Queen does. Catalog
data only, so both policies read it; there is no switch.

Replaying the sweep's blc and m3c deals (20 precon-table games and the
eight decks' 56 mixed-table games, seeds as #7079's): Chitterspitter's
row is priced 1.04 and taken 12 times in 6 seat-games (develop: 7, at
0.50), Growth Spiral cast once in 46 windows (develop: 0 of 94). No game
changed winner, 74 of 76 the same winner and turn. Growth Spiral is still
priced 0.10 in the bot's main phase, so the end-step cast is what is left
(cf. #6593). Against the pin on the precon tables (seeds 62000–62003, 48
games): 34 / 14, 70.8% (56.8–81.8), Elo +154, the same as develop. The
mixed tables M1–M8 hold neither card. Strength suite 915 / 1038, as
develop.
