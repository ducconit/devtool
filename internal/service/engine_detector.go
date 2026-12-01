package service

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// ContainerEngineDetector defines the Strategy interface for detecting container virtualization tools.
type ContainerEngineDetector interface {
	Detect(ctx context.Context) (dockerFound bool, dockerVer string, podmanFound bool, podmanVer string)
}

// OSContainerEngineDetector implements ContainerEngineDetector by querying system PATH and executing version checks.
type OSContainerEngineDetector struct {
	timeout time.Duration
}

// NewOSContainerEngineDetector creates a new OSContainerEngineDetector with the default timeout.
func NewOSContainerEngineDetector() *OSContainerEngineDetector {
	return &OSContainerEngineDetector{
		timeout: 1500 * time.Millisecond,
	}
}

// Detect checks for docker and podman binaries concurrently and returns their versions.
func (d *OSContainerEngineDetector) Detect(ctx context.Context) (dockerFound bool, dockerVer string, podmanFound bool, podmanVer string) {
	var wg sync.WaitGroup
	wg.Add(2)

	// Detect docker concurrently
	go func() {
		defer wg.Done()
		if dockerPath, err := exec.LookPath("docker"); err == nil && dockerPath != "" {
			dockerFound = true
			ctxTimeout, cancel := context.WithTimeout(ctx, d.timeout)
			defer cancel()
			out, err := exec.CommandContext(ctxTimeout, "docker", "--version").Output()
			if err == nil {
				dockerVer = strings.TrimSpace(string(out))
			} else {
				dockerVer = "Installed"
			}
		}
	}()

	// Detect podman concurrently
	go func() {
		defer wg.Done()
		if podmanPath, err := exec.LookPath("podman"); err == nil && podmanPath != "" {
			podmanFound = true
			ctxTimeout, cancel := context.WithTimeout(ctx, d.timeout)
			defer cancel()
			out, err := exec.CommandContext(ctxTimeout, "podman", "--version").Output()
			if err == nil {
				podmanVer = strings.TrimSpace(string(out))
			} else {
				podmanVer = "Installed"
			}
		}
	}()

	wg.Wait()
	return dockerFound, dockerVer, podmanFound, podmanVer
}
