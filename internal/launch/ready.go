package launch

import (
	"fmt"
	"time"

	"github.com/gssquared/gssquared-mcp/internal/client"
)

// WaitHello probes the debug socket until HELLO succeeds or timeout.
func WaitHello(socket string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		c := client.New()
		if err := c.Connect(socket); err != nil {
			last = err
			time.Sleep(50 * time.Millisecond)
			continue
		}
		_, err := c.Hello(0)
		_ = c.Close()
		if err == nil {
			return nil
		}
		last = err
		time.Sleep(50 * time.Millisecond)
	}
	if last == nil {
		last = fmt.Errorf("debug socket not ready: %s", socket)
	}
	return fmt.Errorf("wait hello: %w", last)
}
