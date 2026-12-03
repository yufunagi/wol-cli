package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"wol/internal/config"
	"wol/internal/wol"
)

const Version = "0.1.0"

var reservedNames = map[string]bool{
	"add":     true,
	"remove":  true,
	"rm":      true,
	"delete":  true,
	"list":    true,
	"ls":      true,
	"send":    true,
	"config":  true,
	"help":    true,
	"version": true,
}

// Sender transmits a Wake-on-LAN magic packet.
type Sender func(mac [6]byte, broadcastIP string, port int, ifaceName string) error

// Runner executes CLI commands with injectable IO and packet sender.
type Runner struct {
	Stdout io.Writer
	Stderr io.Writer
	Send   Sender
}

// NewRunner returns a Runner wired to wol.Send.
func NewRunner(stdout, stderr io.Writer) *Runner {
	return &Runner{
		Stdout: stdout,
		Stderr: stderr,
		Send:   wol.Send,
	}
}

// Run executes the CLI with the given arguments and returns an exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return NewRunner(stdout, stderr).Execute(args)
}

// Execute parses arguments and dispatches the requested command.
func (r *Runner) Execute(args []string) int {
	if len(args) == 0 {
		r.printUsage(r.Stdout)
		return 0
	}

	// Extract global --config / -c if placed anywhere, and check top-level --help / --version.
	cfgPath, rest, err := extractConfigFlag(args)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	if len(rest) == 0 {
		r.printUsage(r.Stdout)
		return 0
	}

	switch rest[0] {
	case "-h", "--help", "help":
		r.printUsage(r.Stdout)
		return 0
	case "-v", "--version", "version":
		fmt.Fprintf(r.Stdout, "wol %s\n", Version)
		return 0
	}

	if cfgPath == "" {
		cfgPath, err = config.DefaultPath()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
	}

	switch rest[0] {
	case "add":
		return r.cmdAdd(cfgPath, rest[1:])
	case "remove", "rm", "delete":
		return r.cmdRemove(cfgPath, rest[1:])
	case "list", "ls":
		return r.cmdList(cfgPath, rest[1:])
	case "config":
		return r.cmdConfig(cfgPath, rest[1:])
	case "send":
		return r.cmdSend(cfgPath, rest[1:])
	default:
		return r.cmdSend(cfgPath, rest)
	}
}

func (r *Runner) cmdSend(cfgPath string, args []string) int {
	var (
		portOverride      int
		hasPortOverride   bool
		broadcastOverride string
		ifaceOverride     string
		dryRun            bool
		targets           []string
	)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-h", "--help":
			r.printSendUsage(r.Stdout)
			return 0
		case "--dry-run":
			dryRun = true
		case "-p", "--port":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			p, err := strconv.Atoi(args[i])
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error: invalid port %q\n", args[i])
				return 1
			}
			if err := wol.ValidatePort(p); err != nil {
				fmt.Fprintf(r.Stderr, "Error: %v\n", err)
				return 1
			}
			portOverride = p
			hasPortOverride = true
		case "-b", "--broadcast":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			if _, err := wol.ValidateBroadcast(args[i]); err != nil {
				fmt.Fprintf(r.Stderr, "Error: %v\n", err)
				return 1
			}
			broadcastOverride = args[i]
		case "-i", "--interface":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			if strings.TrimSpace(args[i]) == "" {
				fmt.Fprintf(r.Stderr, "Error: %s requires a non-empty interface name\n", arg)
				return 1
			}
			ifaceOverride = args[i]
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(r.Stderr, "Error: unknown flag %q\n", arg)
				return 1
			}
			targets = append(targets, arg)
		}
	}

	if len(targets) == 0 {
		fmt.Fprintln(r.Stderr, "Error: target name or MAC address is required")
		r.printSendUsage(r.Stderr)
		return 1
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	exitCode := 0
	for _, spec := range targets {
		var (
			label     string
			mac       [6]byte
			port      = wol.DefaultPort
			broadcast = wol.DefaultBroadcast
			ifaceName string
		)

		if target, ok := cfg.Targets[spec]; ok {
			parsedMAC, err := wol.ParseMAC(target.MAC)
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error: target %q has invalid MAC: %v\n", spec, err)
				exitCode = 1
				continue
			}
			mac = parsedMAC
			label = fmt.Sprintf("%s (%s)", spec, wol.FormatMAC(mac))
			port = target.Port
			broadcast = target.Broadcast
			ifaceName = target.Interface
		} else if parsedMAC, err := wol.ParseMAC(spec); err == nil {
			mac = parsedMAC
			label = wol.FormatMAC(mac)
		} else {
			fmt.Fprintf(r.Stderr, "Error: target %q not found in %s (and is not a valid MAC address)\n", spec, cfgPath)
			available := cfg.SortedNames()
			if len(available) > 0 {
				fmt.Fprintf(r.Stderr, "Available targets: %s\n", strings.Join(available, ", "))
			} else {
				fmt.Fprintln(r.Stderr, "No targets registered yet. Use 'wol add <name> <mac>' to add one, or pass a MAC address directly.")
			}
			exitCode = 1
			continue
		}

		if hasPortOverride {
			port = portOverride
		}
		if err := wol.ValidatePort(port); err != nil {
			fmt.Fprintf(r.Stderr, "Error: target %q: %v\n", spec, err)
			exitCode = 1
			continue
		}

		if broadcastOverride != "" {
			broadcast = broadcastOverride
		}
		if _, err := wol.ValidateBroadcast(broadcast); err != nil {
			fmt.Fprintf(r.Stderr, "Error: target %q: %v\n", spec, err)
			exitCode = 1
			continue
		}

		if ifaceOverride != "" {
			ifaceName = ifaceOverride
		}

		ifaceSuffix := ""
		if ifaceName != "" {
			ifaceSuffix = fmt.Sprintf(" [iface: %s]", ifaceName)
		}

		if dryRun {
			fmt.Fprintf(r.Stdout, "[dry-run] Would send magic packet to %s via %s:%d%s\n",
				label, broadcast, port, ifaceSuffix)
			continue
		}

		if err := r.Send(mac, broadcast, port, ifaceName); err != nil {
			fmt.Fprintf(r.Stderr, "Error: failed to wake %q: %v\n", spec, err)
			exitCode = 1
			continue
		}

		fmt.Fprintf(r.Stdout, "Sent magic packet to %s via %s:%d%s\n",
			label, broadcast, port, ifaceSuffix)
	}

	return exitCode
}

func (r *Runner) cmdAdd(cfgPath string, args []string) int {
	var (
		port        = wol.DefaultPort
		broadcast   = wol.DefaultBroadcast
		ifaceName   string
		description string
		force       bool
		positional  []string
	)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-h", "--help":
			r.printAddUsage(r.Stdout)
			return 0
		case "-f", "--force":
			force = true
		case "-p", "--port":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			p, err := strconv.Atoi(args[i])
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error: invalid port %q\n", args[i])
				return 1
			}
			port = p
		case "-b", "--broadcast":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			broadcast = args[i]
		case "-i", "--interface":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			ifaceName = strings.TrimSpace(args[i])
		case "-d", "--desc", "--description":
			if i+1 >= len(args) {
				fmt.Fprintf(r.Stderr, "Error: %s requires a value\n", arg)
				return 1
			}
			i++
			description = args[i]
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(r.Stderr, "Error: unknown flag %q\n", arg)
				return 1
			}
			positional = append(positional, arg)
		}
	}

	if len(positional) != 2 {
		fmt.Fprintln(r.Stderr, "Error: 'add' requires <name> and <mac>")
		r.printAddUsage(r.Stderr)
		return 1
	}

	name := strings.TrimSpace(positional[0])
	rawMAC := positional[1]

	if name == "" {
		fmt.Fprintln(r.Stderr, "Error: target name cannot be empty")
		return 1
	}
	if reservedNames[name] {
		fmt.Fprintf(r.Stderr, "Error: %q is a reserved command name and cannot be used as a target name\n", name)
		return 1
	}

	mac, err := wol.ParseMAC(rawMAC)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	if err := wol.ValidatePort(port); err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	if _, err := wol.ValidateBroadcast(broadcast); err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	_, exists := cfg.Targets[name]
	if exists && !force {
		fmt.Fprintf(r.Stderr, "Error: target %q already exists (use --force to overwrite)\n", name)
		return 1
	}

	cfg.Targets[name] = config.Target{
		MAC:         wol.FormatMAC(mac),
		Port:        port,
		Broadcast:   broadcast,
		Interface:   ifaceName,
		Description: description,
	}

	if err := config.Save(cfgPath, cfg); err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	action := "Added"
	if exists {
		action = "Updated"
	}
	ifaceSuffix := ""
	if ifaceName != "" {
		ifaceSuffix = fmt.Sprintf(", iface: %s", ifaceName)
	}
	fmt.Fprintf(r.Stdout, "%s target %q (%s, %s:%d%s)\n", action, name, wol.FormatMAC(mac), broadcast, port, ifaceSuffix)
	return 0
}

func (r *Runner) cmdRemove(cfgPath string, args []string) int {
	var names []string
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			fmt.Fprintln(r.Stdout, "Usage: wol remove <name> [<name2> ...]")
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(r.Stderr, "Error: unknown flag %q\n", arg)
				return 1
			}
			names = append(names, arg)
		}
	}

	if len(names) == 0 {
		fmt.Fprintln(r.Stderr, "Error: 'remove' requires at least one target name")
		return 1
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	exitCode := 0
	modified := false
	for _, name := range names {
		if _, ok := cfg.Targets[name]; !ok {
			fmt.Fprintf(r.Stderr, "Error: target %q not found\n", name)
			exitCode = 1
			continue
		}
		delete(cfg.Targets, name)
		modified = true
		fmt.Fprintf(r.Stdout, "Removed target %q\n", name)
	}

	if modified {
		if err := config.Save(cfgPath, cfg); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
	}

	return exitCode
}

func (r *Runner) cmdList(cfgPath string, args []string) int {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			fmt.Fprintln(r.Stdout, "Usage: wol list")
			return 0
		}
		fmt.Fprintf(r.Stderr, "Error: unknown argument %q\n", arg)
		return 1
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	names := cfg.SortedNames()
	if len(names) == 0 {
		fmt.Fprintf(r.Stdout, "No targets registered in %s\n", cfgPath)
		return 0
	}

	tw := tabwriter.NewWriter(r.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tMAC\tPORT\tBROADCAST\tINTERFACE\tDESCRIPTION")
	for _, name := range names {
		t := cfg.Targets[name]
		iface := t.Interface
		if iface == "" {
			iface = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\t%s\n", name, t.MAC, t.Port, t.Broadcast, iface, t.Description)
	}
	tw.Flush()
	return 0
}

func (r *Runner) cmdConfig(cfgPath string, args []string) int {
	pathOnly := false
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			fmt.Fprintln(r.Stdout, "Usage: wol config [--path]")
			return 0
		case "--path":
			pathOnly = true
		default:
			fmt.Fprintf(r.Stderr, "Error: unknown argument %q\n", arg)
			return 1
		}
	}

	if pathOnly {
		fmt.Fprintln(r.Stdout, cfgPath)
		return 0
	}

	status := "not created yet"
	if _, err := os.Stat(cfgPath); err == nil {
		status = "exists"
	}
	fmt.Fprintf(r.Stdout, "Config path: %s (%s)\n", cfgPath, status)
	return 0
}

func extractConfigFlag(args []string) (string, []string, error) {
	var cfgPath string
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-c" || arg == "--config":
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("%s requires a path", arg)
			}
			i++
			cfgPath = args[i]
		case strings.HasPrefix(arg, "--config="):
			cfgPath = strings.TrimPrefix(arg, "--config=")
			if cfgPath == "" {
				return "", nil, fmt.Errorf("--config requires a path")
			}
		default:
			rest = append(rest, arg)
		}
	}
	return cfgPath, rest, nil
}

func (r *Runner) printUsage(w io.Writer) {
	fmt.Fprint(w, `wol - Wake-on-LAN CLI tool

Usage:
  wol <name|mac> [<name|mac> ...] [options]       Send magic packet to target(s) or MAC(s)
  wol send <name|mac> [<name|mac> ...] [options]  Explicit send command
  wol add <name> <mac> [options]                  Add a new target
  wol remove <name> [<name2> ...]                 Remove target(s) (aliases: rm, delete)
  wol list                                        List registered targets (alias: ls)
  wol config [--path]                             Show config file path
  wol version                                     Show version

Global options:
  -c, --config <path>        Override config file path (default: %APPDATA%\wol\config.toml or $WOL_CONFIG)
  -h, --help                 Show help
  -v, --version              Show version

Send options:
  -p, --port <port>          Override UDP port (default: target's port or 9)
  -b, --broadcast <ip>       Override broadcast IPv4 (default: target's broadcast or 255.255.255.255)
  -i, --interface <name>     Override source network interface name (e.g. Ethernet, Wi-Fi)
      --dry-run              Show what would be sent without transmitting

Add options:
  -p, --port <port>          UDP port (default: 9)
  -b, --broadcast <ip>       Broadcast IPv4 address (default: 255.255.255.255)
  -i, --interface <name>     Source network interface name (optional)
  -d, --desc <text>          Optional description
  -f, --force                Overwrite if target already exists
`)
}

func (r *Runner) printSendUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: wol [send] <name|mac> [<name|mac> ...] [-p <port>] [-b <broadcast>] [-i <interface>] [--dry-run]")
}

func (r *Runner) printAddUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: wol add <name> <mac> [-p <port>] [-b <broadcast>] [-i <interface>] [-d <description>] [-f]")
}
