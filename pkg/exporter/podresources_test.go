package exporter

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	podresourcesv1 "k8s.io/kubelet/pkg/apis/podresources/v1"
)

func TestResolveAscendPhysicalIDs(t *testing.T) {
	for _, tc := range []struct {
		name     string
		reported []string
		real     string
		want     []string
		invalid  bool
	}{
		{"task runner", []string{"Ascend910-10", "Ascend910-15", "Ascend910-4", "Ascend910-11"}, "Ascend910-0,Ascend910-1,Ascend910-4,Ascend910-5", []string{"Ascend910-0", "Ascend910-1", "Ascend910-4", "Ascend910-5"}, false},
		{"other workload", []string{"Ascend910-5", "Ascend910-14"}, "Ascend910-2,Ascend910-3", []string{"Ascend910-2", "Ascend910-3"}, false},
		{"no override", []string{"Ascend910-10"}, "", nil, false},
		{"wrong count", []string{"Ascend910-10"}, "Ascend910-0,Ascend910-1", nil, true},
		{"duplicates", []string{"Ascend910-10", "Ascend910-15"}, "Ascend910-0,Ascend910-0", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pod := &podresourcesv1.PodResources{Containers: []*podresourcesv1.ContainerResources{
				{Name: "app", Devices: []*podresourcesv1.ContainerDevices{{ResourceName: "huawei.com/Ascend910", DeviceIds: tc.reported}}},
			}}
			got, err := resolveAscendPhysicalIDs(pod, tc.real)
			if (err != nil) != tc.invalid || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v (invalid=%v)", got, err, tc.want, tc.invalid)
			}
		})
	}
}

func TestResolveAscendPhysicalIDsRejectsMultipleContainers(t *testing.T) {
	pod := &podresourcesv1.PodResources{}
	for _, name := range []string{"worker", "sidecar"} {
		pod.Containers = append(pod.Containers, &podresourcesv1.ContainerResources{
			Name: name, Devices: []*podresourcesv1.ContainerDevices{{ResourceName: "huawei.com/Ascend910", DeviceIds: []string{"Ascend910-10"}}},
		})
	}
	if got, err := resolveAscendPhysicalIDs(pod, "Ascend910-0,Ascend910-1"); err == nil || got != nil {
		t.Fatalf("ambiguous allocation accepted: %v, %v", got, err)
	}
}

func TestResolveAscendPhysicalIDsSplitPrefill(t *testing.T) {
	devices := []*podresourcesv1.ContainerDevices{
		{ResourceName: "huawei.com/Ascend910"},
		{ResourceName: "huawei.com/Ascend910"},
	}
	want := []string{}
	for i := 0; i < 16; i++ {
		id := fmt.Sprintf("Ascend910-%d", i)
		devices[i%2].DeviceIds = append(devices[i%2].DeviceIds, id)
		if i != 4 && i != 6 {
			want = append(want, id)
		}
	}
	pod := &podresourcesv1.PodResources{Containers: []*podresourcesv1.ContainerResources{
		{Name: "prefill", Devices: devices},
	}}
	got, err := resolveAscendPhysicalIDs(pod, strings.Join(want, ","))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
}
