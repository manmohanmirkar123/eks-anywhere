package upgradevalidations_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	packagesv1 "github.com/aws/eks-anywhere-packages/api/v1alpha1"
	"github.com/golang/mock/gomock"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	anywherev1 "github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	"github.com/aws/eks-anywhere/pkg/types"
	"github.com/aws/eks-anywhere/pkg/validations/mocks"
	"github.com/aws/eks-anywhere/pkg/validations/upgradevalidations"
)

func TestValidatePackageBundleKubeVersion(t *testing.T) {
	tests := []struct {
		name           string
		clusterVersion anywherev1.KubernetesVersion
		activeBundle   string
		getPBCErr      error
		wantErr        string
	}{
		{
			name:           "matching versions",
			clusterVersion: anywherev1.Kube128,
			activeBundle:   "v1-28-1001",
			wantErr:        "",
		},
		{
			name:           "mismatched versions blocks upgrade",
			clusterVersion: anywherev1.Kube129,
			activeBundle:   "v1-28-1001",
			wantErr:        "the active package bundle \"v1-28-1001\" targets Kubernetes version 1.28 but the cluster is being upgraded to 1.29",
		},
		{
			name:           "no active bundle is skipped",
			clusterVersion: anywherev1.Kube129,
			activeBundle:   "",
			wantErr:        "",
		},
		{
			name:           "package bundle controller not found is skipped",
			clusterVersion: anywherev1.Kube129,
			getPBCErr:      fmt.Errorf("unexpected end of JSON input"),
			wantErr:        "",
		},
		{
			name:           "invalid bundle name",
			clusterVersion: anywherev1.Kube128,
			activeBundle:   "not-a-valid-bundle",
			wantErr:        "invalid package bundle name",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(tt *testing.T) {
			mockCtrl := gomock.NewController(tt)
			k := mocks.NewMockKubectlClient(mockCtrl)
			ctx := context.Background()

			newCluster := baseCluster()
			newCluster.Spec.KubernetesVersion = tc.clusterVersion

			mgmt := &types.Cluster{KubeconfigFile: "test.kubeconfig"}

			pbc := packagesv1.PackageBundleController{
				ObjectMeta: metav1.ObjectMeta{Name: newCluster.Name},
				Spec:       packagesv1.PackageBundleControllerSpec{ActiveBundle: tc.activeBundle},
			}
			k.EXPECT().
				GetPackageBundleController(ctx, mgmt.KubeconfigFile, newCluster.Name).
				Return(pbc, tc.getPBCErr)

			err := upgradevalidations.ValidatePackageBundleKubeVersion(ctx, newCluster, mgmt, k)

			if tc.wantErr == "" {
				if err != nil {
					tt.Errorf("expected no error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				tt.Errorf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}
