# Readings for Un text (S82 GAP9 Q23)

The owner adopted these readings on 2026-12-07 for #6479 (GAP9 plan, owner
answer Q23 (a)). Each card below has one plain reading where its printed text
admits two or names something C2 has not defined. Every card built under one
of them names its reading in a one-sentence caveat. The text of each reading is
the planner's, word for word from `s82/GAP9PLAN.md` on `work/s82-cards`.

## The Sabertooth Wizard

"If you can't choose a creature card this way" is read literally. You get a Treasure when, after the mill, your graveyard holds no creature card whose name begins with "The". A planeswalker card may still be chosen and returned.

## First Officer (Rank)

"activate another player's rank ability" means once this turn, as though you controlled it, paying its cost. This needs activation from another player's command zone (protocol and client).

## The Archenemy's Charm

the chosen scheme comes from the catalog, outside the game, and is set in motion by its caster under ADR 0231's rules even when the caster is not the archenemy. Afterwards it leaves the game, since there is no scheme deck to return it to.

## Mojave Desert

"that player" in the chaos ability is the player for whom chaos ensues.

## Power Struggle

"the same type" is the card type rolled for the first target (artifact, creature or land). The second target must have that type.

## Interrogation Robot

"hasn't been chosen" is scoped to this object for this game. The copy is the named half of the five-way split card, cast as that half.

## Concert Kaboomist

on your own turn, "since the beginning of your last turn" counts from the start of the current turn.

## Guilded Lotus

pledge happens as the permanent enters, once per player per game, as their reminder text says ("if you haven't already this game").

## Guildmark

pledge happens as the permanent enters, once per player per game, as their reminder text says ("if you haven't already this game").

## Ral, Smitten with Order

the −8's flashback and storm stay with each card as it is cast from the graveyard. The granted storm works on the stack, the way a granted flashback does.

## Preston's Stage

a creature spell cast with the granted flash counts as "a spell with flash".

## Seek Bolas's Counsel

outside Planechase, the planeswalk mode puts Pools of Becoming face up in the command zone as the current plane, with no planar deck and no planar die, as the reminder text allows. In a Planechase game it planeswalks normally. Pools of Becoming must be a catalog card (S8-07).

## Oddric, Lunar Marquis

a creature granted devoid is colourless from the grant's timestamp. Ingest becomes a grantable keyword, converting the ingest cards as flanking was converted in #5784.

## Ass Whuppin'

"in any game you can see from your seat" is this game. Silver-bordered comes from Scryfall's `border_color`, acorn from its security stamp.

## Q27

The owner adopted the GAP10 planner's readings on 2026-12-08 for #6479 (GAP10
plan, owner answer Q27 (a), New Magic Game Plus excluded). The text of each is
the planner's, from `s82/GAP10PLAN.md` on `work/s82-cards`.

### The Faction Dragon

A faction is a watermark with a fixed colour set: the ten Ravnica guilds, the five Alara shards, the five Tarkir clans and the five Strixhaven colleges. Its mana cost is one coloured symbol of each of that faction's colours (the Abzan example). The faction is a deck-list choice (S9-07) and the watermark comes from `PrintedFacts.Watermark`.

### Barce, Friend Finder

"It replaces one of your commanders": the dead creature goes to your command zone and becomes your commander even if another player owns it (ownership does not change). The replaced commander stops being a commander; if it is in the command zone it goes to its owner's graveyard. Commander tax and commander damage are counted per commander, so the new one starts at zero.

### Circus of the Sun

"Whenever one or more creatures you control with flying deal combat damage to a player, you may return it to your hand": "it" is each such creature. For each, you may return it; if you do, you draw cards equal to its power. The Performer tokens are S9-01 rows.

### Event Horizon

"Nonbasic lands are Wastes": each nonbasic land loses its land types and abilities, is named Wastes and has "{T}: Add {C}". It does not become basic.

### Pippa, Duchess of Dice

"Reroll any die (Activate only any time it makes sense)" rerolls one die roll while S8-04's modify window for it is open, as Goblin Bookie does; the Die token is an S9-01 text-defined row whose P/T is the result when it is created, and a reroll does not change a Die token already made.

### Saga of Krark Losing His Thumb

"Flip a coin with them. The loser of the flip ...": you flip; if you lose, you are the loser, and if you win, the target opponent is. Flip Ahead replaces each lore counter with a flip (a counter replacement that parks on the coin door of S10-07).

### Wrath of Sod

"{T}: Add one mana of this card's color": a multicoloured land adds one mana of any one of its colours, and a colourless one adds {C}. The manabond counter keeps the creature a land with only that ability for as long as the counter stays.

### The Kami Knight

"Bonuses conferred by equipment" are the parts of an attached Equipment's equipped-creature effects that raise power or toughness or grant a keyword or an ability; restrictions and penalties are not bonuses. "Can't be goaded": goad effects do nothing to those creatures.

### Standard Procedure

"Becomes that card until end of turn" lasts while it is cast: it is cast as the chosen card (its mana cost, text and types) and stays that card on the stack until end of turn or until it leaves the stack. "Currently legal in Standard" is Scryfall's `legalities.standard` at the catalog's last refresh.

### Niv-Mizzet's Diary

"Niv-Mizzet, Firemind" means Niv-Mizzet, the Firemind (no card has the printed name; the Firemind is a catalog card). "It can't cause you to take extra turns": the copy's extra-turn effects give you no extra turn.

### Trigger Happy

The chosen triggered ability goes on the stack under your control as though its trigger event had happened with no event objects: words that refer to the event ("that creature", "that player", "that much") refer to nothing and count as 0, and an intervening "if" is checked as usual. Delayed and reflexive triggers can't be chosen.

### The Zonian Brawler

A "fighting or biting creature" is one dealing damage because a fight or bite effect told it to (the damage event tagged by its cause); combat damage does not count. The commander rule sets starting life to 30 and the minimum deck to 60 in place of Commander's numbers.

### The No Mana Bard

The replacement is per Treasure: for each Treasure a player would create, an opponent of your choice loses 2 life instead (three Treasures at once: 6 life, one opponent chosen per Treasure).

## Q26

The owner answered GAP9's Q26 (a) on 2026-12-07 for #6479 (raised by the S9-24
worker). The text is the owner answer's, from `s82/GAP9PLAN.md` on
`work/s82-cards`. Recorded here by GAP11 batch k021, which files the card Full
with this reading as its one caveat.

### Topdeck the Halls

"Decorated" (premiums, promos, alternate frames or art) is read from the printing's Scryfall data. Premium = the deck entry's foil mark (S8-39); promo = Scryfall's promo flag; alternate frame = a printing whose `frame_effects` include showcase, extendedart or inverted, or whose `border_color` is borderless, or `full_art` is true, or whose `frame` is older than its set's usual frame; alternate art = a printing whose `illustration_id` differs from the card's first printing's.

## Q30

The owner adopted the GAP11 planner's readings on 2026-12-08 for #6479 (GAP11
plan, owner answer Q30 (a)). The text of each is the planner's, from
`s82/GAP11PLAN.md` on `work/s82-cards`. Each card built under one names its
reading in a one-sentence caveat, flagged `CaveatIsReading`.

### The Fearsome Flock

"It becomes a Treasure": its artifact subtypes become Treasure (CR 205.1a: a set subtype replaces the existing ones of that set) and it gains "{T}, Sacrifice this artifact: Add one mana of any color" (the Treasure ability of CR 111.10a); it stays a noncreature artifact and keeps its other abilities.

### The Kinnan Hirer

"Activate the 5GU ability of each creature named Kinnan": each activation is a real activation and its {5}{G}{U} is paid again (CR 602.2: to activate an ability is to put it on the stack and pay its costs); one you can't pay is not activated.

### Pirk, Heroic Captain

The Spacecraft token has station (CR 702.184a) and "{6+}: flying, 2/2" (CR 721.2b), since a Spacecraft without station can never reach 6; "fully station" is reaching the highest {N+} on the Spacecraft.

### B.F.M. (Big Furry Monster), both halves

B.F.M. is one permanent made of two cards: you cast the left half and the right half together as one spell (both in hand, paying both costs), it enters as one 99/99 object represented by both cards, and when it leaves both cards go to the same zone. "If one B.F.M. card leaves the battlefield, sacrifice the other" then never has a lone half to sacrifice.

In C2 the spell is cast from the right half, the one with the mana cost ({B} fifteen times; the left half has none); the left half joins it from the same hand as it is cast. A lone half can never enter the battlefield.

### Goblin Blastronauts

"Copy the ... Attraction visit that caused you to roll that die": rolling to visit is a turn-based action that does not use the stack (CR 505.5, 701.52a), so you copy each visit ability that triggered from that roll (CR 702.159a), prize included, and may choose new targets. For a spell or ability, it is copied from last-known information if it has already left the stack.

## Q34

The owner answered Q34 on 2026-12-10 for #6479 (S82 GAP12, the
library-activation seam). Recorded here by the branch that builds the card,
`feat/s82-gap12-library-activation`. Stroopwafel Cafe is built Full under it
with no caveat.

### Stroopwafel Cafe

The Food ability of the top card of each player's library ("{2}, {T}, Sacrifice this artifact: You gain 3 life." Activate this ability from the top of the library.) is read as: pay {2}, ignore {T}, and treat "sacrifice" as putting that top card into its owner's graveyard; you gain 3 life. It is usable once per top card, any time you could activate a mana ability. The top card is a Food artifact in layer 4 while it is in the library.

In C2: the top card's owner activates it (CR 108.4). "Sacrifice" is a cost that puts the card into its owner's graveyard (not a sacrifice and not a mill), paid as the ability is activated, so the card is gone before anyone can respond and the next card becomes the Food. "Any time you could activate a mana ability" is any time the game is active, the window a mana ability has in this engine; the ability still uses the stack. "Is a Food artifact" has no "in addition to its other types", so its card types and their subtypes become Artifact and Food (CR 205.1a): a land on top is not a land there, and having no mana cost it cannot be cast from there either (CR 202.1b, 118.6).

## Q35

The owner answered Q35 on 2026-12-10 for #6479 (GAP12, The Snapstone
Wielder). The card is built with this reading and no caveat.

### The Snapstone Wielder

"During each of your turns, you can spend mana of any color equal to the number of mana counters you have": at the start of each of your turns you have a pool of N mana of any color (N = your mana counters) spendable during that turn; unspent amount is lost at end of turn; counters are not removed.

In C2 the pool is offered as a player mana ability, "add one mana of any color", usable during your turn as many times as N allows (`game/mana_counter_pool.go`). N is the number of mana counters you have when you use it, so the counter your upkeep gives you is in that turn's pool. Mana it adds empties from your mana pool as steps and phases end like any other mana (CR 500.5); what you have not yet taken from the pool waits until the end of the turn.

## Q36

The owner answered Q36 on 2026-12-10 for #6479 (GAP12, Werewhat, #5465):
where the exiled card is while it is Werewhat's back face, and where it goes
when Werewhat leaves the battlefield. Werewhat is built Full under this
reading with no caveat: the reading answers a question the card's text
leaves open, it does not change what the text says.

### Werewhat

"That card becomes this creature's back face": the exiled card stays in
exile the whole time; Werewhat's back face uses that card's face (its front
face as it sat in exile, CR 712.8a, with nightbound added); when Werewhat
leaves the battlefield the card stays in exile and Werewhat leaves alone, as
the single-faced card it is. The back face has the card's own abilities and
art, and while it is up Werewhat's mana value is its front face's (CR
712.8e).
