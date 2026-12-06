# rex-files

A VS Code style file tree for the Rex terminal. Files open in a micro editor pane beside the tree, so a Rex tab works like a small editor: tree on the left, editor at the top right, shell at the bottom right.

![rex-files in a Rex tab, with main.tf open in micro](docs/screenshot.png)

The tree shows:

- the Material Icon Theme icons, the same set VS Code uses
- git status colours and letters such as `M` and `U`, with a dot on folders that hold changes
- a dot next to each file with unsaved changes in micro
- the file that micro shows, selected and revealed when micro switches files

![Opening the tree, opening and editing files, then closing the tree](docs/demo.gif)

![Opening ip_masq_agent.tf from a Terraform module](docs/demo-ip-masq-agent.gif)

## Requirements

- an Apple silicon Mac with Rex installed in `/Applications`
- a Nerd Font as the Rex terminal font, for the folder arrows and the branch icon

The release bundles its own copy of micro, so micro does not need to be installed.

## Install

Rex has no plugin manager. Like other Rex extensions, rex-files installs into its own folder under `~/.config/rex` and loads from `init.lua`.

Run the installer:

```sh
curl -fsSL https://raw.githubusercontent.com/fawzihmouda/rex-files/main/install.sh | sh
```

The installer:

1. downloads the latest release and checks it against the release's SHA-256 checksum
2. unpacks it into `~/.config/rex/rex-files`
3. adds these lines to `~/.config/rex/init.lua`, after a backup to `init.lua.bak-rex-files`:

   ```lua
   dofile("/Users/me/.config/rex/rex-files/share/rex-files/rex-files.lua")
   rex.bind("cmd+e", "rex_files_toggle")
   ```

4. checks the config with `rex config check`. If the check fails, the installer puts back the previous `init.lua` and the previous install, then stops.
5. copies the micro plugin and the two micro colour schemes into `~/.config/micro`
6. reloads the Rex config

Run the installer again to update. To bind a different key, set `REX_FILES_KEY` on the first install, or change the `rex.bind` line in `init.lua`:

```sh
curl -fsSL https://raw.githubusercontent.com/fawzihmouda/rex-files/main/install.sh | REX_FILES_KEY=cmd+shift+e sh
```

The micro plugin does nothing when micro runs outside rex-files.

### Uninstall

1. Delete the two rex-files lines from `~/.config/rex/init.lua`.
2. Delete `~/.config/rex/rex-files`, `~/.config/micro/plug/rexfiles` and `~/.config/micro/colorschemes/rex-*.micro`.
3. Run `rex config reload`.

### Install with Home Manager

1. Add the flake to the inputs of the Home Manager flake:

   ```nix
   inputs.rex-files = {
     url = "github:fawzihmouda/rex-files";
     inputs.nixpkgs.follows = "nixpkgs";
   };
   ```

2. Add the module to the Home Manager configuration and enable it:

   ```nix
   homeConfigurations.me = home-manager.lib.homeManagerConfiguration {
     # ...
     modules = [
       rex-files.homeManagerModules.default
       { programs.rex-files.enable = true; }
     ];
   };
   ```

3. Switch to the new configuration, then reload the Rex config:

   ```sh
   home-manager switch --flake .
   rex config reload
   ```

To bind a different key, set `programs.rex-files.key`, for example to `"cmd+shift+e"`.

The module adds the same two lines to `~/.config/rex/init.lua` through `xdg.configFile."rex/init.lua".text`. If `init.lua` already exists outside Home Manager, move its contents into that option first, or Home Manager refuses to replace the file.

## Use the tree

Press <kbd>Cmd</kbd>+<kbd>E</kbd> in a Rex tab to open the tree on the left. Press it again to close the tree. The tree opens at the project root: the git repository that holds the shell's folder, or the folder itself outside a repository.

Click a file to open it in micro. Micro opens above the shell on first use. Double-click a file to open it and move the keyboard to micro. Save with <kbd>Ctrl</kbd>+<kbd>S</kbd> in micro.

| Key | Action |
| --- | --- |
| <kbd>↑</kbd> <kbd>↓</kbd> or <kbd>j</kbd> <kbd>k</kbd> | Move the selection |
| <kbd>←</kbd> <kbd>→</kbd> or <kbd>h</kbd> <kbd>l</kbd> | Collapse or expand a folder |
| <kbd>Enter</kbd> | Open the file and move the keyboard to micro |
| <kbd>Space</kbd> | Open the file and keep the keyboard in the tree |
| <kbd>e</kbd> | Move the keyboard to micro |
| <kbd>.</kbd> | Show or hide dotfiles |
| <kbd>?</kbd> | Show the keys |
| <kbd>q</kbd> | Close the tree |

The tree remembers the open folders of each project and one width for all projects. Drag the border between the tree and the shell to change the width.

## Configure the tree

The tree reads `~/.config/rex-files/config.json`. Every field is optional.

| Field | Default | Effect |
| --- | --- | --- |
| `theme` | `"auto"` | `"dark"`, `"light"` or `"auto"`. `"auto"` follows the terminal background. |
| `exclude` | `[".git", ".svn", ".hg", ".DS_Store", "Thumbs.db", "CVS"]` | Names the tree never shows |
| `hideDotfiles` | `false` | Hide dotfiles in projects opened for the first time |
| `gitStatus` | `true` | Show git status colours and letters |

## Build from source

```sh
nix build github:fawzihmouda/rex-files
```

Pushing a `v*` tag builds the release archive on GitHub Actions and attaches it to a GitHub release.

Run the Go tests from a clone:

```sh
go test ./...
```

## Credits

rex-files builds on these MIT-licensed projects:

- Material Icon Theme for the file and folder icons
- micro for the editor. The build patches micro to hide its tab bar.
- Bubble Tea and Lip Gloss for the tree's interface

## Licence

[MIT](LICENSE)
