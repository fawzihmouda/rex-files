{
  lib,
  buildGoModule,
  micro,
  vscode-utils,
  librsvg,
  makeWrapper,
  git,
}:

let
  # Pinned to the version VS Code runs, so the tree shows the same icons.
  materialIcons = vscode-utils.extensionFromVscodeMarketplace {
    name = "material-icon-theme";
    publisher = "PKief";
    version = "5.41.0";
    hash = "sha256-gN3h85O5vnjzcuq5BWreIzPGdd7j9I1D0dvQgSNql9I=";
  };

  # micro with its tab bar hidden, as the tree shows the open files. Rex picks
  # a pane's icon from the program name, so the copy is renamed to drop
  # micro's icon from the pane header.
  editor = micro.overrideAttrs (old: {
    postPatch = (old.postPatch or "") + ''
      substituteInPlace internal/action/tab.go \
        --replace-fail "p.Y = 1" "p.Y = 0" \
        --replace-fail "p.Node.Resize(w, h-1-iOffset)" "p.Node.Resize(w, h-iOffset)" \
        --replace-fail "t.TabWindow.Display()" "" \
        --replace-fail "my == t.Y && len(t.List) > 1" "false"
    '';
  });
in
buildGoModule {
  pname = "rex-files";
  version = "0.1.0";
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod
      ../go.sum
      ../main.go
      ../internal
    ];
  };
  vendorHash = "sha256-qMrrZx5QmrwL0EuMJEjIyE++xfZdzyaCCQbcsDj03ZA=";
  nativeBuildInputs = [
    librsvg
    makeWrapper
  ];
  nativeCheckInputs = [ git ];
  postInstall = ''
    theme=${materialIcons}/share/vscode/extensions/PKief.material-icon-theme
    share=$out/share/rex-files
    mkdir -p $share/icons
    cp $theme/dist/material-icons.json $share/
    for svg in $theme/icons/*.svg; do
      rsvg-convert -w 58 -h 58 --page-width 64 --page-height 64 --left 3 --top 3 \
        "$svg" -o "$share/icons/$(basename "$svg" .svg).png"
    done
    install -Dm755 ${editor}/bin/micro $out/libexec/rex-files/editor
    wrapProgram $out/bin/rex-files --add-flags "--micro $out/libexec/rex-files/editor"
  '';

  meta = {
    description = "VS Code style file tree for the Rex terminal";
    homepage = "https://github.com/fawzihmouda/rex-files";
    license = lib.licenses.mit;
    platforms = lib.platforms.darwin;
    mainProgram = "rex-files";
  };
}
