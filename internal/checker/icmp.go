package checker

import (
	"fmt"
	"net"
	"os"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

// Ping sends a single ICMP echo request to dest and returns the
// round-trip latency. Unlike ICMPChecker, this opens a raw ICMP socket
// directly (rather than shelling out to the OS "ping" binary) and
// typically requires elevated privileges (root or CAP_NET_RAW). It
// measures latency for the "ping" command; it isn't a Checker itself —
// that interface reports up/down, not a duration.
func Ping(dest string) (time.Duration, error) {
	conn, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return 0, fmt.Errorf("open icmp socket (needs root/CAP_NET_RAW): %w", err)
	}
	defer conn.Close()

	msg := icmp.Message{
		Type: ipv4.ICMPTypeEcho, Code: 0,
		Body: &icmp.Echo{ID: os.Getpid() & 0xffff, Seq: 1, Data: []byte("ping")},
	}
	b, err := msg.Marshal(nil)
	if err != nil {
		return 0, err
	}

	dst, err := net.ResolveIPAddr("ip4", dest)
	if err != nil {
		return 0, err
	}

	start := time.Now()
	if _, err := conn.WriteTo(b, dst); err != nil {
		return 0, err
	}

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return 0, err
	}
	reply := make([]byte, 1500)
	n, _, err := conn.ReadFrom(reply)
	if err != nil {
		return 0, err
	}
	latency := time.Since(start)

	rm, err := icmp.ParseMessage(1, reply[:n]) // 1 = ICMP protocol number
	if err != nil {
		return 0, err
	}
	if rm.Type != ipv4.ICMPTypeEchoReply {
		return 0, fmt.Errorf("unexpected reply type: %v", rm.Type)
	}

	return latency, nil
}
