{
  lib,
  config,
  osConfig ? null,
  helpers,
  ...
}:
{
  options = {
    home.desktop = {
      enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.enable";
        default = config.home.enable && config.desktop.enable;
        description = "Enable desktop environment configuration for home-manager modules";
      };

      hyprland.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.enable";
        default = config.home.desktop.enable;
        description = "Enable hyprland for desktop environment";
      };

      hyprland.eww.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.eww.enable";
        default = false;
        description = "Enable Eww bar for Hyprland";
      };

      hyprland.eww.laptopControls.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.eww.laptopControls.enable";
        default = false;
        description = "Enable laptop-only Eww controls for clamshell and headless display modes";
      };

      hyprland.eww.battery.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.eww.battery.enable";
        default = false;
        description = "Show the Eww battery module and collect battery state";
      };

      hyprland.eww.wifi.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.eww.wifi.enable";
        default = false;
        description = "Show the Wi-Fi toggle in the Eww network popup";
      };

      hyprland.eww.modules = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.eww.modules";
        type = lib.types.listOf (lib.types.enum (import ../../../packages/eww-bar/bar-modules.nix));
        default = import ../../../packages/eww-bar/bar-modules.nix;
        description = "Eww bar modules this host's bar has at all; the ones left out are not drawn or collected";
      };

      hyprland.eww.defaultHiddenModules = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.eww.defaultHiddenModules";
        type = lib.types.listOf (lib.types.enum (import ../../../packages/eww-bar/bar-modules.nix));
        default = [ ];
        description = "Eww bar modules hidden until shown from Settings > Bar modules";
      };

      hyprland.waybar.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.waybar.enable";
        default = config.home.desktop.hyprland.enable && !config.home.desktop.hyprland.eww.enable;
        description = "Enable Waybar for Hyprland";
      };

      hyprland.dunst.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.dunst.enable";
        default = config.home.desktop.hyprland.enable;
        description = "Enable Dunst notifications for Hyprland";
      };

      hyprland.playerctld.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.playerctld.enable";
        default = config.home.desktop.hyprland.enable;
        description = "Run playerctld so playerctl, the media keys and the Eww media module act on the most recently active player";
      };

      hyprland.cliphist.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.cliphist.enable";
        default = config.home.desktop.hyprland.enable;
        description = "Keep clipboard history with cliphist and pick from it in rofi with SUPER + V";
      };

      hyprland.tailscale.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.tailscale.enable";
        default = false;
        description = "Run the Tailscale tray icon in the Hyprland session";
      };

      hyprland.awww.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.awww.enable";
        default = false;
        description = "Enable the awww (formerly swww) wallpaper engine and picker for Hyprland";
      };

      hyprland.awww.downloads = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.awww.downloads";
        type = lib.types.attrsOf (import ./hyprland/wallpaper/download-type.nix lib);
        default = { };
        description = "Animated wallpapers to download and convert into ~/Pictures/wallpapers/<name>.webp, outside the repo and the Nix store; converted again only when the recipe changes";
      };

      hyprland.awww.defaultWallpaper = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.awww.defaultWallpaper";
        type = lib.types.str;
        default = "pixel_sunset.png";
        description = "File in ~/Pictures/wallpapers shown until a wallpaper is picked; pixel_sunset.png while it does not exist";
      };

      hyprland.hyprpaper.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.hyprpaper.enable";
        default = config.home.desktop.hyprland.enable && !config.home.desktop.hyprland.awww.enable;
        description = "Enable hyprpaper static wallpaper (fallback engine when awww is off)";
      };

      hyprland.wlogout.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.wlogout.enable";
        default = config.home.desktop.hyprland.enable;
        description = "Enable wlogout power menu for Hyprland";
      };

      hyprland.wlogout.hibernate.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.wlogout.hibernate.enable";
        default = config.home.desktop.hyprland.wlogout.enable;
        description = "Make wlogout's Hibernate button work; when false it stays in the grid, dimmed, and clicking it only closes the menu";
      };

      hyprland.nemo.glass.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.nemo.glass.enable";
        default = config.home.desktop.hyprland.enable;
        description = "Style Nemo as glass panels matching the Eww bar, translucent through its own CSS instead of the browser/file opacity rule";
      };

      hyprland.autoHdr.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.autoHdr.enable";
        default = config.home.desktop.hyprland.enable;
        description = "Let Hyprland switch the monitor into HDR when a fullscreen window asks for it (render:cm_auto_hdr)";
      };

      hyprland.idle.lockTimeout = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.idle.lockTimeout";
        type = lib.types.int;
        default = 900;
        description = "Seconds of idle before the session locks";
      };

      hyprland.idle.dpmsTimeout = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.idle.dpmsTimeout";
        type = lib.types.int;
        default = 1200;
        description = "Seconds of idle before the displays are switched off";
      };

      hyprland.idle.suspend.enable = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.idle.suspend.enable";
        default = false;
        description = "Suspend the machine after suspendTimeout of idle";
      };

      hyprland.idle.suspendTimeout = helpers.mkHomeOpt {
        inherit osConfig;
        path = "home.desktop.hyprland.idle.suspendTimeout";
        type = lib.types.int;
        default = 1800;
        description = "Seconds of idle before suspending, when suspend is enabled";
      };
    };
  };
}
