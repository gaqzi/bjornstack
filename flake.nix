{
  description = "bjornstack development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-darwin" ];
      forEachSystem = nixpkgs.lib.genAttrs systems;
    in
    {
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
              python go pkgs.uv pkgs.jq golangci-lint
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
