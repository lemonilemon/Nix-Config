{
  lib,
  config,
  osConfig ? null,
  helpers,
  ...
}:
{
  options = {
    home.gui = {
      enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.gui.enable";
        default = config.home.enable && config.gui.enable;
        description = "Enable my GUI settings for home-manager modules";
      };
      development = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.gui.development.enable";
          default = config.home.gui.enable;
          description = "Enable development tools";
        };
        zed = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.development.zed.enable";
            default = config.home.gui.development.enable;
            description = "Enable Zed editor";
          };
        };
        vscode = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.development.vscode.enable";
            default = false;
            description = "Enable VS Code editor";
          };
        };
        opencode = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.development.opencode.enable";
            default = false;
            description = "Enable the opencode desktop app";
          };
        };
        t3code = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.development.t3code.enable";
            default = config.home.gui.development.enable;
            description = "Enable T3 Code, a desktop, web and phone front end for the installed coding agents";
          };
        };
        web = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.development.web.enable";
            default = config.home.gui.development.enable;
            description = "Enable web development tools";
          };
        };
      };
      browsers = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.gui.browsers.enable";
          default = config.home.gui.enable;
          description = "Enable the browsers module";
        };

        default = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.gui.browsers.default";
          type = lib.types.enum [
            "zen"
            "firefox"
          ];
          default = "zen";
          description = "Browser that owns the web MIME types";
        };

        firefox = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.browsers.firefox.enable";
            default = false;
            description = "Enable firefox for browsing";
          };
        };
        zen = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.browsers.zen.enable";
            default = config.home.gui.browsers.enable;
            description = "Enable zen for browsing";
          };
        };
      };

      apps = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.gui.apps.enable";
          default = config.home.gui.enable;
          description = "Enable the apps module";
        };
        aerion = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.apps.aerion.enable";
            default = config.home.gui.apps.enable;
            description = "Enable the Aerion mail client";
          };
        };
        deckcraft = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.apps.deckcraft.enable";
            default = config.home.gui.apps.enable;
            description = "Enable DeckCraft, the presentation app";
          };
        };
        gridcraft = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.apps.gridcraft.enable";
            default = config.home.gui.apps.enable;
            description = "Enable GridCraft, the spreadsheet app";
          };
        };
        thunderbird = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.apps.thunderbird.enable";
            default = false;
            description = "Enable the Thunderbird mail client";
          };
        };
        wordcraft = {
          enable = helpers.mkHomeOpt {
            inherit osConfig;
            path = "home.gui.apps.wordcraft.enable";
            default = config.home.gui.apps.enable;
            description = "Enable WordCraft, the word processor";
          };
        };
      };

      kitty = {
        enable = helpers.mkHomeOpt {
          inherit osConfig;
          path = "home.gui.kitty.enable";
          default = config.home.gui.enable;
          description = "Enable kitty terminal";
        };
      };
    };
  };
}
