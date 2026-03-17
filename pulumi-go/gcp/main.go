package main

import (
	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/compute"
	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/storage"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		cfg := config.New(ctx, "")
		project := cfg.Require("project")
		region := "us-central1"
		zone := "us-central1-a"

		vpc, err := compute.NewNetwork(ctx, "My_Pro_1", &compute.NetworkArgs{
			Name:                  pulumi.String("my-pro-1"),
			AutoCreateSubnetworks: pulumi.Bool(false),
			Project:               pulumi.String(project),
		})
		if err != nil {
			return err
		}

		subnet, err := compute.NewSubnetwork(ctx, "My_Pro_1", &compute.SubnetworkArgs{
			Name:        pulumi.String("my-pro-1"),
			IpCidrRange: pulumi.String("10.0.1.0/24"),
			Region:      pulumi.String(region),
			Network:     vpc.ID(),
			Project:     pulumi.String(project),
		})
		if err != nil {
			return err
		}

		_, err = compute.NewRoute(ctx, "My_Pro_1", &compute.RouteArgs{
			Name:           pulumi.String("my-pro-1"),
			Network:        vpc.ID(),
			DestRange:      pulumi.String("0.0.0.0/0"),
			NextHopGateway: pulumi.String("global/gateways/default-internet-gateway"),
			Priority:       pulumi.Int(1000),
			Project:        pulumi.String(project),
		})
		if err != nil {
			return err
		}

		_, err = compute.NewFirewall(ctx, "My_Pro_1-ssh", &compute.FirewallArgs{
			Name:    pulumi.String("my-pro-1-ssh"),
			Network: vpc.ID(),
			Allows: compute.FirewallAllowArray{
				&compute.FirewallAllowArgs{
					Protocol: pulumi.String("tcp"),
					Ports:    pulumi.StringArray{pulumi.String("22")},
				},
			},
			SourceRanges: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			Description:  pulumi.String("My_Pro_1 - Allow SSH"),
			Project:      pulumi.String(project),
		})
		if err != nil {
			return err
		}

		_, err = compute.NewFirewall(ctx, "My_Pro_1-http-https", &compute.FirewallArgs{
			Name:    pulumi.String("my-pro-1-http-https"),
			Network: vpc.ID(),
			Allows: compute.FirewallAllowArray{
				&compute.FirewallAllowArgs{
					Protocol: pulumi.String("tcp"),
					Ports: pulumi.StringArray{
						pulumi.String("80"),
						pulumi.String("443"),
					},
				},
			},
			SourceRanges: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			Description:  pulumi.String("My_Pro_1 - Allow HTTP and HTTPS"),
			Project:      pulumi.String(project),
		})
		if err != nil {
			return err
		}

		_, err = compute.NewFirewall(ctx, "My_Pro_1-egress", &compute.FirewallArgs{
			Name:      pulumi.String("my-pro-1-egress"),
			Network:   vpc.ID(),
			Direction: pulumi.String("EGRESS"),
			Allows: compute.FirewallAllowArray{
				&compute.FirewallAllowArgs{
					Protocol: pulumi.String("all"),
				},
			},
			DestinationRanges: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			Description:       pulumi.String("My_Pro_1 - Allow all outbound"),
			Project:           pulumi.String(project),
		})
		if err != nil {
			return err
		}

		instance, err := compute.NewInstance(ctx, "My_Pro_1", &compute.InstanceArgs{
			Name:        pulumi.String("my-pro-1"),
			MachineType: pulumi.String("e2-micro"),
			Zone:        pulumi.String(zone),
			Project:     pulumi.String(project),
			BootDisk: &compute.InstanceBootDiskArgs{
				InitializeParams: &compute.InstanceBootDiskInitializeParamsArgs{
					Image: pulumi.String("debian-cloud/debian-11"),
				},
			},
			NetworkInterfaces: compute.InstanceNetworkInterfaceArray{
				&compute.InstanceNetworkInterfaceArgs{
					Network:    vpc.ID(),
					Subnetwork: subnet.ID(),
					AccessConfigs: compute.InstanceNetworkInterfaceAccessConfigArray{
						&compute.InstanceNetworkInterfaceAccessConfigArgs{
							NetworkTier: pulumi.String("PREMIUM"),
						},
					},
				},
			},
			Labels: pulumi.StringMap{
				"name": pulumi.String("my-pro-1"),
			},
		})
		if err != nil {
			return err
		}

		bucket, err := storage.NewBucket(ctx, "My_Pro_1", &storage.BucketArgs{
			Name:         pulumi.String("my-pro-1-bucket"),
			Location:     pulumi.String("US"),
			ForceDestroy: pulumi.Bool(true),
			Project:      pulumi.String(project),
			Labels: pulumi.StringMap{
				"name": pulumi.String("my-pro-1"),
			},
		})
		if err != nil {
			return err
		}

		return nil
	})
}
