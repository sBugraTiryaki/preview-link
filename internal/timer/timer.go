package timer

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/preview-link/preview-link/internal/logger"
)

type Timer struct {
	duration   time.Duration
	log        *logger.Logger
	onShutdown func()
}

func New(hours int, log *logger.Logger, onShutdown func()) *Timer {
	return &Timer{
		duration:   time.Duration(hours) * time.Hour,
		log:        log,
		onShutdown: onShutdown,
	}
}

func (t *Timer) Start() {
	endTime := time.Now().Add(t.duration)

	// Handle graceful shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Ticker for periodic updates
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	// Initial countdown display
	t.log.Countdown(time.Until(endTime))

	for {
		select {
		case <-sigChan:
			t.log.Shutdown()
			t.onShutdown()
			os.Exit(0)

		case <-ticker.C:
			remaining := time.Until(endTime)
			if remaining > 0 {
				t.log.Countdown(remaining)
			}

		case <-time.After(time.Until(endTime)):
			t.log.Shutdown()
			t.onShutdown()
			os.Exit(0)
		}
	}
}
