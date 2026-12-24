# Golden Team Buddy

[Versión en español](README.es.md)

A desktop planner for Teamfight Tactics compositions. You pick a starting point (champions on your board and bench) and GTB suggests up to three ways to continue it and, if your bench allows it, one pivot, so you can study your options before or after a match.

GTB does not read the game client or the match in progress. It only works with the champions you enter and static data about the set.

![A level 7 board with its traits, the bench, the champion pool and the suggested variants](docs/screenshots/planner.png)

*The board and bench in the middle, the traits they activate on the left, and the suggested variants on the right. Each one shows who comes in and who goes out.*

| | |
| --- | --- |
| ![The fourth variant, a pivot around the champions on the bench](docs/screenshots/pivot.png) | ![A level 9 board, with 5-cost champions at 15% shop odds](docs/screenshots/level-9.png) |
| *The pivot: a new team built around the bench, with an equally good alternative.* | *Level 9: the champion pool is grouped by cost and shows the shop odds of the current level.* |

## Run it

You need [Go](https://go.dev/dl/) 1.25 or later, [Node.js](https://nodejs.org) 22.12 or later, and Windows 10 or 11 with [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/), which Windows 11 already includes.

```bash
git clone https://github.com/NaisuG/Golden-Team-Buddy.git
cd Golden-Team-Buddy
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails dev
```

The first run takes a little longer because it downloads the dependencies. If something is missing, `wails doctor` tells you what.

To get an executable, run `wails build`: it is left in `build/bin/`. Wails also supports macOS and Linux, but GTB has only been tested on Windows.

Then click champions to fill the board, right-click to send them to the bench, and press **Generate variants**.

## Stack

- Go and [Wails v2](https://wails.io)
- TypeScript (Vite, no framework) for the interface
- Python (standard library only) for the data pipeline

## How it works

The engine (`internal/engine`) suggests two kinds of composition:

- **Continuations** (up to three) build on the board. The first changes at most one champion, the second two and the third three.
- **A pivot**, when there are at least two champions on the bench. It is built around at least half of the bench and can drop the whole board.

Each one shows what goes out and what comes in, with an alternative when there is an equally good one.

To build them, it tries every way of choosing which champions stay and fills the remaining slots with a **beam search**: it adds one champion at a time and keeps the 10 best partial teams instead of only one, so a slower start can still win. Teams are compared criterion by criterion, moving to the next one only on an exact tie:

1. **Strength**: breakpoints actually reached, plus the cost of the champions, which weighs more at higher levels.
2. **Kept**: champions from the starting point that contribute to an active trait.
3. **Synergy**: average cosine similarity between the champions' trait vectors. These are built by hand from the trait list, they are not learned embeddings.

Only champions whose cost has at least a 5% chance per shop slot at the current level are considered, plus the ones already on the board or bench. The level is the number of champions on the board, since the game makes you fill it. The same input always gives the same output.

### Design decisions

| Decision | Why |
| --- | --- |
| Traits are all or nothing | In the game, two champions of a trait that needs three give no bonus. Partial credit led to boards full of half-finished traits. |
| Limited changes to the board | The strongest composition is useless in a match if it means selling everything you have. |
| The pivot depends on the bench | The champions you keep on the bench are what makes changing direction possible. |
| Cost counts, more at higher levels | Giving up a 4-cost for a 1-cost late in the match is a bad trade, even if it completes a trait. |
| Synergy only breaks ties | As part of a weighted sum, it could make up for a trait that never activated. |
| Board and bench are different things | Benched champions do not activate traits, and having bought one is not a commitment to play it. |
| Owned champions are never forced in | The engine can suggest replacing one, within the limit of each composition. |
| Costs under 5% in the shop are not suggested | A plan should not depend on a lucky shop. Champions you already have are always considered. |
| Every champion counts as unlocked | GTB does not model match state, and unlock conditions are met during the match. |
| Data embedded in the binary | No database and nothing to install. Only the images need a connection. |

The comments in the engine go into more detail: "Algorithm" explains how a technique works and why it was used, and "Design decision" records a choice about how the tool should behave.

### Known limits

- Every champion is treated as already unlocked. In Set 19, 32 of the 94 only appear after a condition is met during the match, so a suggestion may include one you cannot buy yet.
- The two versions of Akali can be suggested together, which the game does not allow.
- The weight of cost was set by judging the suggestions as a player, not with match data.
- Shop odds only decide which champions are considered. Among those, a more likely one is not preferred.
- A trait's value depends on the position of its breakpoint, not on its color.
- K/DA counts star levels in the game. Here each champion counts as one.
- Baron Nashor takes two team slots in the game. Here he takes one.

## Project structure

```
app.go, main.go        Wails entry point and frontend bindings
internal/catalog       Data model, loading and validation of the embedded catalog
internal/engine        Shop odds, scoring, search and board summary
internal/board         Board and bench
frontend/              Interface, with its own README
docs/screenshots/      Images for this README
scripts/etl/           Data pipeline (etl.py), trait data and tests
cmd/checkdata/         Runs the engine from the console
```

## Development

```bash
go test ./...
npm --prefix frontend test
python -m unittest discover -s scripts/etl
```

Try the engine from the console, with or without a starting board (catalog keys, e.g. `DA_Sett19`):

```bash
go run ./cmd/checkdata [-bench key,key] [key ...]
```

### Releases

There is no executable to download for now: GTB is shared as source code. The pipeline to publish one is ready in `.github/workflows/release.yml`: pushing a tag such as `v2.0.0` runs the tests, builds the Windows executable and adds it to a release with its SHA-256.

## Data

The catalog in `internal/catalog/data/` is generated with:

```bash
python scripts/etl/etl.py            # set 19, latest Data Dragon version
python scripts/etl/etl.py --offline  # rebuild from what is already in scripts/etl/raw/
```

Sources:

- [Data Dragon](https://developer.riotgames.com/docs/tft), official from Riot: champions in the set, costs, images and the list of traits.
- `scripts/etl/set19.json`, kept in this repo: the traits of each champion and the trait breakpoints. Riot does not publish them, and CommunityDragon has no data since Set 19, when TFT moved to its own client. The pages used to write and cross-check it are listed in its `sources` field.

The pipeline writes nothing if the two sources disagree (a missing or extra champion, a trait that does not exist, an unknown color). A Go test (`TestEmbeddedCatalogIsValid`) also checks the embedded catalog.

For a new set, write `scripts/etl/set<N>.json` and run `etl.py --set <N>`. If a patch changes a trait, edit that file and run it again.

## Authorship

Golden Team Buddy is my personal project: the Go application, the Wails integration, the interface and the data pipeline.

The search and scoring algorithms were developed with the help of AI, under my own design decisions: the ones in the table above, marked as "Design decision" in the code.

## Riot policies

GTB was designed around the [TFT developer policy](https://support-developer.riotgames.com/hc/en-us/articles/22698732381587-Teamfight-Tactics):

- It is meant for use outside a match: it does not read the client, the game's memory or the match state, it is not an overlay, and it does not track opponents.
- It shows several options (several compositions and their alternatives) instead of dictating a single play.
- It does not use the Riot API or API keys, does not show win rates, and is not commercial.

The policy also asks for any product that serves players to be registered on the [Developer Portal](https://developer.riotgames.com), whether or not it uses the API. GTB is not registered, so no executable is distributed.

## Legal

Golden Team Buddy isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are trademarks or registered trademarks of Riot Games, Inc.

Personal, non-commercial project.
