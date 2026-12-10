package ingress

import (
	"slices"
	"strings"

	hyperv1 "github.com/openshift/hypershift/api/hypershift/v1beta1"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

const (
	// ManagedServiceAnnotationsAnnotation lists, comma separated, the
	// annotation keys that HyperShift copied from
	// ingressOperator.loadBalancerService.serviceAnnotations. It lets the
	// reconciler remove keys dropped from the spec while leaving annotations
	// written by other controllers alone.
	ManagedServiceAnnotationsAnnotation = "hypershift.openshift.io/managed-service-annotations"

	// defaultRouterDeploymentLabel selects the router pods of the default
	// ingress controller.
	defaultRouterDeploymentLabel = "ingresscontroller.operator.openshift.io/deployment-ingresscontroller"
)

// ReconcileDefaultIngressLoadBalancerService reconciles the Service of type
// LoadBalancer that publishes the default ingress controller through a load
// balancer controller selected with loadBalancerClass.
func ReconcileDefaultIngressLoadBalancerService(svc *corev1.Service, spec *hyperv1.IngressLoadBalancerService) error {
	isCreate := svc.ResourceVersion == ""

	svc.Spec.Type = corev1.ServiceTypeLoadBalancer
	svc.Spec.Selector = map[string]string{defaultRouterDeploymentLabel: "default"}
	svc.Spec.Ports = []corev1.ServicePort{
		{
			Name:       "http",
			Port:       80,
			Protocol:   corev1.ProtocolTCP,
			TargetPort: intstr.FromString("http"),
		},
		{
			Name:       "https",
			Port:       443,
			Protocol:   corev1.ProtocolTCP,
			TargetPort: intstr.FromString("https"),
		},
	}
	// loadBalancerClass is immutable on Services, so it is only set on create.
	if isCreate && spec.LoadBalancerClass != "" {
		svc.Spec.LoadBalancerClass = ptr.To(spec.LoadBalancerClass)
	}

	if svc.Annotations == nil {
		svc.Annotations = map[string]string{}
	}
	// Remove the keys HyperShift set before and that are no longer requested.
	for _, k := range strings.Split(svc.Annotations[ManagedServiceAnnotationsAnnotation], ",") {
		if _, keep := spec.ServiceAnnotations[k]; k != "" && !keep {
			delete(svc.Annotations, k)
		}
	}
	managed := make([]string, 0, len(spec.ServiceAnnotations))
	for k, v := range spec.ServiceAnnotations {
		svc.Annotations[k] = v
		managed = append(managed, k)
	}
	if len(managed) == 0 {
		delete(svc.Annotations, ManagedServiceAnnotationsAnnotation)
	} else {
		slices.Sort(managed)
		svc.Annotations[ManagedServiceAnnotationsAnnotation] = strings.Join(managed, ",")
	}
	return nil
}
