package registry

import "toci/internal/clients"

// All returns every resource kind the UI can browse, in display order.
// RecentResource is appended last since it fans out across everything
// before it in this slice (see its own doc).
func All(f *clients.Factory) []Resource {
	resources := []Resource{
		NewCompartmentResource(f),
		NewInstanceResource(f),
		NewVcnResource(f),
		NewSubnetResource(f),
		NewRouteTableResource(f),
		NewSecurityListResource(f),
		NewGatewayResource(f),
		NewInternetGatewayResource(f),
		NewNatGatewayResource(f),
		NewServiceGatewayResource(f),
		NewNsgResource(f),
		NewDrgResource(f),
		NewDrgAttachmentResource(f),
		NewDrgRouteTableResource(f),
		NewDrgRouteDistributionResource(f),
		NewLoadBalancerResource(f),
		NewLbListenerResource(f),
		NewLbBackendSetResource(f),
		NewLbRoutingPolicyResource(f),
		NewLbRuleSetResource(f),
		NewLbPathRouteSetResource(f),
		NewLbCertificateResource(f),
		NewLbHostnameResource(f),
		NewBlockVolumeResource(f),
		NewBootVolumeResource(f),
		NewFileSystemResource(f),
		NewBucketResource(f),
		NewOkeResource(f),
		NewNodePoolResource(f),
		NewDbSystemResource(f),
		NewAutonomousDatabaseResource(f),
		NewMysqlDbSystemResource(f),
		NewCloudVmClusterResource(f),
		NewExadbVmClusterResource(f),
	}
	return append(resources, NewRecentResource(resources))
}
