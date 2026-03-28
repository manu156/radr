package detectors

import (
	"context"
	"log"
	"time"

	"linux-desktop-app/core/db"
	"linux-desktop-app/core/models"
)

// StartSystemDetectors checks periodically for high CPU, RAM, or Disk anomalies
func StartSystemDetectors(ctx context.Context, alertChan chan<- models.Alert) {
	ticker := time.NewTicker(10 * time.Second) // Check every 10 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Rule 1: CPU > 90% for more than 3 minutes
			// Check the last 3 minutes of logs. Are all of them > 90?
			// We sample every 5s, so 3 min is 36 samples.
			checkCPUAnomaly(alertChan)

			// Rule 2: Disk > 90% used
			checkDiskAnomaly(alertChan)
		}
	}
}

func checkCPUAnomaly(alertChan chan<- models.Alert) {
	var logs []models.SystemStatLog
	threeMinsAgo := time.Now().Add(-3 * time.Minute)

	// Fetch recent logs
	if err := db.DB.Where("created_at >= ?", threeMinsAgo).Order("created_at asc").Find(&logs).Error; err != nil {
		log.Printf("Error fetching logs for CPU anomaly: %v", err)
		return
	}

	if len(logs) < 10 { // Ensure we have enough data (at least ~50 seconds of it)
		return
	}

	// Check if ALL recent logs in the last 3 minutes are > 90%
	allHigh := true
	for _, l := range logs {
		if l.CPUUsage < 90.0 {
			allHigh = false
			break
		}
	}

	if allHigh {
		// Prevent spamming. Has an alert already been generated in the last 10 minutes?
		var recentAlert models.Alert
		tenMinsAgo := time.Now().Add(-10 * time.Minute)
		db.DB.Where("alert_type = ? AND created_at >= ?", "CPU_HIGH", tenMinsAgo).First(&recentAlert)
		if recentAlert.ID == 0 {
			alert := models.Alert{
				AlertType: "CPU_HIGH",
				Message:   "CPU has been running above 90% for the last 3 minutes.",
				CreatedAt: time.Now(),
			}
			db.DB.Create(&alert)
			alertChan <- alert
		}
	}
}

func checkDiskAnomaly(alertChan chan<- models.Alert) {
	var lastLog models.SystemStatLog
	if err := db.DB.Order("created_at desc").First(&lastLog).Error; err != nil {
		return
	}

	if lastLog.DiskUsage > 90.0 {
		var recentAlert models.Alert
		oneHourAgo := time.Now().Add(-1 * time.Hour)
		db.DB.Where("alert_type = ? AND created_at >= ?", "DISK_HIGH", oneHourAgo).First(&recentAlert)
		if recentAlert.ID == 0 {
			alert := models.Alert{
				AlertType: "DISK_HIGH",
				Message:   "Disk usage has exceeded 90% capacity.",
				CreatedAt: time.Now(),
			}
			db.DB.Create(&alert)
			alertChan <- alert
		}
	}
}

// CheckFileAnomaly validates if a file event requires an alert immediately
func CheckFileAnomaly(filePath string, alertChan chan<- models.Alert) {
	// Rule 3: Any access on sensitive tracked files
	alert := models.Alert{
		AlertType: "SENSITIVE_FILE_ACCESS",
		Message:   "Suspicious activity detected on sensitive file: " + filePath,
		CreatedAt: time.Now(),
	}
	db.DB.Create(&alert)
	alertChan <- alert
}
