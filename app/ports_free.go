package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

const (
	loopback     = "127.0.0.1"
	readyTimeout = 10 * time.Second
	dialTimeout  = 500 * time.Millisecond
	dialPause    = 50 * time.Millisecond
)

// freePorts returns n distinct ports of the loopback that are free now.
func freePorts(n int) ([]uint16, error) {
	ports := make([]uint16, 0, n)
	listeners := make([]net.Listener, 0, n)
	// All are open at once, so that no port is given twice.
	defer func() {
		for _, listener := range listeners {
			// Nothing was accepted, so there is nothing to lose.
			listener.Close()
		}
	}()
	for range n {
		listener, err := net.Listen("tcp", net.JoinHostPort(loopback, "0"))
		if err != nil {
			return nil, fmt.Errorf("find a free port: %w", err)
		}
		listeners = append(listeners, listener)
		address, ok := listener.Addr().(*net.TCPAddr)
		if !ok {
			return nil, errors.New("find a free port: not a TCP address")
		}
		ports = append(ports, uint16(address.Port))
	}
	return ports, nil
}

// sessionEnded reports a session that was over before its ports were ready. It
// holds the value of Done, which is delivered only once.
type sessionEnded struct {
	exit error // may be nil
}

func (e *sessionEnded) Error() string {
	const message = "the proxy core exited before its ports were ready"
	if e.exit == nil {
		return message
	}
	return message + ": " + e.exit.Error()
}

func (e *sessionEnded) Unwrap() error { return e.exit }

// waitReady waits until every port of a session accepts connections.
func waitReady(ctx context.Context, session Session, ports []uint16) error {
	deadline := time.NewTimer(readyTimeout)
	defer deadline.Stop()
	dialer := net.Dialer{Timeout: dialTimeout}
	for _, port := range ports {
		address := net.JoinHostPort(loopback, strconv.Itoa(int(port)))
		for {
			connection, err := dialer.DialContext(ctx, "tcp", address)
			if err == nil {
				// The connection only probed the port.
				connection.Close()
				break
			}
			select {
			case exit := <-session.Done():
				return &sessionEnded{exit: exit}
			case <-ctx.Done():
				return ctx.Err()
			case <-deadline.C:
				return errors.New("the ports of the proxy core are not ready in time")
			case <-time.After(dialPause):
			}
		}
	}
	// Another process may have answered on a port of a session that is over.
	select {
	case exit := <-session.Done():
		return &sessionEnded{exit: exit}
	default:
		return nil
	}
}
