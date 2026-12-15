{
  lib,
  config,
  osConfig ? null,
  helpers,
  ...
}:
{
  options = {
    home.cli = {
      enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.cli.enable";
        default = config.home.enable && config.cli.enable;
        description = "Enable my CLI settings, including configurations for git, nvim, various programs, shells, and multiplexers";
      };

      git = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.git.enable";
          default = config.home.cli.enable;
          description = "Enable git settings";
        };
      };

      nvim = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.nvim.enable";
          default = config.home.cli.enable;
          description = "Enable nvim settings";
        };

        leetcode.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.nvim.leetcode.enable";
          default = false;
          description = "Solve LeetCode problems in Neovim with leetcode.nvim, started with `leet`";
        };
      };

      programs = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.enable";
          default = config.home.cli.enable;
          description = "Enable my CLI programs settings";
        };

        atuin.threads.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.atuin.threads.enable";
          default = false;
          description = "Capture AI coding agents' sessions as Atuin threads, synced like shell history";
        };

        atuin.mcp.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.atuin.mcp.enable";
          default = config.home.cli.programs.atuin.threads.enable;
          description = "Give the coding agents Atuin's MCP server, to search shell history and past threads";
        };

        atuin.historyFilter = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.atuin.historyFilter";
          type = lib.types.listOf lib.types.str;
          default = [ ];
          description = "Regexes (Rust syntax, unanchored) for commands Atuin never records: credentials its secrets_filter only redacts";
        };

        colab.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.colab.enable";
          default = false;
          description = "Give the coding agents Google Colab's MCP server, and tell them to run notebooks and heavy code on Colab instead of locally";
        };

        opencode.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.opencode.enable";
          default = false;
          description = "Enable opencode and its multi-agent setup";
        };

        aerc.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.aerc.enable";
          default = false;
          description = "Enable the aerc mail client";
        };

        awscli.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.awscli.enable";
          default = false;
          description = "Install the AWS CLI";
        };

        ntucool.enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.programs.ntucool.enable";
          default = false;
          description = "Install ntucool, the NTU COOL CLI, from the private input";
        };

        claudeHud.usageSnapshot = lib.mkOption {
          type = lib.types.str;
          readOnly = true;
          default = "${config.home.homeDirectory}/.claude/plugins/claude-hud/usage-snapshot.json";
          description = "Where claude-hud writes Claude's subscription rate limits, for the bar to read";
        };
      };

      shells = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.shells.enable";
          default = config.home.cli.enable;
          description = "Enable shell configuration";
        };

        zoxide = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.cli.shells.zoxide.enable";
            default = config.home.cli.shells.enable;
            description = "Enable zoxide";
          };
        };

        starship = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.cli.shells.starship.enable";
            default = config.home.cli.shells.enable;
            description = "Enable starship prompt";
          };
        };

        zsh = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.cli.shells.zsh.enable";
            default = config.home.cli.shells.enable;
            description = "Enable zsh shell settings";
          };
        };
      };

      multiplexer = {
        program = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.cli.multiplexer.program";
          default = "tmux";
          type = lib.types.enum [
            "tmux"
            "zellij"
          ];
          description = "Which terminal multiplexer to use";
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
  };

}
