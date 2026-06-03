package collector

import (
	"runtime"
	"sync"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// Metrics holds a snapshot of system metrics
type Metrics struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryTotal   uint64  `json:"memory_total"`
	MemoryUsed    uint64  `json:"memory_used"`
	MemoryPercent float64 `json:"memory_percent"`
	DiskTotal     uint64  `json:"disk_total"`
	DiskUsed      uint64  `json:"disk_used"`
	DiskPercent   float64  `json:"disk_percent"`
	NetworkRx     uint64  `json:"network_rx"`
	NetworkTx     uint64  `json:"network_tx"`
	Uptime        uint64  `json:"uptime"`
	Load1         float64 `json:"load_1"`
	Load5         float64 `json:"load_5"`
	Load15        float64 `json:"load_15"`
}

type Collector struct {
	mu          sync.Mutex
	prevNetRx   uint64
	prevNetTx   uint64
	hasPrevNet  bool
}

func New() *Collector {
	return &Collector{}
}

// Collect gathers current system metrics
func (c *Collector) Collect() (*Metrics, error) {
	m := &Metrics{}

	// CPU
	if percent, err := cpu.Percent(0, false); err == nil && len(percent) > 0 {
		m.CPUPercent = round2(percent[0])
	}

	// Memory
	if vmem, err := mem.VirtualMemory(); err == nil {
		m.MemoryTotal = vmem.Total
		m.MemoryUsed = vmem.Used
		m.MemoryPercent = round2(vmem.UsedPercent)
	}

	// Disk (root partition)
	if runtime.GOOS == "windows" {
		if du, err := disk.Usage("C:"); err == nil {
			m.DiskTotal = du.Total
			m.DiskUsed = du.Used
			m.DiskPercent = round2(du.UsedPercent)
		}
	} else {
		if du, err := disk.Usage("/"); err == nil {
			m.DiskTotal = du.Total
			m.DiskUsed = du.Used
			m.DiskPercent = round2(du.UsedPercent)
		}
	}

	// Network (cumulative counters)
	if netIO, err := net.IOCounters(false); err == nil && len(netIO) > 0 {
		c.mu.Lock()
		if c.hasPrevNet {
			m.NetworkRx = netIO[0].BytesRecv - c.prevNetRx
			m.NetworkTx = netIO[0].BytesSent - c.prevNetTx
		}
		c.prevNetRx = netIO[0].BytesRecv
		c.prevNetTx = netIO[0].BytesSent
		c.hasPrevNet = true
		c.mu.Unlock()
	}

	// Uptime
	if uptime, err := host.Uptime(); err == nil {
		m.Uptime = uptime
	}

	// Load average (unix only, windows returns 0)
	if loadAvg, err := load.Avg(); err == nil {
		m.Load1 = round2(loadAvg.Load1)
		m.Load5 = round2(loadAvg.Load5)
		m.Load15 = round2(loadAvg.Load15)
	}

	return m, nil
}

func round2(f float64) float64 {
	return float64(int(f*100)) / 100
}
