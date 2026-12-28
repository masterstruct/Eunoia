package tt

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/masterstruct/Eunoia/internal/board"
)

func TestTTSizeFromMB(t *testing.T) {
	const entrySize = uint(unsafe.Sizeof(Entry{}))

	tests := []struct {
		name string
		mb   uint
		want uint64
	}{
		{
			name: "1mb",
			mb:   1,
			want: uint64((1 * 1024 * 1024) / entrySize),
		},
		{
			name: "8mb",
			mb:   8,
			want: uint64((8 * 1024 * 1024) / entrySize),
		},
		{
			name: "16mb",
			mb:   16,
			want: uint64((16 * 1024 * 1024) / entrySize),
		},
		{
			name: "2gb",
			mb:   2 * 1024,
			want: uint64((2 * 1024 * 1024 * 1024) / entrySize),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sizeFromMiB(tt.mb)
			if got != tt.want {
				t.Fatalf("%d: got %d, want %d", tt.mb, got, tt.want)
			}
		})
	}
}

func TestStoreAndProbe(t *testing.T) {
	tt := NewTable(1)
	var move board.Move
	key := uint64(42)

	tt.Store(key, move, 100, 5, Exact)

	entry, hit := tt.Probe(key)
	if !hit {
		t.Fatalf("expected hit for stored key")
	}
	if entry.key != key || entry.Score() != 100 || entry.Depth() != 5 || entry.Flag() != Exact {
		t.Errorf("got key=%d score=%d depth=%d flag=%v", entry.key, entry.Score(), entry.Depth(), entry.Flag())
	}
}

func TestProbeMiss(t *testing.T) {
	tt := NewTable(1)
	key := uint64(999999)
	_, hit := tt.Probe(key)
	if hit {
		t.Errorf("expected miss on empty table")
	}
}

func TestStoreOverwrites(t *testing.T) {
	tt := NewTable(1)
	var move board.Move
	key := uint64(7)

	tt.Store(key, move, 10, 3, Upper)
	tt.Store(key, move, 20, 6, Lower) // deeper depth - overwrite

	entry, _ := tt.Probe(key)
	if entry.Score() != 20 || entry.Depth() != 6 || entry.Flag() != Lower {
		t.Errorf("expected deeper entry to overwrite, got score=%d depth=%d flag=%v", entry.Score(), entry.Depth(), entry.Flag())
	}
}

func TestStoreKeeps(t *testing.T) {
	tt := NewTable(1)
	var move board.Move
	key := uint64(7)

	tt.Store(key, move, 20, 6, Lower)
	tt.Store(key, move, 10, 2, Upper) // four plies shallower - don't overwrite

	entry, _ := tt.Probe(key)
	if entry.Score() != 20 || entry.Depth() != 6 || entry.Flag() != Lower {
		t.Errorf("expected original deeper entry preserved, got score=%d depth=%d flag=%v", entry.Score(), entry.Depth(), entry.Flag())
	}
}

func TestStoreCollision(t *testing.T) {
	tt := NewTable(1)
	var move board.Move
	keyA := uint64(11)
	keyB := keyA + uint64(len(tt.entries)) // same index, different key

	if tt.index(keyA) != tt.index(keyB) {
		t.Fatalf("keys do not collide")
	}

	tt.Store(keyA, move, 50, 10, Exact) // deep depth
	tt.Store(keyB, move, 1, 1, Upper)   // shallow, but different key - overwrite

	entry, hit := tt.Probe(keyB)
	if !hit || entry.key != keyB || entry.Score() != 1 || entry.Depth() != 1 {
		t.Errorf("expected collision to overwrite regardless of depth, got key=%d score=%d depth=%d",
			entry.key, entry.Score(), entry.Depth())
	}
	_, hit = tt.Probe(keyA)
	if hit {
		t.Errorf("expected keyA to be replaced by colliding keyB")
	}
}

func TestClear(t *testing.T) {
	tt := NewTable(1)
	var move board.Move
	key := uint64(123)

	tt.Store(key, move, 77, 8, Exact)
	_, hit := tt.Probe(key)
	if !hit {
		t.Fatalf("expected hit before clear")
	}

	tt.Clear()
	_, hit = tt.Probe(key)
	if hit {
		t.Errorf("expected miss after Clear")
	}
}

func TestEntry_packData(t *testing.T) {
	tests := []struct {
		name  string
		entry Entry
		want  uint64
	}{
		{
			name: "all fields",
			entry: Entry{
				key:   0x123456789abcdef0,
				move:  board.Move(0x5678),
				score: 0x1234,
				depth: 0x3c,
				flags: Flags(0xa5),
			},
			want: 0xa53c000012345678,
		},
		{
			name: "negative score",
			entry: Entry{
				key:   0xfedcba9876543210,
				move:  board.Move(0xabcd),
				score: -2,
				depth: 0xff,
				flags: Flags(Upper),
			},
			want: 0x03ff0000fffeabcd,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := tt.entry
			got := e.packData()
			if got != tt.want {
				t.Errorf("packData() = %#016x, want %#016x", got, tt.want)
			}
		})
	}
}

func TestEntry_unpackData(t *testing.T) {
	tests := []struct {
		name string
		key  uint64
		data uint64
		want Entry
	}{
		{
			name: "all fields",
			key:  0x123456789abcdef0,
			data: 0xa53c000012345678,
			want: Entry{
				key:   0x123456789abcdef0,
				move:  board.Move(0x5678),
				score: 0x1234,
				depth: 0x3c,
				flags: Flags(0xa5),
			},
		},
		{
			name: "negative score",
			key:  0xfedcba9876543210,
			data: 0x03ff0000fffeabcd,
			want: Entry{
				key:   0xfedcba9876543210,
				move:  board.Move(0xabcd),
				score: -2,
				depth: 0xff,
				flags: Flags(Upper),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unpackData(tt.key, tt.data)
			if got != tt.want {
				t.Errorf("unpackData(key=%#016x, data=%#016x) = %s, want %s",
					tt.key, tt.data, entryToHex(got), entryToHex(tt.want))
			}
		})
	}
}

func TestEntry_packDataRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		entry Entry
	}{
		{
			name: "all fields",
			entry: Entry{
				key:   0x123456789abcdef0,
				move:  board.Move(0x5678),
				score: 0x1234,
				depth: 0x3c,
				flags: Flags(0xa5),
			},
		},
		{
			name: "negative score",
			entry: Entry{
				key:   0xfedcba9876543210,
				move:  board.Move(0xabcd),
				score: -2,
				depth: 0xff,
				flags: Flags(Upper),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unpackData(tt.entry.key, tt.entry.packData())
			if got != tt.entry {
				t.Errorf("got %s, want %s", entryToHex(got), entryToHex(tt.entry))
			}
		})
	}
}

func entryToHex(e Entry) string {
	return fmt.Sprintf(
		"{key:%#016x move:%#06x score:%#06x depth:%#04x flags:%#04x}",
		e.key, uint16(e.move), uint16(e.score), e.depth, e.flags,
	)
}
