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

package platform

import (
	"errors"
	"os"
	"testing"

	"github.com/nvidia/doca-platform/internal/provisioning/utils/truststore"
)

func fakeOSRelease(content string) func(string) ([]byte, error) {
	return func(string) ([]byte, error) {
		if content == "" {
			return nil, os.ErrNotExist
		}
		return []byte(content), nil
	}
}

func readRHCOSFixture(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile("../osrelease/testdata/rhcos-dpu.os-release")
	if err != nil {
		t.Fatalf("read RHCOS fixture: %v", err)
	}
	return string(content)
}

type fakeTrustStoreDetector struct {
	backend truststore.Backend
	err     error
}

func (f fakeTrustStoreDetector) BackendForOS() (truststore.Backend, error) {
	return f.backend, f.err
}

func TestDetect(t *testing.T) {
	detector := &Detector{
		ReadFile:   fakeOSRelease(readRHCOSFixture(t)),
		TrustStore: fakeTrustStoreDetector{backend: truststore.BackendRHEL},
	}

	got, err := detector.Detect()
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if got.ResolvConf != NetworkManagerResolvConf {
		t.Fatalf("resolv.conf=%q want %q", got.ResolvConf, NetworkManagerResolvConf)
	}
	if got.TrustStore.Name != truststore.BackendRHEL.Name {
		t.Fatalf("trust store=%q want %q", got.TrustStore.Name, truststore.BackendRHEL.Name)
	}
}

func TestResolvConf(t *testing.T) {
	tests := []struct {
		name      string
		osRelease string
		want      string
		wantErr   bool
	}{
		{
			name:      "RHCOS DPU uses NetworkManager",
			osRelease: readRHCOSFixture(t),
			want:      NetworkManagerResolvConf,
		},
		{
			name:      "Ubuntu uses systemd-resolved",
			osRelease: "ID=ubuntu\nID_LIKE=debian\n",
			want:      SystemdResolvedResolvConf,
		},
		{
			name:      "Fedora uses NetworkManager",
			osRelease: "ID=fedora\n",
			want:      NetworkManagerResolvConf,
		},
		{
			name:      "unrecognized distribution",
			osRelease: "ID=arch\n",
			wantErr:   true,
		},
		{
			name:    "missing os-release",
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			detector := &Detector{ReadFile: fakeOSRelease(tc.osRelease)}
			got, err := detector.resolvConf()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("resolvConf: %v", err)
			}
			if got != tc.want {
				t.Fatalf("resolv.conf=%q want %q", got, tc.want)
			}
		})
	}
}

func TestDetectTrustStoreError(t *testing.T) {
	detector := &Detector{
		ReadFile:   fakeOSRelease(readRHCOSFixture(t)),
		TrustStore: fakeTrustStoreDetector{err: errors.New("trust store failed")},
	}
	if _, err := detector.Detect(); err == nil {
		t.Fatal("expected error")
	}
}

func TestDetectRHCOSWithoutTrustStoreBinary(t *testing.T) {
	readFile := fakeOSRelease(readRHCOSFixture(t))
	trustStore := truststore.NewDefaultStore()
	trustStore.ReadFile = readFile
	trustStore.LookPath = func(string) (string, error) { return "", errors.New("not installed") }

	detector := &Detector{ReadFile: readFile, TrustStore: trustStore}
	got, err := detector.Detect()
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if got.ResolvConf != NetworkManagerResolvConf {
		t.Fatalf("resolv.conf=%q want %q", got.ResolvConf, NetworkManagerResolvConf)
	}
	if got.TrustStore.Name != truststore.BackendRHEL.Name {
		t.Fatalf("trust store=%q want %q", got.TrustStore.Name, truststore.BackendRHEL.Name)
	}
}
