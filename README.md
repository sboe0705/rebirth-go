# rebirth-go

PC implementation of a hex board game in Go using [Ebitengine](https://ebitengine.org/).
Current state: 1–4 players – you against up to 3 computer players (easy, normal or hard). Tiles are drawn at random from shuffled supplies, with scoring, castles and Scotland mission cards.

## Download

Prebuilt games from the latest release (64-bit):
[Linux](https://github.com/sboe0705/rebirth-go/releases/latest/download/rebirth-linux-amd64.tar.gz) (unpack, run `./rebirth`) ·
[Windows](https://github.com/sboe0705/rebirth-go/releases/latest/download/rebirth-windows-amd64.zip) (unpack, run `rebirth.exe`).

Or play in the browser: <https://sboe0705.github.io/rebirth-go/> (latest `main`, always a random map).

## Requirements

- Go (version see `go.mod`)
- Linux: CGO + a C compiler and X11/GL headers. Fedora:
  ```sh
  sudo dnf install gcc pkg-config mesa-libGL-devel mesa-libGLES-devel libXrandr-devel \
    libXcursor-devel libXinerama-devel libXi-devel libXxf86vm-devel alsa-lib-devel
  ```
- Windows: no further dependencies (Ebitengine needs no CGO there).

## Run & build

```sh
go run ./cmd/rebirth                 # new random map on every start
go run ./cmd/rebirth -seed 42        # reproduce a random map, tile order and computer moves (seed is shown in the window title)
go run ./cmd/rebirth -players 3      # you + 2 computer players (default: choose 1-4 on the start screen)
go run ./cmd/rebirth -level hard     # computer players: easy, normal (default) or hard
go run ./cmd/rebirth -map <name>     # loads internal/board/maps/<name>.txt, e.g. -map example or -map germany
go run ./cmd/rebirth -map <file>     # loads a map file from anywhere, e.g. -map ~/maps/mine.txt
go run ./cmd/rebirth -lax -map <m>   # also loads maps that break the map rules (problems are printed as warnings)
go run ./cmd/rebirth -simulate random,greedy,greedy   # 100 games without window between computer strategies, prints the wins
go run ./cmd/rebirth -simulate greedy,greedy -games 500 -map scotland -seed 7

./scripts/build.sh                   # vet + test + Linux and Windows builds into bin/
./scripts/build-linux.sh
./scripts/build-windows.sh           # cross-compile, also works from Linux
./scripts/build-web.sh               # browser version (WebAssembly) into bin/web/
./scripts/run-web.sh [port]          # build it and serve it on http://localhost:8080/ (needs python3)
./scripts/release.sh                 # tag and publish a new release (see below)
```

## Controls

| Input | Action |
|---|---|
| E / N / H (start screen) | computer players easy / normal / hard |
| 1–4 (start screen) | number of players: you + computer players |
| Left click | on your turn: place your tile (shown top left) on the space |
| Resize / maximize window | the board is refitted to the window |

### Tiles (`internal/board/supply.go`)

Each player has one colour set of 36 tiles: 12 food facilities, 12 energy facilities and 3 settlement tiles each with 1, 2, 3 and 4 houses.
With 4 players each set loses 3 food, 3 energy and one settlement tile each with 2, 3 and 4 houses (27 tiles).
At the start each set is shuffled and 2 tiles are set aside unused; the rest form the player's supply.
Each player holds one tile drawn at random from their supply and draws the next one after placing it.
A tile that fits nowhere on the board when it is the player's turn is discarded (the rules don't cover this).
The game ends when all supplies are empty; the points shown then are the final score.

### Players (`cmd/rebirth/main.go`)

You are player 1 (blue) and start; computer players (red, yellow, green) follow in turn order.
A computer player places its tile after a short pause; all computer players have the same level.
Each level plays a strategy from `internal/ai` (interface `ai.Strategy`, so strategies can be swapped and compared):
- **easy** – `Random`: a random allowed space,
- **normal** – `Greedy`: the space that raises its points (as if the game ended now, castles, open settlements and its own mission cards included) the most with this tile; no planning ahead, ties at random,
- **hard** – `Castellan`: like `Greedy`, but aims to hold many castles at game end: castle points count twice, by outlook – fully for a castle held with a safe lead (the free spaces around it can't overturn it), 60–90 % for a contested one, 20–40 % for one still to win.

More strategies, so far only for `-simulate`:
- `bishop` – like `greedy`, but goes for cathedrals and mission cards: an own cathedral counts as a card worth 4 points while the deck has cards, held cards count twice – fulfilled ones fully, the others up to half by how close it is to the leader.

`-simulate` plays games without window between strategies, one player per strategy in the list (1–4).
Each game gets its own seed derived from `-seed` (and a new random map unless `-map` is given); the seats rotate from game to game, so every strategy starts equally often.
The report shows per strategy the games won alone, the games won together with others (ties) and the average final points:

```
100 games, 3 players, a new random map each game, seed 42 (seats rotate every game)

  player  strategy      wins  shared  avg points
       1    random    0 (0%)       0        99.4
       2    greedy  46 (46%)       0       153.0
       3    greedy  54 (54%)       0       151.2
```
Placed tiles are filled with the owner's colour with a black border and a white icon (dark on yellow tiles); a controlled castle shows its icon in the owner's colour with a black outline.
Not modelled: the 32 neutral tiles of the 2-player game and the castle tie-break for the winner (a tie is shared).

Each player has a panel in a window corner (you bottom left, then clockwise): name, points, score parts, tiles left in supply (and a computer player's level),
and the tile in hand (yours always, a computer player's while it is placing). The player to move has a frame in their colour and a ▶ marker.
The right column lists the last 8 moves between the two right panels (as many as fit); messages appear at the bottom.
On maps with cathedrals a box above your panel lists your mission cards (see below); it grows with the cards.
The board is fitted to the area left of that column without touching the panels or the missions box; if the centered board would touch one,
it is shifted aside as little as possible before it is made smaller (`internal/layout/hud.go`).
Text uses the Go fonts (`golang.org/x/image/font/gofont`, BSD license).

Food facilities go on empty or food spaces, energy facilities on empty or energy spaces, settlement tiles on settlement spaces; one tile per space.
A facility may go on a space of the other facility type only if no free empty space and no free space of its own type is left.
The hovered space shows a preview, or a red outline if the tile is not allowed there.
Placed tiles are drawn as smaller hexagons with an icon: food with leaf, energy with lightning bolt, settlement with 1–4 houses (its settlement symbols). The placement preview shows the tile in its kind colour: food `#2e6b1f` dark green, energy `#d9822b` orange, settlement `#b0302a` red.
Space icons are drawn in a darker shade (55 %) of the space color.

### Scoring (`internal/board/score.go`)

Each panel shows the player's points as if the game ended now, split into:
- **placed** – scored when placing: a facility scores the size of its group (adjacent tiles of the same type and colour),
  a harbor or wind collector scores 1.
  A completed settlement ranks the players by their houses in it: medium 5/3, large 8/5, extra-large 12/8/5;
  a small settlement scores its houses for the player who placed it. On a tie the completing player loses,
  the other ties go by turn order after the completing player. A player alone in a settlement gets all ranks (medium 8, large 13, extra-large 25).
- **castles** – 5 per controlled castle. The first adjacent tile controls a castle; a player takes it over with the most adjacent tiles,
  or when tied for most with the most adjacent facilities among the tied players; otherwise it stays.
- **open settlements** – houses on the player's tiles in incomplete settlements.
- **missions** – fulfilled mission cards (see below).

The move log explains each placement, e.g. `You +9` with `+1 harbor` and `+8 medium settlement completed`,
or `Computer 1 +1` with `+1 food facility group of 1`, `castle taken over (5 at game end)` and `You: castle lost`.

Not scored: round tower bonuses.

### Cathedrals and mission cards (`internal/board/mission.go`)

Scotland rules (SCO p. 4, player aid): a player who places a tile next to a cathedral space puts one of their cathedrals on it
(shown as a row of dots in the players' colours) and draws the top mission card – at most once per cathedral space and player.
Cards are secret and score at game end: 5 points if fulfilled, a tie for first is enough; a Cathedral Bonus card scores 3 without a condition.
A card scores only for its owner; "most" always compares with the other players.

| Card | Counts for a player |
|---|---|
| Most food / energy groups of 3+ | own groups of 3 or more of that facility (a group of 6 is 1 group) |
| Largest food / energy facility | size of the largest own group of that facility |
| Presence in medium / large settlements | settlements of size 2 / 3 with at least 1 own tile |
| Ownership of small / medium settlements | settlements of size 1 / 2 where every space holds an own tile |
| Longest coastline | largest connected group of own tiles on coast spaces; castles, cathedrals and other spaces interrupt it |
| Most harbors | own tiles on harbor spaces |
| Most cathedrals | cathedral spaces with an own cathedral |
| Most castles | controlled castles |
| Tiles around castle Cn / cathedral Kn | own tiles next to that space (tile type and castle owner don't matter) |
| Cathedral bonus | no condition, 3 points |

Castles and cathedrals are numbered `C1…` and `K1…` in map order (by row, then column); the labels are drawn on the spaces when the window is large enough to read them.
The deck (32 cards, the rules don't give the mix) is built from the map and shuffled with the seed: each card above once,
one "Tiles around cathedral" card per cathedral, 3 Cathedral Bonus cards and random distinct "Tiles around castle" cards for the rest.
The "English border" card is not modelled (our maps have no England).

Our reading where the rules are open: a count of 0 never fulfils a card (the rules say so only for the ownership cards);
the coastline "chain" is the largest connected group; a tile next to two cathedral spaces counts for both;
a locked cathedral (2 players) gives nothing; an empty deck gives a cathedral but no card.

Your cards are listed with their current state (`+5` fulfilled, `0` not yet); hovering a card outlines the castle or cathedral it names.
Computer players' cards are hidden: their panels show the number of cards, and their points leave the missions out until the game is over.

CI (`.github/workflows/build.yml`) builds for Linux and Windows on every push and uploads the binaries as artifacts.

### Release

`./scripts/release.sh` shows the latest release tag and the commits since then and suggests the next version
(a commit with `BREAKING` → major, a subject starting with "Add" or "Remove" → minor, else patch; editable).
It checks the repo (`shellcheck scripts/*.sh`, `./scripts/build.sh`) and pushes an annotated tag `vX.Y.Z` from `main`
(`--dry-run` to try it out, `--help` for all options).
The tag triggers `.github/workflows/release.yml`, which builds `rebirth-linux-amd64.tar.gz` and `rebirth-windows-amd64.zip`
(binary, `LICENSE`, `README.md`) and publishes them as a GitHub release. The names are version-independent, so the download links above always point to the latest release.
Tags with a hyphen (e.g. `v1.0.0-rc1`) are marked as pre-releases.

## Map format

Maps are text files under `internal/board/maps/` and are embedded via `go:embed`.
With `-map <file>` (any value containing `/` or ending in `.txt`) a map is read from a file outside the repo instead, e.g. a map you keep for yourself; it is checked against the same rules.
Each line is a hex row, each character a column ("odd-r": odd rows are shifted right by half a tile).
Lines starting with `#` are comments.

Space kinds follow the Rebirth rules (Scotland and Ireland boards):

| Character | Meaning | Color | Icon |
|---|---|---|---|
| `O` | empty space (no symbol): food or energy facility | `#d6e0a8` light green | – |
| `F` | food space: food facility | `#96c878` green | leaf |
| `E` | energy space: energy facility | `#ecd57a` light yellow | lightning bolt |
| `S` | settlement space | `#d4a682` tan | house |
| `C` | castle space (no tiles) | `#a4a4ae` grey | battlements |
| `K` | cathedral space (no tiles, Scotland) | `#b89ad0` lilac | cross |
| `R` | round tower space (no tiles, Ireland) | `#8fc8c0` teal | tower |
| `s` | settlement space with harbor ("+1") | `#d4a682` tan | house + dark plus `#404040` |
| `o` / `f` / `e` | empty / food / energy space with wind collector ("+1") | as `O` / `F` / `E` | dark plus `#404040` |
| `.` / space | no space (water / off-board) | sea background `#2b5d8a` | – |

### Settlements

Adjacent settlement spaces (`S`/`s`) form one settlement, so separate settlements must not touch.
Size = number of spaces: 1 small, 2 medium, 3 large, 4 extra-large (Ireland); more than 4 is an error.
Settlement spaces are drawn with white edges (`#ffffff`).

Map rules (checked when loading and for random maps; all violations are reported with their row and column in the file, counted from 0 without comment lines; `-lax` loads such a map anyway):
- settlements have at most 4 spaces,
- harbors and wind collectors are only at the coast (space next to water),
- harbors only on settlement spaces, at most one per settlement; wind collectors never on settlement spaces,
- castles, cathedrals and round towers (`C`/`K`/`R`) are never adjacent to each other, except a castle next to a cathedral,
- the spaces not locked in 2-player games are connected, so islands are locked completely (see below).

### Spaces locked in 2-player games

In a 2-player game some spaces are covered with neutral tiles (SCO p. 2). Mark them in a second grid after a line `[2 players]`, with the same rows and columns as the map above it: `x` = locked, `.` or space = not locked. Any space can be locked, including castles and cathedrals.
The spaces that are not locked must be connected (a map rule), so islands are locked completely.

```
.OFESOO.
.FCOSSEO
[2 players]
...x....
..x..x..
```

With 2 players a locked space is drawn as a grey tile with a cross and counts as occupied by a neutral tile (the rulebook gives no details, so this is our reading):
- nobody can place there; it doesn't count as a free space for the food/energy fallback rule,
- a settlement with a locked space is completed when its other spaces are occupied and scored by its full size; the neutral tile has no houses,
- the neutral tile belongs to no player, so it counts for no one around a castle and splits facility groups,
- a locked castle can't be controlled and scores nothing; a locked harbor or wind collector can't be used.

With 1, 3 or 4 players the grid is ignored.

Castles and cathedrals are numbered (`C1…`, `K1…`, see mission cards).
They can also get a name in a section after a line `[names]` (after the `[2 players]` grid, if any), one per line: `<row> <column> <name>`, counted like the errors above.
The name is drawn on the space and shown with its number, e.g. "Tiles around castle C9 Wartburg".

```
[names]
9 5 Wartburg
14 3 Kloster Maulbronn
```

### Germany map

`-map germany` is a map of Germany with the same space counts as the Scotland map (143 spaces, 21 castles, 8 cathedrals,
19 settlements of sizes 6 × 1, 9 × 2 and 4 × 3, 8 harbors, 31 food, 31 energy and 16 empty spaces, 32 locked in 2-player games),
so it suits the players' tiles in the same way.
Its 21 castles and 8 monasteries (as cathedral spaces) are real ones, roughly where they are, with their names;
some were moved by one or two spaces so that they don't touch each other, every castle has at least 4 buildable neighbors and every space at least 2 neighbors.
The outline was generated from Germany's border (the 143 hexes that lie most inside it).
Cities are settlements (harbors at the sea ports, in Bremen and in Duisburg, the Rhine port), coal and lignite regions and Alpine hydro power are energy,
farmland is food, and the North Sea coast has wind collectors.
In 2-player games 4 border regions (Netherlands, Czech Republic, Poland, Black Forest) of 8 spaces each are locked; the rest stays connected.

## Random maps

`board.Random(seed, board.DefaultRandom)` (`internal/board/random.go`) builds a board with the space counts of the Scotland map
(`board.OptionsFrom`, read from `maps/scotland.txt`): 143 spaces, 21 castles and 8 cathedrals that are never adjacent,
19 settlements (6 small, 9 medium, 4 large) that never touch each other, 8 harbors in different settlements at the coast,
no wind collectors, 31 food and 31 energy spaces, and the rest empty.
The land is a compact random shape plus 0–2 islands of 5–7 spaces that are 1–2 rows of water off the coast and touch no other land.
For 2-player games 32 spaces are locked (as on the Scotland map): all islands completely, so the open spaces stay connected,
and the rest of the main land in 4 or 5 compact groups of similar size (sizes differ by at most 1)
that start at the coast far apart from each other, never touch, never cut the open main land apart and never lock a settlement completely.
The same seed always gives the same map.

## Structure

```
cmd/rebirth/        entry point, ebiten.Game, computer players, -simulate
internal/hex/       axial coordinates, neighbors, distance, rounding (no pixels)
internal/layout/    hex <-> pixel (pointy-top), corner points
internal/board/     Tile/Board model, map loader, embedded maps, turns (Game)
internal/ai/        computer player strategies and simulation (no rendering)
internal/render/    drawing with ebiten/v2/vector
scripts/            build and release scripts
```
