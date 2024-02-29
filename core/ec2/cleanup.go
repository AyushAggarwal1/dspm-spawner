package ec2

type CleanupInfo struct{
	CleanupInstance bool
	CleanupEbsVolumes bool
	CleanupAmi bool
}

func (amiInfo* AmiInfo)CleanupAmi(imageId string)error{
	return amiInfo.DeleteAmi(imageId)
}

func CleanupInstance(ec2Metadata* EC2Metadata,instanceId string)error{
	return ec2Metadata.TerminateEC2Instance(instanceId)
}