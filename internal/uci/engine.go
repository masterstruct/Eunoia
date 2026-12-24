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

const maxThreads = 256

type Engine struct {
	mu          sync.Mutex
	pos         board.Position
	gameHistory search.Keys
	chess960    bool // TODO
	searching   bool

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

func (e *Engine) setThreads(count int) {
	if count < 1 || count > maxThreads {
		return
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	e.threads = e.threads[:min(count, len(e.threads))]

	// not enough threads currently, spawn more
	for len(e.threads) < count {
		thread := search.NewSearchState(false, e.shared)
		e.threads = append(e.threads, thread)
	}
}

func (e *Engine) handleGo(w io.Writer, args []string) {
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
	states := e.threads
	main := states[0]
	pos := e.pos
	e.searching = true
	for _, ss := range states {
		ss.PrepareForSearch()
		ss.Keys.SetFromGame(&e.gameHistory)
	}
	main.TT().Birthday()
	main.SetLimits(limits, pos.SideToMove)
	e.mu.Unlock()

	e.running.Go(func() {
		var wg sync.WaitGroup

		// spawn helper threads
		for _, helper := range states[1:] {
			wg.Add(1)
			go func(ss *search.SearchState) {
				defer wg.Done()
				ss.SearchBestMove(pos)
			}(helper)
		}

		move := main.SearchBestMove(pos)
		e.shared.Stop.Store(true)
		wg.Wait()

		e.mu.Lock()
		e.searching = false
		e.mu.Unlock()

		if move == board.NullMove {
			fmt.Fprintln(w, "bestmove 0000")
			return
		}
		fmt.Fprintf(w, "bestmove %s\n", move.String())
	})
}

func (e *Engine) isSearching() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.searching
}
