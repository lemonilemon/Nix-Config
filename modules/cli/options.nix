{
  lib,
  config,
  ...
}:
{
  options = {
    home.cli = {
      enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.enable && config.cli.enable;
        description = "Enable my CLI settings, including configurations for git, nvim, various programs, shells, and zellij";
      };

      git = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.enable;
          description = "Enable git settings";
        };
      };

      nvim = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.enable;
          description = "Enable nvim settings";
        };

        leetcode.enable = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Solve LeetCode problems in Neovim with leetcode.nvim, started with `leet`";
        };
      };

      programs = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.enable;
          description = "Enable my CLI programs settings";
        };

        atuin.threads.enable = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Capture AI coding agents' sessions as Atuin threads, synced like shell history";
        };

        atuin.mcp.enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.programs.atuin.threads.enable;
          description = "Give the coding agents Atuin's MCP server, to search shell history and past threads";
        };

        atuin.historyFilter = lib.mkOption {
          type = lib.types.listOf lib.types.str;
          default = [
            # JWT
            ''eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}''
            ''(?i)\bbearer\s+[A-Za-z0-9._~+/-]{20,}''
            # scheme://user:password@
            ''[A-Za-z][A-Za-z0-9+.-]*://[^\s/:@]+:[^\s/@$<{][^\s/@]*@''
            "-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----"
            # DB_PASSWORD=value, --token=value
            ''(?i)\b[A-Z0-9_]*(PASSWORD|PASSWD|SECRET|TOKEN|API_?KEY|ACCESS_?KEY|PRIVATE_?KEY)[A-Z0-9_]*=["']?[^\s"'$<{/~]''
            # --password value
            ''(?i)(^|\s)--?[a-z-]*(password|passwd|secret|token)\s+["']?[^\s"'$<{/~-]''
          ];
          description = "Regexes (Rust syntax, unanchored) for commands Atuin never records: credentials its secrets_filter only redacts";
        };

        colab.enable = lib.mkOption {
          type = lib.types.bool;
          default = config.formFactor == "laptop";
          description = "Give the coding agents Google Colab's MCP server, and tell them to run notebooks and heavy code on Colab instead of locally";
        };

        opencode.enable = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Enable opencode and its multi-agent setup";
        };

        aerc.enable = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Enable the aerc mail client";
        };

        awscli.enable = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Install the AWS CLI";
        };

        ntucool.enable = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Install ntucool, the NTU COOL CLI, from the private input";
        };
      };

      shells = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.enable;
          description = "Enable shell configuration";
        };

        zoxide = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.cli.shells.enable;
            description = "Enable zoxide";
          };
        };

        starship = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.cli.shells.enable;
            description = "Enable starship prompt";
          };
        };

        zsh = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.cli.shells.enable;
            description = "Enable zsh shell settings";
          };
        };
      };

      multiplexer = {
        program = lib.mkOption {
          type = lib.types.enum [
            "tmux"
            "zellij"
          ];
          default = "tmux";
          description = "Choose your terminal multiplexer";
        };
        zellij.enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.multiplexer.program == "zellij";
          description = "Enable zellij multiplexer";
        };
        tmux.enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.cli.multiplexer.program == "tmux";
          description = "Enable tmux multiplexer";
        };
      };
    };

    nixos.cli = {
      enable = lib.mkOption {
        type = lib.types.bool;
        default = config.nixos.enable && config.cli.enable;
        description = "Enable my CLI settings for NixOS modules";
      };
    };
  };

}
