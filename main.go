package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"sync"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	botToken       = "xxx"
	chatID         = "xxx"
	discordWebhook = "xxx"
	logFile        = "tasks.log"
	jmeterPath     = "/opt/jmeter/bin/jmeter.sh"
)

var mentions = "cc: <@412498553890537472> <@441253645187809310> <@796929862564052992> <@611935772551151638>"

func main() {
	fileFlag := flag.String("f", "", "File daftar task")
	daemonFlag := flag.Bool("d", false, "Jalankan di background")
	logFlag := flag.Bool("log", false, "Lihat log")
	parallelFlag := flag.Bool("p", false, "Jalankan semua task secara paralel")
	flag.Parse()

	if *logFlag {
		showLog()
		return
	}

	if *daemonFlag {
		// Jalankan ulang program di background tanpa flag -d
		cmd := exec.Command(os.Args[0], removeFlag(os.Args[1:], "-d")...)
		cmd.Stdout = nil
		cmd.Stderr = nil
		err := cmd.Start()
		if err != nil {
			fmt.Println("Gagal jalan di background:", err)
			return
		}
		fmt.Println("Jalan di background dengan PID", cmd.Process.Pid)
		return
	}

	if *fileFlag == "" {
		fmt.Println("Gunakan -f untuk file daftar task")
		return
	}

	tasks, err := readTasks(*fileFlag)
	if err != nil {
		fmt.Println("Gagal baca file:", err)
		return
	}

	logWriter, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Gagal buka log file:", err)
		return
	}
	defer logWriter.Close()
	logger := log.New(io.MultiWriter(os.Stdout, logWriter), "", log.LstdFlags)

	if *parallelFlag {
		sendNotification("🚒 Menjalankan semua task secara parallel", logger)
		logger.Printf("🚒 Menjalankan semua task secara parallel")
		var wg sync.WaitGroup
		for _, task := range tasks {
			wg.Add(1)
			go func(task string) {
				defer wg.Done()
				logFileName := task + ".log"
				logWriter, err := os.OpenFile(logFileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				if err != nil {
					logger.Printf("Gagal buka log file untuk %s: %v", task, err)
					return
				}
				defer logWriter.Close()
				taskLogger := log.New(io.MultiWriter(os.Stdout, logWriter), "", log.LstdFlags)
				runJMeterTask(task, taskLogger)
			}(task)
		}
		wg.Wait()
	} else {
		sendNotification("🏍️ Menjalankan semua task secara serial", logger)
		logger.Printf("🏍️ Menjalankan semua task secara serial")
		for _, task := range tasks {
			runJMeterTask(task, logger)
		}
	}

	// Notifikasi selesai: Telegram tanpa mentions, Discord dengan mentions
	msg := "🏁🏁🏁 Semua task selesai! 🏁🏁🏁"
	sendTelegram(msg, logger) // tanpa mentions
	discordMsg := msg + "\n" + mentions
	sendDiscordNotification(discordMsg, logger)
}

func removeFlag(args []string, flag string) []string {
	var out []string
	for _, a := range args {
		if a != flag {
			out = append(out, a)
		}
	}
	return out
}

func readTasks(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var tasks []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			tasks = append(tasks, line)
		}
	}
	return tasks, scanner.Err()
}

func showLog() {
	data, err := os.ReadFile(logFile)
	if err != nil {
		fmt.Println("Gagal baca log:", err)
		return
	}
	fmt.Println(string(data))
}

func runJMeterTask(baseName string, logger *log.Logger) {
	c := cases.Title(language.Und)
	label := c.String(strings.ReplaceAll(baseName, "-", " "))
	jmxFile := fmt.Sprintf("%s.jmx", baseName)
	csvFile := fmt.Sprintf("%s.csv", baseName)

	logger.Printf("🚀 Menjalankan %s: %s", label, jmxFile)
	sendNotification(fmt.Sprintf("🚀 Mulai %s: %s", label, jmxFile), logger)

	if _, err := os.Stat(csvFile); err == nil {
		logger.Printf("🗑️ Menghapus file CSV lama: %s", csvFile)
		sendNotification(fmt.Sprintf("🗑️ Menghapus file CSV lama: `%s`", csvFile), logger)
		os.Remove(csvFile)
	}

	cmd := exec.Command(jmeterPath, "-n", "-t", jmxFile, "-l", csvFile)
	cmd.Stdout = logger.Writer()
	cmd.Stderr = logger.Writer()
	cmd.Run()

	logger.Printf("✅ Selesai %s: %s", label, jmxFile)
	sendNotification(fmt.Sprintf("✅ Selesai %s: %s", label, jmxFile), logger)

	generateReport(baseName, logger)
}

func generateReport(baseName string, logger *log.Logger) {
	timestamp := time.Now().Format("0601021504")
	reportDir := fmt.Sprintf("./reports/%s_report_%s", baseName, timestamp)
	os.MkdirAll("./reports", 0755)
	csvFile := fmt.Sprintf("%s.csv", baseName)

	if _, err := os.Stat(csvFile); os.IsNotExist(err) {
		logger.Printf("❌ File %s tidak ditemukan.", csvFile)
		sendNotification(fmt.Sprintf("❌ Gagal generate report: file *%s* tidak ditemukan.", csvFile), logger)
		return
	}

	logger.Printf("📊 Generating HTML Report for %s", csvFile)
	sendNotification(fmt.Sprintf("📊 Mulai generate report untuk *%s*...", csvFile), logger)

	cmd := exec.Command(jmeterPath, "-g", csvFile, "-o", reportDir)
	cmd.Stdout = logger.Writer()
	cmd.Stderr = logger.Writer()
	cmd.Run()

	analyzeAndNotify(csvFile, logger)
	logger.Printf("✅ Report generated: %s", reportDir)
	sendNotification(fmt.Sprintf("✅ Selesai generate report untuk *%s*. Report di: `%s`", csvFile, reportDir), logger)

}

func analyzeAndNotify(csvFile string, logger *log.Logger) {
	file, err := os.Open(csvFile)
	if err != nil {
		logger.Printf("❌ File tidak ditemukan: %s", csvFile)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var (
		count               int
		errorCount          int
		firstTime, lastTime float64
		sumElapsed          float64
		row                 int
	)
	for scanner.Scan() {
		row++
		if row == 1 {
			continue // skip header
		}
		fields := strings.Split(scanner.Text(), ",")
		if len(fields) < 8 {
			continue
		}
		timeVal, _ := parseFloat(fields[0])
		elapsed, _ := parseFloat(fields[1])
		if count == 0 {
			firstTime = timeVal / 1000
		}
		lastTime = timeVal / 1000
		count++
		sumElapsed += elapsed
		// Kolom ke-8 (indeks 7) = success (true/false)
		if strings.ToLower(strings.TrimSpace(fields[7])) != "true" {
			errorCount++
		}
	}
	if count == 0 {
		logger.Printf("❌ Tidak ada sample ditemukan di file CSV.")
		return
	}
	duration := lastTime - firstTime
	tps := 0.0
	if duration > 0 {
		tps = float64(count) / duration
	}
	avgResponse := 0.0
	if count > 0 {
		avgResponse = sumElapsed / float64(count)
	}
	durationMinutes := duration / 60.0
	errorRate := 0.0
	if count > 0 {
		errorRate = float64(errorCount) / float64(count) * 100.0
	}
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")

	logger.Printf("📊 Analisis selesai:")
	logger.Printf("  Total Samples : %d", count)
	logger.Printf("  Duration (s)  : %.2f", duration)
	logger.Printf("  TPS           : %.2f", tps)
	logger.Printf("  Avg Response  : %.2f ms", avgResponse)
	logger.Printf("  Error Rate    : %.2f%%", errorRate)

	payload := map[string]interface{}{
		"username": "PerformanceTest Bot",
		"embeds": []map[string]interface{}{
			{
				"title":       "Hasil Test Load",
				"description": fmt.Sprintf("Berikut adalah hasil analisis dari file CSV: %s", csvFile),
				"color":       65280,
				"fields": []map[string]interface{}{
					{"name": "Status", "value": "✅ Sukses", "inline": true},
					{"name": "Durasi", "value": fmt.Sprintf("%.1f menit", durationMinutes), "inline": true},
					{"name": "Total Samples", "value": fmt.Sprintf("%d", count), "inline": true},
					{"name": "TPS", "value": fmt.Sprintf("%.2f", tps), "inline": true},
					{"name": "Avg Response Time", "value": fmt.Sprintf("%.2f ms", avgResponse), "inline": true},
					{"name": "Error Rate", "value": fmt.Sprintf("%.2f%%", errorRate), "inline": true},
				},
				"footer": map[string]interface{}{
					"text":     "CI/CD Pipeline",
					"icon_url": "https://i.imgur.com/qPHWCup_d.webp?maxwidth=520&shape=thumb&fidelity=high",
				},
				"timestamp": timestamp,
			},
		},
	}
	payloadBytes, _ := json.Marshal(payload)
	logger.Printf("🚀 Mengirim notifikasi ke Discord...")
	sendDiscord(payloadBytes, logger)
	logger.Printf("✅ Notifikasi terkirim.")

	// Kirim ringkasan ke Telegram
	telegramMsg := fmt.Sprintf(
		"📊 Hasil Analisis %s\nTotal: %d | Durasi: %.1f mnt | TPS: %.2f | Avg: %.2f ms | Error: %.2f%%",
		csvFile, count, durationMinutes, tps, avgResponse, errorRate,
	)
	sendTelegram(telegramMsg, logger)

	logger.Printf("✅ Notifikasi analisis terkirim ke Telegram.")
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}

func sendNotification(message string, logger *log.Logger) {
	// Discord juga dikirim di sini agar mirip script bash
	go func() {
		discordPayload := map[string]string{"content": message}
		payloadBytes, _ := json.Marshal(discordPayload)
		http.Post(discordWebhook, "application/json", bytes.NewBuffer(payloadBytes))
	}()

	resp, err := http.PostForm(
		fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken),
		map[string][]string{
			"chat_id": {chatID},
			"text":    {message},
		},
	)
	if err != nil {
		logger.Printf("Gagal kirim Telegram: %v", err)
		return
	}
	defer resp.Body.Close()
}

func sendDiscord(payload []byte, logger *log.Logger) {
	resp, err := http.Post(discordWebhook, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		logger.Printf("Gagal kirim Discord: %v", err)
		return
	}
	defer resp.Body.Close()
}

func sendTelegram(message string, logger *log.Logger) {
	resp, err := http.PostForm(
		fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken),
		map[string][]string{
			"chat_id": {chatID},
			"text":    {message},
		},
	)
	if err != nil {
		logger.Printf("Gagal kirim Telegram: %v", err)
		return
	}
	defer resp.Body.Close()
}

// Tambahkan fungsi baru untuk notifikasi Discord saja
func sendDiscordNotification(message string, logger *log.Logger) {
	discordPayload := map[string]string{"content": message}
	payloadBytes, _ := json.Marshal(discordPayload)
	http.Post(discordWebhook, "application/json", bytes.NewBuffer(payloadBytes))
}
