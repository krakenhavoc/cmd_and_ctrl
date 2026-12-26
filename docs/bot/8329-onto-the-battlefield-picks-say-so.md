# Onto-the-battlefield picks say so (#8329, S75)

Catalog only: no `Config` switch.

**What was wrong.** A `choose_cards` prompt that puts the cards it names onto
the battlefield has to declare `Destination: game.ChooseOntoBattlefield` (or
`…Tapped`, or a free cast, #2680). Without it, `puts.go`'s
`valuePutOntoBattlefield` has no opinion. A pick over the bot's own hand then
reaches `valueKeptInHand` and is priced as a discard, so the bot names nothing.
The exile readers (`exile_put.go`) and the library readers have no opinion
either. bot139's census found 92 card files whose prompt asks "onto the
battlefield" and sets no destination.

**What it does now.** 61 `ChooseCardsPrompt` literals in 61 files declare it:
49 as `ChooseOntoBattlefield` (Show and Tell, Hypergenesis, Eureka, Last March of
the Ents, Kastral, Agency Outfitter, Path of the Schemer, Green Sun's Twilight
and the rest), and 12 whose cards enter tapped as `ChooseOntoBattlefieldTapped`
(Soul of Windgrace, Thieves' Auction, Worldsoul's Rage, Winota, Arthur, Jet,
Owlbear Cub, The Joiner of Cats and others).

**Left alone.**

- Glyph of Reincarnation: its card goes to its owner, who may be another
  player.
- Scrounge: an opponent picks the card the caster gets.
- Reality Shaping and The Command Zone: #8324 declares them.
- 24 prompts on the census are yes/no or option prompts (`MayChoice`,
  `PickOption`, `MayPay`, `ConfirmPrompt`), which have no destination field.
- Elemental Teachings and Verdant Mastery use an opponent's `RevealPick`.
- Wreck and Rebuild goes through `ReturnChosenFromGraveyard`, which declares
  the destination already.

`TestOntoBattlefieldPromptsDeclareTheirDestination` (`cards/effects/tests/o`)
reads the card sources and fails when a new `ChooseCardsPrompt` asks "onto the
battlefield" with no `Destination`. The four above are on its named list.
Show and Tell's, Soul of Windgrace's and Thieves' Auction's card tests assert
the destination for the hand, graveyard-tapped and exile-tapped families.

Measured in
[`../bot-measurements/8329-onto-the-battlefield-picks-say-so.md`](../bot-measurements/8329-onto-the-battlefield-picks-say-so.md).
