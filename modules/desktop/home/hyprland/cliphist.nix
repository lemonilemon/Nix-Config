{
  lib,
  pkgs,
  config,
  ...
}:
let
  cfg = config.services.cliphist;

  cliphist = pkgs.symlinkJoin {
    name = "cliphist-${pkgs.cliphist.version}";
    paths = [ pkgs.cliphist ];
    nativeBuildInputs = [ pkgs.makeWrapper ];
    postBuild = ''
      wrapProgram $out/bin/cliphist \
        --run 'export CLIPHIST_DB_PATH="''${CLIPHIST_DB_PATH:-$XDG_RUNTIME_DIR/cliphist/db}"'
    '';
    meta.mainProgram = "cliphist";
  };

  cliphist-pick = pkgs.writeShellApplication {
    name = "cliphist-pick";
    runtimeInputs = [
      cfg.package
      cfg.clipboardPackage
      config.programs.rofi.finalPackage
      pkgs.coreutils
    ];
    text = ''
      cache="$XDG_RUNTIME_DIR/cliphist-pick"
      mkdir -p "$cache"
      menu="$cache/menu"

      write_menu() {
        local line id preview icon f
        local -a lines
        local -A keep=()
        mapfile -t lines < <(cliphist list)
        for line in "''${lines[@]}"; do
          id=''${line%%$'\t'*}
          preview=''${line#*$'\t'}
          # a browser's HTML twin of a copied image
          [[ $preview == '<meta http-equiv='* ]] && continue
          if [[ $preview =~ ^\[\[\ binary\ data\ (.+)\ ([a-z]+)\ ([0-9]+)x([0-9]+)\ \]\]$ ]]; then
            icon="$cache/$id.''${BASH_REMATCH[2]}"
            [[ -e $icon ]] || cliphist decode "$id" >"$icon"
            keep[$icon]=1
            printf '%s\tImage · %s×%s · %s · %s\0icon\x1f%s\n' "$id" \
              "''${BASH_REMATCH[3]}" "''${BASH_REMATCH[4]}" "''${BASH_REMATCH[2]}" "''${BASH_REMATCH[1]}" "$icon"
          else
            printf '%s\n' "$line"
          fi
        done >"$menu"
        for f in "$cache"/[0-9]*; do
          if [[ -e $f && -z ''${keep[$f]:-} ]]; then
            rm -f "$f"
          fi
        done
      }

      row=0
      while :; do
        write_menu
        theme='entry { placeholder: "Search clipboard"; }'
        mesg=()
        if [[ ! -s $menu ]]; then
          printf '\0nonselectable\x1ftrue\n' >"$menu"
          theme+=' mainbox { children: [ inputbar, message ]; }'
          mesg=(-mesg "Clipboard history is empty")
        fi
        status=0
        out=$(
          rofi -dmenu -no-custom -show-icons \
            -display-columns 2 \
            -format 'i s' \
            -selected-row "$row" \
            -kb-delete-entry "" \
            -kb-custom-1 "Shift+Delete" \
            -theme-str "$theme" \
            "''${mesg[@]}" \
            <"$menu"
        ) || status=$?
        sel=''${out#* }
        [[ $sel == [0-9]*$'\t'* ]] || exit 0
        case $status in
          0)
            cliphist decode <<<"$sel" | wl-copy
            exit 0
            ;;
          10)
            row=''${out%% *}
            cliphist delete <<<"$sel"
            ;;
          *)
            exit 0
            ;;
        esac
      done
    '';
  };
in
{
  config = lib.mkIf config.home.desktop.hyprland.cliphist.enable {
    services.cliphist = {
      enable = true;
      package = cliphist;
    };
    home.packages = [ cliphist-pick ];
  };
}
