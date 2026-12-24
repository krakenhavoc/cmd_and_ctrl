# Arcane Bombardment's free copy (#7895, S75)

`Config.PriceGraveyardCopyCasts` (`graveyard_copy_payoff.go`, one hook in
`valueOfCast`; off = `heuristic-without:PriceGraveyardCopyCasts`). Arcane
Bombardment's trigger declared no purpose, so the turn's first instant or
sorcery was priced as if it were not there. In judged60's
`judged-de7e1a83-1994-s3` (seed 8060100, round 12, develop `bb5e82b69`) the
bot was at 9 life, with four mana open and six instants and sorceries in its
graveyard. It moved Winged Boots twice and never cast the Ponder in its hand.

The trigger now declares `cast_payoff: {spells: instant_or_sorcery,
first_each_turn: true, graveyard_copy: true}`. Those are two additive fields
on `game.CastPayoff` and `protocol.CastPayoffView`; `checkCastPayoff` counts
`GraveyardCopy` as paying. With the switch on, the turn's first instant or
sorcery adds the mean `castFromGraveyardValue` of the instant and sorcery
cards in the bot's graveyard. It adds nothing once the log shows the payoff's
source triggering this turn, or an instant or sorcery of the bot's already
cast this turn.

`TestBombardmentCopyOnItsWindow` (`internal/aiseat/suite`) stamps the
payoff on the frozen view, as a live view now carries it, and fails with the
switch off. The frozen position stays a known miss
(`known-misses/judged-de7e1a83-1994-s3.txt`).

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:PriceGraveyardCopyCasts` on judged60's T1 (dsc-miracle-worker, m3c-creative-energy, lcc-ahoy-mateys, otc-quick-draw) and T4 (blc-animated-army, mkc-deep-clue-sea, otc-quick-draw, dsc-jump-scare), both holding otc-quick-draw's Bombardment; both seatings, rotated, lockstep, `GOMAXPROCS=1`, seeds 8063100–8063115 and 8063400–8063415 | 64 | 33 / 64 decided, 51.6% (39.6–63.4), Elo +11, deal pairs 1 / 0 / 31 split, 0 draws, 0 stalls |
| `boteval strength --tables precon --seeds 4 --seed 8062000` (`GOMAXPROCS=1`), develop `a430b365a` then this branch | 48 | both 30 / 48, 62.5% (48.4–74.8), Elo +89, pairs 7 / 1 / 16: the same 48 games |
| suite | 2752 | 2400 of 2752 against develop's 2400 of 2751 (pin 821): the one new position is a known miss on its frozen view, with 0 new misses |

Bombardment is one card in one precon, so the games can't see it. The fix is
kept because it removes a clearly wrong decision, with no regression in the
games or the suite.
