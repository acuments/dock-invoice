//go:build release

package devenv

// releaseBuild is true for packaged builds: "fyne package -release" sets the
// "release" build tag. These builds use the real data folder of the user.
const releaseBuild = true
