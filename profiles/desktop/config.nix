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
  };
  home.desktop.hyprland.autoHdr.enable = false;

  home.cli.programs.atuin.threads.enable = true;
  home.cli.programs.awscli.enable = true;
  home.cli.programs.ntucool.enable = true;
  home.cli.nvim.leetcode.enable = true;

  nixos.desktop.gnome.enable = false;

  nixos.general.tailscale.enable = true;

  nixos.desktop.bootloader = "limine";
  # This board ignores NVRAM retargeting and boots its cached NixOS-boot path
  # (verified 2026-08-11), so the active loader has to be installed there.
  nixos.desktop.bootloaderFirmwareIgnoresNvram = true;
}
