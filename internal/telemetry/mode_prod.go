//go:build production

package telemetry

// IsProductionBuild indicates whether this binary is compiled as a production release for end users.
// In production builds, this is true and telemetry is strictly disabled for end users.
const IsProductionBuild = true
