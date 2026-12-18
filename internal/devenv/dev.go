//go:build !release

package devenv

// releaseBuild is false for "go run", "go build" and "go test".
const releaseBuild = false
