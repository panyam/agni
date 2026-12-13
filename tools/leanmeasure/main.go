// leanmeasure decodes one board's geometry into protoc-gen-go's structs and into the lean structs,
// and prints what each holds and costs (agni issue 2314). A check decodes a board from its stored
// parts the same way, so the numbers say what moving that code to lean would save.
//
//	go run ./tools/leanmeasure -board /tmp/pourboard/pourboard.xml
//
// make measure-lean-geom writes the pour board and runs this on it. Each row is the median of -runs
// decodes, and "held" is the heap after a forced collection with the decoded board live.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/geom"
	geomlean "github.com/panyam/agni/gen/go/agni/v1/geom/lean"
	"github.com/panyam/agni/readers/ipc2581"
	"github.com/panyam/agni/readers/kicad"
)

type sample struct {
	held, allocBytes, allocs uint64
	decode, gc               time.Duration
}

func main() {
	board := flag.String("board", "", "an IPC-2581 (.xml) or KiCad (.kicad_pcb) board")
	runs := flag.Int("runs", 5, "decodes per structs, the median of which is printed")
	flag.Parse()
	if *board == "" {
		flag.Usage()
		os.Exit(2)
	}
	wire, err := encode(*board)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s: %.1f MiB of BoardGeometry\n", filepath.Base(*board), mib(uint64(len(wire))))
	fmt.Printf("%-14s %10s %10s %12s %12s %10s\n", "structs", "held MiB", "decode ms", "allocs", "alloc'd MiB", "GC ms")
	pb := median(*runs, func() any {
		var m geom.BoardGeometry
		if err := proto.Unmarshal(wire, &m); err != nil {
			panic(err)
		}
		return &m
	})
	lean := median(*runs, func() any {
		var m geomlean.BoardGeometry
		if err := m.Unmarshal(wire); err != nil {
			panic(err)
		}
		return &m
	})
	for _, r := range []struct {
		name string
		s    sample
	}{{"protoc-gen-go", pb}, {"lean", lean}} {
		fmt.Printf("%-14s %10.1f %10d %12d %12.1f %10.2f\n", r.name, mib(r.s.held), r.s.decode.Milliseconds(),
			r.s.allocs, mib(r.s.allocBytes), float64(r.s.gc.Microseconds())/1000)
	}
}

func encode(path string) ([]byte, error) {
	f, err := os.Open(path) // #nosec G304 -- a developer tool reading the board its own -board flag names
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var b *geom.BoardGeometry
	if filepath.Ext(path) == ".kicad_pcb" {
		b, err = kicad.ReadBoardGeometry(f, filepath.Base(path))
	} else {
		b, err = ipc2581.ReadBoardGeometry(f, filepath.Base(path))
	}
	if err != nil {
		return nil, err
	}
	return proto.MarshalOptions{Deterministic: true}.Marshal(b)
}

// median decodes runs times and returns each measure's median.
func median(runs int, decode func() any) sample {
	var ss []sample
	for range runs {
		ss = append(ss, measure(decode))
	}
	pick := func(f func(sample) float64) float64 {
		vs := make([]float64, len(ss))
		for i, s := range ss {
			vs[i] = f(s)
		}
		slices.Sort(vs)
		return vs[len(vs)/2]
	}
	return sample{
		held:       uint64(pick(func(s sample) float64 { return float64(s.held) })),
		allocBytes: uint64(pick(func(s sample) float64 { return float64(s.allocBytes) })),
		allocs:     uint64(pick(func(s sample) float64 { return float64(s.allocs) })),
		decode:     time.Duration(pick(func(s sample) float64 { return float64(s.decode) })),
		gc:         time.Duration(pick(func(s sample) float64 { return float64(s.gc) })),
	}
}

// measure decodes once. gc is one forced collection with the board live, which marks every pointer
// the structs hold.
func measure(decode func() any) sample {
	base := heap()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	start := time.Now()
	v := decode()
	d := time.Since(start)
	runtime.ReadMemStats(&m1)
	held := heap() - base
	start = time.Now()
	runtime.GC()
	gc := time.Since(start)
	runtime.KeepAlive(v)
	return sample{held: held, allocBytes: m1.TotalAlloc - m0.TotalAlloc, allocs: m1.Mallocs - m0.Mallocs, decode: d, gc: gc}
}

func heap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func mib(n uint64) float64 { return float64(n) / (1 << 20) }
