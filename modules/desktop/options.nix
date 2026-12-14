{
  lib,
  config,
  ...
}:
{
  options = {
    home.desktop = {
      enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.enable && config.desktop.enable;
        description = "Enable desktop environment configuration for home-manager modules";
      };

      hyprland.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.enable;
        description = "Enable hyprland for desktop environment";
      };

      hyprland.eww.enable = lib.mkOption {
        type = lib.types.bool;
        default = false;
        description = "Enable Eww bar for Hyprland";
      };

      hyprland.eww.laptopControls.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.formFactor == "laptop";
        description = "Enable laptop-only Eww controls for clamshell and headless display modes";
      };

      hyprland.eww.battery.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.formFactor == "laptop";
        description = "Show the Eww battery module and collect battery state";
      };

      hyprland.eww.wifi.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.nixos.general.network.wifi.enable;
        description = "Show the Wi-Fi toggle in the Eww network popup";
      };

      hyprland.eww.modules = lib.mkOption {
        type = lib.types.listOf (lib.types.enum (import ../../packages/eww-bar/bar-modules.nix));
        default = import ../../packages/eww-bar/bar-modules.nix;
        description = "Eww bar modules this host's bar has at all; the ones left out are not drawn or collected";
      };

      hyprland.eww.defaultHiddenModules = lib.mkOption {
        type = lib.types.listOf (lib.types.enum (import ../../packages/eww-bar/bar-modules.nix));
        default = lib.optional (config.formFactor == "laptop") "storage";
        description = "Eww bar modules hidden until shown from Settings > Bar modules";
      };

      hyprland.waybar.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable && !config.home.desktop.hyprland.eww.enable;
        description = "Enable Waybar for Hyprland";
      };

      hyprland.dunst.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable;
        description = "Enable Dunst notifications for Hyprland";
      };

      hyprland.playerctld.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable;
        description = "Run playerctld so playerctl, the media keys and the Eww media module act on the most recently active player";
      };

      hyprland.cliphist.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable;
        description = "Keep clipboard history with cliphist and pick from it in rofi with SUPER + V";
      };

      hyprland.tailscale.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable && config.nixos.general.tailscale.enable;
        description = "Run the Tailscale tray icon in the Hyprland session";
      };

      hyprland.awww.enable = lib.mkOption {
        type = lib.types.bool;
        default = false;
        description = "Enable the awww (formerly swww) wallpaper engine and picker for Hyprland";
      };

      hyprland.awww.downloads = lib.mkOption {
        type = lib.types.attrsOf (import ./home/hyprland/wallpaper/download-type.nix lib);
        default = { };
        description = "Animated wallpapers to download and convert into ~/Pictures/wallpapers/<name>.webp, outside the repo and the Nix store; converted again only when the recipe changes";
      };

      hyprland.awww.defaultWallpaper = lib.mkOption {
        type = lib.types.str;
        default = "pixel_sunset.png";
        description = "File in ~/Pictures/wallpapers shown until a wallpaper is picked; pixel_sunset.png while it does not exist";
      };

      hyprland.hyprpaper.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable && !config.home.desktop.hyprland.awww.enable;
        description = "Enable hyprpaper static wallpaper (fallback engine when awww is off)";
      };

      hyprland.wlogout.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable;
        description = "Enable wlogout power menu for Hyprland";
      };

      hyprland.wlogout.hibernate.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.wlogout.enable;
        description = "Make wlogout's Hibernate button work; when false it stays in the grid, dimmed, and clicking it only closes the menu";
      };

      hyprland.nemo.glass.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable;
        description = "Style Nemo as glass panels matching the Eww bar, translucent through its own CSS instead of the browser/file opacity rule";
      };

      hyprland.autoHdr.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.home.desktop.hyprland.enable;
        description = "Let Hyprland switch the monitor into HDR when a fullscreen window asks for it (render:cm_auto_hdr)";
      };

      hyprland.idle = {
        lockTimeout = lib.mkOption {
          type = lib.types.int;
          default = 900;
          description = "Seconds of idle before the session locks";
        };

        dpmsTimeout = lib.mkOption {
          type = lib.types.int;
          default = 1200;
          description = "Seconds of idle before the displays are switched off";
        };

        suspend = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = config.formFactor == "laptop";
            description = "Suspend the machine after suspendTimeout of idle";
          };
        };

        suspendTimeout = lib.mkOption {
          type = lib.types.int;
          default = 1800;
          description = "Seconds of idle before suspending, when suspend is enabled";
        };
      };
    };

    nixos.desktop = {
      enable = lib.mkOption {
        type = lib.types.bool;
        default = config.nixos.enable && config.desktop.enable;
        description = "Enable desktop environment configuration";
      };
      gnome.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.nixos.desktop.enable;
        description = "Enable gnome for desktop environment";
      };
      hyprland.enable = lib.mkOption {
        type = lib.types.bool;
        default = config.nixos.desktop.enable;
        description = "Enable hyprland for desktop environment";
      };
      displayManager = lib.mkOption {
        type = lib.types.str;
        default = "sddm";
        description = "The display manager to use for the desktop environment";
      };
      sddmTheme = lib.mkOption {
        type = lib.types.enum [
          "orrery"
          "astronaut"
        ];
        default = "orrery";
        description = "SDDM greeter theme, when displayManager is sddm";
      };
      orrery.introStart = lib.mkOption {
        type = lib.types.nullOr lib.types.str;
        default = "1970-01-01T00:00:00Z";
        description = "ISO 8601 date-time the Orrery greeter's intro starts from; null starts it five years before today";
      };
    };
  };
}
