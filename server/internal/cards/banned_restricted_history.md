# banned_restricted_history.json

Every card ever banned or restricted in a sanctioned Constructed format,
keyed by Scryfall `oracle_id`, one entry per announcement that banned or
restricted it in a format, with that announcement's date and source URL.
It is the pool of Spike, Tournament Grinder's "a card you own from outside
the game that has been banned or restricted in a Constructed format"
(S82 S11-15, #6479, owner answer Q33 (a)). `banned_restricted_history.go`
embeds it; `cards.EverBannedOrRestricted(oracleID)` is the one reader.

## Shape

```json
{
  "built": "2026-11-23",
  "history_source": "https://github.com/taw/magic-search-engine/blob/<sha>/index/banlist_history.json",
  "formats": ["alchemy", "brawl", ...],
  "cards": [
    {"oracle_id": "...", "name": "Skullclamp", "entries": [
      {"format": "standard", "status": "banned", "date": "2004-06-20",
       "source": "http://www.wizards.com/default.asp?x=dci/announce/dci20040601a"}
    ]}
  ]
}
```

`status` is `banned`, `restricted`, `banned_as_commander` (Commander's old
"banned as a general") or `banned_as_companion` (Lutri). `date` is empty
only for a format's first list whose start date is not recorded; `note`
then says so. `TestBannedRestrictedHistoryParsesAndEveryEntryIsSourced`
holds the shape: every entry names a listed format, a status, a date or a
note, and a source URL.

## Sources

1. **The announcement history** kept by mtg.wtf, the search engine at
   [github.com/taw/magic-search-engine](https://github.com/taw/magic-search-engine)
   (MIT licence, copyright Tomasz Wegrzanowski). Its
   `search-engine/lib/ban_list/<format>.rb` files record each banned and
   restricted change by date with the Wizards announcement that made it
   (magic.wizards.com, the old wizards.com DCI announcement pages, and
   web.archive.org copies of them; the Commander Rules Committee's posts
   on mtgcommander.net and Twitter before Wizards took the list over).
   Its `bin/export_banlist_history` writes them all to
   `index/banlist_history.json`, which this file is built from. An entry
   whose announcement has no URL in that history points at the line of
   the `.rb` file that records it (192 entries, mostly the 1994–1999
   lists).
2. **Scryfall's current legalities** as a floor: a card banned or
   restricted today (Scryfall bulk data of 2026-11-23, `all-cards.json.gz`
   on `work/s82-cards`) in a listed format, with no entry for that format
   in the history, is added with that date and Wizards' current list
   (https://magic.wizards.com/en/banned-restricted-list) as its source.
   72 entries come from here, all Conspiracy cards, which Wizards bans by
   card type rather than by name.

The name in each history row is matched to an `oracle_id` through the
Scryfall dump: the full card name first, then a face's name (a split or
double-faced card), and Unfinity's lettered Attraction variants
("Scavenger Hunt (a)" to "(f)") to every variant of that name.

## Formats

Wizards' sanctioned and run Constructed formats: Standard, Pioneer,
Modern, Legacy (with Type 1.5 before it), Vintage (Type 1), Pauper,
Extended, the block formats with a ban (Ice Age, Mirage, Tempest, Urza,
Masques, Mirrodin, Innistrad), MTG Arena's Historic, Timeless, Alchemy,
Brawl (Historic Brawl), Standard Brawl and Competitive Brawl, and
Commander. Left out as community formats: Duel Commander, Premodern,
Penny Dreadful, Old School, PreDH, Oathbreaker, Gladiator and Pauper
Commander. Alchemy's "conjurable" and "specialized" markings are not bans
and are left out; so is every unban (the ban before it is already listed).

## Coverage (built 2026-12-10 from the history at commit date 2026-12-10)

603 cards, 1,330 entries. Cards per format: Legacy 313, Vintage 300,
Pauper 138, Commander 111, Historic 97, Standard 72, Modern 69, Extended
43, Brawl 40, Pioneer 37, Standard Brawl 17, Competitive Brawl 14,
Mirrodin Block 10, Urza Block 7, Alchemy 5, Timeless 5, Ice Age Block 3,
Innistrad Block 2, Masques Block 2, Mirage Block 1, Tempest Block 1. The
newest announcement in the history is 2026-11-30.

Known gaps:

- **Not cross-checked against Wizards or MTG Wiki directly.** The cloud
  run that built it could not reach magic.wizards.com, mtg.wiki or
  api.scryfall.com (the session's network policy refused them). Each
  entry's URL is the history's; a spot check against Wizards' pages is
  still to do.
- **Explorer** (MTG Arena, 2022–2025) has no list of its own here. Its
  bans were Pioneer's plus a few Arena-only ones, which the history does
  not record separately.
- The mtg.wtf history notes that its 1994 Vintage list "doesn't quite
  agree" with MTG Wiki's timeline, and that seven early Type 1 entries sit
  on the first list because the date they were added is not recorded.

## How to update it

After a banned and restricted announcement (and after the next Scryfall
refresh, so the new cards are in the dump):

```sh
git clone --depth 1 https://github.com/taw/magic-search-engine /tmp/mse
# its index/banlist_history.json is checked in; to regenerate it run
# (cd /tmp/mse && ruby bin/export_banlist_history index/banlist_history.json)
python3 -I scripts/build-banned-restricted-history.py \
    /tmp/mse data/scryfall/default-cards.json \
    server/internal/cards/banned_restricted_history.json <bulk file date>
cd server && go test ./internal/cards/ -run 'BannedRestricted|BannedOrRestricted'
```

The script stops on a history format it has not classified (add it to
`TAW_FORMATS` or `SKIPPED_TAW`) and on a card name the dump does not have
(a new card: refresh the dump first). If the history lags an
announcement, add the rows by hand with the announcement's URL and date,
and say so in the commit.
