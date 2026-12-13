{
  lib,
  config,
  pkgs,
  ...
}:
let
  cfg = config.home.general.rime;
  rimeDir = "${config.xdg.dataHome}/fcitx5/rime";
  clearBuild = ''
    rm -rf ${rimeDir}/build
    XDG_RUNTIME_DIR=''${XDG_RUNTIME_DIR:-/run/user/$(id -u)} \
      ${lib.getExe' pkgs.systemd "busctl"} --user --auto-start=no call org.fcitx.Fcitx5 /controller \
      org.fcitx.Fcitx.Controller1 ReloadAddonConfig s rime 2>/dev/null || true
  '';

  grammar = {
    name = "wanxiang-lts-zh-hant";
    url = "https://github.com/amzxyz/rime-wanxiang-data/releases/download/LTS/wanxiang-lts-zh-hant.gram";
    sha256 = "a0580805fc566ab32de30e52e9b56b80cbe1912ace14932bfc2c8d7b74b4e762";
  };

  grammarDownload = pkgs.writeShellScript "rime-grammar-download" ''
    export PATH=${
      lib.makeBinPath [
        pkgs.coreutils
        pkgs.curl
      ]
    }

    out=${lib.escapeShellArg "${rimeDir}/${grammar.name}.gram"}
    state="''${XDG_STATE_HOME:-$HOME/.local/state}/rime/${grammar.name}"
    sha256=${grammar.sha256}

    if [ -f "$out" ] && [ "$(cat "$state" 2>/dev/null)" = "$sha256" ]; then
      exit 0
    fi

    if ! { [ -f "$out" ] && echo "$sha256  $out" | sha256sum -c --quiet; }; then
      mkdir -p "$(dirname "$out")" || exit 1
      curl -fsSL --retry 5 --retry-delay 10 --retry-all-errors \
        -o "$out.part" ${lib.escapeShellArg grammar.url} || exit 1
      if ! echo "$sha256  $out.part" | sha256sum -c --quiet; then
        rm -f "$out.part"
        exit 1
      fi
      mv -f "$out.part" "$out" || exit 1
      echo "${grammar.name}: downloaded"
    fi

    mkdir -p "$(dirname "$state")" || exit 1
    printf '%s\n' "$sha256" >"$state"
  '';
in
{
  config = lib.mkIf cfg.enable (
    lib.mkMerge [
      {
        xdg.dataFile."fcitx5/rime/default.custom.yaml" = {
          text = ''
            patch:
              schema_list:
                - schema: bopomofo_tw
          '';
          # Rime checks file modification time (mtime) to decide whether to rebuild its cache.
          # Since Nix store symlinks have an mtime of 0 (Unix epoch), Rime assumes the config
          # hasn't changed and skips auto-deployment. Deleting the build cache forces Rime
          # to re-evaluate the config on the next startup.
          onChange = clearBuild;
        };

        xdg.dataFile."fcitx5/rime/bopomofo_tw.custom.yaml" = {
          text = ''
            patch:
              menu/alternative_select_labels: ["1", "2", "3", "4", "5", "6", "7", "8", "9", "0"]
          '';
          onChange = clearBuild;
        };
      }

      (lib.mkIf cfg.grammar.enable {
        xdg.dataFile."fcitx5/rime/grammar.yaml" = {
          text = ''
            hant:
              grammar:
                language: ${grammar.name}
              translator/contextual_suggestions: true
              translator/max_homophones: 7
              translator/max_homographs: 7
          '';
          onChange = clearBuild;
        };

        systemd.user.services.rime-grammar = {
          Unit.Description = "Download the Rime language model";

          Service = {
            Type = "exec";
            RemainAfterExit = true;
            ExecStart = grammarDownload;
          };

          Install.WantedBy = [ "default.target" ];
        };
      })
    ]
  );
}
