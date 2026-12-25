# A turned-face-up regrowth or token maker is priced (#7975)

**Change.** Den Protector declares its "when this creature is turned face up,
return target card from your graveyard to your hand" as `Purpose.FaceUp`'s
`GraveyardReturn{card, 1, to_hand}`. The kind `card` is new and is accepted
only inside `FaceUp` and only to hand. Thelonite Hermit declares its four
Saprolings (2/2 under its anthem) as creature tokens. `Config.PriceFaceUpReturns`
(`face_up_return.go`) credits the `turn_face_up` special action with the
graveyard cards of the declared kind, up to the count, at `Weights.Hand` each.
Off is `heuristic-without:PriceFaceUpReturns`.

**Why.** In data74 a face-down Den Protector (`dsc-jump-scare`, manifested,
megamorph {1}{G}) was offered its flip in 42 windows and taken in none, at +1.10
("nothing worth doing"). One window was its own end step on seed 7407301, turn 7,
with eight untapped lands and fourteen cards in the graveyard.

**Unit tests.** `TestDenProtectorFlipIsPricedByItsReturn` uses the frozen window
`free-value-781de2d1-1708-s2`, which also joins the strength suite. With the
switch on the flip is taken; with it off the bot passes.
`TestFaceUpReturnNeedsAGraveyardCard` checks that every move is priced the same
either way when the graveyard is empty.

## Games

On develop `c5efa0d51` plus this change. Two seats with the switch against two
without, rotated. Every seed was played twice with the policies' chairs swapped,
on the table `dsc-jump-scare, mkc-deadly-disguise, blc-squirreled-away,
lcc-explorers-of-the-deep`. Settings: lockstep, `--block-grace 0`, turn budget
40, 40 life, `GOMAXPROCS=1`, from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| seeds | games | switch on wins | 95% CI | pairs: on both / off both / split | stalls |
|---|---:|---:|---|---|---:|
| 7975000–011 | 24 | 12 / 24 (50.0%) | 31.4–68.6% | 0 / 0 / 12 | 0 |

Den Protector was cast face up in these deals. Thelonite Hermit was turned up
once in each seating. The result is noise, and the change is kept because it
removes a clearly wrong pass with no regression.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, seeds 1000–1003, pin
`7f9090ce8b6f`) on develop `4b2953906` plus this change: 16 / 24 (66.7%,
46.7–82.0%), Elo +120, pairs 5 / 1 / 6. That is the same as develop `c5efa0d51`
on the same seeds. The suite is 2511 / 2775 with 0 new misses (pin 836).

## Left

The face-up body of a manifested or cloaked card is still unpriced. Curator
Beastie's 6/6 reach under a 2/2 was offered in 18 windows and taken in none. The
controller's view of its own face-down permanent carries no face-up
characteristics.
