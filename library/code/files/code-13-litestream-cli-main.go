// Source: benbjohnson/litestream — cmd/litestream/main.go  (excerpt: lines 1-237 of 2331 — entrypoint, dispatch, usage; config loading follows)
// Permalink: https://github.com/benbjohnson/litestream/blob/043a31004190d565b90e28a3062a33b9e0376ffa/cmd/litestream/main.go
// License: Apache-2.0 (c) Ben Johnson.

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/url"
	"os"
	"os/user"
	"path"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/superfly/ltx"
	_ "golang.org/x/crypto/x509roots/fallback"
	"gopkg.in/yaml.v2"
	_ "modernc.org/sqlite"

	"github.com/benbjohnson/litestream"
	"github.com/benbjohnson/litestream/abs"
	"github.com/benbjohnson/litestream/file"
	"github.com/benbjohnson/litestream/gs"
	"github.com/benbjohnson/litestream/internal"
	"github.com/benbjohnson/litestream/nats"
	"github.com/benbjohnson/litestream/oss"
	"github.com/benbjohnson/litestream/s3"
	"github.com/benbjohnson/litestream/sftp"
	"github.com/benbjohnson/litestream/webdav"
)

// Version is set via -ldflags "-X main.Version=..." on release and Makefile
// builds; otherwise it is resolved from embedded VCS build info at startup.
var Version = defaultVersion

func init() {
	bi, _ := debug.ReadBuildInfo()
	Version = resolveVersion(Version, bi)
}

// errStop is a terminal error for indicating program should quit.
var errStop = errors.New("stop")

// Sentinel errors for configuration validation
var (
	ErrInvalidSnapshotInterval         = errors.New("snapshot interval must be greater than 0")
	ErrInvalidSnapshotRetention        = errors.New("snapshot retention must be greater than 0")
	ErrInvalidCompactionInterval       = errors.New("compaction interval must be greater than 0")
	ErrInvalidSyncInterval             = errors.New("sync interval must be greater than 0")
	ErrInvalidL0Retention              = errors.New("l0 retention must not be negative")
	ErrInvalidL0RetentionCheckInterval = errors.New("l0 retention check interval must be greater than 0")
	ErrInvalidShutdownSyncTimeout      = errors.New("shutdown-sync-timeout must be >= 0")
	ErrInvalidShutdownSyncInterval     = errors.New("shutdown sync interval must be greater than 0")
	ErrInvalidHeartbeatURL             = errors.New("heartbeat URL must be a valid HTTP or HTTPS URL")
	ErrInvalidHeartbeatInterval        = errors.New("heartbeat interval must be at least 1 minute")
	ErrConfigFileNotFound              = errors.New("config file not found")
)

// ConfigValidationError wraps a validation error with additional context
type ConfigValidationError struct {
	Err   error
	Field string
	Value any
}

func (e *ConfigValidationError) Error() string {
	if e.Value != nil {
		return fmt.Sprintf("%s: %v (got %v)", e.Field, e.Err, e.Value)
	}
	return fmt.Sprintf("%s: %v", e.Field, e.Err)
}

func (e *ConfigValidationError) Unwrap() error {
	return e.Err
}

func main() {
	internal.InitLog(os.Stdout, "INFO", "text", false)

	m := NewMain()
	if err := m.Run(context.Background(), os.Args[1:]); errors.Is(err, errStop) {
		os.Exit(1)
	} else if errors.Is(err, flag.ErrHelp) {
		for _, arg := range os.Args[1:] {
			if arg == "-h" || arg == "-help" || arg == "--help" {
				os.Exit(0)
			}
		}
		os.Exit(1)
	} else if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		var usageErr *usageError
		if errors.As(err, &usageErr) && usageErr.hint != "" {
			_, _ = fmt.Fprintf(os.Stderr, "Try: %s\n", usageErr.hint)
		}
		os.Exit(1)
	}
}

type usageError struct {
	message string
	hint    string
}

func (e *usageError) Error() string {
	return e.message
}

// Main represents the main program execution.
type Main struct{}

// NewMain returns a new instance of Main.
func NewMain() *Main {
	return &Main{}
}

// Run executes the program.
func (m *Main) Run(ctx context.Context, args []string) (err error) {
	// Execute replication command if running as a Windows service.
	if isService, err := isWindowsService(); err != nil {
		return err
	} else if isService {
		return runWindowsService(ctx)
	}

	// Copy "LITESTEAM" environment credentials.
	applyLitestreamEnv()

	// Extract command name.
	var cmd string
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}

	switch {
	case cmd == "":
		m.Usage()
		return flag.ErrHelp
	case cmd == "databases":
		return (&DatabasesCommand{}).Run(ctx, args)
	case cmd == "replicate":
		return m.runReplicate(ctx, args)

	case cmd == "start":
		return (&StartCommand{}).Run(ctx, args)
	case cmd == "stop":
		return (&StopCommand{}).Run(ctx, args)
	case cmd == "register":
		return (&RegisterCommand{}).Run(ctx, args)
	case cmd == "unregister":
		return (&UnregisterCommand{}).Run(ctx, args)
	case cmd == "reset":
		return (&ResetCommand{}).Run(ctx, args)
	case cmd == "restore":
		return (&RestoreCommand{}).Run(ctx, args)
	case cmd == "status":
		return (&StatusCommand{}).Run(ctx, args)
	case cmd == "sync":
		return (&SyncCommand{}).Run(ctx, args)
	case cmd == "list":
		return (&ListCommand{}).Run(ctx, args)
	case cmd == "info":
		return (&InfoCommand{}).Run(ctx, args)
	case cmd == "version":
		return (&VersionCommand{}).Run(ctx, args)
	case cmd == "ltx":
		return (&LTXCommand{}).Run(ctx, args)
	case cmd == "wal":
		// Deprecated: Keep for backward compatibility
		fmt.Fprintln(os.Stderr, "Warning: 'wal' command is deprecated, please use 'ltx' instead")
		return (&LTXCommand{}).Run(ctx, args)

	// Handle help and invalid input after dispatching commands.
	case cmd == "help", cmd == "-h", cmd == "-help", cmd == "--help":
		m.Usage()
		return nil
	case strings.HasPrefix(cmd, "-"):
		return misplacedFlagError(cmd)
	default:
		return fmt.Errorf("litestream %s: unknown command", cmd)
	}
}

// misplacedFlagError returns a usage error for a flag that appears before the
// subcommand, e.g. "litestream -config c.yml databases". Only the subcommands
// parse flags, so the hint shows where the flag belongs rather than guessing
// the intended command. Shell aliases that lead with -config are pointed at
// LITESTREAM_CONFIG, which works in any position.
func misplacedFlagError(arg string) error {
	name := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
	if name == "config" {
		return &usageError{
			message: "flags must come after the subcommand",
			hint: "litestream <command> -config PATH\n" +
				" or: LITESTREAM_CONFIG=PATH litestream <command>",
		}
	}
	return &usageError{
		message: "flags must come after the subcommand",
		hint:    "litestream <command> [flags]",
	}
}

// Usage prints the help screen to STDOUT.
func (m *Main) Usage() {
	fmt.Println(`
litestream is a tool for replicating SQLite databases.

Usage:

	litestream <command> [arguments]

The commands are:

	databases    list databases specified in config file
	info         show daemon information
	list         list all managed databases
	ltx          list available LTX files for a database
	register     register a database for replication
	replicate    runs a server to replicate databases
	reset        reset local state for a database
	restore      recovers database backup from a replica
	start        start replication for a database
	status       display replication status for databases
	stop         stop replication for a database
	sync         force an immediate sync for a database
	unregister   unregister a database from replication
	version      prints the binary version
`[1:])
}
