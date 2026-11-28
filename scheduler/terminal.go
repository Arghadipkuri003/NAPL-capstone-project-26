package scheduler

import (
	"fmt"
	"io"
	"strings"
)

// PrintGantt renders an ASCII/box-drawing Gantt chart with aligned time ticks.
func PrintGantt(w io.Writer, r Result) {
	if len(r.Segments) == 0 {
		fmt.Fprintln(w, "No segments to display.")
		return
	}

	fmt.Fprintf(w, "\n=== GANTT CHART (%s", r.Label)
	if r.Quantum > 0 {
		fmt.Fprintf(w, ", Quantum=%d", r.Quantum)
	}
	fmt.Fprintln(w, ") ===")

	// Determine segment display widths
	type dispSeg struct {
		pid   string
		start int
		end   int
		width int
	}

	// Calculate a suitable scale so it fits nicely on a standard terminal screen
	totalDuration := r.Makespan
	scale := 3
	if totalDuration > 40 {
		scale = 1
	} else if totalDuration > 20 {
		scale = 2
	}

	var dsegs []dispSeg
	for _, s := range r.Segments {
		dur := s.End - s.Start
		wCol := dur * scale
		minW := len(s.PID) + 2
		if wCol < minW {
			wCol = minW
		}
		dsegs = append(dsegs, dispSeg{pid: s.PID, start: s.Start, end: s.End, width: wCol})
	}

	// Chunk segments if the line becomes too long (> 80 cols)
	maxLineLen := 78
	var chunks [][]dispSeg
	var currentChunk []dispSeg
	curLen := 1 // opening border '|'

	for _, ds := range dsegs {
		if len(currentChunk) > 0 && curLen+ds.width+1 > maxLineLen {
			chunks = append(chunks, currentChunk)
			currentChunk = []dispSeg{ds}
			curLen = 1 + ds.width + 1
		} else {
			currentChunk = append(currentChunk, ds)
			curLen += ds.width + 1
		}
	}
	if len(currentChunk) > 0 {
		chunks = append(chunks, currentChunk)
	}

	for chunkIdx, chunk := range chunks {
		if chunkIdx > 0 {
			fmt.Fprintln(w)
		}

		// Top line
		var top strings.Builder
		top.WriteString("┌")
		for i, ds := range chunk {
			top.WriteString(strings.Repeat("─", ds.width))
			if i == len(chunk)-1 {
				top.WriteString("┐")
			} else {
				top.WriteString("┬")
			}
		}
		fmt.Fprintln(w, top.String())

		// Middle line with PID labels centered
		var mid strings.Builder
		mid.WriteString("│")
		for _, ds := range chunk {
			label := ds.pid
			padLeft := (ds.width - len(label)) / 2
			padRight := ds.width - len(label) - padLeft
			mid.WriteString(strings.Repeat(" ", padLeft))
			mid.WriteString(label)
			mid.WriteString(strings.Repeat(" ", padRight))
			mid.WriteString("│")
		}
		fmt.Fprintln(w, mid.String())

		// Bottom line
		var bot strings.Builder
		bot.WriteString("└")
		for i, ds := range chunk {
			bot.WriteString(strings.Repeat("─", ds.width))
			if i == len(chunk)-1 {
				bot.WriteString("┘")
			} else {
				bot.WriteString("┴")
			}
		}
		fmt.Fprintln(w, bot.String())

		// Time ticks below the bottom border
		var ticks strings.Builder
		startStr := fmt.Sprintf("%d", chunk[0].start)
		ticks.WriteString(startStr)
		curPos := len(startStr)

		borderPos := 0
		for _, ds := range chunk {
			borderPos += ds.width + 1 // column of the ending boundary '┘' or '┴'
			tickStr := fmt.Sprintf("%d", ds.end)
			targetPos := borderPos - len(tickStr)/2
			if targetPos < curPos+1 {
				targetPos = curPos + 1
			}
			ticks.WriteString(strings.Repeat(" ", targetPos-curPos))
			ticks.WriteString(tickStr)
			curPos = targetPos + len(tickStr)
		}
		fmt.Fprintln(w, ticks.String())
	}
}

// PrintTable renders an ASCII table containing the metrics for each process and summary.
func PrintTable(w io.Writer, r Result) {
	fmt.Fprintf(w, "\n=== METRIC TABLE (%s", r.Label)
	if r.Quantum > 0 {
		fmt.Fprintf(w, ", Quantum=%d", r.Quantum)
	}
	fmt.Fprintln(w, ") ===")

	sep := "+-------+----+----+----------+----+-----+----+----+"
	header := "| PID   | AT | BT | Priority | CT | TAT | WT | RT |"
	fmt.Fprintln(w, sep)
	fmt.Fprintln(w, header)
	fmt.Fprintln(w, sep)

	for _, m := range r.Metrics {
		fmt.Fprintf(w, "| %-5s | %2d | %2d | %8d | %2d | %3d | %2d | %2d |\n",
			m.PID, m.Arrival, m.Burst, m.Priority, m.Completion, m.Turnaround, m.Waiting, m.Response)
	}
	fmt.Fprintln(w, sep)
	fmt.Fprintf(w, "| AVG   |    |    |          |    | %5.2f | %4.2f | %4.2f |\n",
		r.AvgTAT, r.AvgWT, r.AvgRT)
	fmt.Fprintln(w, sep)

	fmt.Fprintf(w, "\nPerformance Summary:\n")
	fmt.Fprintf(w, "  CPU Utilization : %.2f%%\n", r.CPUUtil)
	fmt.Fprintf(w, "  Throughput      : %.2f processes/time unit\n", r.Throughput)
	fmt.Fprintf(w, "  Makespan        : %d time units\n", r.Makespan)
}
