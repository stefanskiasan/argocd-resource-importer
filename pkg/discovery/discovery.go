package discovery

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/yaml"
)

// DiscoverResources finds unmanaged resources and generates Helm charts
func DiscoverResources(namespace, outputDir string) error {
	// Get Kubernetes client
	client, err := getKubernetesClient()
	if err != nil {
		return fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	// Discover unmanaged resources
	resources, err := findUnmanagedResources(client, namespace)
	if err != nil {
		return fmt.Errorf("failed to find unmanaged resources: %w", err)
	}

	if len(resources) == 0 {
		fmt.Println("No unmanaged resources found")
		return nil
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Process each resource
	for _, resource := range resources {
		if err := processResource(resource, outputDir); err != nil {
			fmt.Printf("Warning: failed to process resource %s: %v\n", resource.Name, err)
			continue
		}
		fmt.Printf("✅ Successfully processed: %s/%s\n", resource.Namespace, resource.Name)
	}

	return nil
}

type UnmanagedResource struct {
	Name      string
	Namespace string
	Kind      string
	APIVersion string
	Manifest  string
}

func getKubernetesClient() (*kubernetes.Clientset, error) {
	// Try in-cluster config first
	config, err := rest.InClusterConfig()
	if err != nil {
		// Fall back to kubeconfig
		kubeconfig := filepath.Join(os.Getenv("HOME"), ".kube", "config")
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, err
		}
	}

	return kubernetes.NewForConfig(config)
}

func findUnmanagedResources(client *kubernetes.Clientset, namespace string) ([]UnmanagedResource, error) {
	var resources []UnmanagedResource
	ctx := context.Background()

	// Check Deployments
	deployments, err := client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	for _, deploy := range deployments.Items {
		// Check if managed by ArgoCD
		if !isManagedByArgoCD(deploy.Annotations, deploy.Labels) {
			yamlData, _ := yaml.Marshal(deploy)
			resources = append(resources, UnmanagedResource{
				Name:      deploy.Name,
				Namespace: deploy.Namespace,
				Kind:      "Deployment",
				APIVersion: "apps/v1",
				Manifest:  string(yamlData),
			})
		}
	}

	// Check StatefulSets
	statefulsets, err := client.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	for _, sts := range statefulsets.Items {
		if !isManagedByArgoCD(sts.Annotations, sts.Labels) {
			yamlData, _ := yaml.Marshal(sts)
			resources = append(resources, UnmanagedResource{
				Name:      sts.Name,
				Namespace: sts.Namespace,
				Kind:      "StatefulSet",
				APIVersion: "apps/v1",
				Manifest:  string(yamlData),
			})
		}
	}

	// Check Services
	services, err := client.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	for _, svc := range services.Items {
		// Skip kubernetes default service
		if svc.Name == "kubernetes" && svc.Namespace == "default" {
			continue
		}
		if !isManagedByArgoCD(svc.Annotations, svc.Labels) {
			yamlData, _ := yaml.Marshal(svc)
			resources = append(resources, UnmanagedResource{
				Name:      svc.Name,
				Namespace: svc.Namespace,
				Kind:      "Service",
				APIVersion: "v1",
				Manifest:  string(yamlData),
			})
		}
	}

	return resources, nil
}

func isManagedByArgoCD(annotations, labels map[string]string) bool {
	// Check for ArgoCD annotations
	if annotations != nil {
		if _, ok := annotations["argocd.argoproj.io/tracking-id"]; ok {
			return true
		}
		if _, ok := annotations["argocd.argoproj.io/instance"]; ok {
			return true
		}
	}

	// Check for ArgoCD labels
	if labels != nil {
		if _, ok := labels["argocd.argoproj.io/instance"]; ok {
			return true
		}
	}

	return false
}

func processResource(resource UnmanagedResource, outputDir string) error {
	// Create temporary file for the resource manifest
	tmpFile, err := os.CreateTemp("", fmt.Sprintf("%s-*.yaml", resource.Name))
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(resource.Manifest); err != nil {
		return err
	}
	tmpFile.Close()

	// Generate Helm chart using helmify
	chartName := fmt.Sprintf("%s-%s", resource.Namespace, resource.Name)
	chartDir := filepath.Join(outputDir, chartName)

	cmd := exec.Command("helmify", chartName)
	cmd.Stdin, err = os.Open(tmpFile.Name())
	if err != nil {
		return err
	}
	cmd.Dir = outputDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("helmify failed: %w\nOutput: %s", err, string(output))
	}

	// Generate ArgoCD Application manifest
	if err := generateArgoCDApplication(resource, chartDir); err != nil {
		return err
	}

	return nil
}

func generateArgoCDApplication(resource UnmanagedResource, chartPath string) error {
	appManifest := fmt.Sprintf(`apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: %s-%s
  namespace: argocd
spec:
  project: default
  source:
    repoURL: https://github.com/stefanskiasan/argocd-resource-importer
    targetRevision: HEAD
    path: %s
  destination:
    server: https://kubernetes.default.svc
    namespace: %s
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
`, resource.Namespace, resource.Name, chartPath, resource.Namespace)

	appFile := filepath.Join(chartPath, "argocd-application.yaml")
	return os.WriteFile(appFile, []byte(appManifest), 0644)
}
