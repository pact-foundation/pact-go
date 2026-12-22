// Package consumer contains the main Pact DSL used in the Consumer
// collaboration test cases, and Provider contract test verification.
package consumer

// TODO: setup a proper state machine to prevent actions -> use type state fluent pattern
// Current issues
// 1. Setup needs to be initialised to get a port -> should be resolved by creating the server at the point of verification
// 2. Ensure that interactions are properly cleared
// 3. Need to ensure only v2 or v3 matchers are added

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pact-foundation/pact-go/v2/command"
	"github.com/pact-foundation/pact-go/v2/internal/native"
	logging "github.com/pact-foundation/pact-go/v2/log"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/utils"
)

// defaultClientTimeout is how long the mock server client waits for the
// native library when MockHTTPProviderConfig.ClientTimeout is left unset.
const defaultClientTimeout = 10 * time.Second

// MockHTTPProviderConfig provides the configuration options for an HTTP mock server
// consumer test.
type MockHTTPProviderConfig struct {
	// Consumer is the name of the Consumer/Client.
	Consumer string

	// Provider is the name of the Providing service.
	Provider string

	// Location of Pact external service invocation output logging.
	// Defaults to `<cwd>/logs`.
	LogDir string

	// Pact files will be saved in this folder.
	// Defaults to `<cwd>/pacts`.
	PactDir string

	// Host is the address of the Mock and Verification Service runs on
	// Examples include 'localhost', '127.0.0.1', '[::1]'
	// Defaults to 'localhost'
	Host string

	// Network is the network of the Mock and Verification Service
	// Examples include 'tcp', 'tcp4', 'tcp6'
	// Defaults to 'tcp'
	// Network string

	// Ports MockServer can be deployed to, can be CSV or Range with a dash
	// Example "1234", "12324,5667", "1234-5667"
	AllowedMockServerPorts string

	// Port the mock service should run on. Leave blank to have one assigned
	// automatically by the OS.
	// Use AllowedMockServerPorts to constrain the assigned range.
	Port int

	// ClientTimeout specifies how long to wait for Pact CLI to start
	// Can be increased to reduce likelihood of intermittent failure
	// Defaults to 10s
	ClientTimeout time.Duration

	// TLS enables a mock service behind a self-signed certificate
	// TODO: document and test this
	TLS bool
}

// httpMockProvider is the entrypoint for http consumer tests
// This object is not thread safe.
type httpMockProvider struct {
	specificationVersion models.SpecificationVersion
	config               MockHTTPProviderConfig
	mockserver           *native.MockServer
}

// MockServerConfig stores the address configuration details of the server for the current executing test
// This is most useful for the use of OS assigned, dynamic ports and parallel tests.
type MockServerConfig struct {
	Port      int
	Host      string
	TLSConfig *tls.Config
}

// ExecuteTest runs the current test case against a Mock Service.
// Will cleanup interactions between tests within a suite
// and write the pact file if successful.
func (p *httpMockProvider) ExecuteTest(t *testing.T, integrationTest func(MockServerConfig) error) error {
	t.Helper()
	log.Println("[DEBUG] pact verify")

	// The port of this test's mock server is kept apart from p.config.Port, so a
	// port the user configured is still there for the next test.
	var err error
	port := p.config.Port
	if p.config.AllowedMockServerPorts != "" && port <= 0 {
		port, err = utils.FindPortInRange(p.config.AllowedMockServerPorts)
	} else if port <= 0 {
		port, err = 0, nil
	}

	if err != nil {
		return errors.New("error: unable to find free port, mock server will fail to start")
	}

	port, err = p.mockserver.Start(fmt.Sprintf("%s:%d", p.config.Host, port), p.config.TLS)
	defer p.reset(port)
	if err != nil {
		//nolint:wrapcheck // MockServer.Start returns the internal/native sentinels
		// (ErrNoInteractions, ErrInvalidMockServerConfig, ...) whose text mirrors the
		// pact_ffi return code; ExecuteTest hands it straight to the user's test output.
		return err
	}

	// Run the integration test
	err = integrationTest(MockServerConfig{
		Port:      port,
		Host:      p.config.Host,
		TLSConfig: GetTLSConfigForTLSMockServer(),
	})

	res, mismatches := p.mockserver.Verify(port, p.config.PactDir)
	p.displayMismatches(t, mismatches)

	if err != nil {
		return err
	}

	if !res {
		return fmt.Errorf("pact validation failed: %+v %+v", res, mismatches)
	}

	if len(mismatches) > 0 {
		return fmt.Errorf("pact validation failed: %+v", mismatches)
	}

	p.mockserver.CleanupPlugins()

	return p.writePact(port)
}

// configure applies the defaults for any unset consumer test configuration.
func (p *httpMockProvider) configure() {
	log.Println("[DEBUG] pact setup")
	dir, _ := os.Getwd()

	if p.config.Host == "" {
		p.config.Host = "127.0.0.1"
	}

	if p.config.LogDir == "" {
		p.config.LogDir = filepath.Join(dir, "logs")
	}

	if p.config.PactDir == "" {
		p.config.PactDir = filepath.Join(dir, "pacts")
	}

	if p.config.ClientTimeout == 0 {
		p.config.ClientTimeout = defaultClientTimeout
	}

	p.mockserver = native.NewHTTPPact(p.config.Consumer, p.config.Provider)
	p.mockserver.WithMetadata("pact-go", "version", strings.TrimPrefix(command.Version, "v"))
	switch p.specificationVersion {
	case models.V2:
		p.mockserver.WithSpecificationVersion(native.SPECIFICATION_VERSION_V2)
	case models.V3:
		p.mockserver.WithSpecificationVersion(native.SPECIFICATION_VERSION_V3)
	case models.V4:
		p.mockserver.WithSpecificationVersion(native.SPECIFICATION_VERSION_V4)
	}
	native.Init(string(logging.LogLevel()))
}

// Clear state between tests.
func (p *httpMockProvider) reset(port int) {
	p.mockserver.CleanupMockServer(port)
	p.mockserver.CleanupPlugins()
	p.configure()
}

// TODO: improve / pretty print this to make it really easy to understand the problems
// See existing Pact/Ruby code examples.
func (p *httpMockProvider) displayMismatches(t *testing.T, mismatches []native.MismatchedRequest) {
	t.Helper()
	if len(mismatches) > 0 {
		if len(callerInfo()) > 0 {
			fmt.Printf("\n\n%s:\n", callerInfo()[len(callerInfo())-1])
		}
		fmt.Println("\tPact Verification Failed for:", t.Name())
		fmt.Println()
		fmt.Println("\t\tDiff:")
		log.Println("[INFO] pact validation failed, errors: ")
		for _, m := range mismatches {
			formattedRequest := fmt.Sprintf("%s %s", m.Method, m.Path)
			switch m.Type {
			case "missing-request":
				fmt.Printf("\t\texpected: \t%s (Expected request that was not received)\n", formattedRequest)
			case "request-not-found":
				fmt.Printf("\t\tactual: \t%s (Unexpected request was received)\n", formattedRequest)
			default:
				// TODO:
			}

			for _, detail := range m.Mismatches {
				switch detail.Type {
				case "HeaderMismatch":
					fmt.Printf("\t\t\t%s\n:", detail.Mismatch)
					fmt.Println("\t\t\texpected: \t", detail.Expected)
					fmt.Println("\t\t\tactual: \t", detail.Actual)
				case "BodyMismatch":
					fmt.Printf("\t\t\t%s\n", detail.Mismatch)
					fmt.Println("\t\t\texpected:\t", detail.Expected)
					fmt.Println("\t\t\tactual:\t\t", detail.Actual)
				}
			}
		}
		fmt.Println()
		fmt.Println()
	}
}

// Stolen from "github.com/stretchr/testify/assert".
func callerInfo() []string {
	var pc uintptr
	var ok bool
	var file string
	var line int
	var name string

	callers := []string{}
	for i := 0; ; i++ {
		pc, file, line, ok = runtime.Caller(i)
		if !ok {
			// The breaks below failed to terminate the loop, and we ran off the
			// end of the call stack.
			break
		}

		// This is a huge edge case, but it will panic if this is the case, see #180
		if file == "<autogenerated>" {
			break
		}

		f := runtime.FuncForPC(pc)
		if f == nil {
			break
		}
		name = f.Name()

		// testing.tRunner is the standard library function that calls
		// tests. Subtests are called directly by tRunner, without going through
		// the Test/Benchmark/Example function that contains the t.Run calls, so
		// with subtests we should break when we hit tRunner, without adding it
		// to the list of callers.
		if name == "testing.tRunner" {
			break
		}

		parts := strings.Split(file, "/")
		file = parts[len(parts)-1]
		if len(parts) > 1 {
			dir := parts[len(parts)-2]
			if (dir != "assert" && dir != "mock" && dir != "require") || file == "mock_test.go" {
				callers = append(callers, fmt.Sprintf("%s:%d", file, line))
			}
		}

		// Drop the package
		segments := strings.Split(name, ".")
		name = segments[len(segments)-1]
		if isTest(name, "Test") ||
			isTest(name, "Benchmark") ||
			isTest(name, "Example") {
			break
		}
	}

	return callers
}

// Stolen from the `go test` tool.
// isTest tells whether name looks like a test (or benchmark, according to prefix).
// It is a Test (say) if there is a character after Test that is not a lower-case letter.
// We don't want TesticularCancer.
func isTest(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	if len(name) == len(prefix) { // "Test" is ok
		return true
	}
	r, _ := utf8.DecodeRuneInString(name[len(prefix):])
	return !unicode.IsLower(r)
}

// writePact may be called after each interaction with a mock server is completed
// the shared core is threadsafe and will merge, as long as the requests come from a single process
// (that is, there isn't separate) instances of the FFI running simultaneously.
func (p *httpMockProvider) writePact(port int) error {
	log.Println("[DEBUG] write pact file")
	if port != 0 {
		//nolint:wrapcheck // WritePactFile returns the internal/native sentinels
		// (ErrUnableToWritePactFile, ErrMockServerNotfound, ...) whose text mirrors the
		// pact_ffi return code.
		return p.mockserver.WritePactFile(port, p.config.PactDir)
	}
	return errors.New("pact server not yet started")
}

// GetTLSConfigForTLSMockServer gets an http transport with
// the certificates already trusted. Alternatively, simply set
// trust level to insecure.
func GetTLSConfigForTLSMockServer() *tls.Config {
	return native.GetTLSConfig()
}
