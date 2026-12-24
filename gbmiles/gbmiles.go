//line gbmiles.gw:100
package gbmiles

import (
	"fmt"
	"path/filepath"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // we will use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbio"    // we will use the {\sc GB\_\,IO} routines for input
	"github.com/sjnam/go-sgb/gbsort"  // and the linksort routine
)

//line gbmiles.gw:62
const MaxN = 128 // maximum and default number of cities

//line gbmiles.gw:199
type cityInfo struct {
	kk            int64  // index of city in the original database
	lat, lon, pop int64  // latitude, longitude, population
	name          string // |"City Name, ST"|
}

//line gbmiles.gw:209
const ( // tight bounds on data entries
	minLat = 2672
	maxLat = 5042
	minLon = 7180
	maxLon = 12312
	minPop = 2521
	maxPop = 875538

//line gbmiles.gw:216
)

//line gbmiles.gw:116
func Miles(n int64, // number of vertices desired
	northWeight int64, // coefficient of latitude in the weight function
	westWeight int64, // coefficient of longitude in the weight function
	popWeight int64, // coefficient of population in the weight function
	maxDistance int64, // maximum distance in an edge, if nonzero
	maxDegree int64, // maximum number of edges per vertex, if nonzero
	seed int64, // random number seed
	dir string) (*gbgraph.Graph, error) {
	return MilesRNG(n, northWeight, westWeight, popWeight,
		maxDistance, maxDegree, seed, gbflip.New(seed), dir)
}

//line gbmiles.gw:136
func MilesRNG(n, northWeight, westWeight, popWeight, maxDistance, maxDegree, seed int64,
	rng *gbflip.RNG, dir string) (*gbgraph.Graph, error) {
	g, _, err := MilesRNGDist(n, northWeight, westWeight, popWeight,
		maxDistance, maxDegree, seed, rng, dir)
	return g, err
}

//line gbmiles.gw:160
func MilesRNGDist(n, northWeight, westWeight, popWeight, maxDistance, maxDegree, seed int64,
	rng *gbflip.RNG, dir string) (*gbgraph.Graph, []int64, error) {

//line gbmiles.gw:172
	if n == 0 || n > MaxN {
		n = MaxN
	}
	if maxDegree == 0 || maxDegree >= n {
		maxDegree = n - 1
	}
	if northWeight > 100000 || westWeight > 100000 || popWeight > 100 ||
		northWeight < -100000 || westWeight < -100000 || popWeight < -100 {
		return nil, nil, gbgraph.BadSpecs // the magnitude of at least one weight is too big
	}

//line gbmiles.gw:163

//line gbmiles.gw:184
	g := gbgraph.NewGraph(n)
	g.ID = fmt.Sprintf("miles(%d,%d,%d,%d,%d,%d,%d)",
		n, northWeight, westWeight, popWeight, maxDistance, maxDegree, seed)
	g.UtilTypes = "ZZIIIIZZZZZZZZ"

//line gbmiles.gw:164

//line gbmiles.gw:253
	nodes := make([]gbsort.Node[cityInfo], MaxN) // array of nodes holding city info
	dist := make([]int64, MaxN*MaxN)             // array of distances
	f, err := gbio.Open(filepath.Join(dir, "miles.dat"))
	if err != nil {
		return nil, nil, gbgraph.EarlyDataFault
		// couldn't open |"miles.dat"| using GraphBase conventions
		//
//line gbmiles.gw:258
//line gbmiles.gw:259
	}
	err = readCities(f, nodes, dist, northWeight, westWeight, popWeight)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = gbgraph.LateDataFault // something's wrong with |"miles.dat"|
	}
	if err != nil {
		return nil, nil, err
	}

//line gbmiles.gw:165

//line gbmiles.gw:334
	sorted := gbsort.LinkSort(&nodes[MaxN-1], rng)
	var filled int64 // the number of vertices already filled
	for j := 127; j >= 0; j-- {
		for p := sorted[j]; p != nil; p = p.Link { // the current node being considered
			if filled < n {

//line gbmiles.gw:364
				v := &g.Vertices[filled]
				v.X.I = maxLon - p.Data.lon // |x| coordinate is complement of longitude
				y := p.Data.lat - minLat
				v.Y.I = y + (y >> 1) // |y| coordinate is 1.5 times latitude
				v.Z.I = p.Data.kk
				v.W.I = p.Data.pop
				v.Name = p.Data.name

//line gbmiles.gw:340
				filled++
			} else {
				p.Data.pop = 0 // this city is not being used
			}
		}
	}

//line gbmiles.gw:166
	origDist := append([]int64(nil), dist...) // the distances, all positive

//line gbmiles.gw:380
	if maxDistance > 0 || maxDegree > 0 /*line gbmiles.gw:394*/ {
//line gbmiles.gw:395
		if maxDegree == 0 {
			maxDegree = MaxN
		}
		if maxDistance == 0 {
			maxDistance = 30000
		}
		for i := range nodes {
			p := &nodes[i]
			if p.Data.pop != 0 { // this city not deleted
				k := p.Data.kk

//line gbmiles.gw:416
				var s *gbsort.Node[cityInfo] // list of nodes containing edges from city |k|
				for ii := range nodes {
					q := &nodes[ii]
					if q.Data.pop != 0 && q != p { // another city not deleted
						j := dist[MaxN*k+q.Data.kk] // distance from |p| to |q|
						if j > maxDistance {
							dist[MaxN*k+q.Data.kk] = -j
						} else {
							q.Key = maxDistance - j
							q.Link = s
							s = q
						}
					}
				}
				sorted := gbsort.LinkSort(s, rng)
				// now all the surviving edges from |p| are in the list |sorted[0]|
				j := int64(0) // |j| counts how many edges have been accepted
				for q := sorted[0]; q != nil; q = q.Link {
					j++
					if j > maxDegree {
						dist[MaxN*k+q.Data.kk] = -dist[MaxN*k+q.Data.kk]
					}
				}

//line gbmiles.gw:406
			}
		}
	} /*line gbmiles.gw:380*/
//line gbmiles.gw:381
	for i := int64(0); i < n; i++ {
		u := &g.Vertices[i]
		j := u.Z.I
		for ii := i + 1; ii < n; ii++ {
			v := &g.Vertices[ii]
			k := v.Z.I
			if dist[MaxN*j+k] > 0 && dist[MaxN*k+j] > 0 {
				g.NewEdge(u, v, dist[MaxN*j+k])
			}
		}
	}

//line gbmiles.gw:168
	return g, origDist, nil
}

//line gbmiles.gw:273
func readCities(f *gbio.File, nodes []gbsort.Node[cityInfo], dist []int64,
	northWeight, westWeight, popWeight int64) error {
	for k := int64(MaxN - 1); k >= 0; k-- /*line gbmiles.gw:283*/ {
//line gbmiles.gw:284
		p := &nodes[k]
		p.Data.kk = k
		if k > 0 {
			p.Link = &nodes[k-1]
		}
		p.Data.name = f.String('[')
		if f.Char() != '[' {
			return gbgraph.SyntaxError // out of sync in \.{miles.dat}
		}
		p.Data.lat = f.Number(10)
		if p.Data.lat < minLat || p.Data.lat > maxLat || f.Char() != ',' {
			return gbgraph.SyntaxError + 1 // latitude data was clobbered
		}
		p.Data.lon = f.Number(10)
		if p.Data.lon < minLon || p.Data.lon > maxLon || f.Char() != ']' {
			return gbgraph.SyntaxError + 2 // longitude data was clobbered
		}
		p.Data.pop = f.Number(10)
		if p.Data.pop < minPop || p.Data.pop > maxPop {
			return gbgraph.SyntaxError + 3 // population data was clobbered
		}
		p.Key = northWeight*(p.Data.lat-minLat) +
			westWeight*(p.Data.lon-minLon) +
			popWeight*(p.Data.pop-minPop) + 0x40000000

//line gbmiles.gw:315
		for j := k + 1; j < MaxN; j++ {
			if f.Char() != ' ' {
				f.NextLine()
			}
			d := f.Number(10)
			dist[MaxN*j+k] = d
			dist[MaxN*k+j] = d
		}

//line gbmiles.gw:309
		f.NextLine()
	} /*line gbmiles.gw:275*/
//line gbmiles.gw:276
	return nil
}
