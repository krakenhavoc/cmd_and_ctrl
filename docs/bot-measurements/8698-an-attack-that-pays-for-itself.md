# An attack that pays for itself (#8698)

Switches: `Config.PriceAttackSacrifices` (`attack_sacrifice.go`) and
`Config.RaceSendsTriggerExtras` (`race_trigger_extra.go`). What they do is in
[docs/bot](../bot/8698-an-attack-that-pays-for-itself.md).

## Positions

| position | before | now |
|---|---|---|
| `judged-d5120688-2031-s0`: Yuma's "sacrifice a land to draw a card?" | gives up Canopy Vista (known miss) | gives up Shefet Dunes, which the label accepts. With `PriceAttackSacrifices` off, the Vista again |
| `judged-20dcac85-1830-s2`: Yuma stays home beside a race | passes (known miss) | still passes |

Both views carry, additively, what the catalog now declares of Yuma.

The second label does not hold at the bot's prices. The trigger is worth
+4.54: a card 1.20 and the Plant 4.90, less the 1.56 Shefet Dunes is worth to
the bot. The double block by Thunderfoot Baloth and Imperiosaur that kills
Yuma costs 5.02, and leaving home 0.12, so the attack is −0.60. (The issue's
estimate of +1.1 took the Dunes at 0.55, its price as one land among many.
It also has an ability, so it is not a surplus land.)

`judged-4e579655-1605-s2`, the other Yuma attack, is a different miss: Yuma is
the bot's only creature and the reserve keeps it home before anything is
priced. Its view is unchanged.

Every strength position with one of the declared creatures on the
battlefield was also run with today's declarations filled in, in memory (Yuma
55, Uro 21, Kellogg 18, Svyelun 15, Lannery Storm 14; none had any of the
others). Two choices changed: the prompt above, and in
`judged-6192784d-1223-s1` Svyelun is declared before Hakbal at the same seat,
both accepted. No position got worse, and the suite has no new miss.

## Games

`boteval arena --rotate --lockstep --oracle-text --autopass`, seeds
8698100–8698147, two arms of 48 games with the switches swapped between the
seats, so each deck plays each seed both ways.

| deck | wins with both on | wins with both off |
|---|---|---|
| otc-desert-bloom (Yuma) | 9 of 48 | 5 of 48 |
| lcc-explorers-of-the-deep | 15 of 48 | 15 of 48 |
| lcc-ahoy-mateys | 4 of 48 | 6 of 48 |
| otc-most-wanted | 22 of 48 | 20 of 48 |
| all | 50 | 46 |

No regression, and too close to call a gain. In 40 of the 48 seeds each side
won one of the two games. The new declarations are in both arms: a switch
takes off what reads them, not the rows.
