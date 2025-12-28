package logger

import (
	"fmt"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
)

type Logger struct{}

func New() *Logger {
	return &Logger{}
}

func (l *Logger) Info(message string) {
	fmt.Printf("%s[INFO]%s %s\n", colorBlue, colorReset, message)
}

func (l *Logger) Success(message string) {
	fmt.Printf("%s✓%s %s\n", colorGreen, colorReset, message)
}

func (l *Logger) Error(message string) {
	fmt.Printf("%s✗ ERROR:%s %s\n", colorRed, colorReset, message)
}

func (l *Logger) Warning(message string) {
	fmt.Printf("%s⚠%s %s\n", colorYellow, colorReset, message)
}

func (l *Logger) Step(step int, total int, message string) {
	fmt.Printf("%s[%d/%d]%s %s\n", colorCyan, step, total, colorReset, message)
}

func (l *Logger) Progress(message string) {
	fmt.Printf("%s→%s %s...\n", colorGray, colorReset, message)
}

func (l *Logger) URL(url string) {
	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════════════════════════╗%s\n", colorGreen, colorReset)
	fmt.Printf("%s║%s  Preview URL: %s%-43s%s %s║%s\n", colorGreen, colorReset, colorCyan, url, colorReset, colorGreen, colorReset)
	fmt.Printf("%s╚══════════════════════════════════════════════════════════╝%s\n", colorGreen, colorReset)
	fmt.Println()
}

func (l *Logger) Countdown(remaining time.Duration) {
	hours := int(remaining.Hours())
	minutes := int(remaining.Minutes()) % 60
	fmt.Printf("%s⏱%s  Time remaining: %dh %dm\n", colorYellow, colorReset, hours, minutes)
}

func (l *Logger) Banner() {
	fmt.Println()
	fmt.Printf("%s╔═══════════════════════════════════════╗%s\n", colorCyan, colorReset)
	fmt.Printf("%s║%s   🚀 Preview-Link for Laravel         %s║%s\n", colorCyan, colorReset, colorCyan, colorReset)
	fmt.Printf("%s║%s   Instant preview URLs for your app  %s║%s\n", colorCyan, colorReset, colorCyan, colorReset)
	fmt.Printf("%s╚═══════════════════════════════════════╝%s\n", colorCyan, colorReset)
	fmt.Println()
}

func (l *Logger) Shutdown() {
	fmt.Println()
	fmt.Printf("%s════════════════════════════════════════%s\n", colorYellow, colorReset)
	fmt.Printf("%s⏱  Preview time expired. Shutting down...%s\n", colorYellow, colorReset)
	fmt.Printf("%s════════════════════════════════════════%s\n", colorYellow, colorReset)
}
