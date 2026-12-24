# Kaust stays home to turn an attacker face up (#7644, S75)

`Config.PriceFaceUpTapper` (`face_up_tapper.go`, [bot.md](../bot.md)). Kaust's
"{T}: Turn target face-down attacking creature you control face up." kept the
flat `ActivateBase` (0.50). That is under `InstantThreshold` in every combat
window, and there is no target in any other, so the bot never chose it over a
pass and attacked with Kaust instead. That is why the
[first slice](7644-an-attackers-other-jobs-at-home.md) left this position a miss.

Now the activation is worth what a free turn-face-up prompt is (#6764), halved
when the target is blocked. It waits for the declare blockers step and needs
only `PassThreshold` there. While Kaust is untapped, a face-down creature's
attack that connects is worth that much more, and Kaust pays for it when he
attacks instead.

| window | before | now |
|---|---|---|
| `judged-60db2b8c-505-s1` | Kaust attacks for 2 | the face-down Salt Road Ambushers attack, Kaust stays home |

An engine-backed test plays the whole combat: the face-down creature attacks,
Kaust turns it up after blocks, and his trigger draws the card.

| suite (2751 positions, develop `bb5e82b693`) | before | after |
|---|---:|---:|
| judged | 2006 / 2365 | 2007 / 2365 |
| all | 2392 | 2393 |
| new misses | 0 | 0 |

Head to head against `heuristic-without:PriceFaceUpTapper`, seeds 3000–3003,
3010–3013 and 3020–3023, each deal played twice with the chairs swapped:

| table | games | wins |
|---|---:|---:|
| mkc-blame-game, mkc-deep-clue-sea, mkc-revenant-recon, mkc-deadly-disguise | 24 | 13 |
| mkc-deadly-disguise twice, mkc-blame-game, mkc-revenant-recon | 24 | 12 |
| all | 48 | 25 (52%, Wilson 38–66%) |

Each combat decision of the seat with the switch, while it controlled Kaust,
was asked again of a fresh policy with the switch off. The answer changed 21
times, in 10 of the 48 games: 7 turn-ups after blocks that were a pass, 8 Kaust
attacks not made, and 6 forced-attack windows with no pass on offer, where the
bot used to turn a creature up before blocks. In 23 of the 24 deals the same
chair won whichever side had the switch. So the switch fires, and the games
show no regression, but they can't tell a small gain from none.

What it does not do:

- The row is matched by its whole text, because it declares no purpose. A
  `Purpose` for it would be better, and needs an owner decision.
- Kaust's draw is not priced: his trigger's row says "draw a card", not when.
- Skirk Alarmist (sacrifices the creature) and Ixidor (costs mana, any
  creature) keep their old price.

The Scryfall dump held only the cards of the built-in decks.
