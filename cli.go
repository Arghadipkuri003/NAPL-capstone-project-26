package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"cpusim/scheduler"
)

var defaultSample = []scheduler.Process{
	{PID: "P1", Arrival: 0, Burst: 5, Priority: 2},
	{PID: "P2", Arrival: 1, Burst: 3, Priority: 1},
	{PID: "P3", Arrival: 2, Burst: 8, Priority: 4},
	{PID: "P4", Arrival: 3, Burst: 2, Priority: 3},
	{PID: "P5", Arrival: 9, Burst: 4, Priority: 1},
}

func parseProcesses(input string) ([]scheduler.Process, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("no processes provided")
	}

	var procs []scheduler.Process
	items := strings.Split(input, ",")
	for _, item := range items {
		parts := strings.Split(strings.TrimSpace(item), ":")
		if len(parts) < 3 {
			return nil, fmt.Errorf("invalid process format %q (expected PID:Arrival:Burst[:Priority])", item)
		}
		pid := strings.TrimSpace(parts[0])
		arrival, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, fmt.Errorf("invalid arrival time in %q: %v", item, err)
		}
		burst, err := strconv.Atoi(strings.TrimSpace(parts[2]))
		if err != nil {
			return nil, fmt.Errorf("invalid burst time in %q: %v", item, err)
		}
		prio := 1
		if len(parts) >= 4 {
			prio, err = strconv.Atoi(strings.TrimSpace(parts[3]))
			if err != nil {
				return nil, fmt.Errorf("invalid priority in %q: %v", item, err)
			}
		}
		procs = append(procs, scheduler.Process{
			PID:      pid,
			Arrival:  arrival,
			Burst:    burst,
			Priority: prio,
		})
	}
	return procs, nil
}

func runCLI(algo string, quantum int, procsStr string, sample bool, compareAll bool, csvPath string) error {
	var procs []scheduler.Process
	var err error

	if procsStr != "" {
		procs, err = parseProcesses(procsStr)
		if err != nil {
			return err
		}
	} else if sample {
		procs = defaultSample
	} else {
		// Interactive prompt if input is from a terminal, or fallback to sample
		fmt.Println("==================================================")
		fmt.Println("           CPU SCHEDULING SIMULATOR (CLI)         ")
		fmt.Println("==================================================")
		fmt.Println("Enter processes as PID:Arrival:Burst[:Priority] separated by commas.")
		fmt.Println("Example: P1:0:5:2, P2:1:3:1, P3:2:8:4")
		fmt.Print("Press Enter to use default sample processes [P1-P5]: ")

		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			text := strings.TrimSpace(scanner.Text())
			if text != "" {
				procs, err = parseProcesses(text)
				if err != nil {
					return err
				}
			} else {
				procs = defaultSample
				fmt.Println("Loaded default sample processes.")
			}
		} else {
			procs = defaultSample
		}
	}

	if compareAll {
		fmt.Println("\n==================================================")
		fmt.Println("               ALGORITHM COMPARISON               ")
		fmt.Println("==================================================")
		type compRow struct {
			algo   string
			avgWT  float64
			avgTAT float64
			avgRT  float64
			cpu    float64
			tp     float64
		}
		var rows []compRow

		q := quantum
		if q <= 0 {
			q = 2
		}

		for _, a := range scheduler.Order {
			res, err := scheduler.Run(a, procs, q)
			if err != nil {
				return fmt.Errorf("%s failed: %w", a, err)
			}
			scheduler.PrintGantt(os.Stdout, res)
			scheduler.PrintTable(os.Stdout, res)
			rows = append(rows, compRow{
				algo:   res.Label,
				avgWT:  res.AvgWT,
				avgTAT: res.AvgTAT,
				avgRT:  res.AvgRT,
				cpu:    res.CPUUtil,
				tp:     res.Throughput,
			})
		}

		fmt.Println("\n==================================================")
		fmt.Println("              OVERALL COMPARISON TABLE            ")
		fmt.Println("==================================================")
		fmt.Println("+-----------------------------+--------+---------+--------+---------+------------+")
		fmt.Println("| Algorithm                   | Avg WT | Avg TAT | Avg RT | CPU (%) | Throughput |")
		fmt.Println("+-----------------------------+--------+---------+--------+---------+------------+")
		for _, r := range rows {
			fmt.Printf("| %-27s | %6.2f | %7.2f | %6.2f | %6.2f%% | %10.2f |\n",
				r.algo, r.avgWT, r.avgTAT, r.avgRT, r.cpu, r.tp)
		}
		fmt.Println("+-----------------------------+--------+---------+--------+---------+------------+")
		return nil
	}

	if algo == "" {
		algo = "fcfs"
	}
	algo = strings.ToLower(algo)
	if quantum <= 0 && algo == "rr" {
		quantum = 2
	}

	res, err := scheduler.Run(algo, procs, quantum)
	if err != nil {
		return err
	}

	scheduler.PrintGantt(os.Stdout, res)
	scheduler.PrintTable(os.Stdout, res)

	if csvPath != "" {
		f, err := os.Create(csvPath)
		if err != nil {
			return fmt.Errorf("failed to create CSV file: %w", err)
		}
		defer f.Close()

		if err := scheduler.WriteCSV(f, res); err != nil {
			return fmt.Errorf("failed to write CSV: %w", err)
		}
		fmt.Printf("\n[+] Successfully exported results to CSV: %s\n", csvPath)
	}

	return nil
}
