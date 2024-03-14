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
	return CleanupInstanceAndResources(region,accessKeyId,secretAccessKey,sessionToken,instanceId)
}

func CleanupEbsVolumesAndSnapshots(region,accessKeyId,secretAccessKey,sessionToken,instanceId string)error{
	return DeleteEbsVolumesAndSnapshots(region,accessKeyId,secretAccessKey,sessionToken,instanceId)
}