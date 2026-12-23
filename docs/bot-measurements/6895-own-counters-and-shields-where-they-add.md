# Own counters and shields where they add (#6895, S75)

`Config.PriceOwnPickGain` (`own_pick_gain.go`). Found by #3615's round-11
judged study: a trigger's pick among the bot's own creatures was priced
flat, so the first creature listed won. Summon: Ixion's last +1/+1
counters went on Ixion as chapter III resolved (`judged-3a8dc282-873-s3`),
Earthbender Ascension's counter on a 24/24 trampling Mountain over a 3/3 Ape
(`judged-84ffaaad-2469-s1`), Singer of Swift Rivers' shield counter on an
animated Forest over Hakbal (`judged-96678cbd-766-s3`). Each candidate is
now priced by what the effect adds to it, as a tiebreak under
`OwnPermanentTarget`: nothing on a Saga creature whose lore has reached its
last chapter (CR 704.5s), for a keyword grant it already has, or for growth
on a creature whose power already meets every opponent's life; a shield,
indestructible or hexproof by what losing the creature costs
(`sacrificeLoss`, the commander's recast included); otherwise its body. The
same gain is the tiebreak of a Beneficial pick. Wording that moves, kills or
fights with the pick is left alone. The three positions pass
(`TestOwnPickGoesWhereItAdds`).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| measurement | base | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-flatownpicks`, tables A–E | develop `49a28e9e7` + #6904 | 1000–1015 | 160 | 79 / 81, 49.4% (41.7–57.0), Elo −4 | 0 / 1, 79 split |
| `boteval strength` against the pin, curated | develop `1b2cd33d4` + this change | 1000–1011 | 72 | 50 / 22, 69.4% (58.0–78.9), Elo +143 | 16 / 2, 18 split |
| strength suite | | | 1004 positions | 805 (+3, the three positions; no new miss), the pin 443 | |

The head to head is a mirror within noise: one deal of 80 turned on the
policy. It is kept for the clearly wrong decision it removes.
