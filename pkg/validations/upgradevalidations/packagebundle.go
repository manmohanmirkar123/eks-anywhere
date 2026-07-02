package upgradevalidations

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	anywherev1 "github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	"github.com/aws/eks-anywhere/pkg/logger"
	"github.com/aws/eks-anywhere/pkg/types"
	"github.com/aws/eks-anywhere/pkg/validations"
)

// ValidatePackageBundleKubeVersion validates that the Kubernetes version of the
// active curated packages bundle matches the Kubernetes version the cluster is
// being upgraded to. Curated packages are sourced from the active bundle of the
// cluster's PackageBundleController, and the bundle name encodes the Kubernetes
// version it targets (e.g. "v1-28-1001"). If the cluster is upgraded to a new
// Kubernetes version without also upgrading the active package bundle, the
// installed packages will not match the new Kubernetes version. This blocks the
// upgrade until the user activates a package bundle for the target version.
//
// The validation is skipped when curated packages are not in use, i.e. when the
// cluster has no PackageBundleController or its active bundle is unset.
func ValidatePackageBundleKubeVersion(ctx context.Context, newCluster *anywherev1.Cluster, managementCluster *types.Cluster, kubectl validations.KubectlClient) error {
	pbc, err := kubectl.GetPackageBundleController(ctx, managementCluster.KubeconfigFile, newCluster.Name)
	if err != nil {
		// Curated packages may not be installed for this cluster. Skip the
		// validation rather than block the upgrade.
		logger.V(3).Info("Skipping package bundle Kubernetes version validation", "cluster", newCluster.Name, "reason", err.Error())
		return nil
	}

	if pbc.Spec.ActiveBundle == "" {
		logger.V(3).Info("Skipping package bundle Kubernetes version validation: no active package bundle", "cluster", newCluster.Name)
		return nil
	}

	bundleKubeVersion, err := packageBundleKubeVersion(pbc.Spec.ActiveBundle)
	if err != nil {
		return fmt.Errorf("validating package bundle Kubernetes version: %v", err)
	}

	clusterKubeVersion := string(newCluster.Spec.KubernetesVersion)
	if bundleKubeVersion != clusterKubeVersion {
		return fmt.Errorf(
			"the active package bundle %q targets Kubernetes version %s but the cluster is being upgraded to %s; activate a package bundle for Kubernetes version %s before upgrading",
			pbc.Spec.ActiveBundle, bundleKubeVersion, clusterKubeVersion, clusterKubeVersion,
		)
	}

	return nil
}

// packageBundleKubeVersion extracts the "<major>.<minor>" Kubernetes version
// encoded in a package bundle name of the form "v<major>-<minor>-<build>".
func packageBundleKubeVersion(bundleName string) (string, error) {
	parts := strings.Split(strings.TrimPrefix(bundleName, "v"), "-")
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid package bundle name %q, expected format v<major>-<minor>-<build>", bundleName)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid package bundle name %q, major version is not a number: %v", bundleName, err)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid package bundle name %q, minor version is not a number: %v", bundleName, err)
	}
	return fmt.Sprintf("%d.%d", major, minor), nil
}
