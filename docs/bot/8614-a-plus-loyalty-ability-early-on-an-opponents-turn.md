# A plus loyalty ability early on an opponent's turn (#8614, S75)

`Config.LoyaltyOnOpponentsTurn` (`loyalty_eot.go`, in `config_timing.go`; off in
`BaselineConfig` and as `heuristic-without:LoyaltyOnOpponentsTurn`). It widens
[#6681's end-step rule](6681-a-plus-loyalty-ability-in-the-end-step.md).

**What was wrong.** Teferi, Master of Time may activate his loyalty abilities on
any player's turn. #6681 let his +1 loot (priced 1.00, under `InstantThreshold`)
clear `LeftoverThreshold`, but only in the end step, the last window of the
turn. Every earlier window of an opponent's turn passed, so a Teferi killed before
that end step lost the turn's activation. In the bot205 audit that happened on
both opponents' turns Teferi saw an upkeep of. In seed 2051006, turn 20, Ugin,
the Ineffable's −3 destroyed him in that player's main phase. In seed 2051000,
turn 23, five attackers killed him in combat on 4 loyalty.

**What it does now.** On an opponent's turn, the same bar holds in every window
with an empty stack, from the upkeep on. So the +1 is taken in the first such
window, and the loyalty it adds is there for that player's combat. The reason
still says `loyalty activation this turn`. On the bot's own turn nothing changes:
its main phase is a sorcery window, where the normal bar decides. A minus ability
keeps the normal bar.

`loyalty_eot_test.go` pins it: the +1 is taken in an opponent's upkeep, draw step,
main phase and declare-attackers step; it waits in the bot's own upkeep; and with
the switch off it waits for the end step as before.

Measured in [../bot-measurements/8614-8619-loyalty-activations-a-turn-lost.md](../bot-measurements/8614-8619-loyalty-activations-a-turn-lost.md).
