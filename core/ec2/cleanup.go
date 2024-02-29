package ec2

type CleanupInfo struct{
	CleanupInstance bool
	CleanupEbsVolumes bool
	CleanupAmi bool
}

func (amiInfo* AmiInfo)CleanupAmi(imageId string)error{
	return amiInfo.DeleteAmi(imageId)
}

func CleanupInstance(region,accessKeyId,secretAccessKey,sessionToken,instanceId string)error{
	return TerminateEC2Instance(region,accessKeyId,secretAccessKey,sessionToken,instanceId)
}

func CleanupEbsVolumes(region,accessKeyId,secretAccessKey,sessionToken,instanceId string)error{
	return DeleteEbsVolumes(region,accessKeyId,secretAccessKey,sessionToken,instanceId)
}