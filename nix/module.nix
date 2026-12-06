{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.programs.rex-files;
  package = pkgs.callPackage ./package.nix { };
in
{
  options.programs.rex-files.enable = lib.mkEnableOption "rex-files, a VS Code style file tree for Rex";

  config = lib.mkIf cfg.enable {
    home.packages = [ package ];

    # The micro plugin reports open and unsaved files to the tree and opens
    # the files the tree asks for. It does nothing outside rex-files.
    xdg.configFile."micro/plug/rexfiles".source = ../micro/rexfiles;
    xdg.configFile."micro/colorschemes/rex-dark.micro".source = ../micro/colorschemes/rex-dark.micro;
    xdg.configFile."micro/colorschemes/rex-light.micro".source = ../micro/colorschemes/rex-light.micro;

    xdg.configFile."rex/init.lua".text = lib.mkAfter (
      builtins.replaceStrings
        [ "@rexFiles@" "@stateHome@" ]
        [ "${package}" config.xdg.stateHome ]
        (builtins.readFile ../rex/rex-files.lua)
    );
  };
}
