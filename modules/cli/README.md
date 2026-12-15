# CLI Module

This module provides comprehensive command-line interface tools and configurations, including shell setup, terminal multiplexer, version control, and an extensively configured Neovim editor.

## Overview

The CLI module is designed to provide a complete terminal-based development environment with:
- **Neovim**: Full IDE-like experience with LSP, completion, AI integration, and extensive plugins
- **Shells**: zsh with starship prompt and zoxide navigation
- **Git**: Version control configuration
- **Zellij**: Terminal multiplexer for workspace management
- **CLI Programs**: System utilities, AI tools, and productivity enhancers

## Structure

```
cli/
├── default.nix      # Module entry point
├── options.nix      # Feature flag definitions
├── home/            # Home Manager configurations
│   ├── default.nix  # Home Manager module entry
│   ├── options.nix  # Home-specific option definitions
│   ├── git/         # Git configuration
│   ├── nvim/        # Neovim configuration (nixvim)
│   │   ├── options/ # Editor settings and keymaps
│   │   └── plugins/ # Plugin configurations
│   ├── programs/    # CLI utilities
│   │   └── ai/      # AI coding agents (claude-code, codex, opencode, ...) + AGENTS.md
│   ├── shells/      # Shell configurations (zsh, starship, zoxide)
│   ├── tmux/        # tmux, the sesh picker, and a herdr session per tmux session
│   └── zellij/      # Terminal multiplexer config
└── nixos/           # NixOS system-level CLI settings
```

## Feature Flags

Control CLI components via options defined in `options.nix`:

```nix
# Top-level
home.cli.enable          # Enable entire CLI module (default: true if home and cli enabled)

# Git
home.cli.git.enable      # Enable git configuration (default: follows cli.enable)

# Neovim
home.cli.nvim.enable     # Enable Neovim (default: follows cli.enable)
home.cli.nvim.leetcode.enable # leetcode.nvim and the `leet` alias (default: false)

# Programs
home.cli.programs.enable # Enable CLI utilities (default: follows cli.enable)
home.cli.programs.atuin.threads.enable # Capture coding-agent sessions as Atuin threads (default: false)
home.cli.programs.atuin.mcp.enable     # Atuin's MCP server for the coding agents (default: follows atuin.threads.enable)
home.cli.programs.atuin.historyFilter  # Regexes for commands never recorded (default: JWTs, bearer tokens, URL passwords, private keys, credential assignments and flags)
home.cli.programs.colab.enable         # Colab's MCP server for the coding agents, plus an AGENTS.md section telling them to run notebooks and heavy code there (default: laptop only)
home.cli.programs.opencode.enable      # Enable opencode (default: false)
home.cli.programs.aerc.enable          # Enable the aerc mail client (default: false)
home.cli.programs.awscli.enable        # Install the AWS CLI (default: false)
home.cli.programs.ntucool.enable       # Install ntucool from the private input (default: false)

# Shells
home.cli.shells.enable   # Enable shell configuration (default: follows cli.enable)
home.cli.shells.zsh.enable      # Enable zsh
home.cli.shells.starship.enable # Enable starship prompt
home.cli.shells.zoxide.enable   # Enable zoxide directory jumper

# Zellij
home.cli.zellij.enable   # Enable zellij terminal multiplexer (default: follows cli.enable)
```

## Components

### Git (`home/git/`)

Version control configuration including:
- User identity and email
- Default branch settings
- Merge and diff tools
- Aliases and shortcuts
- Git LFS support (if needed)
- On WSL, SSH goes through Windows' `ssh.exe` by absolute path, so it uses the 1Password agent on Windows and does not depend on `$PATH` (a tmux server started before WSL appended the Windows path would otherwise not find it)

**Usage**: Configuration is automatically applied when `home.cli.git.enable = true`

### Neovim (`home/nvim/`)

Extensive Neovim configuration using [nixvim](https://github.com/nix-community/nixvim).

#### Structure

**`options/`**: Core editor configuration
- `opts.nix`: Editor options (line numbers, tabs, search, etc.)
- `keymaps.nix`: Custom key bindings
- `colorschemes.nix`: Color scheme configuration (Catppuccin)

**`plugins/`**: Organized by functionality

```
plugins/
├── ai/                 # AI assistants
│   ├── avante.nix      # Avante AI
│   └── CopilotChat.nix # GitHub Copilot Chat
├── code/               # Code editing tools
│   ├── competitest.nix # Competitive programming
│   ├── coderunner.nix  # Code execution
│   ├── jupytext.nix    # Jupyter notebooks as plain text
│   ├── leetcode.nix    # LeetCode in Neovim
│   ├── markdown.nix    # Markdown support
│   ├── template.nix    # File templates
│   ├── typst.nix       # Typst document system
│   └── vimtex.nix      # LaTeX editing
├── completion/         # Code completion
│   ├── cmp.nix         # nvim-cmp completion engine
│   └── lspkind.nix     # LSP kind icons
├── files/              # File navigation
│   ├── neotree.nix     # File tree explorer
│   └── telescope.nix   # Fuzzy finder
├── formatting/         # Code formatting
│   └── conform.nix     # Formatter integration
├── git/                # Git integration
│   ├── gitsigns.nix    # Git decorations
│   └── lazygit.nix     # Git TUI
├── lsp/                # Language Server Protocol
│   ├── lsp.nix         # LSP configuration
│   └── trouble.nix     # Diagnostics UI
├── snippets/           # Code snippets
│   └── luasnip.nix     # Snippet engine
├── treesitter/         # Syntax parsing
│   └── treesitter.nix  # Treesitter config
├── ui/                 # User interface
│   ├── bufferline.nix  # Buffer/tab line
│   ├── lualine.nix     # Status line
│   ├── noice.nix       # UI improvements
│   └── notify.nix      # Notification system
└── utils/              # Utilities
    ├── colorizer.nix   # Color highlighting
    ├── comment.nix     # Commenting
    ├── comment-box.nix # Comment boxes
    ├── edgy.nix        # Window layout
    ├── flash.nix       # Navigation
    ├── hardtime.nix    # Vim training
    ├── snacks.nix      # Utility collection
    ├── transparent.nix # Transparent background
    ├── whichkey.nix    # Keybinding hints
    └── zellij-nav.nix  # Zellij integration
```

#### Key Features

**Default text handler**: on desktop hosts Neovim (in kitty) is the default
application for plain text, Markdown, CSV/TSV, JSON/TOML/YAML/XML, logs,
patches, TeX/BibTeX/Typst, shell scripts and Makefiles, and Python, C/C++, Go,
Rust, Lua, Nix and JavaScript sources. The types are listed in
`nvim/default.nix`; a text type missing there goes to whichever installed app
claims it.

**LSP Support**: Language Server Protocol integration for:
- Code completion
- Go-to-definition
- Hover documentation
- Diagnostics
- Code actions

**AI Integration**:
- GitHub Copilot for code suggestions
- Avante AI for advanced assistance
- CopilotChat for conversational coding help

**Competitive Programming**:
- CompetiTest for running test cases
- Code Runner for quick execution
- leetcode.nvim, started as its own Neovim with `leet`. Python 3 by default (`:Leet lang` switches). That session has no LSP, completion, Copilot or format-on-save. Sign in by pasting the browser's `Cookie` request header.

**Document Editing**:
- VimTeX for LaTeX
- Typst support
- Markdown with preview capabilities
- Jupyter notebooks (`.ipynb`) edited as plain text via jupytext

**Navigation**:
- Telescope fuzzy finder (files, grep, buffers, etc.)
- Neo-tree file explorer
- Flash for quick movement
- Zoxide integration

#### Customization

To add a new plugin:

1. Create `plugins/<category>/<plugin-name>.nix`:
   ```nix
   { config, lib, ... }:
   {
     config = lib.mkIf config.home.cli.nvim.enable {
       programs.nixvim.plugins.<plugin> = {
         enable = true;
         # plugin configuration
       };
     };
   }
   ```

2. Import in `nvim/default.nix`

To modify keymaps, edit `options/keymaps.nix`.

### Shells (`home/shells/`)

Shell environment configuration:

**zsh** (`zsh.nix`):
- Interactive shell with extensive customization
- Plugins: zsh-autocomplete (the `zsh-autocomplete` flake input, pinned to a commit),
  nix-zsh-completions and zsh-nix-shell from nixpkgs
- zsh-autocomplete is the only caller of `compinit` (see [NixOS Integration](#nixos-integration))
- Vi line editing (zsh picks it because `$EDITOR` is nvim); `Ctrl+G` opens the command
  line in `$EDITOR`, matching Claude Code
- History configuration
- Completion system
- Shell aliases and functions

**starship** (`starship.nix`):
- Fast, customizable prompt
- Git status integration
- Language version indicators
- Directory truncation
- Execution time display

**zoxide** (`zoxide.nix`):
- Smart directory jumping
- Learning-based navigation
- Replaces `cd` with smarter alternatives

### Programs (`home/programs/`)

CLI utility configurations:

- **ai/**: AI tools — `claude-code`, `codex`, `antigravity-cli` (`agy`), `pi`, `skills`, `ccusage`, and `opencode` with a custom multi-agent setup (team-lead, product-manager, developer, code-reviewer), which is off unless `home.cli.programs.opencode.enable` is set. Also installs `socat` and `bubblewrap` for sandboxing. Codex goes through Home Manager's `programs.codex` with `mutableSettings`, so activation merges only the declared keys into `~/.codex/config.toml` and Codex keeps writing its project trust, model and plugin state there.
- **ai/ MCP servers**: Declared once in Home Manager's `programs.mcp.servers` and handed to each agent: Claude Code gets them through a generated `hm` plugin linked under `~/.claude/skills/` (tools appear as `mcp__plugin_hm_<server>__<tool>`), Codex through the `mcp_servers` table merged into its config, and pi and agy through `~/.pi/agent/mcp.json` and `~/.gemini/config/mcp_config.json`. Those two are real files that each activation merges `~/.config/mcp/mcp.json` into, the same way as claude-hud's config: declared fields win, while servers added with `pi mcp add` or `agy mcp add` and fields the agents set themselves, such as agy's `disabled`, are kept. A server removed from Nix stays in both files until it is deleted there.
- **ai/ colab**: With `home.cli.programs.colab.enable` (default on laptops), the shared MCP servers include Google's [colab-mcp](https://github.com/googlecolab/colab-mcp), pinned by the `colab-mcp` flake input to a release commit. Its dependencies (an exact `fastmcp` 2.x pin and two libraries nixpkgs lacks) come from upstream's own `uv.lock`: the `colab-mcp` wrapper runs `uv run --frozen` against the store copy with nixpkgs' Python 3.13 and keeps the virtualenv in `~/.cache/colab-mcp`. The first start on a machine downloads the locked wheels; later starts take about a second. The server's one tool, `open_colab_browser_connection`, opens a Colab tab in the browser; once that tab connects, the notebook tools (`add_code_cell`, `run_code_cell`, `get_cells`, ...) appear through `tools/list_changed`, so it needs a browser on the same machine. `ai/colab.md`, appended to `AGENTS.md`, tells agents to run notebooks and compute-heavy Python there, checkpointing long jobs to Drive, and keep builds, tests and git local.
- **ai/ claude-hud**: Claude Code's statusline, packaged in the overlay as `pkgs.claude-hud` from the pinned `claude-hud` flake input rather than installed from its plugin marketplace. Claude Code is enabled through Home Manager's `programs.claude-code` with `mutableSettings`, so activation merges only `statusLine` into `~/.claude/settings.json` and Claude Code keeps writing the rest. `~/.claude/plugins/claude-hud/config.json` is merged the same way, as a real file rather than a link, because claude-hud ignores a symlinked config: keys declared in `ai/default.nix` win on every activation, and `/claude-hud:configure` can still set the rest. It sets `display.externalUsageWritePath`, so every session writes its subscription `rate_limits` to `~/.claude/plugins/claude-hud/usage-snapshot.json` (mode 0600). The path is the read-only option `home.cli.programs.claudeHud.usageSnapshot`, which the eww bar reads for its Claude quota card.
- **ai/ herdr**: A terminal multiplexer that runs several agents side by side and shows each pane's state. `~/.config/herdr/config.toml` is generated here so herdr nests cleanly inside tmux: prefix `ctrl+g` (tmux keeps `ctrl+b`, nvim's cmp keeps `ctrl+space`), and the tab row is hidden while a workspace has a single tab so tmux keeps the top row and herdr's chrome stays on the left edge. Notifications go to the desktop (`ui.toast.delivery = "system"`), because a herdr client in a hidden tmux session cannot show its own toasts. herdr still skips them for the agent in a client's active tab, so the tmux status module from `tmux/herdr.nix` is the main signal. Only the file is symlinked, not the directory, since herdr writes its log and session state alongside it. Its zsh completion is generated at build time too, since herdr prints the script instead of shipping one.
- **ai/AGENTS.md**: The single global agent instruction file, symlinked to `~/AGENTS.md`, `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.pi/agent/AGENTS.md`, and, when opencode is enabled, `~/.config/opencode/AGENTS.md`, so every agent reads identical content and cannot drift. With `home.cli.programs.colab.enable`, `ai/colab.md` is appended to it. The link targets the Nix store, so it is read-only — agents cannot append to it in place.
- **ai/ my-voice**: Personal writing-voice skill (tone rules, zh-TW conventions, AI-tell ban list, sample excerpts) for text published under lemonilemon's name. Its content lives in the private `lemonilemon/my-voice` repo, not here, because this repo and its Cachix cache are public. Each machine clones it once with `just voice-clone` to `~/.local/share/my-voice`, and `ai/default.nix` links both `~/.agents/skills/my-voice` (pi's native skill root, shared home of CLI-installed skills) and `~/.claude/skills/my-voice` (claude-code) to that checkout with `mkOutOfStoreSymlink`, so the content never enters the Nix store. Edits there apply immediately; commit and push them in that repo. Without the clone the links dangle and agents simply don't see the skill. Linked skills are declared in the `nixManagedSkills` attrset in `ai/default.nix`; one line per skill generates both links.
- **atuin.nix**: Shell history sync and search (alternative to ctrl+r). With `home.cli.programs.atuin.threads.enable` (laptop and desktop), the daemon also captures coding-agent sessions (Claude Code, Codex, opencode, Pi) as threads, synced end-to-end encrypted like history, including each tool call's input and output; `atuin resume` picks one to continue here, on another machine, or in another agent with `--in`. Capture starts when it is turned on; `atuin threads import` backfills older sessions. The config file is a read-only store link, so `atuin config enable threads` cannot write it; set the option instead. `home.cli.programs.atuin.mcp.enable` (default: follows `threads.enable`) adds `atuin mcp` to the shared MCP servers, so the coding agents can search shell history and past threads themselves.
- **default.nix**: installs the 1Password CLI as `op`. On WSL, `op` is a wrapper around Windows' `op.exe` (install it with `winget install AgileBits.1Password.CLI`), so it unlocks through the 1Password app on Windows instead of signing in separately; the Linux `_1password-cli` package is not installed there
- **awscli.nix**: The AWS CLI v2 (`aws`), on for laptop and desktop through `home.cli.programs.awscli.enable`. It installs only the package: `~/.aws` stays unmanaged, so profiles, SSO sessions and credentials stay out of the repo and the store
- **ntucool** (private input): The NTU COOL CLI, on for laptop and desktop through `home.cli.programs.ntucool.enable`. The module lives in the private `lemonilemon/nix-private` repo, not here; it installs `ntucool`, links its agent skill into `~/.claude/skills` and `~/.agents/skills`, and writes `~/.config/ntucool/config.toml`. See [Private tools](../../README.md#private-tools)
- **fastfetch.nix**: System information display
- **yazi.nix**: Terminal file manager
- **utils.nix**: General CLI utilities

### Tmux (`home/tmux/`)

The default multiplexer (`home.cli.multiplexer.program = "tmux"`). zsh attaches to it from every interactive terminal, except inside herdr panes (`HERDR_ENV=1`), where herdr would see `tmux` instead of the agent running in the pane.

- **default.nix**: tmux settings, plugins (catppuccin, vim-tmux-navigator, resurrect + continuum, yank, which-key) and the zsh autostart.
- **sesh.nix**: `prefix+T` opens sesh's picker over tmux sessions, sesh configs and zoxide directories. One tmux session per task.
- **herdr.nix**: gives each tmux session its own named herdr session. `prefix+a` opens a `herdr` window running `herdr --session <tmux session>`, with the name reduced to the characters herdr accepts (`A-Z a-z 0-9 . _ -`). Pressed from that window, it returns to the previous one; if tmux-resurrect brought the window back as a plain shell, it restarts herdr in it. Each named session is its own herdr server, so herdr's sidebar only shows the current task. A catppuccin status module covers the rest: it lists every herdr session with blocked agents (red dot) or finished agents you have not looked at yet (green dot), and disappears when there are none. Active when both tmux and `home.cli.programs` are enabled.

### Zellij (`home/zellij/`)

Terminal multiplexer configuration:

- Workspace management
- Tab and pane layouts
- Plugin integration
- Neovim integration for seamless navigation
- Session management

**Key features**:
- Alternative to tmux with modern defaults
- Built-in layouts
- Plugin system
- Floating panes
- Session resurrection

## Usage

### Enabling CLI Module

In your profile's `config.nix`:

```nix
{
  cli.enable = true;  # Enable all CLI components
}
```

### Selective Component Control

```nix
{
  cli.enable = true;

  # Disable specific components
  home.cli.zellij.enable = false;  # Use tmux instead
  home.cli.nvim.enable = false;    # Use different editor
}
```

### Adding Custom Packages

Add CLI tools in your module or profile:

```nix
{
  home.packages = with pkgs; [
    ripgrep
    fd
    bat
    # your custom CLI tools
  ];
}
```

## NixOS Integration

The `nixos/` directory contains system-level CLI configurations that require root privileges or system-wide settings.
With zsh enabled, it sets `programs.zsh.enableGlobalCompInit = false`, leaving `compinit` to
zsh-autocomplete.

## Neovim Quick Reference

### Default Keymaps

Key bindings are defined in `nvim/options/keymaps.nix`. Common patterns:
- Leader key for custom commands
- File navigation via Telescope
- LSP bindings for code intelligence
- Git integration via lazygit

### Plugin Management

All plugins are managed declaratively through nixvim:
- No manual `:PackerSync` or similar commands needed
- Configuration changes require rebuilding the system/home-manager
- Plugins are downloaded and built by Nix

### LSP Configuration

LSP servers are configured in `plugins/lsp/lsp.nix`. To add a language:

1. Add the LSP server to `programs.nixvim.plugins.lsp.servers`
2. Optionally add formatters to `plugins/formatting/conform.nix`
3. Rebuild to apply changes

## Best Practices

1. **Keep plugins organized**: Place plugins in appropriate category subdirectories
2. **Use feature flags**: Leverage options for conditional configuration
3. **Document custom keymaps**: Comment complex key bindings in `keymaps.nix`
4. **Test before committing**: Always test Neovim config changes before committing
5. **Modular configuration**: Keep plugin configs in separate files for maintainability

## Troubleshooting

### Neovim Issues

```bash
# Check nixvim configuration
nix eval .#nixosConfigurations.<profile>.config.home-manager.users.<username>.programs.nixvim

# Test Neovim in isolation
nix run .#nixosConfigurations.<profile>.config.home-manager.users.<username>.programs.nixvim.package
```

### Shell Not Loading

Ensure zsh is set as default shell:
```bash
echo $SHELL  # Should show path to zsh
chsh -s $(which zsh)
```

### Plugin Not Loading

1. Check the plugin is enabled via feature flag
2. Verify import in `nvim/default.nix`
3. Check for syntax errors in plugin configuration
4. Rebuild and restart Neovim

## Dependencies

External flake inputs used by CLI module:
- `nixvim`: Neovim configuration framework
- `catppuccin`: Color scheme
- Custom plugin sources (template.nvim, coderunner.nvim, etc.) defined in `flake.nix`
