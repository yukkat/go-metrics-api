package agent

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"

	"github.com/yukkat/go-metrics-api/internal/repository"
)

func CollectSystemMetrics(s *repository.MemStorage) {
	memory, err := mem.VirtualMemory()
	if err == nil {
		s.SetGauge("TotalMemory", float64(memory.Total))
		s.SetGauge("FreeMemory", float64(memory.Free))
	}

	percentages, err := cpu.Percent(0, true)
	if err == nil {
		for i, value := range percentages {
			name := fmt.Sprintf("CPUutilization%d", i+1)
			s.SetGauge(name, value)
		}
	}
}
