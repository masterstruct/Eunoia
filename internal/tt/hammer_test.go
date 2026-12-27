package tt

import (
	"math"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/masterstruct/Eunoia/internal/board"
	"github.com/masterstruct/Eunoia/internal/random"
)

// deterministic values from any given key
func generateValues(key uint64) (move board.Move, score int16, depth uint8) {
	// input key doesn't have high bits
	// set, so score and depth would be 0
	r := random.NewPRNG(key).Next()

	return board.Move(r >> 48), int16(r >> 32), uint8(r >> 24)
}

func TestHammer(t *testing.T) {
	const (
		workers = 16
		rounds  = 100_000

		entries = 4  // how many entries will be accessed
		keys    = 16 // how many keys map to each entry - collisions
	)

	table := NewTable(1)

	// distance from one key to another
	// so they map to adjacent entries
	step := math.MaxUint64/table.totalEntries + 1

	var hits atomic.Uint64
	var wg sync.WaitGroup

	for w := range workers {
		wg.Go(func() {
			rng := random.NewPRNG(uint64(w))

			// never returns 0
			randomKey := func() uint64 {
				value := rng.Next()
				return (value%entries)*step + // select one random entry from `entries`
					(value>>32)%keys + 1 // select a colliding key from available `keys`
			}

			for range rounds {
				// random store
				key := randomKey()
				move, score, depth := generateValues(key)
				table.Store(key, move, score, int32(depth), Exact)

				// random probe
				key = randomKey()
				e, hit := table.Probe(key)
				if !hit {
					continue
				}
				hits.Add(1)

				if !assertEntry(t, key, e) {
					return
				}
			}
		})
	}
	wg.Wait()

	if hits.Load() == 0 {
		t.Error("no hits")
	}
}

func assertEntry(t *testing.T, key uint64, entry Entry) bool {
	t.Helper()

	// because generateValues() is deterministic,
	// entry and newly generated values should match

	move, score, depth := generateValues(key)
	if entry.Move() != move || entry.Score() != score || entry.Depth() != int32(depth) || entry.Flag() != Exact {
		t.Errorf("corrupt entry for key %#x: %+v", key, entry)
		return false
	}
	return true
}
