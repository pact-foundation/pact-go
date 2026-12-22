package consumer

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"testing"

	"github.com/pact-foundation/pact-go/v2/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecuteTestKeepsConfiguredPort(t *testing.T) {
	port, err := utils.GetFreePort()
	require.NoError(t, err)

	p, err := NewV2Pact(MockHTTPProviderConfig{
		Consumer: "consumer",
		Provider: "provider",
		PactDir:  t.TempDir(),
		Port:     port,
	})
	require.NoError(t, err)

	assert.Equal(t, port, executeTestOnMockServer(t, p, "a first request on the configured port"))
	assert.Equal(t, port, executeTestOnMockServer(t, p, "a second request on the configured port"))
	assert.Equal(t, port, executeTestOnMockServer(t, p, "a third request on the configured port"))
}

func TestExecuteTestAssignsPortForEachTestWhenNoneConfigured(t *testing.T) {
	p, err := NewV2Pact(MockHTTPProviderConfig{
		Consumer: "consumer",
		Provider: "provider",
		PactDir:  t.TempDir(),
	})
	require.NoError(t, err)

	first := executeTestOnMockServer(t, p, "a request on an assigned port")

	// With that port taken, the next test only works if it is assigned a port
	// of its own instead of holding on to the port of the previous test.
	holdPort(t, first)

	second := executeTestOnMockServer(t, p, "a request while the previous port is taken")
	assert.NotEqual(t, first, second)
}

func TestExecuteTestPicksFromAllowedMockServerPortsForEachTest(t *testing.T) {
	first, err := utils.GetFreePort()
	require.NoError(t, err)
	second, err := utils.GetFreePort()
	require.NoError(t, err)

	p, err := NewV2Pact(MockHTTPProviderConfig{
		Consumer:               "consumer",
		Provider:               "provider",
		PactDir:                t.TempDir(),
		AllowedMockServerPorts: fmt.Sprintf("%d,%d", first, second),
	})
	require.NoError(t, err)

	assert.Equal(t, first, executeTestOnMockServer(t, p, "a request while both allowed ports are free"))

	// With the first allowed port taken, the next test has to move on to the
	// second one.
	holdPort(t, first)

	assert.Equal(t, second, executeTestOnMockServer(t, p, "a request while the first allowed port is taken"))
}

// executeTestOnMockServer runs one interaction through ExecuteTest, calls the
// mock server on the address the test was given and returns the port of that
// address.
func executeTestOnMockServer(t *testing.T, p *V2HTTPMockProvider, description string) int {
	t.Helper()

	var port int
	err := p.AddInteraction().
		UponReceiving(description).
		WithRequest("GET", "/").
		WillRespondWith(http.StatusOK).
		ExecuteTest(t, func(msc MockServerConfig) error {
			port = msc.Port

			url := "http://" + net.JoinHostPort(msc.Host, strconv.Itoa(msc.Port)) + "/"
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
			if err != nil {
				return fmt.Errorf("building the mock server request: %w", err)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				return fmt.Errorf("calling the mock server: %w", err)
			}
			defer func() { _ = res.Body.Close() }()

			return nil
		})
	require.NoError(t, err, description)

	return port
}

// holdPort listens on the given local port until the end of the test, so that
// no mock server can start on it.
func holdPort(t *testing.T, port int) {
	t.Helper()

	var lc net.ListenConfig
	l, err := lc.Listen(context.Background(), "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
}
