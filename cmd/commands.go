package main

func init() {
	launchInstance.Flags().StringP("user", "u", "", "Specify a user present in ~/.aws/credentials")
	launchInstance.Flags().StringP("credspath", "", "", "Path to the file storing the credentials")
	launchInstance.Flags().StringP("ami-id", "", "", "AMI ID for launching the instance")
	launchInstance.Flags().StringP("aws_region", "", "", "AWS region to launch the instance")

	createAmi.Flags().StringP("instance_id", "", "", "ID of the EC2 instance")
	createAmi.Flags().StringP("request_secret", "", "", "Internal request secret for clouddefense backend")
	createAmi.Flags().StringP("instance_scan_info_id", "", "", "Instance scan info id for clouddefense backend")
	createAmi.Flags().StringP("aws_secret_key", "", "", "AWS Secret Access Key")
	createAmi.Flags().StringP("access_key", "", "", "AWS Access Key ID")
	createAmi.Flags().StringP("session_token", "", "", "AWS Session Token")
	createAmi.Flags().StringP("aws_region", "", "", "AWS Region")

	createSnapshot.Flags().StringP("instance-id", "", "", "Instance id of the desired EC2 instance")
	createSnapshot.Flags().StringP("credspath", "", "", "Path to AWS credentials")
	createSnapshot.Flags().StringP("user", "", "", "A valid user present in the credentials")
	createSnapshot.Flags().StringP("aws_region", "", "", "AWS region to launch the instance")

	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.AddCommand(launchInstance)
	rootCmd.AddCommand(createAmi)
	rootCmd.AddCommand(createSnapshot)

	rootCmd.AddCommand(startRouter)
}
