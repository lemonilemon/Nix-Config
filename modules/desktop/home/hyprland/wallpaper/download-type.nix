lib:
lib.types.submodule {
  options = {
    url = lib.mkOption {
      type = lib.types.str;
      description = "Video to download";
    };

    sha256 = lib.mkOption {
      type = lib.types.strMatching "[0-9a-f]{64}";
      description = "SHA-256 of the download, in hex; any other file fails instead of being converted";
    };

    filter = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      description = "ffmpeg video filter that cuts the loop, run before scaling to size";
    };

    size = lib.mkOption {
      type = lib.types.strMatching "[0-9]+x[0-9]+";
      default = "1920x1080";
      description = "Width x height the wallpaper is scaled and center-cropped to";
    };

    quality = lib.mkOption {
      type = lib.types.nullOr (lib.types.ints.between 0 100);
      default = null;
      description = "WebP quality; null encodes lossless";
    };
  };
}
