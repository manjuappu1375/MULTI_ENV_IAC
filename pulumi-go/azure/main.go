package main

import (
	"github.com/pulumi/pulumi-azure-native-sdk/compute/v2"
	"github.com/pulumi/pulumi-azure-native-sdk/network/v2"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v2"
	"github.com/pulumi/pulumi-azure-native-sdk/storage/v2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {

		location := "eastus"

		rg, err := resources.NewResourceGroup(ctx, "My_Pro_1", &resources.ResourceGroupArgs{
			ResourceGroupName: pulumi.String("My_Pro_1"),
			Location:          pulumi.String(location),
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		nsg, err := network.NewNetworkSecurityGroup(ctx, "My_Pro_1", &network.NetworkSecurityGroupArgs{
			NetworkSecurityGroupName: pulumi.String("My_Pro_1"),
			ResourceGroupName:        rg.Name,
			Location:                 pulumi.String(location),
			SecurityRules: network.SecurityRuleTypeArray{
				&network.SecurityRuleTypeArgs{
					Name:                     pulumi.String("Allow-SSH"),
					Priority:                 pulumi.Int(100),
					Protocol:                 pulumi.String("Tcp"),
					Access:                   pulumi.String("Allow"),
					Direction:                pulumi.String("Inbound"),
					SourceAddressPrefix:      pulumi.String("*"),
					SourcePortRange:          pulumi.String("*"),
					DestinationAddressPrefix: pulumi.String("*"),
					DestinationPortRange:     pulumi.String("22"),
				},
				&network.SecurityRuleTypeArgs{
					Name:                     pulumi.String("Allow-HTTP"),
					Priority:                 pulumi.Int(110),
					Protocol:                 pulumi.String("Tcp"),
					Access:                   pulumi.String("Allow"),
					Direction:                pulumi.String("Inbound"),
					SourceAddressPrefix:      pulumi.String("*"),
					SourcePortRange:          pulumi.String("*"),
					DestinationAddressPrefix: pulumi.String("*"),
					DestinationPortRange:     pulumi.String("80"),
				},
				&network.SecurityRuleTypeArgs{
					Name:                     pulumi.String("Allow-HTTPS"),
					Priority:                 pulumi.Int(120),
					Protocol:                 pulumi.String("Tcp"),
					Access:                   pulumi.String("Allow"),
					Direction:                pulumi.String("Inbound"),
					SourceAddressPrefix:      pulumi.String("*"),
					SourcePortRange:          pulumi.String("*"),
					DestinationAddressPrefix: pulumi.String("*"),
					DestinationPortRange:     pulumi.String("443"),
				},
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		rt, err := network.NewRouteTable(ctx, "My_Pro_1", &network.RouteTableArgs{
			RouteTableName:    pulumi.String("My_Pro_1"),
			ResourceGroupName: rg.Name,
			Location:          pulumi.String(location),
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		_, err = network.NewRoute(ctx, "My_Pro_1-default", &network.RouteArgs{
			RouteName:         pulumi.String("My_Pro_1-default"),
			RouteTableName:    rt.Name,
			ResourceGroupName: rg.Name,
			AddressPrefix:     pulumi.String("0.0.0.0/0"),
			NextHopType:       pulumi.String("Internet"),
		})
		if err != nil {
			return err
		}

		vnet, err := network.NewVirtualNetwork(ctx, "My_Pro_1", &network.VirtualNetworkArgs{
			VirtualNetworkName: pulumi.String("My_Pro_1"),
			ResourceGroupName:  rg.Name,
			Location:           pulumi.String(location),
			AddressSpace: &network.AddressSpaceArgs{
				AddressPrefixes: pulumi.StringArray{pulumi.String("10.0.0.0/16")},
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		subnet, err := network.NewSubnet(ctx, "My_Pro_1", &network.SubnetArgs{
			SubnetName:         pulumi.String("My_Pro_1"),
			VirtualNetworkName: vnet.Name,
			ResourceGroupName:  rg.Name,
			AddressPrefix:      pulumi.String("10.0.1.0/24"),
			NetworkSecurityGroup: &network.NetworkSecurityGroupTypeArgs{
				Id: nsg.ID(),
			},
			RouteTable: &network.RouteTableTypeArgs{
				Id: rt.ID(),
			},
		})
		if err != nil {
			return err
		}

		pip, err := network.NewPublicIPAddress(ctx, "My_Pro_1", &network.PublicIPAddressArgs{
			PublicIpAddressName:      pulumi.String("My_Pro_1"),
			ResourceGroupName:        rg.Name,
			Location:                 pulumi.String(location),
			PublicIPAllocationMethod: pulumi.String("Static"),
			Sku: &network.PublicIPAddressSkuArgs{
				Name: pulumi.String("Standard"),
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		nic, err := network.NewNetworkInterface(ctx, "My_Pro_1", &network.NetworkInterfaceArgs{
			NetworkInterfaceName: pulumi.String("My_Pro_1"),
			ResourceGroupName:    rg.Name,
			Location:             pulumi.String(location),
			IpConfigurations: network.NetworkInterfaceIPConfigurationArray{
				&network.NetworkInterfaceIPConfigurationArgs{
					Name: pulumi.String("My_Pro_1-ipconfig"),
					Subnet: &network.SubnetTypeArgs{
						Id: subnet.ID(),
					},
					PublicIPAddress: &network.PublicIPAddressTypeArgs{
						Id: pip.ID(),
					},
					PrivateIPAllocationMethod: pulumi.String("Dynamic"),
				},
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		_, err = compute.NewVirtualMachine(ctx, "My_Pro_1", &compute.VirtualMachineArgs{
			VmName:            pulumi.String("My-Pro-1"),
			ResourceGroupName: rg.Name,
			Location:          pulumi.String(location),
			HardwareProfile: &compute.HardwareProfileArgs{
				VmSize: pulumi.String("Standard_B1s"),
			},
			StorageProfile: &compute.StorageProfileArgs{
				ImageReference: &compute.ImageReferenceArgs{
					Publisher: pulumi.String("Canonical"),
					Offer:     pulumi.String("0001-com-ubuntu-server-jammy"),
					Sku:       pulumi.String("22_04-lts"),
					Version:   pulumi.String("latest"),
				},
				OsDisk: &compute.OSDiskArgs{
					CreateOption: pulumi.String("FromImage"),
					ManagedDisk: &compute.ManagedDiskParametersArgs{
						StorageAccountType: pulumi.String("Standard_LRS"),
					},
				},
			},
			OsProfile: &compute.OSProfileArgs{
				ComputerName:  pulumi.String("My-Pro-1"),
				AdminUsername: pulumi.String("azureuser"),
				AdminPassword: pulumi.String("MyPro1@Secure123!"),
			},
			NetworkProfile: &compute.NetworkProfileArgs{
				NetworkInterfaces: compute.NetworkInterfaceReferenceArray{
					&compute.NetworkInterfaceReferenceArgs{
						Id: nic.ID(),
					},
				},
			},
			Tags: pulumi.StringMap{
				"Name": pulumi.String("My_Pro_1"),
			},
		})
		if err != nil {
			return err
		}

		sa, err := storage.NewStorageAccount(ctx, "My_Pro_1", &storage.StorageAccountArgs{
			AccountName:       pulumi.String("mypro1storage"),
			ResourceGroupName: rg.Name,
			Location:          pulumi.String(location),
			Kind:              pulumi.String("StorageV2"),
			Sku: &storage.SkuArgs{
				Name: pulumi.String("Standard_LRS"),
			},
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
