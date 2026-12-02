# S82 GAP6 seams: Mystery Booster 2 playtest cards (#6479, #5465)

Same rules as s82/SEAM5.md (read it) with group letters E-H and branches `feat/s82-seam6-<group>-<slug>`; trailers `Issue: #5465` and `Refs #6479` in the body. These are playtest cards with one-off mechanics: each is a real printed card and must work, Full, no caveats. Where a mechanic needs something the game has no concept of (teams, sideboards, a match), build the smallest honest model of it in the engine; stop only where it truly needs an owner decision or protocol + client work, and then name the decision. Notes after each card are the GAP5 worker's words for the missing piece.

## Group E

- A Girl and Her Dogs (9dffded8-b11f-4460-97f0-f847dc92e41f), #5465: "create a 1/1 white legendary Dog creature token and name it" needs a player-chosen (free-text) name for a created token, and the legend rule then reads it; no such seam exists.
- Blurry Visionary (37c09de4-7cc3-457e-9471-e9a9fc73339d), #5465: sleeving two library cards together into a modal double-faced card is a physical-card action with no engine form.
- Built Bear (9a422c31-817d-4a86-b54b-720de3a4c50d), #5465: legacy is a deck-building point system whose choices (keywords, mana ability, size, enters draw) are made out of the game and change the card's abilities; no way to carry a per-card deckbuilding choice into a game.
- Cleaver Blow (fd92bb50-de99-4f07-ad61-defc4b68515c), #5465: multicleave, an additional cost that removes the bracketed words from the spell's text for each payment; no seam rewrites a spell's text by payments.
- Essence of Ajani (115e3d3a-1625-4cb7-b988-6addcbac6713, #5465): an Emblem-layout card that is cast as a spell and put into the command zone as it resolves. No seam casts an emblem card.
- Friarball (141fb212-6115-4590-8807-5f2c1af091d2, #5465): coststorm needs a per-turn tally of the mana values of spells cast and lands played (additive snapshot field) and a copy-per-distinct-value cast trigger; not contained.
- Hish of the Snake Cult (0f15dd1b-3d32-4d58-ba46-957f108ae677, #5465): needs poisonous N (no keyword in the engine) and daunt granted to a changed-type group ("Nagas and Serpents you control are Snakes").
- Keeper of the Crown // Coronation of the Wilds (8ba8b599-f724-4845-9169-81adf2aa6142, #5465): the {L} legendary-source mana symbol has no cost seam.
- Lutri, Pauper Otter (ffb6e274-dc19-4280-8dcd-020c5920ede2, #5465): the companion condition "no cards with a silver, gold, orange, or purple expansion symbol" needs each deck card's printings' set and border data, which the deck checker's card record does not carry.
- Magus of the Chains (401c5a8a-25f7-493a-b8d7-8679dd6949d6, #5465): a draw replacement that discards, then draws again or mills, can recurse into itself; no seam for a draw replacement that draws.
- Microscope (8dde3f91-ebc8-4de6-9261-88010e1a7c73, #5465): makes a permanent card in a graveyard a 0/0 black Germ creature in addition to its other types until end of turn, ending if it leaves the graveyard; no seam applies a layered type-changing effect to a card in a graveyard.
- Pokey, the Scallywagg (146fe477-129f-42af-825d-6e524089fd5a, #5465): replacing a coin flip with a d20 roll and the reverse.
- Rule with an Even Hand (23a31434-6923-47bb-9d6e-ae774573116e, #5465): conspiracy in the command zone with "can't attack with an odd number of creatures".
- Starting Town NPC (88309ff4-a49f-4a16-b3ac-4fc1710e5223, #5465): granting every creature card in hand a {1}{G} Adventure named Fetch Herbs, and a +1/+1 counter on creatures cast from exile.
- The Colossal Dreadmaw (549443ab-620e-433a-b782-386cb23b0052, #5465): casting creature cards "as though they were" this card, becoming it.
- Toddler's Rage (d8c850fb-dfc9-4e56-b942-5d3803629d0d, #5465): tantrum (trample for blocking) has no seam.
- Vuzzle Spaceship (e2470cf2-7640-416d-a7b6-c6c272803212, #5465): the Spaceship N mechanic (thresholds on +1/+1 counters, damage removing counters).
- Wrenn and One (7b587921-00d3-42c0-b295-b62310173390, #5465): a land that is also a planeswalker (loyalty on a land, loyalty abilities, playing it as a land); no precedent.
- Zone of Flame (b5fb9366-8541-46d8-ac4a-f80d639bbdda, #5465): an Aura that enchants a zone, and a trigger for cards entering or leaving that zone.

## Group F

- Abbot of the Sacred Meeple (9f318608-da70-438c-823a-a03b89d8c4ac), #5465: sinecure and the Monk Track, "production phases", sheep and buildings: a board-game subsystem, not rules this engine has.
- Boltfire (c17c0a21-ee10-4303-9c7f-24ba3e832a32), #5465: flashforward casts the card "from exile", but the card never says how it gets there, and "then put it on the bottom of your library" replaces the spell's destination; no such cast-from-exile alternative cost.
- Catch of the Day (9681be84-240c-4ea9-9aa0-5563c7933ceb), #5465: three independent "as it enters, choose one for each" choices that set its keyword, its attack-trigger effect and its power/toughness; no seam for per-category entry choices that define a creature's size.
- Creepy Crawler (def02469-f0da-45d1-805d-9eb68d405829), #5465: "afraid of you" needs a per-turn record of which player a Horror, Nightmare, enchantment or face-down creature you control entered or attacked; no such tally.
- Flanking Licid (36596e3b-786c-40b7-94e7-333513e393ac, #5465): printed type "Summon Licid". The type-line parser reads types "Summon" and "Licid" and never "Creature", so the card can't be a creature or be cast as one; needs a "Summon"-as-creature type-line seam.
- Glade of the Pump Spells (7bf6cb04-a987-4f8f-a070-7ba801ab01ac, #5465): a land that is played by paying its mana cost {2}{G} as the land drop; no seam for a mana cost on a land play.
- Immersturm Battlefield (63640d0d-0e67-4080-8349-f32648cf0fd7, #5465): Realm subtype and the Host ability (hosted creatures at a Realm) have no seam.
- Knight of Lost Causes (9416bfc9-53bf-4213-b6f2-bcdbb5762ad4, #5465): "way behind" needs a per-turn record of whether at any point an opponent led by 10 life, 3 creatures or 3 cards in hand; no such tally.
- Luxior, Ignited (23b10fbe-8de0-4829-ac49-6ff425acca1e, #5465): an Artifact Planeswalker Equipment whose loyalty abilities attach itself and whose bonus counts its own loyalty counters; no seam for a permanent that is both an Equipment and a planeswalker.
- Map to Lorthos's Temple (8ef14bd8-f40a-46cb-adc3-137951ad4e25, #5465): a three-objective quest with checked-off boxes that persist on the permanent; no seam for objective tracking, and the Lorthos, the Tidemaker token row.
- Phyrexian Seedling (c6ae196c-3700-48cd-ae40-b66d2995b8b6, #5465): proliferatelink, "damage dealt by this creature also causes you to proliferate that many times", has no seam.
- Processing Plant (d48c87ee-8bc0-4a50-b38f-5653e491c66c, #5465): moving a card an opponent owns from exile to its owner's graveyard, as an optional ETB choice with an else branch.
- Runed Terror (bf1a8680-7e90-4492-ac70-0ff11f9213dd, #5465): players taking phases sequentially instead of turns.
- TL;DR (071de5f6-4b88-421c-847c-14efa774268d, #5465): "has any abilities other than keywords" needs a keyword-only test over a permanent's abilities.
- The Heron Moon (4e7d4fdb-ff80-4192-a78c-78c8bce8c955, #5465): counting any opponent-owned card put into exile, and casting a copy of Emrakul, the Promised End for free.
- Toofer, Keeper of the Full Grip (d4389272-603b-4530-80c3-969fd944c52b, #5465): a 'gains card advantage' event comparing hand sizes across a spell's resolution.
- Werewhat (660ac55e-023e-4153-bfc1-42995cb9cd77, #5465): a daybound permanent whose back face is a chosen exiled card.
- Yawgmoth's Day Planner (22f5e27d-dc22-4acc-9189-c00d912c49e8, #5465): casting spells from the graveyard with only mana from life-paying abilities, and exiling every card that would go to your graveyard.

## Group G

- Alberix, the Trade Planet (69c8ec4d-d720-4607-abce-9d241ad3b00a), #5465: planet resources (exile the top five cards as the permanent's resources, move them to hand) is a new card-linked resource zone with no seam.
- Boulder Jockey (e8b11347-69ea-4703-9625-c998b45a198a), #5465: {D}, a land drop spent as mana, needs a new cost symbol paid from the land-drop count.
- Champion of the Hareish (91213e68-5a02-4a53-afd5-d317b02c5c93), #5465: a per-player "buddy list" of creature types written during the game; no per-player written list seam.
- Defender of the Queue (14a40b09-13fe-402f-97d6-e08e0b5ff764), #5465: positioning, an ordered row of the controller's creatures with left/right adjacency; no battlefield-order seam.
- Flavor Disaster (32c9411f-141d-4d35-9042-a9a0868351a1, #5465): negamorph (a morph whose turn-face-up cost puts a -1/-1 counter on it) with an enters-or-turned-face-up trigger. No negamorph seam.
- Glimpse, the Unthinkable (ab6b0048-0be6-4ff2-916e-b6a246eb765f, #5465): "can't be chosen" and "the name can't be chosen" (against any choice, including named-card and random picks); no seam.
- Intangible Vibes (f08383c6-1701-4817-9cd6-cd66e9d4119a, #5465): "All creatures are tokens" needs token-ness as a layered characteristic, and the cease-to-exist rule for those creatures.
- Kozilek, Compleated (fd0592e0-021a-450f-b0fb-e4a242dc16bf, #5465): {C/P} colourless Phyrexian mana, the cast trigger with a discard-by-difference and annihinfect (sacrifice a permanent per poison counter) have no seams.
- Madlands (f6521057-432a-4ff7-a400-3bb8d3275c27, #5465): madness on a land (discard into exile, then play it as a land for {0}, spending the land drop); no seam for playing a land from exile through madness.
- Marchesa's Surprise Party (d6541327-14ad-4617-ae75-7dfac12a9939, #5465): a secret-mission conspiracy (secretly chosen condition, reveal and collect the reward); the conspiracy seam covers hidden agenda only.
- Planeswalkerificate (a2e4b83d-efef-480f-a624-7a055d98e589, #5465): an Aura that makes a creature a planeswalker whose loyalty is its toughness and which has loyalty abilities.
- Pyromancy 101 (05cae189-f0c5-403b-9216-262ff186c92d, #5465): Teach, exiling the spell "taught" to a creature that gains "{T}: copy the exiled card, cast the copy for its teach cost".
- Snap Judgment (941d06da-96e7-4926-b042-aa7b697326fb, #5465): "the player who wins this game also wins the match" has no match model.
- Tax Taker (b58e7316-57e1-4cd7-a1d2-885a5338f951, #5465): an event for an opponent paying a tax (extra mana) from a spell or permanent you control.
- The Many Deeds of Belzenlok (db99d574-b082-4383-b7f4-70ae7b2c8a37, #5465): copying a chapter ability of a Saga card exiled from a graveyard.
- Two by Four (cf526a2c-e0db-43f6-b237-9b19e2ad4ff3, #5465): base power and base toughness counters.
- Who's That Praetor? (fdbf4121-117f-4b08-b074-68e99da58913, #5465): a random choice among named cards and a token copy of a card that is not in play.
- You Compleat Me (01ac8323-28c5-4ab6-984c-5067aacb89c5, #5465): a maximum life total (capping life at 10 for the rest of the game).

## Group H

- All-Star Kicker (9923b095-e97a-4bc1-8755-635c5064cbc8), #5465: assist kicker and "your team" passing a permanent or card to a teammate: teams do not exist.
- Brigid, Who's Seen Some Stuff (f4bf3077-b06b-4cb8-8ff4-3adf4f9da8e9), #5465: thoughtweft ("all printed keyword abilities of other creatures you control with thoughtweft") needs a layer-6 grant that reads another permanent's printed keywords; no seam reads them.
- Chea, Friend to Maybe Too Many (c3020f78-15d5-4166-a610-75522a454e0a), #5465: "Familiar spells you cast have flash" needs a cast-timing filter on "is a familiar" (ten creature types or "Familiar" in the name); game.PermissionFilter holds at most two creature types and has no name test.
- Don't Worry About It (ff57cf4a-be86-4ef6-9165-dc1e2324615e, #5465): "Enchant card in your hand", an Aura that stays on the battlefield attached to a card in a hand, costs {1} less and copies on cast. No engine seam for an Aura enchanting a hand card.
- Fludge, Gunk Guardian (f281fb62-83d8-4721-b1d1-20aab3e008cf, #5465): needs "Gunk" cards, a colourless cycling-{4} sorcery card type created into an opponent's library; no such card exists in the catalog or engine.
- Heart of a Duelist (b7608bd3-8e59-494b-a737-ee25a9b39db7, #5465): "You may draw cards from anywhere in your library" needs a draw that lets the player choose any library card, a new draw-source seam.
- Jund 'Em Out (e3051f3c-65c1-46cd-b02c-ed89b84d2768, #5465): the copy of a randomly chosen named card must be cast without paying its mana cost as the spell resolves; the collection-copy seam (CopyNamedFromCollection...) is a cast permission that lasts until the next end step, not a cast during resolution.
- Lich's Duel Mastery (04a7c544-5db7-4d9e-afb7-4ea526bf34b5, #5465): "shields" exiled face down that replace life loss, and "when it leaves the battlefield you lose the game" have no seam.
- Maestros' Totally Safe Hideout (98b264d6-897b-49d9-82c4-ce82610fa62e, #5465): "land casualty 2" (as this land enters, sacrifice a creature with power 2 or greater to create a token copy of the land); no casualty-on-a-land seam.
- Meandered Towershell (4d4b4e51-2d50-4e7c-bb3a-d193c3a20a2d, #5465): an Aura granting a triggered ability that exiles the creature and the Aura and returns both on the next turn attached and attacking; no seam for returning an Aura attached to the returning creature at a later declare-attackers step.
- Plant a Sapling // Fully-Grown Treefolk (9a847227-1b19-46a9-8f14-30b2eb0e78a4, #5465): shuffling the resolving spell into the library transformed has no seam.
- Questing Cosplayer (1cf823e6-ef87-4aea-9166-70ed5d351f28, #5465): the Questing Role token (enchanted creature has all abilities of Questing Beast).
- Spuzzem Strategist (209377f6-e958-43dc-94f6-eb4e6ac6ecc4, #5465): "You make all choices for Spuzzems you control" (another player's controller making a permanent's choices).
- Terry Pin, Turboturtle (25797228-948e-450b-ad4b-2e33c3a69b73, #5465): ignoring "Activate only as a sorcery" on all abilities has no seam (only loyalty abilities have one).
- There // They're // Their (a865ed92-d1aa-416a-b8cd-d4cef11b0fef, #5465): a three-face split card.
- Under-Construction Skyscraper (b8d7a2fb-ffc7-4f1f-8121-a7cc6b5e8fcb, #5465): a mana ability with a Scry 1 rider (only a gain-life rider exists for mana abilities); the leveler bands also set P/T, which a land must not get.
- Wormhole Warp (0b1d9312-3fef-415b-8615-2ceaf54eb858, #5465): sideboard access (revealing from an opponent's sideboard).
- Your Wish Is My Command (47a6a5e9-61a2-45a8-b2b9-90d12d16658d, #5465): casting an instant or sorcery from the sideboard, with an extra mode on modal spells.
