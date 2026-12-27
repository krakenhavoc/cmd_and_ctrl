# An attack that pays for itself (#8698, S75)

A creature's own "whenever this attacks" trigger is part of what its attack
is worth (`attackTriggerValue`, [#6795](6795-an-attack-that-bounces-off-a-blocker.md)), but
only when the catalog row says it fires on the attack. Most rows don't. The
bot kept Yuma, Proud Protector home beside a Desert it could have turned into
a card and a 4/2, because nothing in the view said the attack did that.

## What is declared

- **Yuma, Proud Protector**: the land it may sacrifice fires on the attack
  (`fires: self_attacks`, `sacrifice_payoff.of: land`), and a Desert card put
  into its controller's graveyard makes the 4/2 Plant (`fires:
  your_card_binned`, `fires_subtype: Desert`).
- **Other optional sacrifices**: Terror Ballista, Vampire Gourmand, Surtland
  Flinger, Beetle-Headed Merchants, Benthic Criminologists, Hei Bai.
- **Legends whose attack simply gives something**: Captain Lannery Storm,
  Kellogg, Astrid Peth, Michelangelo (Mutant BFF), Svyelun, Braulios (the
  draw), Uro (not the land), Boomerang, The Unbeatable Squirrel Girl,
  Slimefoot and Squee, Squee (Dubious Monarch), Brimaz, Slash, Ultron the
  Annihilator, Jedit Ojanen of Efrava, Queen Brahne (not the Wizard's ping).

Triggers with an X, a condition or a target are not declared here: no
self-attack field says how much one of those is worth.

## What reads it

- `Config.PriceAttackSacrifices` (`attack_sacrifice.go`): the attack is worth
  the best answer to the sacrifice it will offer, never below nothing, over
  the permanents of the class the row names. Every such answer, in the
  attack's price and in the prompt itself, counts what a card makes as it
  goes to the graveyard. So Yuma's prompt gives up the Desert, not a dual
  land.
- `Config.RaceSendsTriggerExtras` (`race_trigger_extra.go`): a committed race
  or attrition plan counts damage only and leaves every other creature home.
  Once its swing is declared, an attacker whose own trigger makes the attack
  worth sending goes too, when the bot's life stays above the plan's
  crack-back plus the biggest opposing power.

A row the source's own attack fires is also no longer read as what declining
a tax gives an opponent (Svyelun's ward {1} on another Merfolk), nor as a
token maker that leaves a blocker behind when it is removed.

`BaselineConfig()` turns both switches off; `heuristic-without:<switch>` seats
today's heuristic without one. Measured in
[8698](../bot-measurements/8698-an-attack-that-pays-for-itself.md).
