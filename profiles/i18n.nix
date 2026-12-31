{
  config,
  lib,
  pkgs,
  ...
}:
let
  rime = config.home.general.rime.enable;
in
{
  fonts.fontconfig.defaultFonts = {
    sansSerif = [
      "Noto Sans"
      "Noto Sans CJK TC"
    ];
    serif = [
      "Noto Serif"
      "Noto Serif CJK TC"
    ];
    monospace = [
      "JetBrainsMono Nerd Font"
      "Noto Sans Mono CJK TC"
    ];
  };

  i18n = {
    defaultLocale = "en_US.UTF-8";
    supportedLocales = [
      "en_US.UTF-8/UTF-8"
      "zh_TW.UTF-8/UTF-8"
    ];
    inputMethod = {
      enable = true;
      type = "fcitx5";
      fcitx5 = {
        waylandFrontend = true;
        addons =
          with pkgs;
          [
            fcitx5-gtk
            kdePackages.fcitx5-qt
            (callPackage ../packages/fcitx5-0c/package.nix { })
            fcitx5-material-color
            qt6Packages.fcitx5-chinese-addons
          ]
          ++ lib.optionals rime [
            fcitx5-rime
            rime-data
          ];
        settings = {
          inputMethod = {
            "Groups/0" = {
              Name = "Default";
              "Default Layout" = "us";
              DefaultIM = "keyboard-us";
            };
            "Groups/0/Items/0".Name = "keyboard-us";
            "Groups/0/Items/1".Name = "zuin"; # 靈犀注音
            "Groups/0/Items/2" = lib.mkIf rime { Name = "rime"; };
            GroupOrder."0" = "Default";
          };
        };
      };
    };
  };
}
