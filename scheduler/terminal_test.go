package scheduler

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintGanttAndTable(t *testing.T) {
	ps := []Process{
		{"P1", 0, 5, 2},
		{"P2", 1, 3, 1},
		{"P3", 2, 8, 4},
	}

	for _, algo := range []string{"fcfs", "sjf", "rr", "priority"} {
		res, err := Run(algo, ps, 2)
		if err != nil {
			t.Fatalf("algorithm %s failed: %v", algo, err)
		}

		var gb bytes.Buffer
		PrintGantt(&gb, res)
		gOutput := gb.String()
		if !strings.Contains(gOutput, "GANTT CHART") || !strings.Contains(gOutput, "P1") {
			t.Errorf("algorithm %s gantt chart output missing expected elements: %s", algo, gOutput)
		}

		var tb bytes.Buffer
		PrintTable(&tb, res)
		tOutput := tb.String()
		if !strings.Contains(tOutput, "METRIC TABLE") || !strings.Contains(tOutput, "AVG") {
			t.Errorf("algorithm %s table output missing expected elements: %s", algo, tOutput)
		}
	}
}
