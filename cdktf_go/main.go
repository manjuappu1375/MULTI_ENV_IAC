package main

import (
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
	"github.com/hashicorp/terraform-cdk-go/cdktf"

	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/internetgateway"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/instance"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/provider"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/routetable"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/routetableassociation"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/s3bucket"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/securitygroup"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/subnet"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/vpc"
)

type MyPro1Stack struct {
	cdktf.TerraformStack
}

func NewMyPro1Stack(scope constructs.Construct, id string) *MyPro1Stack {
	stack := &MyPro1Stack{}
	stack.TerraformStack = cdktf.NewTerraformStack(scope, &id)

	provider.NewAwsProvider(stack, jsii.String("aws"), &provider.AwsProviderConfig{
		Region: jsii.String("us-east-1"),
	})

	myVpc := vpc.NewVpc(stack, jsii.String("My_Pro_1_vpc"), &vpc.VpcConfig{
		CidrBlock:          jsii.String("10.0.0.0/16"),
		EnableDnsHostnames: jsii.Bool(true),
		EnableDnsSupport:   jsii.Bool(true),
		Tags: &map[string]*string{
			"Name": jsii.String("My_Pro_1"),
		},
	})

	igw := internetgateway.NewInternetGateway(stack, jsii.String("My_Pro_1_igw"),
		&internetgateway.InternetGatewayConfig{
			VpcId: myVpc.Id(),
			Tags: &map[string]*string{
				"Name": jsii.String("My_Pro_1"),
			},
		})

	mySubnet := subnet.NewSubnet(stack, jsii.String("My_Pro_1_subnet"), &subnet.SubnetConfig{
		VpcId:               myVpc.Id(),
		CidrBlock:           jsii.String("10.0.1.0/24"),
		AvailabilityZone:    jsii.String("us-east-1a"),
		MapPublicIpOnLaunch: jsii.Bool(true), // enables auto-assign public IPv4
		Tags: &map[string]*string{
			"Name": jsii.String("My_Pro_1"),
		},
	})

	rt := routetable.NewRouteTable(stack, jsii.String("My_Pro_1_rt"), &routetable.RouteTableConfig{
		VpcId: myVpc.Id(),
		Route: []routetable.RouteTableRoute{
			{
				CidrBlock: jsii.String("0.0.0.0/0"),
				GatewayId: igw.Id(),
			},
		},
		Tags: &map[string]*string{
			"Name": jsii.String("My_Pro_1"),
		},
	})

	routetableassociation.NewRouteTableAssociation(stack, jsii.String("My_Pro_1_rt_assoc"),
		&routetableassociation.RouteTableAssociationConfig{
			SubnetId:     mySubnet.Id(),
			RouteTableId: rt.Id(),
		})

	sg := securitygroup.NewSecurityGroup(stack, jsii.String("My_Pro_1_sg"),
		&securitygroup.SecurityGroupConfig{
			Name:        jsii.String("My_Pro_1"),
			Description: jsii.String("My_Pro_1 Security Group"),
			VpcId:       myVpc.Id(),
			Ingress: []securitygroup.SecurityGroupIngress{
				{
					Description: jsii.String("SSH"),
					Protocol:    jsii.String("tcp"),
					FromPort:    jsii.Number(22),
					ToPort:      jsii.Number(22),
					CidrBlocks:  jsii.Strings("0.0.0.0/0"),
				},
				{
					Description: jsii.String("HTTP"),
					Protocol:    jsii.String("tcp"),
					FromPort:    jsii.Number(80),
					ToPort:      jsii.Number(80),
					CidrBlocks:  jsii.Strings("0.0.0.0/0"),
				},
				{
					Description: jsii.String("HTTPS"),
					Protocol:    jsii.String("tcp"),
					FromPort:    jsii.Number(443),
					ToPort:      jsii.Number(443),
					CidrBlocks:  jsii.Strings("0.0.0.0/0"),
				},
			},
			Egress: []securitygroup.SecurityGroupEgress{
				{
					Protocol:   jsii.String("-1"),
					FromPort:   jsii.Number(0),
					ToPort:     jsii.Number(0),
					CidrBlocks: jsii.Strings("0.0.0.0/0"),
				},
			},
			Tags: &map[string]*string{
				"Name": jsii.String("My_Pro_1"),
			},
		})

	ec2 := instance.NewInstance(stack, jsii.String("My_Pro_1_ec2"), &instance.InstanceConfig{
		Ami:                      jsii.String("ami-0c02fb55956c7d316"),
		InstanceType:             jsii.String("t2.micro"),
		SubnetId:                 mySubnet.Id(),
		VpcSecurityGroupIds:      jsii.Strings(*sg.Id()),
		AssociatePublicIpAddress: jsii.String("true"),
		Tags: &map[string]*string{
			"Name": jsii.String("My_Pro_1"),
		},
	})

	bucket := s3bucket.NewS3Bucket(stack, jsii.String("My_Pro_1_s3"), &s3bucket.S3BucketConfig{
		Bucket: jsii.String("my-pro-1-bucket"),
		Tags: &map[string]*string{
			"Name": jsii.String("My_Pro_1"),
		},
	})

	return stack
}

func main() {
	app := cdktf.NewApp(nil)
	NewMyPro1Stack(app, "My_Pro_1")
	app.Synth()
}