# An equip isn't paid with the Treasure it replaces (#7938, S75)

`Config.EquipKeepsAttachedTreasure` (`equip_payment_attached.go`, one check
beside `idleEquip` in `moves.go`; off = `heuristic-without:EquipKeepsAttachedTreasure`).
An equip whose mana is more than the bot's untapped repeatable sources,
floating mana and unattached one-shot sources make has to crack a
Treasure attached to one of its creatures, or the equip's own source.
It is priced as an idle equip (−1.00, below passing).

**The miss.** #3615 judged62's `judged-7d858831-1571-s3`: deal 6262304,
seat 3 (lcc-ahoy-mateys), round 10. Gemcutter Buccaneer makes Treasures
Equipment with equip Pirate {1}. Every land was tapped, an untapped
Treasure was on Admiral Brass, and a tapped one was unattached. The bot
equipped the tapped one onto Brass at +0.90, paid by sacrificing the one
already there. Brass kept its +2/+0 and the bot lost a Treasure. In the
round's 24 games, 10 of the 23 Treasure equips went this way (deals
6262302, 6262304 and 6262305, all lcc-ahoy-mateys).

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on
the same seeds), rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `30cde900d` (#7907) plus this commit. Decks
come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| judged62's T3: blc-peace-offering, otc-grand-larceny, mkc-deadly-disguise, lcc-ahoy-mateys | 7938000–015 | 32 | 16 (50.0%) | 33.6–66.4 | none |
| lcc-ahoy-mateys, blc-family-matters, dsc-death-toll, m3c-tricky-terrain | 7938100–115 | 32 | 16 (50.0%) | 33.6–66.4 | none |
| **both** | | **64** | **32 (50.0%)** | **38.1–61.9** | **none** |

Elo +0. Every deal but one was won by the same chair, deck and turn in
both seatings. In 7938011 the same chair won in both seatings, on
different turns. The A,B,A,B run of the T3 table was cut short by the
host's memory limit after 11 games. Its last 5 deals were replayed with
`--seed 7938011 --games 5` and the seats and decks rotated left by one,
which puts every contestant in the chair `Order` gives it in game 11.

**Strength suite:** develop with judged62's positions, switch off, 2491 of
2760. With the switch on, 2492 of 2760 (pin 829). Only
`judged-7d858831-1571-s3` changed, and it now passes.

**What the games can't show:** the rule only acts when every repeatable
source is tapped and a Treasure is attached. That happens a few times a
game for one deck, and the Treasure it keeps didn't decide any of these
64 games. It is kept because it removes a clearly wrong decision with no
regression.
