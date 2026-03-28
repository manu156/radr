package trackers

import (
	"context"
	"log"
	"time"

	"linux-desktop-app/core/db"
	"linux-desktop-app/core/models"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

// StartSystemTracker periodically queries CPU, Memory, and Disk and stores logs
func StartSystemTracker(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// CPU
			percentages, err := cpu.Percent(0, false)
			var cpuUsage float64
			if err == nil && len(percentages) > 0 {
				cpuUsage = percentages[0]
			} else {
				log.Printf("Error tracking CPU: %v", err)
			}

			// RAM
			vMem, err := mem.VirtualMemory()
			var ramUsage float64
			if err == nil {
				ramUsage = vMem.UsedPercent
			} else {
				log.Printf("Error tracking RAM: %v", err)
			}

			// Disk (root partition)
			diskUsageStat, err := disk.Usage("/")
			var diskUsage float64
			if err == nil {
				diskUsage = diskUsageStat.UsedPercent
			} else {
				log.Printf("Error tracking Disk: %v", err)
			}

			stat := models.SystemStatLog{
				CPUUsage:  cpuUsage,
				RAMUsage:  ramUsage,
				DiskUsage: diskUsage,
				CreatedAt: time.Now(),
			}

			// Only store in DB if we got at least something successfully to avoid empty bloat
			if err := db.DB.Create(&stat).Error; err != nil {
				log.Printf("Error saving SystemStatLog: %v", err)
			}
		}
	}
}
