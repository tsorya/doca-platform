/*
Copyright 2026 NVIDIA

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package platform detects the OS-specific configuration dpu-agent uses.
package platform

import (
	"fmt"
	"os"

	"github.com/nvidia/doca-platform/internal/provisioning/utils/osrelease"
	"github.com/nvidia/doca-platform/internal/provisioning/utils/truststore"
)

const (
	// NetworkManagerResolvConf is the resolver file NetworkManager maintains.
	NetworkManagerResolvConf = "/etc/resolv.conf"
	// SystemdResolvedResolvConf is the non-stub resolver file maintained by systemd-resolved.
	SystemdResolvedResolvConf = "/var/run/systemd/resolve/resolv.conf"
)

// resolvConfByID maps os-release IDs and ID_LIKE entries to their resolver configuration file.
var resolvConfByID = map[string]string{
	"rhel":   NetworkManagerResolvConf,
	"centos": NetworkManagerResolvConf,
	"fedora": NetworkManagerResolvConf,
	"debian": SystemdResolvedResolvConf,
	"ubuntu": SystemdResolvedResolvConf,
}

// Platform holds the OS-specific configuration selected once at startup.
type Platform struct {
	ResolvConf string
	TrustStore truststore.Backend
}

// TrustStoreDetector selects the CA trust-store backend.
type TrustStoreDetector interface {
	BackendForOS() (truststore.Backend, error)
}

// Detector detects the platform configuration.
type Detector struct {
	ReadFile       func(string) ([]byte, error)
	OSReleasePaths []string
	TrustStore     TrustStoreDetector
}

// NewDefaultDetector returns a Detector for the host's OS.
func NewDefaultDetector() *Detector {
	return &Detector{
		ReadFile:       os.ReadFile,
		OSReleasePaths: osrelease.DefaultPaths,
		TrustStore:     truststore.NewDefaultStore(),
	}
}

// Detect selects the resolver configuration and trust-store backend. Trust-store selection matches
// os-release only, so a missing CA tool does not prevent the agent from starting; applying a bundle
// reports that error later.
func (d *Detector) Detect() (Platform, error) {
	resolvConf, err := d.resolvConf()
	if err != nil {
		return Platform{}, fmt.Errorf("detecting the resolver configuration: %w", err)
	}
	trustStoreDetector := d.TrustStore
	if trustStoreDetector == nil {
		trustStoreDetector = truststore.NewDefaultStore()
	}
	trustStoreBackend, err := trustStoreDetector.BackendForOS()
	if err != nil {
		return Platform{}, fmt.Errorf("detecting the CA trust-store backend: %w", err)
	}
	return Platform{ResolvConf: resolvConf, TrustStore: trustStoreBackend}, nil
}

func (d *Detector) resolvConf() (string, error) {
	readFile := d.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}
	info, err := osrelease.Load(readFile, d.OSReleasePaths)
	if err != nil {
		return "", err
	}
	for _, id := range info.IDs() {
		if path, ok := resolvConfByID[id]; ok {
			return path, nil
		}
	}
	return "", fmt.Errorf("no resolver configuration for OS %v", info.IDs())
}
