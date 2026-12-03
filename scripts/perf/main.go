// Run a release-like Ergo binary against a fresh, deterministic backlog.
// Fixture creation and claim resets happen outside the measured commands.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/sandover/ergo/v6/internal/ergo"
)

type sample struct {
	WallMS       float64 `json:"wall_ms"`
	CPUMS        float64 `json:"cpu_ms"`
	PeakRSSBytes *int64  `json:"peak_rss_bytes,omitempty"`
}

type result struct {
	Name         string   `json:"name"`
	Samples      []sample `json:"samples"`
	MedianWallMS float64  `json:"median_wall_ms"`
	P95WallMS    *float64 `json:"p95_wall_ms,omitempty"`
	MedianCPUMS  float64  `json:"median_cpu_ms"`
	PeakRSSBytes *int64   `json:"peak_rss_bytes,omitempty"`
}

type report struct {
	MeasuredAt   time.Time                     `json:"measured_at"`
	GOOS         string                        `json:"goos"`
	GOARCH       string                        `json:"goarch"`
	Machine      string                        `json:"machine,omitempty"`
	Binary       string                        `json:"binary"`
	BinarySHA256 string                        `json:"binary_sha256"`
	Version      string                        `json:"version"`
	Fixture      ergo.LargeBacklogFixtureStats `json:"fixture"`
	Results      []result                      `json:"results"`
}

func main() {
	binaryFlag := flag.String("binary", "./bin/ergo", "binary to measure")
	tasksFlag := flag.Int("tasks", 0, "tasks in the fixture (0 uses the default of 1500)")
	samplesFlag := flag.Int("samples", 30, "warm command runs per operation")
	outputFlag := flag.String("output", "", "optional JSON report path")
	machineFlag := flag.String("machine", "", "machine label for comparing reports")
	flag.Parse()
	if *samplesFlag < 20 {
		fail("--samples must be at least 20 to report a useful 95th percentile")
	}
	binary, err := filepath.Abs(*binaryFlag)
	if err != nil {
		fail("binary path: %v", err)
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		fail("read binary: %v", err)
	}
	sum := sha256.Sum256(data)
	version, err := exec.Command(binary, "version").Output()
	if err != nil {
		fail("read binary version: %v", err)
	}
	dir, err := os.MkdirTemp("", "ergo-perf-*")
	if err != nil {
		fail("create fixture directory: %v", err)
	}
	defer os.RemoveAll(dir)
	fixture, err := ergo.WriteLargeBacklogFixture(dir, ergo.LargeBacklogFixtureOptions{TaskCount: *tasksFlag})
	if err != nil {
		fail("create fixture: %v", err)
	}
	report := report{
		MeasuredAt: time.Now().UTC(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		Machine: *machineFlag, Binary: binary, BinarySHA256: hex.EncodeToString(sum[:]),
		Version: strings.TrimSpace(string(version)), Fixture: fixture,
	}

	cold := run(binary, dir, "list", "--json")
	report.Results = append(report.Results, summarize("first list --json, no cache", []sample{cold}))
	operations := []struct {
		name string
		args []string
	}{
		{"list --ready", []string{"list", "--ready"}},
		{"list --json", []string{"list", "--json"}},
		{"show", []string{"show", "T00001"}},
	}
	for _, operation := range operations {
		values := make([]sample, 0, *samplesFlag)
		for i := 0; i < *samplesFlag; i++ {
			values = append(values, run(binary, dir, operation.args...))
		}
		report.Results = append(report.Results, summarize(operation.name, values))
	}
	parallel := make([]sample, 0, *samplesFlag)
	for i := 0; i < *samplesFlag; i++ {
		parallel = append(parallel, runParallelReads(binary, dir, 4))
	}
	report.Results = append(report.Results, summarize("4 concurrent ready lists (batch)", parallel))
	// Fixture leaves end with the todo group followed by the doing group.
	claimID := fmt.Sprintf("T%05d", fixture.LeafCount-fixture.FinalDoing-fixture.FinalTodo+1)
	claims := make([]sample, 0, *samplesFlag)
	for i := 0; i < *samplesFlag; i++ {
		run(binary, dir, "open", claimID)
		claims = append(claims, run(binary, dir, "claim", claimID, "--agent", "benchmark@local"))
	}
	report.Results = append(report.Results, summarize("claim", claims))
	printReport(report)
	if *outputFlag != "" {
		if err := os.MkdirAll(filepath.Dir(*outputFlag), 0755); err != nil {
			fail("create report directory: %v", err)
		}
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fail("encode report: %v", err)
		}
		if err := os.WriteFile(*outputFlag, append(encoded, '\n'), 0644); err != nil {
			fail("write report: %v", err)
		}
		fmt.Printf("JSON report: %s\n", *outputFlag)
	}
}

func run(binary, dir string, args ...string) sample {
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		fail("ergo %v: %v", args, err)
	}
	return sample{
		WallMS:       float64(time.Since(start).Microseconds()) / 1000,
		CPUMS:        float64((cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()).Microseconds()) / 1000,
		PeakRSSBytes: peakRSS(cmd.ProcessState),
	}
}

func runParallelReads(binary, dir string, count int) sample {
	commands := make([]*exec.Cmd, 0, count)
	start := time.Now()
	for i := 0; i < count; i++ {
		cmd := exec.Command(binary, "list", "--ready")
		cmd.Dir = dir
		cmd.Stdout = io.Discard
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			for _, started := range commands {
				_ = started.Wait()
			}
			fail("start concurrent read: %v", err)
		}
		commands = append(commands, cmd)
	}
	var cpu time.Duration
	for _, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			fail("concurrent read: %v", err)
		}
		cpu += cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	}
	return sample{WallMS: float64(time.Since(start).Microseconds()) / 1000,
		CPUMS: float64(cpu.Microseconds()) / 1000}
}

func summarize(name string, values []sample) result {
	walls := make([]float64, len(values))
	cpus := make([]float64, len(values))
	var peak *int64
	for i, value := range values {
		walls[i], cpus[i] = value.WallMS, value.CPUMS
		if value.PeakRSSBytes != nil && (peak == nil || *value.PeakRSSBytes > *peak) {
			copy := *value.PeakRSSBytes
			peak = &copy
		}
	}
	slices.Sort(walls)
	slices.Sort(cpus)
	middle := len(values) / 2
	median := walls[middle]
	medianCPU := cpus[middle]
	if len(values)%2 == 0 {
		median = (walls[middle-1] + walls[middle]) / 2
		medianCPU = (cpus[middle-1] + cpus[middle]) / 2
	}
	result := result{Name: name, Samples: values, MedianWallMS: median,
		MedianCPUMS: medianCPU, PeakRSSBytes: peak}
	if len(values) > 1 {
		p95 := walls[int(math.Ceil(0.95*float64(len(values))))-1]
		result.P95WallMS = &p95
	}
	return result
}

func printReport(report report) {
	fmt.Printf("%s on %s/%s (%d tasks, %d backlog records)\n", report.Version, report.GOOS, report.GOARCH, report.Fixture.TaskCount, report.Fixture.BacklogRecords)
	fmt.Println("Operation                         median wall   p95 wall   median CPU   highest peak RSS")
	for _, result := range report.Results {
		memory := "unavailable"
		p95 := "-"
		if result.P95WallMS != nil {
			p95 = fmt.Sprintf("%.1f ms", *result.P95WallMS)
		}
		if result.PeakRSSBytes != nil {
			memory = fmt.Sprintf("%.1f MiB", float64(*result.PeakRSSBytes)/(1024*1024))
		}
		fmt.Printf("%-33s %8.1f ms %10s %10.1f ms %18s\n", result.Name,
			result.MedianWallMS, p95, result.MedianCPUMS, memory)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
