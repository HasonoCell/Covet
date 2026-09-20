package controller

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"covetrol/covet-controller/internal/store"
	appsv1 "covetrol/pkg/apis/apps/v1"
	corev1 "covetrol/pkg/apis/core/v1"
)

type fakeAgent struct {
	mu       sync.Mutex
	pods     map[string]corev1.Pod
	applyErr error
	applyLog []string
}

func newFakeAgent() *fakeAgent {
	return &fakeAgent{pods: make(map[string]corev1.Pod)}
}

func (a *fakeAgent) ApplyPod(pod corev1.Pod) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.applyLog = append(a.applyLog, pod.Metadata.Name)
	if a.applyErr != nil {
		return a.applyErr
	}
	pod.Status.Phase = "Running"
	a.pods[pod.Metadata.Name] = pod
	return nil
}

func (a *fakeAgent) GetPod(name string) (corev1.Pod, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	pod, ok := a.pods[name]
	if !ok {
		return corev1.Pod{}, errors.New("pod not found")
	}
	return pod, nil
}

func (a *fakeAgent) ListPods() ([]corev1.Pod, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	pods := make([]corev1.Pod, 0, len(a.pods))
	for _, pod := range a.pods {
		pods = append(pods, pod)
	}
	return pods, nil
}

func (a *fakeAgent) DeletePod(name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.pods, name)
	return nil
}

func (a *fakeAgent) podNames() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	names := make([]string, 0, len(a.pods))
	for name := range a.pods {
		names = append(names, name)
	}
	return names
}

func testReplicaSet(name string, replicas int) appsv1.ReplicaSet {
	return appsv1.ReplicaSet{
		APIVersion: "apps/v1",
		Kind:       "ReplicaSet",
		Metadata:   corev1.ObjectMeta{Name: name},
		Spec: appsv1.ReplicaSetSpec{
			Replicas: replicas,
			Selector: map[string]string{"app": name},
			Template: corev1.Pod{
				Metadata: corev1.ObjectMeta{Labels: map[string]string{"tier": "demo"}},
				Spec:     corev1.PodSpec{Containers: []corev1.ContainerSpec{{Name: "app", Image: "busybox"}}},
			},
		},
	}
}

func TestReconcileCreatesAndRemovesPods(t *testing.T) {
	t.Chdir(t.TempDir())
	agent := newFakeAgent()
	ctrl := New(agent)
	if err := ctrl.Apply(testReplicaSet("demo", 2)); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got := len(agent.podNames()); got != 2 {
		t.Fatalf("pod count after apply = %d, want 2", got)
	}

	if err := store.SaveReplicaSet(testReplicaSet("demo", 1)); err != nil {
		t.Fatalf("SaveReplicaSet: %v", err)
	}
	status, err := ctrl.Reconcile("demo")
	if err != nil {
		t.Fatalf("Reconcile scale down: %v", err)
	}
	if status.ReadyReplicas != 1 || len(agent.podNames()) != 1 {
		t.Fatalf("status=%+v pods=%v, want one ready pod", status, agent.podNames())
	}
}

func TestReconcileAllIsolatesFailuresAndRunStopsOnContext(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := store.SaveReplicaSet(testReplicaSet("a", 1)); err != nil {
		t.Fatalf("SaveReplicaSet a: %v", err)
	}
	if err := store.SaveReplicaSet(testReplicaSet("b", 1)); err != nil {
		t.Fatalf("SaveReplicaSet b: %v", err)
	}

	agent := newFakeAgent()
	agent.applyErr = errors.New("agent unavailable")
	ctrl := New(agent)
	err := ctrl.ReconcileAll()
	if err == nil || !strings.Contains(err.Error(), `replica set "a"`) || !strings.Contains(err.Error(), `replica set "b"`) {
		t.Fatalf("ReconcileAll error = %v, want both workloads", err)
	}

	agent.applyErr = nil
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	if err := ctrl.Run(ctx, time.Millisecond); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	if len(agent.podNames()) != 2 {
		t.Fatalf("run pod count = %d, want 2", len(agent.podNames()))
	}
}
