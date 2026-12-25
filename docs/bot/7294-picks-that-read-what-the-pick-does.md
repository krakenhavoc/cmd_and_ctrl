# Picks that read what the pick does (#7294, #7295, S75)

Two picks the engine declares nothing about, each its own switch, both
on:

- **A card exiled to be played this turn** (`Config.ImpulsePickPlayable`,
  `impulse_pick.go`). Florian, Voldaren Scion's "exile one of those cards
  (you may play it this turn)", Nahiri's Warcrafting, Case of the Burning
  Masks and the s82 gap b157 family name the card that is exiled with a
  window that closes at the end of the turn. Over the library the pick
  fell to the tutor price and took the dearest card: Demon of Fate's
  Design with two lands up over Sol Ring, The Lord of Pain with every
  source tapped over a land it could still play. A card the bot cannot
  play this turn is now worth only the take floor: a land needs the bot's
  own main phase and a land drop, a spell its untapped sources and pool,
  and outside the bot's own main phase an instant or flash. The prompt is
  matched by its `(you may play it this turn)` wording, which
  `TestFlorianQuestionCarriesTheImpulseMarker` pins. Expressive
  Iteration's prompt names the card that goes to the bottom and is not
  matched.
- **A power and toughness switch** (`Config.PriceSwitchPicks`,
  `switch_pick.go`). Inversion Behemoth's pick took the flat own-permanent
  price for each of the bot's creatures, so it switched its own
  summoning-sick Ulalek and itself to 5/2 and 9/2. Now the bot's own
  creature gains a quarter per point of power only when it can still
  attack this turn and is tougher than it is strong; one with no power
  dies to the switch and costs what losing it costs; any other costs
  0.2. An opponent's creature is worth its removal price where the switch
  kills it (power 0, or no more than its damage) and nothing otherwise.

`BaselineConfig()` turns both off. `heuristic-impulsepickraw` and
`heuristic-switchpickflat` seat today's heuristic without each.
