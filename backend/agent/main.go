//go:build linux

// The PulseWatch agent reports this machine's usage every 15 seconds.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const interval = 15 * time.Second

var client = &http.Client{Timeout: 10 * time.Second}

func read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Printf("read %s: %v", path, err)
	}
	return string(b)
}

func num(s string) uint64 { n, _ := strconv.ParseUint(s, 10, 64); return n }

// cpuTimes returns total and idle time since boot.
func cpuTimes() (total, idle uint64) {
	line, _, _ := strings.Cut(read("/proc/stat"), "\n")
	for i, f := range strings.Fields(line) {
		if i == 0 || i > 8 { // label, or guest time already counted in user time
			continue
		}
		total += num(f)
		if i == 4 || i == 5 { // idle, iowait
			idle += num(f)
		}
	}
	return
}

func memory() (used, total uint64) {
	var free uint64
	for _, l := range strings.Split(read("/proc/meminfo"), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			total = num(f[1]) * 1024
		case "MemAvailable:":
			free = num(f[1]) * 1024
		}
	}
	return total - free, total
}

func disk() (used, total uint64) {
	var s syscall.Statfs_t
	if err := syscall.Statfs("/", &s); err != nil {
		log.Printf("disk: %v", err)
		return
	}
	size := uint64(s.Bsize)
	return (s.Blocks - s.Bfree) * size, s.Blocks * size
}

// netBytes sums received and sent bytes on all interfaces except loopback.
func netBytes() (rx, tx uint64) {
	for _, l := range strings.Split(read("/proc/net/dev"), "\n") {
		name, rest, ok := strings.Cut(l, ":")
		f := strings.Fields(rest)
		if ok && strings.TrimSpace(name) != "lo" && len(f) >= 9 {
			rx += num(f[0])
			tx += num(f[8])
		}
	}
	return
}

func rate(now, before uint64, seconds float64) uint64 {
	if now < before { // counter reset
		return 0
	}
	return uint64(float64(now-before) / seconds)
}

func post(url, token string, body any) (int, []byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	return res.StatusCode, out, err
}

// register logs in once, creates this server and saves its token.
func register(api, file string) string {
	in := bufio.NewScanner(os.Stdin)
	ask := func(q string) string { fmt.Print(q); in.Scan(); return strings.TrimSpace(in.Text()) }
	email := ask("PulseWatch email: ")
	password := ask("PulseWatch password (visible while you type): ")

	var login struct{ Token string }
	code, out, err := post(api+"/auth/login", "", map[string]string{"email": email, "password": password})
	if err != nil || code != 200 || json.Unmarshal(out, &login) != nil {
		log.Fatalf("login failed (status %d): %v %s", code, err, out)
	}
	host, _ := os.Hostname()
	var created struct{ Token string }
	code, out, err = post(api+"/servers", login.Token, map[string]string{"name": host})
	if err != nil || code != 201 || json.Unmarshal(out, &created) != nil {
		log.Fatalf("registration failed (status %d): %v %s", code, err, out)
	}
	if err := os.WriteFile(file, []byte(created.Token), 0o600); err != nil {
		log.Fatalf("save token: %v", err)
	}
	return created.Token
}

func main() {
	api := os.Getenv("PULSEWATCH_URL")
	if api == "" {
		api = "http://localhost:8080/api/v1"
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(home, ".pulsewatch-agent-token")
	saved, _ := os.ReadFile(file)
	token := strings.TrimSpace(string(saved))
	if token == "" {
		token = register(api, file)
	}

	host, _ := os.Hostname()
	total, idle := cpuTimes()
	rx, tx := netBytes()
	last := time.Now()
	log.Printf("reporting to %s every %s", api, interval)
	for range time.Tick(interval) {
		t, i := cpuTimes()
		r, s := netBytes()
		secs := time.Since(last).Seconds()
		last = time.Now()
		cpu := 0.0
		if t > total {
			cpu = min(100, max(0, 100*(1-(float64(i)-float64(idle))/float64(t-total))))
		}
		memUsed, memTotal := memory()
		diskUsed, diskTotal := disk()
		up, _, _ := strings.Cut(read("/proc/uptime"), ".")
		code, out, err := post(api+"/agent/metrics", token, map[string]any{
			"hostname": host, "cpu_percent": cpu,
			"mem_used": memUsed, "mem_total": memTotal,
			"disk_used": diskUsed, "disk_total": diskTotal,
			"net_rx_bps": rate(r, rx, secs), "net_tx_bps": rate(s, tx, secs),
			"uptime_seconds": num(up),
		})
		total, idle, rx, tx = t, i, r, s
		switch {
		case err != nil:
			log.Printf("send failed: %v", err)
		case code == 401:
			log.Fatalf("token rejected. Delete %s and run again.", file)
		case code != 204:
			log.Printf("send failed: status %d %s", code, out)
		default:
			log.Printf("sent: cpu %.0f%%, memory %d%%", cpu, memUsed*100/max(memTotal, 1))
		}
	}
}
