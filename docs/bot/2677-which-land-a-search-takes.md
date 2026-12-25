# Which land a search takes (#2677)

A library search scores each answer by `cardValue`, and every land is
the same flat value, so before `LandColorNeed` the bot took the first
land offered. A land now adds `LandColorNeed` (0.30) times its fit
(`landColorFit`, `card_choices.go`): for each colour its repeatable mana
abilities make (`produced`), 1/(1 + the bot's sources of that colour) if
the hand or the commander has a pip of it, and 0.1 if nothing asks for
it. So a G-hungry hand with no G source fetches Breeding Pool over
Island, a dual beats a basic that meets the hand equally, and a
missing colour beats a fourth source of one the bot has. The same score
picks a land out of a `choose_cards` look at the library.
