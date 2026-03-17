package main

import (
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/ec2"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {

		vpc, err := ec2.NewVpc(ctx, "My_Pro_1", &ec2.VpcArgs{
			CidrBlock:          pulumi.String("10.0.0.0/16"),
			EnableDnsHostnames: pulumi.Bool(true),
			EnableDnsSupport:   pulumi.Bool(true),
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		igw, err := ec2.NewInternetGateway(ctx, "My_Pro_1", &ec2.InternetGatewayArgs{
			VpcId: vpc.ID(),
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		subnet, err := ec2.NewSubnet(ctx, "My_Pro_1", &ec2.SubnetArgs{
			VpcId:               vpc.ID(),
			CidrBlock:           pulumi.String("10.0.1.0/24"),
			AvailabilityZone:    pulumi.String("us-east-1a"),
			MapPublicIpOnLaunch: pulumi.Bool(true), // enables auto-assign public IPv4
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		routeTable, err := ec2.NewRouteTable(ctx, "My_Pro_1", &ec2.RouteTableArgs{
			VpcId: vpc.ID(),
			Routes: ec2.RouteTableRouteArray{
				&ec2.RouteTableRouteArgs{
					CidrBlock: pulumi.String("0.0.0.0/0"),
					GatewayId: igw.ID(),
				},
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		_, err = ec2.NewRouteTableAssociation(ctx, "My_Pro_1", &ec2.RouteTableAssociationArgs{
			SubnetId:     subnet.ID(),
			RouteTableId: routeTable.ID(),
		})
		if err != nil {
			return err
		}

		sg, err := ec2.NewSecurityGroup(ctx, "My_Pro_1", &ec2.SecurityGroupArgs{
			Name:        pulumi.String("My_Pro_1"),
			Description: pulumi.String("My_Pro_1 Security Group"),
			VpcId:       vpc.ID(),
			Ingress: ec2.SecurityGroupIngressArray{
				&ec2.SecurityGroupIngressArgs{
					Description: pulumi.String("SSH"),
					Protocol:    pulumi.String("tcp"),
					FromPort:    pulumi.Int(22),
					ToPort:      pulumi.Int(22),
					CidrBlocks:  pulumi.StringArray{pulumi.String("0.0.0.0/0")},
				},
				&ec2.SecurityGroupIngressArgs{
					Description: pulumi.String("HTTP"),
					Protocol:    pulumi.String("tcp"),
					FromPort:    pulumi.Int(80),
					ToPort:      pulumi.Int(80),
					CidrBlocks:  pulumi.StringArray{pulumi.String("0.0.0.0/0")},
				},
				&ec2.SecurityGroupIngressArgs{
					Description: pulumi.String("HTTPS"),
					Protocol:    pulumi.String("tcp"),
					FromPort:    pulumi.Int(443),
					ToPort:      pulumi.Int(443),
					CidrBlocks:  pulumi.StringArray{pulumi.String("0.0.0.0/0")},
				},
			},
			Egress: ec2.SecurityGroupEgressArray{
				&ec2.SecurityGroupEgressArgs{
					Protocol:   pulumi.String("-1"),
					FromPort:   pulumi.Int(0),
					ToPort:     pulumi.Int(0),
					CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
				},
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		instance, err := ec2.NewInstance(ctx, "My_Pro_1", &ec2.InstanceArgs{
			Ami:                      pulumi.String("ami-0c02fb55956c7d316"),
			InstanceType:             pulumi.String("t2.micro"),
			SubnetId:                 subnet.ID(),
			VpcSecurityGroupIds:      pulumi.StringArray{sg.ID()},
			AssociatePublicIpAddress: pulumi.Bool(true),
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		bucket, err := s3.NewBucketV2(ctx, "My_Pro_1", &s3.BucketV2Args{
			Bucket: pulumi.String("my-pro-1-bucket"),
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		return nil
	})
}