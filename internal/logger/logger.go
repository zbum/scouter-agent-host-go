package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	instance *Logger
	once     sync.Once
)

type Logger struct {
	mu       sync.Mutex
	logDir   string
	keepDays int
	rotation bool

	currentDate string
	file        *os.File

	lastLogIDs map[string]time.Time
	stopCh     chan struct{}
}

func GetInstance() *Logger {
	once.Do(func() {
		instance = &Logger{
			logDir:     "./logs",
			keepDays:   365,
			rotation:   true,
			lastLogIDs: make(map[string]time.Time),
			stopCh:     make(chan struct{}),
		}
		go instance.cleanupLoop()
	})
	return instance
}

func (l *Logger) SetLogDir(dir string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logDir = dir
}

func (l *Logger) SetKeepDays(days int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.keepDays = days
}

func (l *Logger) SetRotation(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rotation = enabled
}

func Println(id string, msg interface{}) {
	GetInstance().println(id, 0, msg)
}

func PrintlnThrottled(id string, sec int, msg interface{}) {
	GetInstance().println(id, sec, msg)
}

func Info(msg string) {
	GetInstance().println("INFO", 0, msg)
}

func (l *Logger) println(id string, throttleSec int, msg interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if throttleSec > 0 {
		if last, ok := l.lastLogIDs[id]; ok {
			if time.Since(last) < time.Duration(throttleSec)*time.Second {
				return
			}
		}
		l.lastLogIDs[id] = time.Now()
	}

	now := time.Now()
	dateStr := now.Format("20060102")
	logMsg := fmt.Sprintf("[%s] [%s] %v", now.Format("2006-01-02 15:04:05"), id, msg)

	log.Println(logMsg)

	if l.rotation {
		if l.currentDate != dateStr || l.file == nil {
			l.rotateFile(dateStr)
		}
		if l.file != nil {
			fmt.Fprintln(l.file, logMsg)
		}
	}
}

func (l *Logger) rotateFile(dateStr string) {
	if l.file != nil {
		l.file.Close()
	}

	if err := os.MkdirAll(l.logDir, 0755); err != nil {
		log.Printf("Failed to create log dir: %v", err)
		return
	}

	filename := filepath.Join(l.logDir, fmt.Sprintf("agent-%s.log", dateStr))
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return
	}
	l.file = f
	l.currentDate = dateStr
}

func (l *Logger) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-l.stopCh:
			return
		case <-ticker.C:
			l.cleanOldLogs()
		}
	}
}

func (l *Logger) cleanOldLogs() {
	l.mu.Lock()
	keepDays := l.keepDays
	logDir := l.logDir
	l.mu.Unlock()

	entries, err := os.ReadDir(logDir)
	if err != nil {
		return
	}

	cutoff := time.Now().AddDate(0, 0, -keepDays)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(logDir, entry.Name()))
		}
	}
}

func (l *Logger) Stop() {
	close(l.stopCh)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}
