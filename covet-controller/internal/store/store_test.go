package store

import (
	"testing"

	appsv1 "covetrol/pkg/apis/apps/v1"
	corev1 "covetrol/pkg/apis/core/v1"
)

func TestListReplicaSetsReturnsSortedPersistedSpecs(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"zeta", "alpha", "middle"} {
		if err := SaveReplicaSet(appsv1.ReplicaSet{
			Metadata: corev1.ObjectMeta{Name: name},
		}); err != nil {
			t.Fatalf("SaveReplicaSet(%q): %v", name, err)
		}
	}
	names, err := ListReplicaSets()
	if err != nil {
		t.Fatalf("ListReplicaSets: %v", err)
	}
	want := []string{"alpha", "middle", "zeta"}
	if len(names) != len(want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names = %v, want %v", names, want)
		}
	}
}
