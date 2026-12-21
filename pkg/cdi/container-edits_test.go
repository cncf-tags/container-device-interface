/*
   Copyright © 2021 The CDI Authors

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

package cdi

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	oci "github.com/opencontainers/runtime-spec/specs-go"
	"github.com/stretchr/testify/require"
	cdi "tags.cncf.io/container-device-interface/specs-go"
)

func TestValidateContainerEdits(t *testing.T) {
	type testCase struct {
		name    string
		edits   *cdi.ContainerEdits
		invalid bool
	}
	positiveTimeout, zeroTimeout, negativeTimeout := 5, 0, -1
	for _, tc := range []*testCase{
		{
			name:  "valid, empty edits",
			edits: nil,
		},
		{
			name: "valid, env var",
			edits: &cdi.ContainerEdits{
				Env: []string{"BAR=BARVALUE1"},
			},
		},
		{
			name: "invalid env, empty var",
			edits: &cdi.ContainerEdits{
				Env: []string{""},
			},
			invalid: true,
		},
		{
			name: "invalid env, no var name",
			edits: &cdi.ContainerEdits{
				Env: []string{"=foo"},
			},
			invalid: true,
		},
		{
			name: "invalid env, no assignment",
			edits: &cdi.ContainerEdits{
				Env: []string{"FOOBAR"},
			},
			invalid: true,
		},
		{
			name: "valid device, path only",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path: "/dev/null",
					},
				},
			},
		},
		{
			name: "valid device, path+type",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path: "/dev/null",
						Type: "c",
					},
				},
			},
		},
		{
			name: "valid device, path+type+permissions",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path:        "/dev/null",
						Type:        "b",
						Permissions: "rwm",
					},
				},
			},
		},
		{
			name: "invalid device, empty path",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path: "",
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device, wrong type",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path: "/dev/vendorctl",
						Type: "f",
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device, wrong permissions",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path:        "/dev/vendorctl",
						Type:        "b",
						Permissions: "to land",
					},
				},
			},
			invalid: true,
		},
		{
			name: "valid device, with NoPermissions",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path:        "/dev/vendorctl",
						Type:        "b",
						Permissions: NoPermissions,
					},
				},
			},
		},
		{
			name: "valid device cgroup rules",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:        "c",
						Major:       226,
						Minor:       cdi.DeviceCgroupMinorAny,
						Permissions: "rwm",
					},
					{
						Type:  "b",
						Major: 8,
						Minor: 0,
					},
					{
						Type:  "c",
						Major: 10,
						Minor: -1,
					},
				},
			},
		},
		{
			name: "invalid device cgroup rule, missing major",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:  "c",
						Minor: 3,
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device cgroup rule, zero major",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:  "c",
						Major: 0,
						Minor: 0,
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device cgroup rule, negative major",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:  "c",
						Major: -1,
						Minor: 0,
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device cgroup rule, negative minor",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:  "c",
						Major: 226,
						Minor: -2,
					},
				},
			},
			invalid: true,
		},
		{
			// "a" would grant access to every device, not to all types of the
			// device given by the major and minor.
			name: "invalid device cgroup rule, all devices type",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:  "a",
						Major: 226,
						Minor: cdi.DeviceCgroupMinorAny,
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device cgroup rule, wrong permissions",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:        "c",
						Major:       226,
						Minor:       cdi.DeviceCgroupMinorAny,
						Permissions: "to land",
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device cgroup rule, NoPermissions",
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:        "c",
						Major:       226,
						Minor:       cdi.DeviceCgroupMinorAny,
						Permissions: NoPermissions,
					},
				},
			},
			invalid: true,
		},
		{
			name: "valid mount",
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/dev/vendorctl",
						ContainerPath: "/dev/vendorctl",
					},
				},
			},
		},
		{
			name: "invalid mount, empty host path",
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "",
						ContainerPath: "/dev/vendorctl",
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid mount, empty container path",
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/dev/vendorctl",
						ContainerPath: "",
					},
				},
			},
			invalid: true,
		},
		{
			name: "valid hooks",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "prestart",
						Path:     "/usr/local/bin/prestart-vendor-hook",
						Args:     []string{"--verbose"},
						Env:      []string{"VENDOR_ENV1=value1"},
					},
					{
						HookName: "createRuntime",
						Path:     "/usr/local/bin/cr-vendor-hook",
						Args:     []string{"--debug"},
						Env:      []string{"VENDOR_ENV2=value2"},
					},
					{
						HookName: "createContainer",
						Path:     "/usr/local/bin/cc-vendor-hook",
						Args:     []string{"--create"},
						Env:      []string{"VENDOR_ENV3=value3"},
					},
					{
						HookName: "startContainer",
						Path:     "/usr/local/bin/sc-vendor-hook",
						Args:     []string{"--start"},
						Env:      []string{"VENDOR_ENV4=value4"},
					},
					{
						HookName: "poststart",
						Path:     "/usr/local/bin/poststart-vendor-hook",
						Env:      []string{"VENDOR_ENV5=value5"},
					},
					{
						HookName: "poststop",
						Path:     "/usr/local/bin/poststop-vendor-hook",
					},
				},
			},
		},
		{
			name: "invalid hook, empty path",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "prestart",
					},
				},
			},
			invalid: true,
		},
		{
			name: "valid hook, positive timeout",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "createContainer",
						Path:     "/usr/local/bin/cc-vendor-hook",
						Timeout:  &positiveTimeout,
					},
				},
			},
		},
		{
			// The OCI runtime spec requires a hook timeout, if set, to be
			// greater than zero.
			name: "invalid hook, zero timeout",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "createContainer",
						Path:     "/usr/local/bin/cc-vendor-hook",
						Timeout:  &zeroTimeout,
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid hook, negative timeout",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "createContainer",
						Path:     "/usr/local/bin/cc-vendor-hook",
						Timeout:  &negativeTimeout,
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid hook, wrong hook name",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "misCreateRuntime",
						Path:     "/usr/local/bin/cr-vendor-hook",
						Args:     []string{"--debug"},
						Env:      []string{"VENDOR_ENV2=value2"},
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid hook, wrong env",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "poststart",
						Path:     "/usr/local/bin/cr-vendor-hook",
						Args:     []string{"--debug"},
						Env:      []string{"=value2"},
					},
				},
			},
			invalid: true,
		},
		{
			name: "valid rdt config",
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID: "foo.bar",
				},
			},
		},
		{
			name: "valid rdt config, root clos",
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID: "/",
				},
			},
		},
		{
			name: "invalid rdt config, invalid closID (slash)",
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID: "foo/bar",
				},
			},
			invalid: true,
		},
		{
			name: "invalid rdt config, invalid closID (dot)",
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID: ".",
				},
			},
			invalid: true,
		},
		{
			name: "invalid rdt config, invalid closID (double dot)",
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID: "..",
				},
			},
			invalid: true,
		},
		{
			name: "invalid rdt config, invalid closID (newline)",
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID: "foo\nbar",
				},
			},
			invalid: true,
		},
		{
			name: "valid Linux net device",
			edits: &cdi.ContainerEdits{
				NetDevices: []*cdi.LinuxNetDevice{
					{
						HostInterfaceName: "eno1",
						Name:              "netdev0",
					},
				},
			},
		},
		{
			name: "invalid Linux net device, empty host interface name",
			edits: &cdi.ContainerEdits{
				NetDevices: []*cdi.LinuxNetDevice{
					{
						HostInterfaceName: "",
						Name:              "netdev0",
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid Linux net device, empty container interface name",
			edits: &cdi.ContainerEdits{
				NetDevices: []*cdi.LinuxNetDevice{
					{
						HostInterfaceName: "eno1",
						Name:              "",
					},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device node, negative major",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{Path: "/dev/foo", Type: "c", Major: -1, Minor: 3},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device node, negative minor",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{Path: "/dev/foo", Type: "c", Major: 1, Minor: -1},
				},
			},
			invalid: true,
		},
		{
			name: "invalid device node, nil",
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{nil},
			},
			invalid: true,
		},
		{
			name: "invalid net device, nil",
			edits: &cdi.ContainerEdits{
				NetDevices: []*cdi.LinuxNetDevice{nil},
			},
			invalid: true,
		},
		{
			name: "invalid hook, nil",
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{nil},
			},
			invalid: true,
		},
		{
			name: "invalid mount, nil",
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{nil},
			},
			invalid: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edits := ContainerEdits{tc.edits}
			err := edits.Validate()
			if tc.invalid {
				require.Error(t, err)
				// Apply must reject invalid edits without touching the spec.
				spec := &oci.Spec{}
				require.Error(t, edits.Apply(spec))
				require.Equal(t, &oci.Spec{}, spec)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestApplyContainerEdits(t *testing.T) {
	nullDeviceMajor := int64(1)
	nullDeviceMinor := int64(3)

	mode := uint32(0666)
	nullDeviceFileMode := (*os.FileMode)(&mode)
	if runtime.GOOS == "darwin" {
		nullDeviceMajor = 3
		nullDeviceMinor = 2
	}

	// An existing host directory and a symlink to a device node, for the
	// bind mounts injected into a container with a user namespace.
	hostDir := t.TempDir()
	nullLink := filepath.Join(hostDir, "null")
	require.NoError(t, os.Symlink("/dev/null", nullLink))

	type testCase struct {
		name   string
		spec   *oci.Spec
		edits  *cdi.ContainerEdits
		result *oci.Spec
	}
	for _, tc := range []*testCase{
		{
			name:   "empty spec, empty edits",
			spec:   &oci.Spec{},
			edits:  nil,
			result: &oci.Spec{},
		},
		{
			name: "empty spec, env var",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				Env: []string{"BAR=BARVALUE1"},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					Env: []string{
						"BAR=BARVALUE1",
					},
				},
			},
		},
		{
			name: "empty spec, duplicate env vars use last value",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				Env: []string{
					"FOO=old",
					"FOO=new",
				},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					Env: []string{
						"FOO=new",
					},
				},
			},
		},
		{
			name: "non-empty spec, env var with existing key is replaced",
			spec: &oci.Spec{
				Process: &oci.Process{
					Env: []string{
						"FOO=old",
						"BAR=old",
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Env: []string{
					"FOO=new",
				},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					Env: []string{
						"FOO=new",
						"BAR=old",
					},
				},
			},
		},
		{
			name: "empty spec, device",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path: "/dev/null",
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					Devices: []oci.LinuxDevice{
						{
							Path:     "/dev/null",
							Type:     "c",
							Major:    nullDeviceMajor,
							Minor:    nullDeviceMinor,
							FileMode: nullDeviceFileMode,
						},
					},
					Resources: &oci.LinuxResources{
						Devices: []oci.LinuxDeviceCgroup{
							{
								Allow:  true,
								Type:   "c",
								Major:  &nullDeviceMajor,
								Minor:  &nullDeviceMinor,
								Access: "rwm",
							},
						},
					},
				},
			},
		},
		{
			name: "empty spec, device cgroup rules",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				DeviceCgroupRules: []*cdi.DeviceCgroupRule{
					{
						Type:        "c",
						Major:       226,
						Minor:       cdi.DeviceCgroupMinorAny,
						Permissions: "rw",
					},
					{
						// An omitted permission defaults to "rwm".
						Type:  "b",
						Major: 8,
						Minor: cdi.DeviceCgroupMinorAny,
					},
					{
						Type:  "c",
						Major: 1,
						Minor: 3,
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					Resources: &oci.LinuxResources{
						Devices: []oci.LinuxDeviceCgroup{
							{
								Allow:  true,
								Type:   "c",
								Major:  int64ptr(226),
								Access: "rw",
							},
							{
								Allow:  true,
								Type:   "b",
								Major:  int64ptr(8),
								Access: "rwm",
							},
							{
								Allow:  true,
								Type:   "c",
								Major:  int64ptr(1),
								Minor:  int64ptr(3),
								Access: "rwm",
							},
						},
					},
				},
			},
		},
		{
			name: "empty spec, device with explicitly empty permissions",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path:        "/dev/nil",
						Type:        "c",
						Major:       nullDeviceMajor,
						Minor:       nullDeviceMinor,
						Permissions: NoPermissions,
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					Devices: []oci.LinuxDevice{
						{
							Path:  "/dev/nil",
							Type:  "c",
							Major: nullDeviceMajor,
							Minor: nullDeviceMinor,
						},
					},
					Resources: &oci.LinuxResources{
						Devices: []oci.LinuxDeviceCgroup{
							{
								Allow:  true,
								Type:   "c",
								Major:  &nullDeviceMajor,
								Minor:  &nullDeviceMinor,
								Access: "",
							},
						},
					},
				},
			},
		},
		{
			name: "empty spec, device with omitted permissions",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path:        "/dev/nil",
						Type:        "c",
						Major:       nullDeviceMajor,
						Minor:       nullDeviceMinor,
						Permissions: "",
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					Devices: []oci.LinuxDevice{
						{
							Path:  "/dev/nil",
							Type:  "c",
							Major: nullDeviceMajor,
							Minor: nullDeviceMinor,
						},
					},
					Resources: &oci.LinuxResources{
						Devices: []oci.LinuxDeviceCgroup{
							{
								Allow:  true,
								Type:   "c",
								Major:  &nullDeviceMajor,
								Minor:  &nullDeviceMinor,
								Access: "rwm",
							},
						},
					},
				},
			},
		},
		{
			name: "empty spec, device, env var",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				Env: []string{
					"FOO=BAR",
				},
				DeviceNodes: []*cdi.DeviceNode{
					{
						Path: "/dev/null",
						Type: "c",
					},
				},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					Env: []string{
						"FOO=BAR",
					},
				},
				Linux: &oci.Linux{
					Devices: []oci.LinuxDevice{
						{
							Path:     "/dev/null",
							Type:     "c",
							Major:    nullDeviceMajor,
							Minor:    nullDeviceMinor,
							FileMode: nullDeviceFileMode,
						},
					},
					Resources: &oci.LinuxResources{
						Devices: []oci.LinuxDeviceCgroup{
							{
								Allow:  true,
								Type:   "c",
								Major:  &nullDeviceMajor,
								Minor:  &nullDeviceMinor,
								Access: "rwm",
							},
						},
					},
				},
			},
		},
		{
			name: "empty spec, mount",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/dev/host-vendorctl",
						ContainerPath: "/dev/cntr-vendorctl",
					},
				},
			},
			result: &oci.Spec{
				Mounts: []oci.Mount{
					{
						Source:      "/dev/host-vendorctl",
						Destination: "/dev/cntr-vendorctl",
					},
				},
			},
		},
		{
			name: "empty spec, hooks",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				Hooks: []*cdi.Hook{
					{
						HookName: "prestart",
						Path:     "/usr/local/bin/prestart-vendor-hook",
						Args:     []string{"--verbose"},
						Env:      []string{"VENDOR_ENV1=value1"},
					},
					{
						HookName: "createRuntime",
						Path:     "/usr/local/bin/cr-vendor-hook",
						Args:     []string{"--debug"},
						Env:      []string{"VENDOR_ENV2=value2"},
					},
					{
						HookName: "createContainer",
						Path:     "/usr/local/bin/cc-vendor-hook",
						Args:     []string{"--create"},
						Env:      []string{"VENDOR_ENV3=value3"},
					},
					{
						HookName: "startContainer",
						Path:     "/usr/local/bin/sc-vendor-hook",
						Args:     []string{"--start"},
						Env:      []string{"VENDOR_ENV4=value4"},
					},
					{
						HookName: "poststart",
						Path:     "/usr/local/bin/poststart-vendor-hook",
						Env:      []string{"VENDOR_ENV5=value5"},
					},
					{
						HookName: "poststop",
						Path:     "/usr/local/bin/poststop-vendor-hook",
					},
				},
			},
			result: &oci.Spec{
				Hooks: &oci.Hooks{
					Prestart: []oci.Hook{ //nolint:staticcheck // ignore SA1019 - Prestart is deprecated, but must be tested.
						{
							Path: "/usr/local/bin/prestart-vendor-hook",
							Args: []string{"--verbose"},
							Env:  []string{"VENDOR_ENV1=value1"},
						},
					},
					CreateRuntime: []oci.Hook{
						{
							Path: "/usr/local/bin/cr-vendor-hook",
							Args: []string{"--debug"},
							Env:  []string{"VENDOR_ENV2=value2"},
						},
					},
					CreateContainer: []oci.Hook{
						{
							Path: "/usr/local/bin/cc-vendor-hook",
							Args: []string{"--create"},
							Env:  []string{"VENDOR_ENV3=value3"},
						},
					},
					StartContainer: []oci.Hook{
						{
							Path: "/usr/local/bin/sc-vendor-hook",
							Args: []string{"--start"},
							Env:  []string{"VENDOR_ENV4=value4"},
						},
					},
					Poststart: []oci.Hook{
						{
							Path: "/usr/local/bin/poststart-vendor-hook",
							Env:  []string{"VENDOR_ENV5=value5"},
						},
					},
					Poststop: []oci.Hook{
						{
							Path: "/usr/local/bin/poststop-vendor-hook",
						},
					},
				},
			},
		},
		{
			name: "empty spec, rdt",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID:           "clos-1",
					L3CacheSchema:    "L3:0=ff;1=ff",
					MemBwSchema:      "MB:0=50;1=50",
					Schemata:         []string{"L2:0=ffff"},
					EnableMonitoring: true,
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					IntelRdt: &oci.LinuxIntelRdt{
						ClosID:           "clos-1",
						L3CacheSchema:    "L3:0=ff;1=ff",
						MemBwSchema:      "MB:0=50;1=50",
						Schemata:         []string{"L2:0=ffff"},
						EnableMonitoring: true,
					},
				},
			},
		},
		{
			name: "non-empty spec, overriding rdt",
			spec: &oci.Spec{
				Linux: &oci.Linux{
					IntelRdt: &oci.LinuxIntelRdt{
						ClosID:           "clos-1",
						L3CacheSchema:    "L3:0=ff",
						MemBwSchema:      "MB:0=100",
						Schemata:         []string{"L2:0=ffff"},
						EnableMonitoring: true,
					},
				},
			},
			edits: &cdi.ContainerEdits{
				IntelRdt: &cdi.IntelRdt{
					ClosID:           "clos-2",
					L3CacheSchema:    "L3:0=f",
					EnableMonitoring: false,
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					IntelRdt: &oci.LinuxIntelRdt{
						ClosID:           "clos-2",
						L3CacheSchema:    "L3:0=f",
						EnableMonitoring: false,
					},
				},
			},
		},
		{
			name: "empty spec, Linux net devices",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				NetDevices: []*cdi.LinuxNetDevice{
					{
						HostInterfaceName: "eno1",
						Name:              "netdev0",
					},
					{
						HostInterfaceName: "eno2",
						Name:              "netdev1",
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					NetDevices: map[string]oci.LinuxNetDevice{
						"eno1": {
							Name: "netdev0",
						},
						"eno2": {
							Name: "netdev1",
						},
					},
				},
			},
		},
		{
			name: "non-empty spec, overriding Linux net devices",
			spec: &oci.Spec{
				Linux: &oci.Linux{
					NetDevices: map[string]oci.LinuxNetDevice{
						"eno1": {
							Name: "netdev1",
						},
					},
				},
			},
			edits: &cdi.ContainerEdits{
				NetDevices: []*cdi.LinuxNetDevice{
					{
						HostInterfaceName: "eno1",
						Name:              "netdev2",
					},
					{
						HostInterfaceName: "eno2",
						Name:              "netdev1",
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					NetDevices: map[string]oci.LinuxNetDevice{
						"eno1": {
							Name: "netdev2",
						},
						"eno2": {
							Name: "netdev1",
						},
					},
				},
			},
		},
		{
			name: "additional GIDs are applied",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				AdditionalGIDs: []uint32{4, 5, 6},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					User: oci.User{
						AdditionalGids: []uint32{4, 5, 6},
					},
				},
			},
		},
		{
			name: "existing additional GIDs are not duplicated",
			spec: &oci.Spec{
				Process: &oci.Process{
					User: oci.User{
						AdditionalGids: []uint32{4},
					},
				},
			},
			edits: &cdi.ContainerEdits{
				AdditionalGIDs: []uint32{4, 5},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					User: oci.User{
						AdditionalGids: []uint32{4, 5},
					},
				},
			},
		},
		{
			name: "duplicate GIDs are ignored",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				AdditionalGIDs: []uint32{4, 5, 6, 5, 6, 4},
			},
			result: &oci.Spec{
				Process: &oci.Process{
					User: oci.User{
						AdditionalGids: []uint32{4, 5, 6},
					},
				},
			},
		},
		{
			name: "additional GID 0 is skipped",
			spec: &oci.Spec{},
			edits: &cdi.ContainerEdits{
				AdditionalGIDs: []uint32{0},
			},
			result: &oci.Spec{},
		},
		{
			name: "apply mount edits do not change the order of original mounts",
			spec: &oci.Spec{
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/b",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/a",
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/some/host/path3",
						ContainerPath: "/dest/edit",
					},
				},
			},
			result: &oci.Spec{
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path3",
						Destination: "/dest/edit",
					},
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/b",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/a",
					},
				},
			},
		},
		{
			name: "mount added by edit comes after existing ones of same number of path parts",
			spec: &oci.Spec{
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/c",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/b",
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/some/host/path3",
						ContainerPath: "/dest/path/a",
					},
				},
			},
			result: &oci.Spec{
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/c",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/b",
					},
					{
						Source:      "/some/host/path3",
						Destination: "/dest/path/a",
					},
				},
			},
		},
		{
			name: "mount added to container with Linux user namespace and uid/gid mappings",
			spec: &oci.Spec{
				Linux: &oci.Linux{
					UIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      1000,
							Size:        999,
						},
					},
					GIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      2000,
							Size:        777,
						},
					},
					Namespaces: []oci.LinuxNamespace{
						{
							Type: oci.UserNamespace,
							Path: "/foo/bar",
						},
					},
				},
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/c",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/b",
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/some/host/path3",
						ContainerPath: "/dest/path/a",
						Type:          "bind",
					},
					{
						HostPath:      "/some/host/path4",
						ContainerPath: "/dest/path/d",
						Type:          "bind",
						Options:       []string{"rbind"},
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					UIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      1000,
							Size:        999,
						},
					},
					GIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      2000,
							Size:        777,
						},
					},
					Namespaces: []oci.LinuxNamespace{
						{
							Type: oci.UserNamespace,
							Path: "/foo/bar",
						},
					},
				},
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/c",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/b",
					},
					{
						Source:      "/some/host/path3",
						Destination: "/dest/path/a",
						Type:        "bind",
						Options:     []string{"idmap"},
					},
					{
						Source:      "/some/host/path4",
						Destination: "/dest/path/d",
						Type:        "bind",
						Options:     []string{"rbind", "ridmap"},
					},
				},
			},
		},
		{
			name: "device node mount added to container with Linux user namespace and uid/gid mappings",
			spec: &oci.Spec{
				Linux: &oci.Linux{
					UIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      1000,
							Size:        999,
						},
					},
					GIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      2000,
							Size:        777,
						},
					},
					Namespaces: []oci.LinuxNamespace{
						{
							Type: oci.UserNamespace,
							Path: "/foo/bar",
						},
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/dev/null",
						ContainerPath: "/dest/path/a",
						Options:       []string{"ro", "bind"},
					},
					{
						HostPath:      "/some/host/path1",
						ContainerPath: "/dest/path/b",
						Options:       []string{"ro", "bind"},
					},
					{
						HostPath:      hostDir,
						ContainerPath: "/dest/path/c",
						Options:       []string{"ro", "rbind"},
					},
					{
						HostPath:      nullLink,
						ContainerPath: "/dest/path/d",
						Options:       []string{"ro", "bind"},
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					UIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      1000,
							Size:        999,
						},
					},
					GIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      2000,
							Size:        777,
						},
					},
					Namespaces: []oci.LinuxNamespace{
						{
							Type: oci.UserNamespace,
							Path: "/foo/bar",
						},
					},
				},
				Mounts: []oci.Mount{
					{
						Source:      "/dev/null",
						Destination: "/dest/path/a",
						Options:     []string{"ro", "bind"},
					},
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/b",
						Options:     []string{"ro", "bind", "idmap"},
					},
					{
						Source:      hostDir,
						Destination: "/dest/path/c",
						Options:     []string{"ro", "rbind", "ridmap"},
					},
					{
						Source:      nullLink,
						Destination: "/dest/path/d",
						Options:     []string{"ro", "bind"},
					},
				},
			},
		},
		{
			name: "mount added to container with Linux user namespace and only uid mappings",
			spec: &oci.Spec{
				Linux: &oci.Linux{
					UIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      1000,
							Size:        999,
						},
					},
					Namespaces: []oci.LinuxNamespace{
						{Type: oci.UserNamespace},
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/some/host/path1",
						ContainerPath: "/dest/path/a",
						Type:          "bind",
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					UIDMappings: []oci.LinuxIDMapping{
						{
							ContainerID: 0,
							HostID:      1000,
							Size:        999,
						},
					},
					Namespaces: []oci.LinuxNamespace{
						{Type: oci.UserNamespace},
					},
				},
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/a",
						Type:        "bind",
					},
				},
			},
		},
		{
			name: "mount added to container with Linux user namespace without uid/gid mappings",
			spec: &oci.Spec{
				Linux: &oci.Linux{
					Namespaces: []oci.LinuxNamespace{
						{Type: oci.UserNamespace},
					},
				},
			},
			edits: &cdi.ContainerEdits{
				Mounts: []*cdi.Mount{
					{
						HostPath:      "/some/host/path1",
						ContainerPath: "/dest/path/a",
						Type:          "bind",
					},
					{
						HostPath:      "/some/host/path2",
						ContainerPath: "/dest/path/b",
						Type:          "bind",
						Options:       []string{"rbind"},
					},
				},
			},
			result: &oci.Spec{
				Linux: &oci.Linux{
					Namespaces: []oci.LinuxNamespace{
						{Type: oci.UserNamespace},
					},
				},
				Mounts: []oci.Mount{
					{
						Source:      "/some/host/path1",
						Destination: "/dest/path/a",
						Type:        "bind",
					},
					{
						Source:      "/some/host/path2",
						Destination: "/dest/path/b",
						Type:        "bind",
						Options:     []string{"rbind"},
					},
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edits := ContainerEdits{tc.edits}
			err := edits.Validate()
			require.NoError(t, err)
			err = edits.Apply(tc.spec)
			require.NoError(t, err)
			require.Equal(t, tc.result, tc.spec)
		})
	}
}

func TestAppend(t *testing.T) {
	type testCase struct {
		name   string
		dst    *ContainerEdits
		src    []*ContainerEdits
		result *ContainerEdits
	}
	for _, tc := range []*testCase{
		{
			name: "merge nil into nil",
			dst:  nil,
			src: []*ContainerEdits{
				nil,
			},
			result: nil,
		},
		{
			name: "merge non-nil into nil",
			dst:  nil,
			src: []*ContainerEdits{
				{
					ContainerEdits: &cdi.ContainerEdits{
						Env: []string{
							"var1=val1",
						},
					},
				},
			},
			result: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					Env: []string{
						"var1=val1",
					},
				},
			},
		},
		{
			name: "merge nil into non-nil",
			dst: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					Env: []string{
						"var1=val1",
					},
				},
			},
			src: []*ContainerEdits{
				nil,
			},
			result: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					Env: []string{
						"var1=val1",
					},
				},
			},
		},
		{
			name: "merge multiple into non-nil",
			dst: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					Env: []string{
						"var0=val0",
					},
				},
			},
			src: []*ContainerEdits{
				{
					ContainerEdits: &cdi.ContainerEdits{
						Env: []string{
							"var1=val1",
						},
						DeviceNodes: []*cdi.DeviceNode{
							{
								Path: "/dev/dev1",
							},
						},
						IntelRdt: &cdi.IntelRdt{
							ClosID:        "clos-1",
							L3CacheSchema: "L3:0=ff",
							Schemata:      []string{"L2: 0xFFFF"},
						},
					},
				},
				{
					ContainerEdits: &cdi.ContainerEdits{
						Env: []string{
							"var2=val2",
							"var3=val3",
						},
						DeviceNodes: []*cdi.DeviceNode{
							{
								Path: "/dev/dev2",
							},
							{
								Path: "/dev/dev3",
							},
						},
					},
				},
				{
					ContainerEdits: &cdi.ContainerEdits{
						Env: []string{
							"var4=val4",
						},
						DeviceNodes: []*cdi.DeviceNode{
							{
								Path: "/dev/dev4",
							},
						},
						IntelRdt: &cdi.IntelRdt{
							ClosID: "clos-2",
						},
					},
				},
			},
			result: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					Env: []string{
						"var0=val0",
						"var1=val1",
						"var2=val2",
						"var3=val3",
						"var4=val4",
					},
					DeviceNodes: []*cdi.DeviceNode{
						{
							Path: "/dev/dev1",
						},
						{
							Path: "/dev/dev2",
						},
						{
							Path: "/dev/dev3",
						},
						{
							Path: "/dev/dev4",
						},
					},
					IntelRdt: &cdi.IntelRdt{
						ClosID: "clos-2",
					},
				},
			},
		},
		{
			name: "merge additional GIDs does not deduplicate",
			dst: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					AdditionalGIDs: []uint32{5},
				},
			},
			src: []*ContainerEdits{
				{
					ContainerEdits: &cdi.ContainerEdits{
						AdditionalGIDs: []uint32{0},
					},
				},
				{
					ContainerEdits: &cdi.ContainerEdits{
						AdditionalGIDs: []uint32{5},
					},
				},
				{
					ContainerEdits: &cdi.ContainerEdits{
						AdditionalGIDs: []uint32{6, 7, 6},
					},
				},
			},
			result: &ContainerEdits{
				ContainerEdits: &cdi.ContainerEdits{
					AdditionalGIDs: []uint32{5, 0, 5, 6, 7, 6},
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := tc.dst
			for _, src := range tc.src {
				dst = dst.Append(src)
			}
			require.Equal(t, tc.result, dst, "append container edits")
		})
	}
}

func TestDeepCopyDeviceNode(t *testing.T) {
	var nilDeviceNode *DeviceNode
	require.Nil(t, nilDeviceNode.DeepCopy())
	nilWrappedDeviceNode := &DeviceNode{}
	require.Equal(t, nilWrappedDeviceNode.DeepCopy(), &DeviceNode{})

	mode := os.FileMode(0o660)
	uid, gid := uint32(1000), uint32(1001)
	orig := &DeviceNode{
		&cdi.DeviceNode{
			Path:     "/dev/x",
			FileMode: &mode,
			UID:      &uid,
			GID:      &gid,
		},
	}

	c := orig.DeepCopy()
	require.Equal(t, orig,
		&DeviceNode{
			&cdi.DeviceNode{
				Path:     c.Path,
				FileMode: orig.FileMode,
				UID:      orig.UID,
				GID:      orig.GID,
			},
		},
	)
	require.Equal(t, *orig.FileMode, *c.FileMode)
	require.Equal(t, *orig.UID, *c.UID)
	require.Equal(t, *orig.GID, *c.GID)

	// No pointer is shared: changing the copy leaves the original untouched.
	*c.FileMode, *c.UID, *c.GID = 0o600, 0, 0
	require.Equal(t, os.FileMode(0o660), *orig.FileMode)
	require.Equal(t, uint32(1000), *orig.UID)
	require.Equal(t, uint32(1001), *orig.GID)
}
