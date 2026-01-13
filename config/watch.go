package config

import (
	"os"
	"sync"
	"time"
)

// Watcher watches configuration files for changes
type Watcher struct {
	filePath    string
	lastModTime time.Time
	onChange    func()
	stopChan    chan bool
	mutex       sync.Mutex
	running     bool
}

// NewWatcher creates a new file watcher
func NewWatcher(filePath string, onChange func()) *Watcher {
	return &Watcher{
		filePath: filePath,
		onChange: onChange,
		stopChan: make(chan bool),
	}
}

// Start begins watching the file for changes
func (w *Watcher) Start(interval time.Duration) {
	w.mutex.Lock()
	if w.running {
		w.mutex.Unlock()
		return
	}
	w.running = true
	w.mutex.Unlock()

	// Get initial mod time
	info, err := os.Stat(w.filePath)
	if err == nil {
		w.lastModTime = info.ModTime()
	}

	go w.watch(interval)
}

// watch polls the file for changes
func (w *Watcher) watch(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.checkForChanges()
		case <-w.stopChan:
			return
		}
	}
}

// checkForChanges checks if the file has been modified
func (w *Watcher) checkForChanges() {
	info, err := os.Stat(w.filePath)
	if err != nil {
		return
	}

	if info.ModTime().After(w.lastModTime) {
		w.lastModTime = info.ModTime()
		if w.onChange != nil {
			w.onChange()
		}
	}
}

// Stop stops watching the file
func (w *Watcher) Stop() {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	if w.running {
		w.stopChan <- true
		w.running = false
	}
}

// WatchFile watches a config file and reloads on changes
func (c *Config) WatchFile(filePath string, interval time.Duration) *Watcher {
	watcher := NewWatcher(filePath, func() {
		c.LoadJSON(filePath)
	})
	watcher.Start(interval)
	return watcher
}
