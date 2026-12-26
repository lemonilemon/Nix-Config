# General Module

This module provides fundamental system settings and user environment configurations that are common across all profiles. It handles core NixOS settings, Nix configuration, programming language toolchains, fonts, and various utilities.

## Overview

The General module serves as the foundation for system functionality:
- **NixOS Settings**: Core system configuration, Nix daemon settings, and experimental features
- **Programming Languages**: Development toolchains for multiple languages
- **Fonts**: System and user font configuration
- **Utilities**: Common tools and helpers
- **nix-ld**: Compatibility layer for running non-NixOS binaries
- **nh**: Nix CLI helper, with a weekly `nh clean all` of old generations and gcroots
- **Secrets Management**: Configuration for handling sensitive data
- **PDF Tools**: PDF viewers and utilities

## Structure

```
general/
├── default.nix          # Module entry point
├── options.nix          # Feature flag definitions
├── home/                # Home Manager configurations
│   ├── default.nix      # Home Manager module entry
│   ├── options.nix      # Home-specific options
│   ├── fonts/           # Font configuration
│   ├── pdf/             # PDF tools
│   ├── programlangs/    # Programming language packages
│   ├── rime/            # Rime schema and language model for fcitx5
│   ├── secrets/         # Secrets management
│   └── utils/           # Utility programs
└── nixos/               # NixOS system-level settings
    ├── default.nix      # NixOS module entry
    ├── base.nix         # Base system settings
    ├── settings.nix     # Nix daemon and flake settings
    ├── nixld.nix        # nix-ld configuration
    ├── nh.nix           # nh, NH_FLAKE and the weekly cleanup timer
    ├── network.nix      # NetworkManager, wireless, firmware and DNS
    ├── firewall.nix     # Firewall ports and trusted subnets
    ├── printing.nix     # CUPS and Avahi printer discovery
    ├── secrets.nix      # System-level sops-nix key source
    ├── syncthing.nix    # Obsidian vault sync mesh
    ├── tailscale.nix    # Tailscale daemon, with this user as operator
    └── power.nix        # Governor, auto-cpufreq, powertop, thermald, UPower
```

## Feature Flags

Control General module components via options:

### Home Manager Options
```nix
home.general.enable             # Enable all general home settings (default: true if home and general enabled)
home.general.fonts.enable       # Enable font configuration (default: follows general.enable)
home.general.pdf.enable         # Enable PDF tools (default: follows general.enable)
home.general.programlangs.enable # Enable programming languages (default: follows general.enable)
home.general.rime.enable        # Enable the Rime configuration (default: false)
home.general.rime.grammar.enable # Download and enable the 萬象 language model (default: follows rime.enable)
home.general.secrets.enable     # Enable secrets management (default: follows general.enable)
home.general.utils.enable       # Enable utilities (default: follows general.enable)
home.general.obsidian.enable    # Enable the Obsidian vault (default: follows general.enable, off on wsl)
home.general.obsidian.vaultPath # Absolute path of the vault (default: ~/Documents/notes)

# Programming language packages (customizable list)
home.general.programlangs.packages = [ pkgs.gcc pkgs.python3 ... ];
```

### NixOS Options
```nix
nixos.general.enable            # Enable general NixOS settings (default: true if nixos and general enabled)
nixos.general.nixld.enable      # Enable nix-ld (default: follows general.enable)
nixos.general.nix.enable        # Enable Nix settings (default: follows general.enable)
nixos.general.nix.maxFree       # Bytes; a minFree collection stops once this much is free (default: 30 GiB)
nixos.general.nh.enable         # Install nh (default: follows general.enable)
nixos.general.nh.flake          # NH_FLAKE (default: ~/nixos-config#$NIXHOST)
nixos.general.nh.clean.enable   # Weekly `nh clean all` (default: follows nh.enable)
nixos.general.nh.clean.keep     # Generations kept per profile regardless of age (default: 5)
nixos.general.nh.clean.keepSince # Generations and gcroots newer than this are kept (default: "14d")
nixos.general.printing.enable   # Enable CUPS printing (default: false; a profile opts in)
nixos.general.tailscale.enable  # Join the tailnet (default: false; a profile opts in)
nixos.general.network.dns.servers # DNS-over-TLS resolvers, address#hostname (default: [ ]; profiles/base.nix: Google)
```

Form-factor-derived options. Each defaults from `formFactor` (see
`profiles/README.md`) and can be overridden on its own by a profile:

```nix
nixos.general.power.enable              # off on wsl
nixos.general.power.governor            # "powersave" on laptop, "performance" otherwise
nixos.general.power.autoCpufreq.enable  # laptop only; owns the governor when on
nixos.general.power.autoCpufreq.settings
nixos.general.power.powertop.enable     # laptop only
nixos.general.power.thermald.enable     # laptop only; intended for Intel mobile platforms
nixos.general.power.upower.enable       # laptop only
nixos.general.power.upower.criticalPowerAction  # "HybridSleep" (upstream default); laptop profile: "PowerOff"

nixos.general.network.enable            # off on wsl
nixos.general.network.manager.enable    # NetworkManager plus the VPN plugins
nixos.general.network.wifi.enable       # laptop only; also seeds the bar's Wi-Fi toggle
nixos.general.network.firmware.enable   # redistributable firmware (wifi, GPU, microcode)

nixos.general.firewall.enable           # off on wsl

nixos.general.nix.minFree               # Bytes; below this during a build, Nix collects garbage.
                                        # 10 GiB, or 0 (off) on wsl: its virtual disk reports space
                                        # the Windows drive may not have
nixos.general.firewall.allowedTCPPorts  # [ ]
nixos.general.firewall.allowedUDPPorts  # [ ]
nixos.general.firewall.trustedSubnets   # IPv4 subnets accepted wholesale
nixos.general.firewall.trustedInterfaces # accepted wholesale; tailscale0 when Tailscale is on

nixos.general.syncthing.enable          # follows home.general.obsidian.enable; off on wsl
nixos.general.syncthing.deviceName      # "laptop" / "desktop"; picks this host's identity

home.general.obsidian.enable            # off on wsl
```

`home.general.obsidian.vaultPath` is the single source of truth for where the
vault is. The Syncthing folder, obsidian.nvim's workspace and the Obsidian
package all read it, so there is no per-consumer copy to drift. It has no
form-factor component -- only `enable` does.

`auto-cpufreq` and the static governor are mutually exclusive by construction:
`power.nix` only sets `powerManagement.cpuFreqGovernor` when
`autoCpufreq.enable` is false, because auto-cpufreq rewrites the governor at
runtime and two owners of one knob is a bug waiting to happen.

## Components

### NixOS Settings (`nixos/`)

#### `base.nix`
Core NixOS system configuration:
- Boot loader settings
- Kernel parameters
- System-wide packages
- Service configurations
- Security settings
- User account management

#### `settings.nix`
Nix daemon and package manager configuration:
- Experimental features (flakes, nix-command)
- Binary cache settings
- Trusted users and substituters
- Garbage collection when the store runs low during a build (`min-free` and
  `max-free`). It only removes unused store paths, never generations; old
  generations are the weekly nh timer's job (see `nh.nix`)
- Auto-optimization
- Build settings (cores, max-jobs)
- HTTP/2 for cache downloads, off unless `nixos.general.nix.http2` is set, so each download
  from a cache gets its own connection

**Key features**:
```nix
nix.settings = {
  experimental-features = [ "nix-command" "flakes" ];
  auto-optimise-store = true;
  # ... additional settings
};
```

#### `nixld.nix`
Configures [nix-ld](https://github.com/Mic92/nix-ld) for running non-NixOS binaries:
- Dynamic linker compatibility
- Library path configuration
- Enables running pre-compiled binaries from other distros
- Useful for proprietary software and binary distributions

**Use case**: Running AppImages, downloaded binaries, or software that expects FHS filesystem layout.

#### `nh.nix`
Installs [nh](https://github.com/nix-community/nh), driven by `nixos.general.nh.*`:

- `NH_FLAKE` names this repo together with the host's `nixosConfigurations`
  entry, so `nh os switch` needs no arguments. Without the entry nh would look
  up the hostname, and every host is `SpaceNix`.
- A weekly systemd timer runs `nh clean all` as root, with `--keep` and
  `--keep-since` taken from `clean.keep` and `clean.keepSince`. The same
  arguments are baked into `nh-clean-now`, which adds `--ask` so it shows the
  plan before deleting; `just clean` and the Eww storage popup's "Clean up now"
  both run it. `all` covers the system profile and every user's
  `~/.local/state/nix/profiles`, where Home Manager adds a generation on each
  switch; `sudo nix-collect-garbage -d` and `nix.gc.automatic` leave those
  alone. It also deletes gcroots older than `keepSince`, which includes
  `result` links and `.direnv` shells; nix-direnv rebuilds a shell on the next
  `cd` into its project.
- Keep `clean.keep` at or above the bootloader's generation limit, so every
  boot menu entry still has its system in the store. nh does not otherwise
  protect a profile's current generation: after rolling back more than `keep`
  generations, the one in use survives only while it is newer than `keepSince`.

#### `network.nix`
Network-related system settings, driven by `nixos.general.network.*`:
- NetworkManager with the OpenVPN and OpenConnect plugins
- Standalone `networking.wireless` explicitly off, since NetworkManager runs
  its own supplicant and the two conflict
- Redistributable firmware
- With `dns.servers` set, systemd-resolved sends every lookup to those servers
  over DNS-over-TLS, falling back to plain DNS to the same servers when TLS is
  blocked, and NetworkManager stops passing DHCP and VPN DNS servers on
- A wpa_supplicant OpenSSL workaround that applies on every host

#### `firewall.nix`
Firewall configuration, driven by `nixos.general.firewall.*`: the allowed TCP
and UDP port lists, plus `trustedSubnets` and `trustedInterfaces`, which are
accepted wholesale on the input chain. `trustedInterfaces` defaults to the
Tailscale interface on hosts running Tailscale, so every tailnet device reaches
every port. The subnet rules are emitted as `iptables` commands against the
`nixos-fw` chain because that is NixOS' default firewall backend; they are IPv4
only.

#### `printing.nix`
Printing, driven by `nixos.general.printing.enable`: the CUPS daemon plus
Avahi with the mDNS NSS plug-in, so driverless (IPP Everywhere / AirPrint)
printers on the local network show up in print dialogs with no queue to
configure. CUPS listens on `localhost:631` only; its web UI there accepts
any `wheel` member for admin actions. Off by default: a host opts in from
its profile's `config.nix`, as the laptop does.

#### `power.nix`
Power and thermal management, driven by `nixos.general.power.*`: CPU governor,
auto-cpufreq, powertop tunings, thermald and UPower. `power-profiles-daemon` is
held off here because it conflicts with both auto-cpufreq and a static
governor.

#### `secrets.nix`
Points sops-nix at the age key for **system** secrets
(`~/.config/sops/age/keys.txt`, the same file the Home Manager side uses). It
has no feature flag of its own on purpose: it is the key source for the whole
category rather than a feature, and sops-nix's config block is gated on
`sops.secrets != {}`, so it is free on a host that declares no secrets.

#### `tailscale.nix`
Tailscale, driven by `nixos.general.tailscale.enable`: runs `tailscaled`, opens
its UDP port (41641) so peers can connect directly instead of through a relay,
and makes the flake's user the operator, so `tailscale up`/`down` and the tray
icon (`home.desktop.hyprland.tailscale.enable`) work without sudo. Its
interface is trusted by default (`nixos.general.firewall.trustedInterfaces`),
so every tailnet device reaches every port on the host. The first
login is still manual: `sudo tailscale up --operator=$USER`, then open the
printed URL. Off by default: the laptop and desktop opt in from their
profiles' `config.nix`.

#### `syncthing.nix`
Syncs the Obsidian vault between hosts, driven by `nixos.general.syncthing.*`.
The folder it syncs is `home.general.obsidian.vaultPath` -- the same option
obsidian.nvim reads -- rather than a path of its own, and
`nixos.general.syncthing.enable` follows `home.general.obsidian.enable`, since
there is nothing to sync on a host with no vault.

The device mesh — which machines hold the vault — is a literal in the module
rather than an option, because it is one global fact rather than a per-host
knob. Each host derives its peer list by removing itself from that mesh, using
`deviceName`.

The split that makes this fully declarative: **device IDs are public** (each is
a hash of the public half of a certificate) so they are committed in the
module, while the **private keys live in `secrets/syncthing.yaml`** and each
host decrypts only its own. A reinstalled host therefore restores its key from
sops and is immediately the same device to every peer — no re-pairing.

Two things are deliberate and easy to undo by accident:

- **The vault is also a git working tree** (it has a GitHub remote and
  auto-commits). Syncthing's ignore list may therefore only name paths the
  vault's own ignore rules already cover — ignoring a *tracked* file would
  reach the other machine as a deletion and get committed as one. The current
  list is per-machine state, regenerable caches, and `.git` itself, which git
  already moves between hosts. The vault tracks the same list as `.stignore`,
  line for line: Syncthing rewrites that file from this list on every start,
  so the two change together.
- **Version snapshots are stored outside the vault** via `versioning.fsPath`
  (`~/.local/state/syncthing/versions/`). Syncthing's default location is
  `<folder>/.stversions`, which would put a copy of every past revision inside
  an auto-committing repo. Every directory between the home directory and that
  path (and the vault) is declared through tmpfiles with the user's ownership:
  tmpfiles creates a missing parent as root, then refuses to create anything
  beneath it.

**Sync is LAN-only.** `globalAnnounceEnabled`, `relaysEnabled` and `natEnabled`
are off, so the hosts announce their addresses to no external server, ask the
router to forward no port, and Syncthing contacts nothing outside the local
network (the nixpkgs build is tagged `noupgrade`, and
`urAccepted = -1` declines usage reporting). Local discovery, a UDP broadcast on
21027 that never leaves the network segment, is what finds peers.

That is also what makes committing the device IDs safe in a public repo. A
device ID is only a privacy problem when there is an address record to resolve
it against: global discovery's lookups are unauthenticated, so with announcing
on, anyone holding an ID could resolve it to the machine's public IP and online
status. With announcing off there is nothing to resolve.

The cost is that devices sync when they share a network. For off-LAN sync,
either turn the two options back on, or give each device a static address
alongside `"dynamic"` -- Syncthing resolves the address list per entry, so
local discovery and a fixed address (a VPN name, say) compose rather than
conflict.

The web UI stays bound to `127.0.0.1:8384`. That matters on the desktop, which
trusts `192.168.0.0/24` wholesale in its firewall: binding loopback is what
keeps that LAN bypass from also exposing the admin interface.

Adding a device: put its ID in the `mesh` attribute set. Non-NixOS devices (the
Android phone) are entered the same way, with `null` as a placeholder until the
device reports its ID; null rows are dropped rather than emitted.

### Home Manager Settings (`home/`)

#### Programming Languages (`programlangs/`)

Configures development toolchains for multiple programming languages.

**Default packages** (defined in `home/default.nix`):
```nix
home.general.programlangs.packages = [
  gcc              # C/C++ compiler
  python3          # Python with numpy
  uv               # Python package manager
  micromamba       # Python virtualenv manager
  nodejs           # Node.js runtime
  bun              # JavaScript runtime
  jre8             # Java Runtime Environment
  rustc            # Rust compiler
  cargo            # Rust package manager
];
```

**Customization**:
```nix
# In your profile or module
home.general.programlangs.packages = with pkgs; [
  # Override with your preferred languages
  go
  zig
  julia
  # Or extend the defaults
] ++ config.home.general.programlangs.packages;
```

**Language-specific configuration**:
- Python includes numpy by default via `python3.withPackages`
- Package managers included where applicable (cargo, npm via nodejs, uv)
- `~/.local/bin` is prepended to `PATH` via `home.sessionPath`, so executables
  from `uv tool install` resolve

#### Fonts (`fonts/`)

System and user font configuration:
- Font packages installation
- Font discovery and caching
- Font rendering settings
- Fallback font configuration

**Common fonts included**:
- Monospace fonts for terminal/coding
- System fonts
- Icon fonts (Nerd Fonts)
- CJK fonts (if needed)
- Metric-compatible substitutes for the Microsoft Office fonts

**Usage**:
```nix
fonts.packages = with pkgs; [
  nerd-fonts.jetbrains-mono
  noto-fonts
  noto-fonts-cjk
];
```

#### Obsidian (`options.nix` only)

`home.general.obsidian` has no module directory of its own: it is a fact about
the machine that three existing modules consume, rather than configuration in
its own right.

| Consumer | Reads |
|----------|-------|
| `general/nixos/syncthing.nix` | `vaultPath` as the synced folder, `enable` via the syncthing flag |
| `cli/home/nvim/plugins/code/markdown.nix` | `vaultPath` as obsidian.nvim's workspace, `enable` as the plugin flag |
| `gui/home/apps/default.nix` | `enable`, to decide whether to install the Obsidian package |

`tests/host-options.nix` asserts that the first two resolve to the same
path. That is not ceremony: obsidian.nvim previously pointed at
`~/obsidian/school`, a directory that did not exist, and nothing reported it.

#### PDF Tools (`pdf/`)

PDF viewer and manipulation tools:
- PDF readers (Zathura, evince, etc.)
- PDF utilities
- Document viewing configuration

#### Rime (`rime/`)

- `rime.enable` also makes `profiles/i18n.nix` install the fcitx5 addon and list
  Rime as an input method
- `bopomofo_tw` (注音·臺灣正體) is the only schema. Its candidates are labelled
  1–0 instead of ⇧1–⇧0; picking one is still Shift+number
- A change to these files recompiles Rime's `build` folder with `rime_deployer`
  in its own process, then asks the running fcitx5 to reload it, so a rebuild
  needs no fcitx5 restart
- `grammar.enable`: `grammar.yaml` turns on Rime's language model, and the
  `rime-grammar` user service downloads the 萬象 model
  (`wanxiang-lts-zh-hant.gram`, about 385 MB) into `~/.local/share/fcitx5/rime`,
  outside the Nix store, checking its SHA-256. A record in
  `~/.local/state/rime` skips the work until the hash changes. Turning the
  option off leaves the file behind

#### Secrets Management (`secrets/`)

Configuration for handling sensitive data:
- Secret encryption/decryption tools
- Credential management
- SSH/GPG integration
- Secure storage configuration

**Note**: Actual secrets should never be committed to the repository. This module configures the tools and frameworks for managing secrets.

#### Utilities (`utils/`)

Common utility programs and tools:
- System utilities
- File management tools
- Archive handlers
- Text processing tools
- Miscellaneous helpers

## Usage

### Basic Enablement

In your profile's `config.nix`:
```nix
{
  general.enable = true;  # Enable all general settings
}
```

This is enabled by default in most profiles.

### Selective Component Control

```nix
{
  general.enable = true;

  # Disable specific components
  home.general.pdf.enable = false;      # Don't install PDF tools
  nixos.general.nixld.enable = false;   # Disable nix-ld
}
```

### Customizing Programming Languages

**Replace defaults**:
```nix
{
  home.general.programlangs.packages = with pkgs; [
    # Only install these languages
    go
    lua
    ruby
  ];
}
```

**Extend defaults**:
```nix
{
  home.general.programlangs.packages = with pkgs;
    config.home.general.programlangs.packages ++ [
      # Add to existing defaults
      haskellPackages.ghc
      dotnet-sdk
    ];
}
```

**Add Python packages**:
```nix
{
  home.general.programlangs.packages = with pkgs; [
    (python3.withPackages (ps: with ps; [
      numpy
      pandas
      matplotlib
      requests
      # your packages here
    ]))
  ];
}
```

### Adding System Packages

For system-wide packages not managed by Home Manager:
```nix
# In a profile or module
environment.systemPackages = with pkgs; [
  your-package
];
```

### Adding User Packages

For user-specific packages:
```nix
# In home manager configuration
home.packages = with pkgs; [
  your-package
];
```

## Nix Configuration

### Experimental Features

This configuration enables modern Nix features:
- **Flakes**: New package and configuration format
- **nix-command**: New CLI interface (`nix build`, `nix run`, etc.)

### Binary Caches

Configured to use:
- Official NixOS cache
- Community caches (if any)
- Custom caches (can be added)

### Optimizations

- **Auto-optimization**: Automatic hard-linking of identical files in `/nix/store`
- **Garbage collection**: Regular cleanup of unused packages
- **Build optimization**: Parallel builds based on CPU cores

## Best Practices

1. **Language toolchains**: Install language-specific tools via the programming languages module rather than adding them individually
2. **Secrets**: Never commit secrets; use proper secrets management
3. **System vs User packages**: Use `environment.systemPackages` for system services, `home.packages` for user tools
4. **Font configuration**: Add fonts to Home Manager for user-specific needs, to system for display managers
5. **nix-ld usage**: Only enable if you need to run non-NixOS binaries; it's not needed for most pure Nix setups

## Troubleshooting

### Binary Not Working

If a downloaded binary doesn't work:
1. Enable `nixos.general.nixld.enable = true`
2. Rebuild the system
3. Check library dependencies with `ldd <binary>`

### Python Package Issues

For Python packages not available in nixpkgs:
```bash
# Use uv or pip in a virtual environment
uv venv
source .venv/bin/activate
uv pip install <package>
```

### Font Not Showing

1. Verify font is in `fonts.packages`
2. Rebuild Home Manager configuration
3. Clear font cache: `fc-cache -f`
4. Verify with: `fc-list | grep <font-name>`

### Nix Store Growing Large

```bash
# Run the weekly nh cleanup now; it shows the plan and asks before deleting
just clean

# Manual garbage collection
nix-collect-garbage -d

# Remove old generations
nix-collect-garbage --delete-older-than 30d

# Check disk usage
du -sh /nix/store
```

## Integration with Other Modules

The General module is foundational and is typically enabled across all profiles:

- **CLI module**: Depends on general settings for shell environment
- **Desktop module**: Uses font configuration from general
- **GUI module**: Relies on nix-ld for some proprietary applications
- **All modules**: Benefit from Nix settings and optimizations

## Configuration Files

### Important Files to Customize

1. **`home/default.nix`**: Modify default programming language packages
2. **`nixos/settings.nix`**: Adjust Nix daemon settings for your needs
3. **`home/fonts/default.nix`**: Add or remove font packages
4. **`home/utils/default.nix`**: Include utility programs you commonly use

## Dependencies

- **nix-ld**: Optional, for binary compatibility
- **nixpkgs**: All packages come from nixpkgs
- **home-manager**: User environment management

## Notes

- This module is designed to be enabled by default
- Most settings are sensible defaults that work across all profiles
- Customizations should typically happen at the profile level
- The module is structured to allow granular control via feature flags while maintaining good defaults
