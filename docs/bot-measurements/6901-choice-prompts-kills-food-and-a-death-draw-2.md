# Choice prompts: kills, Food and a death draw (#6901, S75)

Found by #3615's round-11 judged study: three choice prompts answered by
the first option.

- `Config.DamageByKills` (`damage_kills.go`): a combat damage division of
  the bot's attacker (CR 510.1c) is priced by the blockers it gives lethal
  damage, each at its removal price, an anthem lord ("Other Vampires you
  control get +1/+1") with the bonus it gives its controller's creatures of
  that type. Five damage now kills Legion Lieutenant, not a Vampire token
  (`judged-84351bed-1779-s1`).
- `Config.FoodByLife` (`food_treasure.go`): "a Food or a Treasure" weighs 3
  life at `MarginalLife` against one mana, a mana source's worth while the
  hand or command zone holds a card the bot's sources cannot cast yet, half
  that otherwise. At 8 life under Sheoldred with mana to spare the bot
  takes the Food (`judged-2b2f7add-2178-s0`).
- `Config.SacrificeDiesCredit` (`sacrifice_dies.go`): a sacrificed creature
  with a dies row costs its body less what the row pays (Solemn
  Simulacrum's draw at the Hand weight), and a land costs a mana source more
  while a card in hand or the command zone waits on mana. Korvold eats
  Solemn, not a Mountain, with Ureni (8) in hand and The Ur-Dragon (9) in the
  command zone on seven lands (`judged-ad052ef7-1306-s1`).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `1b2cd33d4` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-ignoreward`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| strength suite | | 1004 positions | 804 (+2; no new miss), the pin 443 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.
| head to head against `heuristic-flatdefenders`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| head to head against `heuristic-flatchoices`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 52 / 20, 72.2% (61.0–81.2), Elo +166 | 17 / 1, 18 split |
| strength suite | | 1004 positions | 805 (+3; no new miss), the pin 443 | |

An exact mirror head to head. It is kept for the clearly wrong decisions it
removes.
