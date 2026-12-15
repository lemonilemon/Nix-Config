{
  ...
}:
{
  home.desktop.hyprland.eww.enable = true;
  home.desktop.hyprland.awww.enable = true;
  home.desktop.hyprland.awww.defaultWallpaper = "autumnrain.webp";
  # Chillhop's "White Oak" loop (Jeff Östberg, Geneviève Lacroix) via motionbgs; frames 52-92 loop seamlessly
  home.desktop.hyprland.awww.downloads.autumnrain = {
    url = "https://motionbgs.com/dl/hd/2886";
    sha256 = "7cfba785b53cf7a070bf1395908f3c221aecb054ee66bf058cfba586072ce301";
    filter = "trim=start_frame=52:end_frame=93,setpts=PTS-STARTPTS";
    size = "1920x1200";
  };
  home.desktop.hyprland.wlogout.hibernate.enable = false;

  home.cli.programs.atuin.threads.enable = true;
  home.cli.programs.awscli.enable = true;
  home.cli.programs.ntucool.enable = true;
  home.cli.nvim.leetcode.enable = true;

  nixos.desktop.gnome.enable = false;

  nixos.general.printing.enable = true;
  nixos.general.tailscale.enable = true;
  nixos.general.power.upower.criticalPowerAction = "PowerOff";

  nixos.desktop.bootloader = "limine";

  # This panel is 1920x1200 (AU Optronics 0x339F, eDP-1); the option defaults
  # to the desktop's 1920x1080.
  nixos.desktop.bootloaderResolution = "1920x1200";

  # Verified 2026-08-27: with Limine leading BootOrder, the firmware still
  # demoted it during boot and loaded the cached NixOS-boot path.
  nixos.desktop.bootloaderFirmwareIgnoresNvram = true;
}
