# go-sgb

A project that rewrites Donald Knuth's
[Stanford GraphBase](https://www-cs-faculty.stanford.edu/~knuth/sgb.html)
(SGB) in Go, as **literate programs written with GWEB**.
The `.gw` documents are the primary artifacts: `gtangle` extracts the Go source
from them, and `gweave`+`luatex` typesets them as PDF documents.

Knuth's own words have been kept wherever they still apply; remarks about Go, and
about the differences between this version and the original, have been added. This
is not part of the Stanford GraphBase: the original files remain the only
authoritative ones.

## Structure

The SGB is built in three layers, and the port follows the same structure.

| Layer | Package/directory | Notes |
| --- | --- | --- |
| Kernel | [gbflip](gbflip/gbflip.gw) | Random numbers |
| | [gbio](gbio/gbio.gw) | Data file input/output |
| | [gbgraph](gbgraph/gbgraph.gw) | Graph data structures |
| | [gbsort](gbsort/gbsort.gw) | Linked-list sorting |
| Generators and utilities | [gbbasic](gbbasic/gbbasic.gw) | Six standard graph generators |
| | [gbbooks](gbbooks/gbbooks.gw) | Character-interaction graphs from works of literature |
| | [gbecon](gbecon/gbecon.gw) | Flow graphs between sectors of the U.S. economy |
| | [gbgames](gbgames/gbgames.gw) | College football score graphs |
| | [gbgates](gbgates/gbgates.gw) | Gate graphs of logic circuits (RISC, multiplier) |
| | [gblisa](gblisa/gblisa.gw) | Mona Lisa pixel matrices, planar and bipartite graphs |
| | [gbmiles](gbmiles/gbmiles.gw) | Distance graphs between North American cities |
| | [gbplane](gbplane/gbplane.gw) | Planar graphs from Delaunay triangulations |
| | [gbraman](gbraman/gbraman.gw) | Ramanujan graphs (based on quaternions) |
| | [gbrand](gbrand/gbrand.gw) | Random graphs |
| | [gbroget](gbroget/gbroget.gw) | Graphs from Roget's Thesaurus |
| | [gbsave](gbsave/gbsave.gw) | Saving and restoring graphs |
| | [gbwords](gbwords/gbwords.gw) | Graphs of five-letter words |
| | [gbdijk](gbdijk/gbdijk.gw) | Dijkstra's shortest paths + priority queues |
| Demos | [demos/assign_lisa](demos/assign_lisa/assign_lisa.gw) | The assignment problem (Hungarian algorithm) |
| | [demos/book_components](demos/book_components/book_components.gw) | Biconnected components |
| | [demos/chain_bound](demos/chain_bound/chain_bound.gw) | The longest chain of football victories (not in the original SGB) |
| | [demos/econ_order](demos/econ_order/econ_order.gw) | Near-triangular ordering of economic sectors |
| | [demos/football](demos/football/football.gw) | Finding chains of victories between teams |
| | [demos/girth](demos/girth/girth.gw) | Girth and diameter of Ramanujan graphs |
| | [demos/ladders](demos/ladders/ladders.gw) | Word ladders |
| | [demos/miles_span](demos/miles_span/miles_span.gw) | Minimum spanning trees |
| | [demos/multiply](demos/multiply/multiply.gw) | Multiplying numbers by simulating a logic circuit |
| | [demos/queen](demos/queen/queen.gw) | Queen moves; the change file [queen_wrap.ch](demos/queen/queen_wrap.ch) makes the board wrap around |
| | [demos/roget_components](demos/roget_components/roget_components.gw) | Strong components of the Roget graph |
| | [demos/take_risc](demos/take_risc/take_risc.gw) | Multiplication and division with the RISC circuit |
| | [demos/word_components](demos/word_components/word_components.gw) | Connected components of the word graph |
| Installation test | [test_sample](test_sample.gw) | A sample of every generator (repository root) |

Each package directory has the same name as its package
(`gbflip/gbflip.gw` → package `gbflip`). Each package's `.gw` yields both the
code (`package.go`) and its tests (`package_test.go`); the demonstration
programs in `demos/` have no tests. The **GWEB** formatting hints they share
are collected in [gbtypes.gw](gbtypes.gw) at the root and pulled in with `@i`;
so is the text in [boilerplate.gw](boilerplate.gw), which appears on every contents page.

**The tangled `.go` and `_test.go` files of the library packages (the `gb…`
entries in the table above) are committed to the repository so that `go get`
works.** The other generated files — the `.go` of the demos and of the root
test program, and every `.tex` and `.pdf` — are not committed (see
`.gitignore`). The primary artifact is always the `.gw`; `gb…/*.go` can be
regenerated from it at any time.

## Installation and use

The packages can be used as a library right away. Because the `.go` files of
the `gb…` packages are in the repository, you do not need the **GWEB** tools.
Fetch the packages you need with `go get`:

```sh
go get github.com/sjnam/go-sgb/gbgraph@latest
```

```go
import (
    "github.com/sjnam/go-sgb/gbgraph"
    "github.com/sjnam/go-sgb/gbwords"
)
```

To add the whole module as a dependency, use
`go get github.com/sjnam/go-sgb@latest`.

## Building

You need the **GWEB** literate programming tools (`gtangle`, `gweave`) and
`luatex` for typesetting. `make twill` also needs `gtwill`, `gtwill-refsort`,
and Python 3.

```sh
make            # tangle everything, then go vet + go test
make tangle     # .gw -> .go (+ _test.go) for the library packages
make test       # go vet + go test
make doc        # typeset each .gw into a .pdf
make twill      # typeset each .gw as a book-style .pdf with gtwill, with a mini-index on every right-hand page
make clean      # remove generated files (but not the .go files of the packages)
```

The standard Go tools work as well. The `.go` files of the library packages are
already present; to build the demos too, first generate their `.go` files with
`make` (or, for a single demo, with a command like `make demos/queen`):

```sh
go build ./...
go test ./...
go test ./<pkg> -run TestName
go vet ./...
```

## Verification

The root program `test_sample` calls nearly every generator. Its standard output
**matches [sample.correct](sample.correct) byte for byte**, and its by-product
`test.gb` **matches `test.correct` byte for byte**; those are the files that Knuth
distributes with the original programs. To repeat the test, copy the files of
[data](data) into `/usr/local/sgb/data`, and say

```sh
make test_sample
go run test_sample.go > sample.out
diff sample.out sample.correct
```

The packages have also been compared with the original C programs: thousands of
graphs, with many different parameters, were generated by both and saved, and the
output of the demos was compared too. Aside from the limits that the original sets
on the use of memory, the only differences found are due to errors in the original
programs; the webs mention them where they occur.

The stray vertex ("Testing") that the original creates with `gb_typed_alloc`
just past the vertex array (`vertices[7]`) is reproduced by giving `gbgraph` an
`AllocVertex` function (the counterpart of SGB's `gb_typed_alloc`). Since
`NewGraph` reserves extra capacity in the vertex slice, this vertex is appended
in place: it can be reached through `Index` without invalidating existing
vertex and arc pointers, and `gbsave` saves it along with the rest.
