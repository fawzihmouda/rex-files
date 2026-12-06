{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.programs.rex-files;
  package = pkgs.callPackage ./package.nix { };
  share = "${package}/share/rex-files";
in
{
  options.programs.rex-files = {
    enable = lib.mkEnableOption "rex-files, a VS Code style file tree for Rex";
    key = lib.mkOption {
      type = lib.types.str;
      default = "cmd+e";
      description = "Key that opens or closes the tree.";
    };
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ package ];

    # The micro plugin reports open and unsaved files to the tree and opens
    # the files the tree asks for. It does nothing outside rex-files.
    xdg.configFile."micro/plug/rexfiles".source = "${share}/micro/rexfiles";
    xdg.configFile."micro/colorschemes/rex-dark.micro".source = "${share}/micro/colorschemes/rex-dark.micro";
    xdg.configFile."micro/colorschemes/rex-light.micro".source = "${share}/micro/colorschemes/rex-light.micro";

    xdg.configFile."rex/init.lua".text = lib.mkAfter ''
      dofile("${share}/rex-files.lua")
      rex.bind("${cfg.key}", "rex_files_toggle")
    '';
  };
}
