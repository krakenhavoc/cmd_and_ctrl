# A share of each player's life (#8333, S75)

`Config.PriceLifeShareLoss` (`life_share_loss.go`, in `config_life.go`; off in
`BaselineConfig` and as `heuristic-without:PriceLifeShareLoss`).

**What was wrong.** Dire Fleet Ravager's enters trigger reads "each player
loses a third of their life, rounded up". The row declared nothing, so the
heuristic priced the Ravager's cast as a 4/4 menace, deathtouch body and its
granted encore (Graywater's Fixer) as the copy's attack alone. In bot138's seed
13820002, round 9, the bot at 16 life had the encore for five mana against one
opponent at 26: the copy's trigger takes 9 from the opponent and 6 from the bot.
It was priced +1.20, and Aetherborn Marauder from hand (+4.20) was cast instead.

**What it does now.** The card declares `game.Purpose.EachPlayerLosesLifeShare:
3`, an additive field refused off the card and below 2. With the switch on, a
cast, a return to the battlefield (`returnedPermanentValue`) and each encore
copy are worth:

- each opponent's loss at `DamageToOpponent`, and `LethalBonus` for one it
  kills (a seat at 1 life loses its last point);
- less the bot's own loss on its life curve (`Weights.LifeCostValue`), so a
  third taken near the danger line costs more than one taken at 40.

Each player's loss is a share of their own total, read before any is lost (CR
608.2c). Encore's copies enter together, but their triggers resolve one at a
time, so each copy takes its share of what the one before left. The protocol's
`Priced` ignores the field, so every other reader prices the card as before.

In the seed's window the encore is now +3.18 (was +1.20) against the Marauder's
+4.06. The opponent's 9 less the bot's own 6 at 16 life nets +1.98, which
still leaves it below the Marauder's body, so the Marauder is cast there. Into an
opponent at 1 after combat, the encore is the kill.

Measured in
[`../bot-measurements/8333-a-share-of-each-players-life.md`](../bot-measurements/8333-a-share-of-each-players-life.md).
