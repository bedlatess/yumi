package networkprobe

import (
	"log"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Result struct {
	LatencyMS  float64 `json:"latency_ms"`
	PacketLoss float64 `json:"packet_loss"`
}

func ProbeServerURLs(serverURLs []string, timeout time.Duration) Result {
	if len(serverURLs) == 0 {
		return Result{PacketLoss: 100}
	}

	results := make(chan float64, len(serverURLs))
	var wg sync.WaitGroup

	for _, serverURL := range serverURLs {
		serverURL := serverURL
		wg.Add(1)
		go func() {
			defer wg.Done()
			latency, err := probeURL(serverURL, timeout)
			if err != nil {
				log.Printf("[agent] ping probe to %s failed: %v", serverURL, err)
				return
			}
			results <- latency
		}()
	}

	wg.Wait()
	close(results)

	var total float64
	success := 0
	for latency := range results {
		total += latency
		success++
	}

	loss := float64(len(serverURLs)-success) / float64(len(serverURLs)) * 100
	if success == 0 {
		return Result{PacketLoss: loss}
	}

	return Result{
		LatencyMS:  total / float64(success),
		PacketLoss: loss,
	}
}

func probeURL(rawURL string, timeout time.Duration) (float64, error) {
	addr, err := addressFromURL(rawURL)
	if err != nil {
		return 0, err
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		if isPermissionError(err) {
			log.Printf("[agent] Ping module requires root/admin privilege")
		}
		return 0, err
	}
	conn.Close()

	return float64(time.Since(start).Microseconds()) / 1000.0, nil
}

func addressFromURL(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	host := parsed.Hostname()
	port := parsed.Port()
	if port == "" {
		switch parsed.Scheme {
		case "wss", "https":
			port = "443"
		default:
			port = "80"
		}
	}

	return net.JoinHostPort(host, port), nil
}

func isPermissionError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "permission") || strings.Contains(msg, "operation not permitted") || strings.Contains(msg, "access is denied")
}
