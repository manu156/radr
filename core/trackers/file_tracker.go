package trackers

import (
	"bytes"
	"context"
	"encoding/binary"
	"log"
	"time"

	"linux-desktop-app/core/db"
	"linux-desktop-app/core/models"

	"golang.org/x/sys/unix"
)

// StartFileTracker watches specific sensitive files for reads (IN_ACCESS) using unix.Inotify
func StartFileTracker(ctx context.Context, pathsToWatch []string, alertChan chan<- models.Alert) {
	fd, err := unix.InotifyInit()
	if err != nil {
		log.Printf("Error initializing inotify: %v", err)
		return
	}
	defer unix.Close(fd)

	watchMap := make(map[int]string)

	for _, path := range pathsToWatch {
		// IN_ACCESS tracks file reads. IN_MODIFY tracks writes.
		wd, err := unix.InotifyAddWatch(fd, path, unix.IN_ACCESS|unix.IN_MODIFY)
		if err != nil {
			log.Printf("Warning: Failed to watch path '%s': %v (Make sure you run as root)", path, err)
		} else {
			watchMap[wd] = path
			log.Printf("Successfully started watching: %s", path)
		}
	}

	// Create a channel to pump events
	eventChan := make(chan *unix.InotifyEvent)
	go func() {
		buf := make([]byte, unix.SizeofInotifyEvent*4096)
		for {
			n, err := unix.Read(fd, buf)
			if err != nil {
				if err == unix.EINTR {
					continue // Ignore interrupted system call
				}
				// If fd is closed due to context cancellation, this will error and exit
				return
			}
			if n < unix.SizeofInotifyEvent {
				continue
			}

			offset := 0
			for offset <= n-unix.SizeofInotifyEvent {
				var raw unix.InotifyEvent
				err := binary.Read(bytes.NewReader(buf[offset:offset+unix.SizeofInotifyEvent]), binary.LittleEndian, &raw)
				if err != nil {
					break
				}
				eventChan <- &raw
				// move offset including dynamic name length
				offset += unix.SizeofInotifyEvent + int(raw.Len)
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			// closing fd stops the read loop
			return
		case raw := <-eventChan:
			path, ok := watchMap[int(raw.Wd)]
			if !ok {
				continue
			}

			// We only care if it was a file access/read or modify
			if (raw.Mask&unix.IN_ACCESS) == unix.IN_ACCESS || (raw.Mask&unix.IN_MODIFY) == unix.IN_MODIFY {
				// Record an event
				fileLog := models.FileAccessLog{
					FilePath:  path,
					ProcessID: 0, // Inotify doesn't give PID unfortunately, would need eBPF/auditd
					CreatedAt: time.Now(),
				}

				if err := db.DB.Create(&fileLog).Error; err != nil {
					log.Printf("Error saving FileAccessLog: %v", err)
				}

				// Create alert inline since file accesses are immediately suspicious
				alertType := "SENSITIVE_FILE_ACCESS"
				msg := "Suspicious READ activity detected on sensitive file: " + path
				if (raw.Mask & unix.IN_MODIFY) == unix.IN_MODIFY {
					alertType = "SENSITIVE_FILE_MODIFIED"
					msg = "Suspicious WRITE activity detected on sensitive file: " + path
				}

				alert := models.Alert{
					AlertType: alertType,
					Message:   msg,
					CreatedAt: time.Now(),
				}
				if err := db.DB.Create(&alert).Error; err == nil {
					// Use non-blocking send or small buffered channel to avoid deadlocks
					select {
					case alertChan <- alert:
					default:
						log.Printf("Alert channel full, dropped file alert.")
					}
				}
			}
		}
	}
}
