package ingress

import (
	"testing"

	. "github.com/onsi/gomega"

	hyperv1 "github.com/openshift/hypershift/api/hypershift/v1beta1"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

func TestReconcileDefaultIngressLoadBalancerService(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                  string
		resourceVersion       string
		existingClass         *string
		existingAnnotations   map[string]string
		spec                  hyperv1.IngressLoadBalancerService
		wantLoadBalancerClass *string
		wantAnnotations       map[string]string
	}{
		{
			name: "When creating the Service, it should set the class, the annotations and the managed keys",
			spec: hyperv1.IngressLoadBalancerService{
				LoadBalancerClass: "lb.example.com/f5-vip",
				ServiceAnnotations: map[string]string{
					"lb.example.com/vip":       "10.20.0.10",
					"lb.example.com/partition": "hub",
				},
			},
			wantLoadBalancerClass: ptr.To("lb.example.com/f5-vip"),
			wantAnnotations: map[string]string{
				"lb.example.com/vip":                "10.20.0.10",
				"lb.example.com/partition":          "hub",
				ManagedServiceAnnotationsAnnotation: "lb.example.com/partition,lb.example.com/vip",
			},
		},
		{
			name: "When creating the Service with only a class, it should not track annotations",
			spec: hyperv1.IngressLoadBalancerService{
				LoadBalancerClass: "lb.example.com/f5-vip",
			},
			wantLoadBalancerClass: ptr.To("lb.example.com/f5-vip"),
			wantAnnotations:       map[string]string{},
		},
		{
			name:            "When updating the Service, it should keep the existing class",
			resourceVersion: "1",
			existingClass:   ptr.To("lb.example.com/f5-vip"),
			spec: hyperv1.IngressLoadBalancerService{
				LoadBalancerClass: "lb.example.com/f5-vip",
			},
			wantLoadBalancerClass: ptr.To("lb.example.com/f5-vip"),
			wantAnnotations:       map[string]string{},
		},
		{
			name:            "When an annotation is removed from the spec, it should remove it from the Service and keep foreign annotations",
			resourceVersion: "1",
			existingClass:   ptr.To("lb.example.com/f5-vip"),
			existingAnnotations: map[string]string{
				"lb.example.com/vip":                "10.20.0.10",
				"lb.example.com/partition":          "hub",
				"lb.example.com/status":             "allocated",
				ManagedServiceAnnotationsAnnotation: "lb.example.com/partition,lb.example.com/vip",
			},
			spec: hyperv1.IngressLoadBalancerService{
				LoadBalancerClass:  "lb.example.com/f5-vip",
				ServiceAnnotations: map[string]string{"lb.example.com/vip": "10.20.0.11"},
			},
			wantLoadBalancerClass: ptr.To("lb.example.com/f5-vip"),
			wantAnnotations: map[string]string{
				"lb.example.com/vip":                "10.20.0.11",
				"lb.example.com/status":             "allocated",
				ManagedServiceAnnotationsAnnotation: "lb.example.com/vip",
			},
		},
		{
			name:            "When all annotations are removed from the spec, it should drop the managed keys annotation",
			resourceVersion: "1",
			existingClass:   ptr.To("lb.example.com/f5-vip"),
			existingAnnotations: map[string]string{
				"lb.example.com/vip":                "10.20.0.10",
				ManagedServiceAnnotationsAnnotation: "lb.example.com/vip",
			},
			spec: hyperv1.IngressLoadBalancerService{
				LoadBalancerClass: "lb.example.com/f5-vip",
			},
			wantLoadBalancerClass: ptr.To("lb.example.com/f5-vip"),
			wantAnnotations:       map[string]string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := NewWithT(t)
			svc := &corev1.Service{
				ObjectMeta: metav1.ObjectMeta{
					ResourceVersion: tc.resourceVersion,
					Annotations:     tc.existingAnnotations,
				},
				Spec: corev1.ServiceSpec{LoadBalancerClass: tc.existingClass},
			}

			err := ReconcileDefaultIngressLoadBalancerService(svc, &tc.spec)
			g.Expect(err).ToNot(HaveOccurred())

			g.Expect(svc.Spec.Type).To(Equal(corev1.ServiceTypeLoadBalancer))
			g.Expect(svc.Spec.LoadBalancerClass).To(Equal(tc.wantLoadBalancerClass))
			g.Expect(svc.Spec.Selector).To(Equal(map[string]string{
				"ingresscontroller.operator.openshift.io/deployment-ingresscontroller": "default",
			}))
			g.Expect(svc.Spec.Ports).To(ConsistOf(
				corev1.ServicePort{Name: "http", Port: 80, Protocol: corev1.ProtocolTCP, TargetPort: intstr.FromString("http")},
				corev1.ServicePort{Name: "https", Port: 443, Protocol: corev1.ProtocolTCP, TargetPort: intstr.FromString("https")},
			))
			g.Expect(svc.Annotations).To(Equal(tc.wantAnnotations))
		})
	}
}
