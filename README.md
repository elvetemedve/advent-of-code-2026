# Advent of Code 2026

Solutions to [Advent of Code 2026](https://adventofcode.com/2026) puzzles, written in Go.

## Project structure

```
.
├── flake.nix            # Nix dev shell providing Go and gopls
├── flake.lock           # Pinned nixpkgs revision
├── go.mod               # Single Go module for all days
├── day1/
│   ├── day1.go          # Solution (package main) with a main() that reads an input file
│   ├── day1_test.go     # Unit tests for Solve()
│   ├── input_sample.txt # Small sample input
│   └── input.txt        # Puzzle input
└── day2/
    ├── day2.go
    ├── day2_test.go
    └── input.txt
```

Each day lives in its own `dayN/` directory and is a standalone `package main`:

- `dayN.go` contains the `Solve` function(s), the input loader and a `main()` that
  prints the Part 1 and Part 2 answers.
- `dayN_test.go` contains table-driven tests for the solution logic.
- `input*.txt` files are the puzzle inputs, passed to the program as its only argument.

## Setting up Go with Nix

The repository ships a flake with a development shell containing `go` and `gopls`.
You need [Nix](https://nixos.org/download) with flakes enabled
(`experimental-features = nix-command flakes`).

```sh
nix develop
```

This drops you into a shell where `go` and `gopls` are available. Check it with:

```sh
go version
```

## Running the tests

From the repository root (inside `nix develop`):

```sh
# all days
go test ./...

# a single day
go test ./day1
go test ./day2

# verbose output, with each sub-test listed
go test -v ./day1
```

## Running the solutions

Every program takes exactly one argument: the path to the input file.
Run it from the repository root:

```sh
go run ./day1 day1/input.txt
go run ./day2 day2/input.txt
```

Each prints both answers:

```
Part1 solution: ...
Part2 solution: ...
```

To try the sample input of day 1:

```sh
go run ./day1 day1/input_sample.txt
```

Or build a binary first:

```sh
go build -o bin/day1 ./day1
./bin/day1 day1/input.txt
```

Exit codes: `1` for a wrong number of arguments, `2` if the input file cannot be read or parsed.

## Input formats

| Day | Input format |
|-----|--------------|
| 1   | One integer ID per line; blank lines are ignored |
| 2   | A single line of waypoint letters (`r`, `o`, `y`, `g`, `b`, `v`) |
| 3   | A rectangular grid map of a forest, one row per line: `#` is a tree, `.` is empty ground; blank lines are ignored |
| 4   | One barcode per line, made of color letters (`r`, `o`, `y`, `g`, `b`, `v`) and `?` for an unreadable symbol; blank lines are ignored |
| 5   | A single line of space-separated buttons, each in square brackets, e.g. `[9] [*9] [/2] [1->9] [oct] [bksp]` |
| 6   | An undirected graph as one adjacency line per node: `node-neighbor,neighbor,...`; blank lines are ignored |
| 7   | One instruction per line that places a named location: `NAME is at X,Y`, `NAME is +DX,-DY from OTHER` or `NAME is between A and B`; blank lines are ignored |
| 8   | Three lines, in this order: `Seed: TEXT`, `Password start: N` and `Password length: N`; blank lines are ignored |

Day 3 example (`day3/input_sample1.txt`):

```
.#..#
.....
.....
.#..#
.....
```

Day 4 example (`day4/input_part1_sample16.txt`, first lines):

```
rgbrgbrgbr
?rv
o??v???y
??bg?v??
```

Part 1 treats each line as a separate barcode; Part 2 joins all lines into one barcode. Besides `input.txt`, `day4/` contains `input_part1_sample16.txt` and `input_part2_sample16.txt` for checking each part.

Day 5 example (`day5/input_part1_sample4268.txt`):

```
[9] [*9] [/2] [1->9] [oct] [bksp]
```

Day 6 example (`day6/input_part1_sample6.txt`):

```
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
```

Each line lists a node ID before the `-` and some of its neighbors after it, separated by commas.
Edges are undirected, so listing an edge once is enough: `7-8` also makes 7 a neighbor of 8.
Duplicate edges are merged, and node IDs need not be contiguous (ID 0 and unused IDs are simply
isolated nodes). The sample above describes this 3×3 grid:

```
4--9--2
|  |  |
1--6--5
|  |  |
3--8--7
```

Part 1 prints the center node, the node with the smallest total distance to all reachable nodes.

Day 7 example (`day7/input_part1_sample10185,13797.txt`):

```
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
```

Location names are uppercase letters. Each line places one location in one of three ways:

- `NAME is at X,Y`: at absolute coordinates (non-negative integers).
- `NAME is +DX,-DY from OTHER`: offset from another location. Each offset needs an explicit
  `+` or `-` sign, even when it is zero (`+0,-0`).
- `NAME is between A and B`: at the midpoint of two other locations.

Lines can come in any order, so a line may refer to a location that is placed further down.
Lines that `SHOVEL` doesn't depend on are ignored, even if they refer to a location that is
never placed (`G is +0,-0 from H` above). Part 1 prints the coordinates of `SHOVEL` as `x,y`;
for the sample that is `10185,13797`, the expected answer in the file name.

Day 8 example (`day8/input_part1_sample_dceacbed.txt`):

```
Seed: abcde
Password start: 60
Password length: 8
```

- `Seed` is the string the generator starts from: any characters except whitespace.
- `Password start` is the 1-based position of the password's first character in the
  generated string.
- `Password length` is the number of characters in the password.

The three lines must come in this order. Part 1 prints the password found at `Password start`;
Part 2 reads it 100,000,000,000,000 positions further on. `day8/input_part2_sample_edebcaac.txt`
has the same content as the Part 1 sample; each file name holds that part's expected answer
(`dceacbed` and `edebcaac`).
