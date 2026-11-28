//go:build linux

package telemetry

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// SystemHardwareSource reads Linux cgroup-v2 CPU/memory usage and the capacity
// of the filesystem containing dataDir. It never contacts an external service.
type SystemHardwareSource struct {
	dataDir       string
	now           func() time.Time
	mu            sync.Mutex
	lastCPU       uint64
	lastAt        time.Time
	lastNetwork   networkCounters
	lastNetworkAt time.Time
}

func NewSystemHardwareSource(dataDir string) HardwareSource {
	return &SystemHardwareSource{dataDir: dataDir, now: time.Now}
}

func (s *SystemHardwareSource) Read(ctx context.Context) (HardwareReading, error) {
	var out HardwareReading
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	now := s.now()
	out.CPUPercent = s.cpuPercent(now)
	out.MemoryUsed, out.MemoryTotal = readCgroupMemory()
	if out.MemoryUsed != nil && out.MemoryTotal != nil {
		available := *out.MemoryTotal - *out.MemoryUsed
		if available < 0 {
			available = 0
		}
		out.MemoryAvailable = &available
	}
	logicalCPUs := int(math.Ceil(cgroupCPUs()))
	if logicalCPUs > 0 {
		out.LogicalCPUs = &logicalCPUs
	}
	out.DiskUsed, out.DiskTotal = readFilesystem(s.dataDir)
	out.NetworkRXBytesPerSecond, out.NetworkTXBytesPerSecond = s.networkRates(now)
	return out, nil
}

func (s *SystemHardwareSource) networkRates(now time.Time) (*float64, *float64) {
	current, ok := readNetworkDeviceCounters()
	if !ok {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, previousAt := s.lastNetwork, s.lastNetworkAt
	s.lastNetwork, s.lastNetworkAt = current, now
	if previousAt.IsZero() {
		return nil, nil
	}
	return networkRates(previous, current, now.Sub(previousAt))
}

type networkCounters struct {
	rxBytes uint64
	txBytes uint64
}

func readNetworkDeviceCounters() (networkCounters, bool) {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return networkCounters{}, false
	}
	return parseNetworkDeviceCounters(string(data))
}

func parseNetworkDeviceCounters(raw string) (networkCounters, bool) {
	var total networkCounters
	interfaces := 0
	for _, line := range strings.Split(raw, "\n") {
		nameAndCounters := strings.SplitN(line, ":", 2)
		if len(nameAndCounters) != 2 {
			continue
		}
		name := strings.TrimSpace(nameAndCounters[0])
		if name == "" || name == "lo" {
			continue
		}
		fields := strings.Fields(nameAndCounters[1])
		if len(fields) < 16 {
			return networkCounters{}, false
		}
		rx, rxErr := strconv.ParseUint(fields[0], 10, 64)
		tx, txErr := strconv.ParseUint(fields[8], 10, 64)
		if rxErr != nil || txErr != nil ||
			total.rxBytes > math.MaxUint64-rx || total.txBytes > math.MaxUint64-tx {
			return networkCounters{}, false
		}
		total.rxBytes += rx
		total.txBytes += tx
		interfaces++
	}
	return total, interfaces > 0
}

func networkRates(previous, current networkCounters, elapsed time.Duration) (*float64, *float64) {
	if elapsed <= 0 {
		return nil, nil
	}
	seconds := elapsed.Seconds()
	var rx, tx *float64
	if current.rxBytes >= previous.rxBytes {
		value := float64(current.rxBytes-previous.rxBytes) / seconds
		if !math.IsInf(value, 0) && !math.IsNaN(value) {
			rx = &value
		}
	}
	if current.txBytes >= previous.txBytes {
		value := float64(current.txBytes-previous.txBytes) / seconds
		if !math.IsInf(value, 0) && !math.IsNaN(value) {
			tx = &value
		}
	}
	return rx, tx
}

func (s *SystemHardwareSource) cpuPercent(now time.Time) *float64 {
	usage, ok := readCgroupCPUUsage()
	if !ok {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previousUsage, previousAt := s.lastCPU, s.lastAt
	s.lastCPU, s.lastAt = usage, now
	if previousAt.IsZero() || !now.After(previousAt) || usage < previousUsage {
		return nil
	}
	elapsedMicros := float64(now.Sub(previousAt)) / float64(time.Microsecond)
	capacity := cgroupCPUs()
	if elapsedMicros <= 0 || capacity <= 0 {
		return nil
	}
	percent := (float64(usage-previousUsage) / elapsedMicros) / capacity * 100
	if math.IsNaN(percent) || math.IsInf(percent, 0) {
		return nil
	}
	percent = math.Max(0, math.Min(100, percent))
	return &percent
}

func readCgroupCPUUsage() (uint64, bool) {
	data, err := os.ReadFile("/sys/fs/cgroup/cpu.stat")
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "usage_usec" {
			value, err := strconv.ParseUint(fields[1], 10, 64)
			return value, err == nil
		}
	}
	return 0, false
}

func cgroupCPUs() float64 {
	if data, err := os.ReadFile("/sys/fs/cgroup/cpu.max"); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) == 2 && fields[0] != "max" {
			quota, qErr := strconv.ParseFloat(fields[0], 64)
			period, pErr := strconv.ParseFloat(fields[1], 64)
			if qErr == nil && pErr == nil && quota > 0 && period > 0 {
				return quota / period
			}
		}
	}
	if data, err := os.ReadFile("/sys/fs/cgroup/cpuset.cpus.effective"); err == nil {
		if count := countCPUSet(strings.TrimSpace(string(data))); count > 0 {
			return float64(count)
		}
	}
	if n := runtime.NumCPU(); n > 0 {
		return float64(n)
	}
	return 0
}

func countCPUSet(raw string) int {
	total := 0
	for _, part := range strings.Split(raw, ",") {
		bounds := strings.SplitN(strings.TrimSpace(part), "-", 2)
		start, err := strconv.Atoi(bounds[0])
		if err != nil || start < 0 {
			return 0
		}
		end := start
		if len(bounds) == 2 {
			end, err = strconv.Atoi(bounds[1])
			if err != nil || end < start {
				return 0
			}
		}
		total += end - start + 1
	}
	return total
}

func readCgroupMemory() (*int64, *int64) {
	currentRaw, currentErr := os.ReadFile("/sys/fs/cgroup/memory.current")
	if currentErr != nil {
		return nil, nil
	}
	current, err := strconv.ParseInt(strings.TrimSpace(string(currentRaw)), 10, 64)
	if err != nil || current < 0 {
		return nil, nil
	}
	used := current
	limitRaw, limitErr := os.ReadFile("/sys/fs/cgroup/memory.max")
	if limitErr != nil {
		return &used, nil
	}
	limitText := strings.TrimSpace(string(limitRaw))
	if limitText == "max" {
		total := hostMemoryTotal()
		return &used, total
	}
	totalValue, err := strconv.ParseInt(limitText, 10, 64)
	if err != nil || totalValue <= 0 {
		return &used, nil
	}
	total := totalValue
	if used > total {
		used = total
	}
	return &used, &total
}

func hostMemoryTotal() *int64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "MemTotal:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil
		}
		kib, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || kib <= 0 || kib > math.MaxInt64/1024 {
			return nil
		}
		total := kib * 1024
		return &total
	}
	return nil
}

func readFilesystem(path string) (*int64, *int64) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(filepath.Clean(path), &stat); err != nil || stat.Blocks == 0 {
		return nil, nil
	}
	blockSize := int64(stat.Bsize)
	if blockSize <= 0 || stat.Blocks > uint64(math.MaxInt64)/uint64(blockSize) {
		return nil, nil
	}
	total := int64(stat.Blocks) * blockSize
	availableBlocks := stat.Bavail
	if availableBlocks > stat.Blocks {
		return nil, nil
	}
	used := int64(stat.Blocks-availableBlocks) * blockSize
	return &used, &total
}
