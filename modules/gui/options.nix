{
  lib,
  config,
  ...
}:
{
  options = {
    home.gui = {
      enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.enable && config.gui.enable;
        description = "Enable my GUI settings for home-manager modules";
      };
      development = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.gui.enable;
          description = "Enable development tools";
        };
        t3code = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.development.enable;
            description = "Enable T3 Code, a desktop, web and phone front end for the installed coding agents";
          };
        };
        web = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.development.enable;
            description = "Enable web development tools";
          };
        };
      };
      browsers = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.gui.enable;
          description = "Enable the browsers module";
        };

        default = lib.mkOption {
          type = lib.types.enum [
            "zen"
            "firefox"
          ];
          default = "zen";
          description = "Browser that owns the web MIME types";
        };

        firefox = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = false;
            description = "Enable firefox for browsing";
          };
        };
        zen = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.browsers.enable;
            description = "Enable zen for browsing";
          };
        };
      };

      apps = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.gui.enable;
          description = "Enable the apps module";
        };
        aerion = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.apps.enable;
            description = "Enable the Aerion mail client";
          };
        };
        deckcraft = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.apps.enable;
            description = "Enable DeckCraft, the presentation app";
          };
        };
        gridcraft = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.apps.enable;
            description = "Enable GridCraft, the spreadsheet app";
          };
        };
        thunderbird = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = false;
            description = "Enable the Thunderbird mail client";
          };
        };
        wordcraft = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.home.gui.apps.enable;
            description = "Enable WordCraft, the word processor";
          };
        };
      };

      kitty = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.home.gui.enable;
          description = "Enable kitty terminal";
        };
      };
    };

    nixos.gui = {
      enable = lib.mkOption {
        type = lib.types.bool;
        default = config.nixos.enable && config.gui.enable;
        description = "Enable my GUI settings for NixOS modules";
      };
      development = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.nixos.gui.enable;
          description = "Enable development tools for NixOS modules";
        };
        web = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.nixos.gui.development.enable;
            description = "Enable web development tools for NixOS modules";
          };
        };
      };
      apps = {
        enable = lib.mkOption {
          type = lib.types.bool;
          default = config.nixos.gui.enable;
          description = "Enable the apps module for NixOS modules";
        };
      };
    };
  };
}
