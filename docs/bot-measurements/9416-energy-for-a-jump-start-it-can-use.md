# Energy is paid only for a jump-start the bot can use (#9416, S75)

2026-12-28 UTC, develop plus #9393 (`7eb4a4be8c`). Switch:
`Config.EnergyBuysUsableJumpStart` (`heuristic/idle_energy_payment.go`, in
`config_bodies.go`; off = `heuristic-without:EnergyBuysUsableJumpStart`). On in
`DefaultConfig`, off in `BaselineConfig`.

A may-pay of energy whose question gives an instant or sorcery card in the
bot's graveyard jump-start is declined when the hand is empty, or when the bot
has the mana for no such card this turn, a counterspell aside. The mana is what
it has open, plus its land drop when the hand holds another card to discard.

ADR 0129's price of an energy counter is unchanged, and so is every other energy
payment. Which card Filigree Racer picks is #8178 and is not touched.

## The issue's windows

`dsc-miracle-worker, m3c-graveyard-overdrive, otc-desert-bloom, mkc-deep-clue-sea`,
seeds 9410000 and 9410001, replayed on the base.

| window | hand | switch off | switch on |
|---|---|---|---|
| 9410000, turn 7 | empty | pays | declines |
| 9410001, turn 11 | Elvish Mystic, six open lands | pays | pays |

The second is the payment after which the bot cast the Mystic instead. A cast
was open to it, so it is left alone: whether the jump-start is worth the discard
is not read.

## Suite and games

Measured with #9419 and #9420, in
[9420-x-cards-by-mana.md](9420-x-cards-by-mana.md#suite-and-games): the suite is
2773 / 2964 with and without them, and 48 games on against off went 23 / 48
(95% CI 34.5%–61.7%). They check for a large regression only and show no gain.
