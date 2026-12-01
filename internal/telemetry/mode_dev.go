//go:build !production

package telemetry

// IsProductionBuild indicates whether this binary is compiled as a production release for end users.
// In dev builds, this is false.
const IsProductionBuild = false
