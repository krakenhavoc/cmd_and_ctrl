# A delayed flicker of the bot's own permanent is priced by what it repeats (#8029, S75)

`Config.OwnDelayedFlickersPriced` (`flicker_later.go`; off =
`heuristic-without:OwnDelayedFlickersPriced`), bot238. Venser, the
Sojourner's +2 now declares `FlickersLater`. The bot's own pick of a delayed
flicker kept the flat own-permanent price, so the +2 tied Peregrine Drake,
Thraben Inspector, a Forest and the bot's own Clue token at +1.70 (bot80,
seed 9 turn 5). With the switch it is priced as `ownFlickerValue` prices a
flicker at once: a token costs what it is worth, a pick with an enters
trigger gains what that trigger does again, and one with nothing to repeat
gains nothing.

`TestOwnDelayedFlickerRepeatsEnters` (Venser's +2 at Cloudblazer, not a Clue
or a Mountain) fails with the switch off; `TestOwnDelayedFlickerOfATokenCostsIt`
keeps the +2 off the Clue.

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:OwnDelayedFlickersPriced`, a local list (atraxa-superfriends with Venser, Roon of the Hidden Realm, Cloudblazer, Peregrine Drake, Thraben Inspector, Mulldrifter, Wood Elves, Sea Gate Oracle, Kor Skyfisher and Coiling Oracle swapped in; not committed) beside lcc-explorers-of-the-deep, otc-desert-bloom, m3c-graveyard-overdrive and beside dsc-jump-scare, otc-most-wanted, blc-peace-offering, seeds 8029100–8029115, both seatings, lockstep | 64 | 33 / 64 decided, 51.6% (39.6–63.4), Elo +11, deal pairs 1 / 0 / 31 split, 0 stalls |
| `boteval strength --tables precon --seeds 4 --seed 7992000`, develop `f4e4bc1b9` then this branch | 48 | both 30 / 48, 62.5% (48.4–74.8), Elo +89, pairs 8 / 2 / 14 |
| suite | 2958 | 2764 on both (pin 909), the same missed list |

The games can't tell the change from noise, as expected of a card one deck in
four carries. It is kept because it removes a clearly wrong pick (a token the
flicker destroys) with no regression in the games or the suite.
