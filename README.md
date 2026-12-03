# wol

[日本語 (Japanese)](README.ja.md)

A lightweight Wake-on-LAN (WoL) CLI tool for Windows written in Go with zero external dependencies.  
Save target MAC addresses, ports, broadcast IPs, and aliases in a TOML config file, then wake a machine simply by running `wol <alias>`.

## Features

- Send Wake-on-LAN magic packets by alias (`wol main-pc`) or directly by MAC address (`wol AA:BB:CC:DD:EE:FF`)
- Wake multiple targets at once (`wol main-pc nas`)
- Manage targets from the CLI (`add`, `list`, `remove`, `config`)
- Accepts flexible MAC formats (`AA:BB:CC:DD:EE:FF`, `AA-BB-CC-DD-EE-FF`, `AABBCCDDEEFF`)
- Per-target UDP port, broadcast IPv4, and source network interface (`-i`) configuration
- `--dry-run` mode to preview without transmitting
- Single standalone `.exe` binary with no runtime dependencies

## Build

Requires Go 1.24 or later.

```powershell
go build -o wol.exe .
```

Place `wol.exe` in a directory on your `PATH` (for example, `%USERPROFILE%\bin`) to use `wol` from anywhere.

## Usage

### Add a target (`add`)

```powershell
# Basic (default port: 9, default broadcast: 255.255.255.255)
wol add main-pc AA:BB:CC:DD:EE:FF

# Specify port, broadcast IP, network interface, and description
wol add nas 11-22-33-44-55-66 -p 7 -b 192.168.1.255 -i Ethernet -d "Home NAS"

# Overwrite an existing target
wol add main-pc AA:BB:CC:DD:EE:FF -b 192.168.1.255 --force
```

> **Windows tip**: If your machine has virtual network adapters (WSL, Docker, VPN, etc.), `255.255.255.255` may be routed to the wrong interface. Specify your subnet broadcast IP with `-b` (e.g., `-b 192.168.1.255`) and/or the source adapter name with `-i` (e.g., `-i Ethernet` or `-i Wi-Fi`).

### Send a magic packet

```powershell
# Wake by alias
wol main-pc

# Wake directly by unregistered MAC address
wol AA:BB:CC:DD:EE:FF

# Wake multiple targets (aliases and MAC addresses can be mixed)
wol main-pc nas

# Temporarily override port, broadcast IP, or source interface
wol main-pc -p 7 -b 192.168.1.255 -i Ethernet

# Preview without sending
wol main-pc --dry-run
```

### List targets (`list` / `ls`)

```powershell
wol list
```

### Remove targets (`remove` / `rm` / `delete`)

```powershell
wol remove main-pc
```

### Show config path (`config`)

```powershell
wol config
wol config --path
```

## Configuration File

By default, the config file is stored at `%APPDATA%\wol\config.toml`.  
You can override the path with the `WOL_CONFIG` environment variable or the `-c` / `--config <path>` flag.

```toml
# Wake-on-LAN targets configuration

[targets.main-pc]
mac = "AA:BB:CC:DD:EE:FF"
port = 9
broadcast = "192.168.1.255"
interface = "Ethernet"
description = "Desktop PC"

[targets.nas]
mac = "11:22:33:44:55:66"
port = 7
broadcast = "255.255.255.255"
```

## Tests

```powershell
go test -v ./...
```

## License

[MIT](LICENSE)
