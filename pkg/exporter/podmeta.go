package exporter

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PodMetadata resolves the metadata a device allocation fact does not carry.
type PodMetadata interface {
	Pod(ctx context.Context, namespace, name string) (*corev1.Pod, error)
}

// PodGetter is the narrow Kubernetes seam required to read Pod metadata.
type PodGetter interface {
	Get(ctx context.Context, name string, options metav1.GetOptions) (*corev1.Pod, error)
}

// PodGetters returns the Pod client of one namespace.
type PodGetters func(namespace string) PodGetter

// PodMetadataReader resolves Pod metadata through the Kubernetes API.
type PodMetadataReader struct {
	pods PodGetters
}

// NewPodMetadataReader creates a Pod metadata resolver.
func NewPodMetadataReader(pods PodGetters) *PodMetadataReader {
	return &PodMetadataReader{pods: pods}
}

// Pod returns the UID and device allocation annotations of the current Pod.
func (reader *PodMetadataReader) Pod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	if reader.pods == nil {
		return nil, fmt.Errorf("no Pod client configured")
	}
	pod, err := reader.pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("get Pod %s/%s: %w", namespace, name, err)
	}
	if pod.UID == "" {
		return nil, fmt.Errorf("Pod %s/%s has no UID", namespace, name)
	}
	return pod, nil
}
