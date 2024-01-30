
package main


func init() {
	launchInstance.Flags().StringP("user", "u", "", "Specify a user present in ~/.aws/credentials")
	launchInstance.Flags().StringP("credspath","","","Path to the file storing the credentials")
	launchInstance.Flags().StringP("ami-id","","","AMI ID for launching the instance")

	createAmi.Flags().StringP("instance-id","","","ID of the EC2 instance")
	createAmi.Flags().StringP("user","","","Specify a user present in ~/.aws/credentials")
	createAmi.Flags().StringP("credspath","","","Path to the file storing the credentials")

	createSnapshot.Flags().StringP("instance-id","","","Instance id of the desired EC2 instance")
	createSnapshot.Flags().StringP("credspath","","","Path to AWS credentials")
	createSnapshot.Flags().StringP("user","","","A valid user present in the credentials")

	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.AddCommand(launchInstance)
	rootCmd.AddCommand(createAmi)
	rootCmd.AddCommand(createSnapshot)
}