package board

import "testing"

func TestComputeHash(t *testing.T) {
	pos := StartingPosition()
	want := uint64(14802051004317534813)
	got := ZobristTable.ComputeHashes(&pos)

	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}

func TestIncrementalZobrist(t *testing.T) {
	pos, err := ParseFEN(KiwipeteFEN)
	if err != nil {
		t.Fatalf("bad FEN: %v", err)
	}

	checked := 0
	walkAndVerifyHash(t, pos, 4, &checked)

	if checked == 0 {
		t.Fatal("no positions checked")
	}
	t.Logf("checked %d positions", checked)
}

func walkAndVerifyHash(t *testing.T, pos Position, depth int, checked *int) {
	t.Helper()
	if depth <= 0 {
		return
	}

	var movelist Movelist
	GenerateLegalMoves(&pos, &movelist, All)

	for i := 0; i < movelist.Len; i++ {
		newPos := pos
		newPos.Make(movelist.Moves[i].Move)

		want := ZobristTable.ComputeHashes(&newPos)
		if newPos.Hash != want {
			t.Errorf("move %v depth %d: incremental hash %d, computed hash %d", movelist.Moves[i], depth, newPos.Hash, want)
		}
		*checked++

		walkAndVerifyHash(t, newPos, depth-1, checked)
	}
}
