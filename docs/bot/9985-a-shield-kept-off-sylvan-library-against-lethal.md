# A shield kept off Sylvan Library against a lethal attack (#9985, S75)

Sylvan Library's "pay 4 life to keep it?" was priced by the life alone: 1 plus
`costValue` of the 4 life, which #9036 (`confirm_life_attack.go`) charges at the
life the next attack leaves. The card being kept was never read. In look24's
seed 2424100 (curated table 2, round 7) wubrg-dragons was on 8 life in its draw
step, with 16, 15 and 11 power across the table. Sylvan offered Teferi's
Protection, and the bot put it back on top. It died to the next swing. A card
put back is the next one drawn, which comes after the attack that kills the bot,
so the decline saved 4 life the bot was about to lose anyway.

With `Config.LifeKeepsShield` (`life_keeps_shield.go`), the keep is worth what a
shield that stops lethal damage saves (`shieldLethalSave`, as `ward_survive.go`
prices a ward whose removal keeps the bot alive) when all of these hold:

- the confirm keeps a card (`AcceptKeepsCard`), named in its prompt and in the
  bot's hand;
- the card is an instant-speed shield that prevents combat damage to the bot,
  as `heldCombatFog` reads one (`shieldSpell`, declaring `prevent`, not stamped
  `cant_cast`);
- the bot's mana pays for it, colour by colour;
- the next attack is lethal (`heldLethalReach`);
- the life paid isn't the bot's last.

Only the bot's own hand and the battlefield are read. `BaselineConfig()` turns
it off, and `heuristic-without:LifeKeepsShield` seats today's heuristic without
it in the arena.

Replayed on seed 2424100, the bot keeps Teferi's Protection, and the game then
runs into #9987: at 4 life, with Aurelia's 3 damage to each opponent on the
stack, it casts Utter End through City of Brass and dies to the trigger.

## Measurement

On develop `5e18f9b42` (roll-up 149). Of the curated and wide decks, only
wubrg-dragons (curated table 2) holds Sylvan Library beside a shield (Teferi's
Protection), so the switch is inert on the other tables by construction.

| check | result |
|---|---|
| head to head against `heuristic-without:LifeKeepsShield`, curated table 2, seeds 2426000–2426047, both seatings | 96 games, 48 / 96, 50.0% (40.2–59.8%), Elo +0; pairs 0 / 0 / 48 split, 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin | 16 / 24, 66.7% (46.7–82.0%): the same 24 games, winners and turns, as develop |
| strength suite | 2809 / 2999 on both, 0 new misses |
