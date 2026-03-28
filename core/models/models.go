package models

import (
	"time"
)

// SystemStatLog represents periodic system stats logs
type SystemStatLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CPUUsage  float64   `json:"cpu_usage"`
	RAMUsage  float64   `json:"ram_usage"`
	DiskUsage float64   `json:"disk_usage"`
	CreatedAt time.Time `json:"created_at"`
}

// FileAccessLog represents recorded sensitive file reads
type FileAccessLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FilePath  string    `json:"file_path"`
	ProcessID int       `json:"process_id"` // Optional: Can be tracked with some methods
	CreatedAt time.Time `json:"created_at"`
}

// Alert represents an anomaly that has been detected
type Alert struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	AlertType   string    `json:"alert_type"` // e.g. "CPU_HIGH", "SENSITIVE_FILE_READ"
	Message     string    `json:"message"`
	IsRead      bool      `json:"is_read" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at"`
}
