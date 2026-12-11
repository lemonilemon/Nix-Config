{
  lib,
  config,
  isWSL,
  ...
}:
{
  config = lib.mkIf config.home.cli.programs.enable {
    programs.atuin = {
      enable = true;
      enableZshIntegration = true;
      daemon.enable = !isWSL;
      # Let fzf own Ctrl-R; Atuin still records history and is reachable via its
      # up-arrow binding. Prevents the fzf/Atuin Ctrl-R conflict warning.
      flags = [ "--disable-ctrl-r" ];
      settings = {
        auto_sync = true;
        sync_frequency = "5m";
        sync_address = "https://api.atuin.sh";
        history_filter = config.home.cli.programs.atuin.historyFilter;
        threads = lib.mkIf config.home.cli.programs.atuin.threads.enable {
          capture = true;
        };
      };
    };

    programs.mcp.servers.atuin = lib.mkIf config.home.cli.programs.atuin.mcp.enable {
      command = lib.getExe config.programs.atuin.package;
      args = [ "mcp" ];
    };
  };
}
