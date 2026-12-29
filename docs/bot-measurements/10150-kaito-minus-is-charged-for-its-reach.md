# Kaito's minus is charged for the reach it leaves (#10150, S75)

bot331, round 11. Branch `feat/bot-r11-bot331-2`, on develop `02bf55c8a`
(roll-up 166).

## The change

`exposed_loyalty.go`: `Config.PriceExposedLoyalty` (#7720) charged a minus
loyalty ability only when its source is a planeswalker. Kaito, Bane of
Nightmares is a 3/4 Ninja creature on its controller's turn, which replaces its
card types (CR 205.1b), so the charge never applied in the window where its
loyalty abilities are priced. `loyaltyPermanent` now also reads a permanent with
loyalty counters and a loyalty ability as a walker.

It reads `PriceExposedLoyalty`. The dedicated switch
(`ExposedLoyaltyReadsCounters`) belongs in `config_permanents.go`, which the
pricing lane holds this round, so the exact change is posted on #10150. The
measurements below used that switch in a local build.

## Tests

`TestExposedLoyaltyReadsACreatureWalker10150`: Kaito on 4 as a creature, its −2
at an opposing 1/1. Next to a 2/2 the −2 is charged; next to a 1/1 only it is
priced as with the charge off. It fails on develop and passes with `-count=20`.

## Measurements

Wide table, `--decks jund-landfall,atraxa-superfriends,group-hug,dimir-ninjas
--rotate --lockstep`, seeds 13310100–13310131, played twice: the branch in
chairs 0 and 2, then in chairs 1 and 3, so each deal is played by both policies.

| | games | branch wins | rate | Wilson 95% |
|---|---:|---:|---:|---|
| head to head | 64 | 32 | 50.0% | 38.1–61.9% |

Pairs: the branch won both 0, develop won both 0, the same deck won both 32 (28
on the same turn). 0 stalls, 0 draws.

`boteval strength --no-games` against the pin: 2830 / 3017 on develop and on the
branch, 0 new misses.

Only the Ninjas deck has Kaito, so the games can't show a gain; 4 of 32 deals
played differently. It is kept because it removes a clearly wrong price (three
−2s to 2 loyalty, each Kaito lost before its controller's next turn) with no
measured regression. The arena runs used `--no-tally`.
