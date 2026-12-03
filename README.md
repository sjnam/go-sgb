# go-sgb

[한국어](README.ko.md) | English

A project that rewrites Donald Knuth's
[Stanford GraphBase](https://www-cs-faculty.stanford.edu/~knuth/sgb.html)
(SGB) in Go, as **literate programs written in Korean with GWEB**.
The `.gw` documents are the primary artifacts: `gtangle` extracts the Go source
from them, and `gweave`+`luatex` typesets them as Korean PDF documents.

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
| | [demos/econ_order](demos/econ_order/econ_order.gw) | Near-triangular ordering of economic sectors |
| | [demos/football](demos/football/football.gw) | Finding chains of victories between teams |
| | [demos/girth](demos/girth/girth.gw) | Girth and diameter of Ramanujan graphs |
| | [demos/ladders](demos/ladders/ladders.gw) | Word ladders |
| | [demos/miles_span](demos/miles_span/miles_span.gw) | Minimum spanning trees |
| | [demos/multiply](demos/multiply/multiply.gw) | Multiplying large numbers with a multiplication circuit |
| | [demos/queen](demos/queen/queen.gw) | Queen moves |
| | [demos/roget_components](demos/roget_components/roget_components.gw) | Strong components of the Roget graph |
| | [demos/take_risc](demos/take_risc/take_risc.gw) | Multiplication and division with the RISC circuit |
| | [demos/word_components](demos/word_components/word_components.gw) | Connected components of the word graph |
| Installation test | [test_sample](test_sample.gw) | A sample of every generator (repository root) |

Each package directory has the same name as its package
(`gbflip/gbflip.gw` → package `gbflip`). Each package's `.gw` yields both the
code (`package.go`) and its tests (`package_test.go`); the demonstration
programs in `demos/` have no tests. The **GWEB** formatting hints they share
are collected in [gbtypes.gw](gbtypes.gw) at the root and pulled in with `@i`.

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
`luatex` (with `kotexgweb`) for typesetting Korean. `make twill` also needs
`gtwill` and `gtwill-refsort`.

```sh
make            # tangle + go vet + go test
make tangle     # each .gw -> .go (+ _test.go for packages)
make test       # go vet + go test
make doc        # typeset each .gw into a .pdf
make twill      # typeset each .gw as a book-style .pdf with gtwill, with a mini-index on every right-hand page
make clean      # remove generated files (keeps the .gw sources and data/)
```

The standard Go tools work as well. The `.go` files of the library packages are
already present; to build the demos too, first generate their `.go` with
`make tangle`:

```sh
go build ./...
go test ./...
go test ./<pkg> -run TestName
go vet ./...
```

## Verification

The demos' output is checked against the values Knuth published and against
`cweb-sgb/test.correct` and `cweb-sgb/sample.correct`. The root program
`test_sample` calls nearly every generator; its standard output was confirmed
to **match `sample.correct` byte for byte**, and its by-product `test.gb` to
**match `test.correct` byte for byte** (the data is read from
`/usr/local/sgb/data`).

The stray vertex ("Testing") that the original creates with `gb_typed_alloc`
just past the vertex array (`vertices[7]`) is reproduced by giving `gbgraph` an
`AllocVertex` function (the counterpart of SGB's `gb_typed_alloc`). Since
`NewGraph` reserves extra capacity in the vertex slice, this vertex is appended
in place: it can be reached through `Index` without invalidating existing
vertex and arc pointers, and `gbsave` saves it along with the rest.
