{
  description = "bjornstack development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-darwin" ];
      forEachSystem = nixpkgs.lib.genAttrs systems;
      # The markdown formatter bs-fmt ships with, which the tests run too.
      mdformatFor = pkgs:
        let
          checksProject =
            (builtins.fromTOML (builtins.readFile ./checks/pyproject.toml)).project;
        in
        assert nixpkgs.lib.assertMsg
          (builtins.elem "mdformat==${pkgs.mdformat.version}" checksProject.dependencies)
          "mdformat is ${pkgs.mdformat.version}, checks/pyproject.toml names another version: pin it in flake.nix";
        pkgs.mdformat.withPlugins (plugins: [
          plugins.mdformat-gfm
          plugins.mdformat-frontmatter
        ]);
    in
    {
      # The shared checks a project puts in its dev shell.
      packages = forEachSystem (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          python = pkgs.python315;
          mdformat = mdformatFor pkgs;
          # -I keeps the project's PYTHONPATH out, and the source goes on
          # sys.path in the process so no variable reaches what bs-fmt runs.
          # mdformat goes in by its path, not on PATH: a project's own
          # formatters see the PATH of its dev shell.
          start = ''
            import functools
            import sys
            source, version, mdformat, *args = sys.argv[1:]
            sys.path.insert(0, source)
            from bs_checks.cli import main
            from bs_checks.markdown import format_markdown
            run_mdformat = functools.partial(format_markdown, mdformat=mdformat)
            sys.exit(main(args, version=version, format_markdown=run_mdformat))
          '';
          bs-fmt = pkgs.writeShellApplication {
            name = "bs-fmt";
            text = ''
              exec ${python}/bin/python3 -I -c ${nixpkgs.lib.escapeShellArg start} \
                ${./checks/src} ${nixpkgs.lib.escapeShellArg (self.rev or (self.dirtyRev or "unknown"))} \
                ${mdformat}/bin/mdformat "$@"
            '';
          };
        in
        {
          default = pkgs.symlinkJoin {
            name = "bjornstack-checks";
            # Each command is a Python package of its own, wrapped above.
            paths = [ bs-fmt ];
            # What `nix run` starts.
            meta.mainProgram = "bs-fmt";
          };
        });

      devShells = forEachSystem (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          # Update on purpose: the newest stable minor nixpkgs has.
          python = pkgs.python315;
          go = pkgs.go_1_27;
          # The guards need exactly v2.16.0. flake.lock holds a nixpkgs that has
          # it; a lock update that changes it stops the shell from building.
          golangci-lint =
            assert nixpkgs.lib.assertMsg (pkgs.golangci-lint.version == "2.16.0")
              "golangci-lint is ${pkgs.golangci-lint.version}, the guards need 2.16.0: pin it in flake.nix";
            pkgs.golangci-lint;
        in
        {
          default = pkgs.mkShell {
            packages = [
              python go pkgs.uv pkgs.jq golangci-lint (mdformatFor pkgs)
              # The scripts use GNU flags (stat -c, date -d); macOS gets them here.
              pkgs.coreutils pkgs.gnused pkgs.gawk pkgs.gnugrep pkgs.findutils
              pkgs.gnutar pkgs.diffutils pkgs.bash pkgs.util-linux pkgs.getconf
            ];
            # script/bootstrap re-runs itself through nix develop until it sees
            # this; without it, bootstrap never stops.
            FLAKE_DEV_SHELL = "bjornstack";
            UV_PYTHON = "${python}/bin/python3";
            UV_PYTHON_DOWNLOADS = "never";
            # bd for a machine with none. Appended, not in packages: ahead of the
            # machine's own bd, this older one could migrate its databases.
            shellHook = ''
              export PATH="$PATH:${pkgs.beads}/bin"
            '';
          };
        });
    };
}
