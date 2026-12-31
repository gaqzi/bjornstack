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
          version = self.rev or (self.dirtyRev or "unknown");
          bs-fmt = pkgs.writeShellApplication {
            name = "bs-fmt";
            text = ''
              exec ${python}/bin/python3 -I -c ${nixpkgs.lib.escapeShellArg start} \
                ${./checks/src} ${nixpkgs.lib.escapeShellArg version} \
                ${mdformat}/bin/mdformat "$@"
            '';
          };
          # No runtimeInputs: the suites see the PATH of the project's dev
          # shell, so its Go, Python and gotestsum are the ones they run.
          startTest = ''
            import sys
            source, version, *args = sys.argv[1:]
            sys.path.insert(0, source)
            from bs_checks.suites import main
            sys.exit(main(args, version=version))
          '';
          bs-test = pkgs.writeShellApplication {
            name = "bs-test";
            text = ''
              exec ${python}/bin/python3 -I -c ${nixpkgs.lib.escapeShellArg startTest} \
                ${./checks/src} ${nixpkgs.lib.escapeShellArg version} "$@"
            '';
          };
          buildGoModule = pkgs.buildGoModule.override { go = pkgs.go_1_27; };
          # The tools by others, pinned in bs/gotools (bs-lblc).
          gomagi = buildGoModule {
            name = "gomagi";
            src = ./bs/gotools;
            vendorHash = "sha256-IFxIv8J9UxYMR0k3e2xbugwTFJ6edFF6fz8s3flawtQ=";
            buildPhase = "go install github.com/nao1215/gomagi/cmd/gomagi";
            installPhase = "install -D $GOPATH/bin/gomagi $out/bin/gomagi";
            doCheck = false;
          };
          bs-mutate = buildGoModule {
            name = "bs-mutate";
            # bs/go.mod replaces the guards with the checkout's.
            src = nixpkgs.lib.fileset.toSource {
              root = ./.;
              fileset = nixpkgs.lib.fileset.unions [ ./bs ./guards/go ];
            };
            modRoot = "bs";
            subPackages = [ "cmd/bs-mutate" ];
            # Keeps the hash when only the guards' source changes.
            proxyVendor = true;
            vendorHash = "sha256-A0C7wjRoY8z8ov96a0tmj+r9rm7VLtEfQld5riGvP/g=";
            ldflags = [
              "-X main.version=${version}"
              "-X main.gomagiPath=${gomagi}/bin/gomagi"
            ]
            # The tests of mutated code run inside it; a Mac has none.
            ++ nixpkgs.lib.optional pkgs.stdenv.hostPlatform.isLinux
              "-X main.bwrapPath=${pkgs.bubblewrap}/bin/bwrap";
            # script/test bs runs the tests, which need git and gomagi.
            doCheck = false;
          };
          bs-review-retro = buildGoModule {
            name = "bs-review-retro";
            # bs/go.mod replaces the guards with the checkout's.
            src = nixpkgs.lib.fileset.toSource {
              root = ./.;
              fileset = nixpkgs.lib.fileset.unions [ ./bs ./guards/go ];
            };
            modRoot = "bs";
            subPackages = [ "cmd/bs-review-retro" ];
            # The same modules as bs-mutate's, from the one bs/go.mod.
            inherit (bs-mutate) proxyVendor vendorHash;
            ldflags = [ "-X main.version=${version}" ];
            # script/test bs runs the tests.
            doCheck = false;
          };
        in
        {
          default = pkgs.symlinkJoin {
            name = "bjornstack-checks";
            # Each command is a package of its own, built above. gomagi is
            # here for the tests of bs-mutate, which take it from PATH.
            paths = [ bs-fmt bs-test bs-mutate bs-review-retro gomagi ];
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
              pkgs.gopls
              # This flake's own bs-fmt and bs-test, so that the script/test
              # of a change to them runs the changed ones.
              self.packages.${system}.default
              # The Go suite and bs-test's black-box test run it.
              pkgs.gotestsum
              # The scripts use GNU flags (stat -c, date -d); macOS gets them here.
              pkgs.coreutils pkgs.gnused pkgs.gawk pkgs.gnugrep pkgs.findutils
              pkgs.gnutar pkgs.diffutils pkgs.bash pkgs.util-linux pkgs.getconf
            ]
            # go test of bs-mutate takes bwrap from PATH.
            ++ nixpkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [ pkgs.bubblewrap ];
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
