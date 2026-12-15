package agent

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

func CollectSystemMetrics(s *repository.MemStorage) {
	memory, err := mem.VirtualMemory()
	if err != nil {
		logger.Log.Warn("failed to collect memory metrics", zap.Error(err))
	} else {
		s.SetGauge("TotalMemory", float64(memory.Total))
		s.SetGauge("FreeMemory", float64(memory.Free))
	}

	percentages, err := cpu.Percent(time.Second, true)
	if err != nil {
		logger.Log.Warn("failed to collect cpu metrics", zap.Error(err))
	} else {
		for i, value := range percentages {
			name := fmt.Sprintf("CPUutilization%d", i+1)
			s.SetGauge(name, value)
		}
	}
}
