{
  lib,
  ...
}:
{
  # Sound
  services.pulseaudio.enable = false; # Use pipewire instead
  security.rtkit.enable = true;
  services.pipewire = {
    enable = true;
    alsa.enable = true;
    alsa.support32Bit = true;
    pulse.enable = true;
    # screensharing
    wireplumber.enable = true;
  };
}
