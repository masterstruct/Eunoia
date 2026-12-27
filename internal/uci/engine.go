package uci

import (
	"fmt"
	"io"
	"strconv"
	"sync"

	"github.com/masterstruct/Eunoia/internal/board"
	"github.com/masterstruct/Eunoia/internal/search"
	"github.com/masterstruct/Eunoia/internal/tt"
)

type Engine struct {
	mu          sync.Mutex
	pos         board.Position
	gameHistory search.Keys
	chess960    bool // TODO

	shared  *search.Shared
	threads []*search.SearchState

	running sync.WaitGroup
}

func newEngine() *Engine {
	shared := search.NewShared(tt.DefaultSizeMiB)
	main := search.NewSearchState(true, shared)

	e := &Engine{
		pos:     board.StartingPosition(),
		shared:  shared,
		threads: []*search.SearchState{main},
	}
	main.UpdateMoveOverhead(search.DefaultMoveOverhead)
	e.gameHistory.SetGamePosition(e.pos.Hash)
	return e
}

func (e *Engine) handleGo(w io.Writer, args []string) {
	e.mu.Lock()
	state := e.threads[0]
	state.PrepareForSearch()
	pos := e.pos
	state.Keys.SetFromGame(&e.gameHistory)
	e.mu.Unlock()

	limits := search.GoLimits{}

	// returns the integer following args[i] and ok bool
	intArg := func(i int) (int64, bool) {
		if i+1 >= len(args) {
			return 0, false
		}
		n, err := strconv.ParseInt(args[i+1], 10, 64)
		return n, err == nil
	}

	for i, arg := range args {
		switch arg {
		case "movetime":
			if v, ok := intArg(i); ok {
				limits.MoveTime = v
			}
		case "nodes":
			if v, ok := intArg(i); ok {
				limits.Nodes = v
			}
		case "wtime":
			if v, ok := intArg(i); ok {
				limits.WTime = v
			}
		case "btime":
			if v, ok := intArg(i); ok {
				limits.BTime = v
			}
		case "winc":
			if v, ok := intArg(i); ok {
				limits.WInc = v
			}
		case "binc":
			if v, ok := intArg(i); ok {
				limits.BInc = v
			}
		case "depth":
			if v, ok := intArg(i); ok {
				limits.Depth = v
			}
		case "infinite":
			limits.Infinite = true
		}
	}

	e.mu.Lock()
	e.threads[0].SetLimits(limits, pos.SideToMove)
	e.mu.Unlock()

	e.running.Go(func() {
		move := state.SearchBestMove(pos)

		if move == board.NullMove {
			fmt.Fprintln(w, "bestmove 0000")
			return
		}
		fmt.Fprintf(w, "bestmove %s\n", move.String())
	})
}
