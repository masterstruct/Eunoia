package uci

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/masterstruct/Eunoia/internal/board"
	"github.com/masterstruct/Eunoia/internal/search"
	"github.com/masterstruct/Eunoia/internal/tt"
)

func Loop(r io.Reader, w io.Writer) {
	scanner := bufio.NewScanner(r)

	eng := newEngine()
	defer eng.cancelSearchAndWait()

	for scanner.Scan() {
		_ = scanner.Err()

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		cmd, args := fields[0], fields[1:]

		switch cmd {
		case "quit":
			return

		case "isready":
			fmt.Fprintln(w, "readyok")

		case "uci":
			fmt.Fprintln(w, "id name Eunoia", Version())
			fmt.Fprintln(w, "id author Master Struct")
			fmt.Fprintln(w, "option name Threads type spin default 1 min 1 max", maxThreads)
			fmt.Fprintln(w, "option name Hash type spin default", tt.DefaultSizeMiB, "min 1 max 33554432")
			fmt.Fprintln(w, "option name Clear Hash type button")
			fmt.Fprintln(w, "option name UCI_Chess960 type check default false")
			fmt.Fprintln(w, "option name Move Overhead type spin default", search.DefaultMoveOverhead, "min", search.MinMoveOverhead, "max", search.MaxMoveOverhead)
			fmt.Fprintln(w, "uciok")

		case "setoption":
			eng.runIfIdle(w, "info string Can't set Option while searching", func() {
				eng.handleSetOption(args)
			})

		case "position":
			eng.runIfIdle(w, "info string Can't set Position while searching", func() {
				if err := eng.handlePosition(args); err != nil {
					fmt.Fprintf(w, "info string %v\n", err)
				}
			})

		case "ucinewgame":
			eng.runIfIdle(w, "info string Can't start new game while searching", func() {
				eng.mu.Lock()
				main := eng.threads[0]
				main.PrepareForSearch()
				main.ClearTables()
				for _, helper := range eng.threads[1:] {
					helper.ClearLocal()
				}
				eng.mu.Unlock()
			})

		case "go":
			eng.runIfIdle(w, "info string Already searching", func() {
				eng.handleGo(w, args)
			})

		case "stop":
			eng.cancelSearchAndWait()

		case "perft":
			eng.runIfIdle(w, "info string Can't run Perft while searching", func() {
				if len(args) == 0 {
					return
				}

				depth, err := strconv.Atoi(args[0])
				if err != nil {
					return
				}

				eng.mu.Lock()
				pos := eng.pos
				eng.mu.Unlock()

				perftRes := board.Perft(&pos, depth)
				fmt.Fprintln(w, "total:", perftRes.Nodes)
				fmt.Fprintln(w, "time:", perftRes.Time)
				fmt.Fprintln(w, "nps:", perftRes.NPS)
			})

		case "d":
			eng.mu.Lock()
			s := eng.pos.String()
			eng.mu.Unlock()
			fmt.Fprintln(w, s)
		}
	}
}

func (e *Engine) cancelSearch() {
	e.mu.Lock()
	e.shared.Stop.Store(true)
	e.mu.Unlock()
}

// cancels and waits until the engine quits the search
func (e *Engine) cancelSearchAndWait() {
	e.cancelSearch()
	e.running.Wait()
}

func (e *Engine) runIfIdle(w io.Writer, message string, run func()) {
	if e.isSearching() {
		fmt.Fprintln(w, message)
		return
	}
	run()
}
