# Evercoat Ursine's free play (#6764, S75)

#3615's round-12 study found Evercoat Ursine's "you may play one of the
exiled cards without paying its mana cost" answered "choose nothing" 7 of
7 times (seed 27703): the choose_cards prompt did not say what the pick
does, so every answer took the flat price and the empty answer, offered
first, won. The prompt now declares `choose_destination:
"play_free_exile"` (`game.ChoosePlayFreeFromExile`), and
`Config.PricePlayFreePicks` (`free_play_pick.go`) prices the pick as the
play: a land by `putGain` with a land drop left, any other card by what it
resolves into for no mana. `TestEvercoatUrsinePlaysTheBetterCard` and
`TestEvercoatUrsinePlaysALandOnlyWithADropLeft` pin the rule, and the
Ursine's engine test pins the declaration. Off in `heuristic-noplayfree`.

Develop `fcce33b6a` (roll-up 17) plus this change, 2026-12-21 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals, no
stalls. Three of the four Bloomburrow precons hold the Ursine.

| measurement | seeds | games | result | deal pairs: current / other / split |
|---|---|---:|---|---|
| head to head against `heuristic-noplayfree`, precon BLC table | 111200–111215 | 32 | 18 / 14, 56.2% (39.3–71.8), Elo +44 | 2 / 0 / 14 |
| `boteval strength --tables precon` against the pin | 111300–111303 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 5 / 5 / 14 |
| the same deals, `heuristic-noplayfree` against the pin | 111300–111303 | 48 | 24 / 24; all 48 games the same winner on the same turn | 5 / 5 / 14 |
| strength suite | | 1040 positions | 926, the pin 463, the same as develop; no position holds the prompt | |
