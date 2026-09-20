package proxy

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	corev1 "covetrol/pkg/apis/core/v1"
	networkingv1 "covetrol/pkg/apis/networking/v1"
)

type fakeAgent struct {
	pods []corev1.Pod
}

func (a fakeAgent) ApplyPod(corev1.Pod) error { return nil }
func (a fakeAgent) GetPod(string) (corev1.Pod, error) {
	return corev1.Pod{}, errors.New("not implemented")
}
func (a fakeAgent) ListPods() ([]corev1.Pod, error) { return a.pods, nil }
func (a fakeAgent) DeletePod(string) error          { return nil }

func TestResolveEndpointsFiltersSelectorAndReadiness(t *testing.T) {
	p := New(fakeAgent{pods: []corev1.Pod{
		{Metadata: corev1.ObjectMeta{Name: "ready", Labels: map[string]string{"app": "demo"}}, Status: corev1.PodStatus{Phase: "Running", PodIP: "10.0.0.2"}},
		{Metadata: corev1.ObjectMeta{Name: "pending", Labels: map[string]string{"app": "demo"}}, Status: corev1.PodStatus{Phase: "Pending", PodIP: "10.0.0.3"}},
		{Metadata: corev1.ObjectMeta{Name: "other", Labels: map[string]string{"app": "other"}}, Status: corev1.PodStatus{Phase: "Running", PodIP: "10.0.0.4"}},
	}})
	endpoints, err := p.ResolveEndpoints(networkingv1.Service{
		Metadata: corev1.ObjectMeta{Name: "demo"},
		Spec:     networkingv1.ServiceSpec{Selector: map[string]string{"app": "demo"}, TargetPort: 8080},
	})
	if err != nil {
		t.Fatalf("ResolveEndpoints: %v", err)
	}
	if len(endpoints) != 1 || endpoints[0] != "10.0.0.2:8080" {
		t.Fatalf("endpoints = %v, want [10.0.0.2:8080]", endpoints)
	}
}

func TestNextEndpointRoundRobinIsSafeConcurrently(t *testing.T) {
	p := New(fakeAgent{})
	endpoints := []string{"one", "two", "three"}
	for i, want := range []string{"one", "two", "three", "one"} {
		if got := p.nextEndpoint(endpoints); got != want {
			t.Fatalf("endpoint %d = %q, want %q", i, got, want)
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = p.nextEndpoint(endpoints)
		}()
	}
	wg.Wait()
}

func TestServeContextStopsWithoutReadyEndpoints(t *testing.T) {
	p := New(fakeAgent{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- p.ServeContext(ctx, networkingv1.Service{
			Metadata: corev1.ObjectMeta{Name: "empty"},
			Spec:     networkingv1.ServiceSpec{Port: 0, TargetPort: 8080},
		})
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ServeContext error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatalf("ServeContext did not stop")
	}
}
