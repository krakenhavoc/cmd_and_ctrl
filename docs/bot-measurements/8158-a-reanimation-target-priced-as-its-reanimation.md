# A reanimation target priced as its reanimation will price it (#8158, bot108)

bot108 (#3615) audited graveyard recursion and reanimation, as in #8154. A
search into the bot's own graveyard (Entomb, Vile Entomber, Buried Alive,
Final Parting) priced a creature by its body (`CreatureValue`). The
reanimation that then returns it prices the same card with
`returnedPermanentValue` (#6699): its enters effect, its drain, its engine and
its landing ability. With the whole library on offer (#8154), Vile Entomber
ranked Ghalta, Stampede Tyrant (8.07) over Gray Merchant of Asphodel, which its
reanimation prices at 33.42 against a body of 3.80. That was seed 10810500,
round 15, with Exhume and Victimize in hand and the last opponent at 11.

**The change.** `Config.GraveyardPickReturnedWorth` (`graveyard_pick_worth.go`;
off is `heuristic-without:GraveyardPickReturnedWorth`) puts a worth function
on `graveyardPlan` (`graveyardPlanOf`). `graveyardPickValue` reads it for the
candidate, and the plan's `best` for the best creature already in the
graveyard, in a search (`choices.go`) and in a look that bins the rest
(`look_bin.go`). A static ability is still priced at the body, as on the
reanimation (Elesh Norn's −2/−2).

The branch is stacked on `feat/bot-r11-bot108-1` (#8154): without it, most of
the cards this price would choose are never offered.

| measurement | result |
|---|---|
| unit tests (`graveyard_pick_worth_test.go`) | with Reanimate in hand, devotion 6 and the opponent at 5, Entomb takes Gray Merchant over Craw Wurm, and takes the Wurm with the switch off. With Gray Merchant already in the graveyard, the bigger body is the new target |
| the 24 Karador games replayed (seeds 10810300+, 10810400+, 10810500+), against branch 1 | 8 games hold a graveyard search, and the picks change in 6 of them; a game diverges after its first change. Gray Merchant ×3 (over Razaketh, Dread Return, Terastodon), Noxious Gearhulk ×3 (over Razaketh twice, Dread Return), Massacre Wurm ×1. Ghalta stays the pick in the other 2. The cards binned were then returned: Persist and Dance of the Dead on Gearhulk, Dread Return on Gray Merchant, Karador casting Massacre Wurm and Gearhulk from the graveyard |
| head to head, on vs off (both with #8154), both seatings, rotation, lockstep, turn budget 60, on the three Karador lineups, seeds 10830000–015 (96 games) | 48 / 96, 50.0% (Wilson 40.2–59.8), Elo +0. Every deal split, 0 draws, 0 stalls. Noise: a few picks in one seat's games |
| `boteval strength --seeds 4` against the pin, on develop `b322d0cec` | 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 6 (5/1) / 6 split, identical game for game to branch 1 |
| suite | 2622 / 2840 (pin 860), the same as develop. One run under load reported `judged-8e410fd4-1052-s1` (Necromancy over Deadly Tempest) as a miss. That position decides Deadly Tempest with the switch on and off when asked alone, and passed on the rerun |

Kept because it removes a clearly wrong decision, with no regression in games
or the suite: binning a vanilla body over the drain or the removal the
reanimation will pay for.
