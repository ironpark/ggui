{
  description = "ggui: a GPU-drawn UI toolkit for Go, and the ggui command that builds and ships its apps";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;

      forAllSystems =
        f:
        lib.genAttrs [
          "x86_64-linux"
          "aarch64-linux"
          "aarch64-darwin"
        ] (system: f nixpkgs.legacyPackages.${system});

      # A ggui app is Go without cgo: what it needs of the system it opens at
      # run time through purego, by name (docs/linux.md lists them). Nix has
      # no global library path for those names to resolve in, so the Linux
      # ones are listed here.
      runtimeLibraries =
        pkgs:
        lib.optionals pkgs.stdenv.hostPlatform.isLinux (
          with pkgs;
          [
            # Drawing: libglvnd's libGL, libOpenGL, libGLESv2 and libEGL,
            # and Vulkan for the native renderer.
            libGL
            vulkan-loader
            # Wayland windows.
            wayland
            libxkbcommon
            # X11 windows.
            libx11
            libxcursor
            libxext
            libxi
            libxinerama
            libxrandr
            libxrender
          ]
        );

      # The ggui command, a module of its own in cmd/ggui.
      ggui =
        pkgs:
        # The Go that go.mod names.
        pkgs.buildGo127Module (finalAttrs: {
          pname = "ggui";
          # The command's releases are tags, which a flake does not see.
          version = "0-unstable-${
            lib.concatStringsSep "-" [
              (lib.substring 0 4 self.lastModifiedDate)
              (lib.substring 4 2 self.lastModifiedDate)
              (lib.substring 6 2 self.lastModifiedDate)
            ]
          }";

          src = lib.fileset.toSource {
            root = ./cmd/ggui;
            fileset = ./cmd/ggui;
          };

          vendorHash = "sha256-j8PqN9cDHJRjqqxf+P7ZQ54fkltcm74ohvALvC6m+6I=";

          # As the Homebrew formula builds it. Signing a macOS app away from
          # a Mac needs the cgo build of the release archives.
          env.CGO_ENABLED = 0;

          # What `ggui version` prints, with the flake's revision standing in
          # for the release's tag.
          ldflags = [
            "-s"
            "-w"
            "-X main.releaseVersion=${finalAttrs.version}+${self.shortRev or self.dirtyShortRev or "dirty"}"
          ];

          # The tests run go, git and the network; CI runs them.
          doCheck = false;

          meta = {
            description = "Create, run, build and ship ggui apps";
            homepage = "https://github.com/ironpark/ggui";
            license = lib.licenses.asl20;
            mainProgram = "ggui";
            platforms = lib.platforms.linux ++ lib.platforms.darwin;
          };
        });
    in
    {
      packages = forAllSystems (pkgs: {
        default = ggui pkgs;
      });

      # `nix flake check` builds the package.
      checks = self.packages;

      overlays.default = final: _prev: { ggui = ggui final; };

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [
            # The version go.mod names.
            go_1_27
            gopls
            # Taskfile.yml.
            go-task
            # staticcheck, for `task lint`, as CI runs it.
            go-tools
            # benchstat, for `task bench:compare`.
            goperf
            # The js/wasm tests run under node.
            nodejs
            # wasm-opt, for `ggui build --target web`.
            binaryen
          ];

          # What the tests and examples draw with: the binaries go builds
          # have no run path, so the shell lends them the libraries.
          LD_LIBRARY_PATH = lib.makeLibraryPath (runtimeLibraries pkgs);
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
