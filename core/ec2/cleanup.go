package ec2

import (
	dspmiam "dspmspawner/core/iam"
	"time"

	log "github.com/sirupsen/logrus"
)

type CleanupInfo struct {
	CleanupInstance   bool
	CleanupEbsVolumes bool
	CleanupAmi        bool
}

type CleanupMetadata struct {
	CredsInfo  *dspmiam.DefaultCredInfo
	InstanceId string
}

func (amiInfo *AmiInfo) CleanupAmi(imageId string) error {
	return amiInfo.DeleteAmi(imageId)
}

func CleanupInstance(region, accessKeyId, secretAccessKey, sessionToken, instanceId string) error {
	return CleanupInstanceAndResources(region, accessKeyId, secretAccessKey, sessionToken, instanceId)
}

func CleanupEbsVolumesAndSnapshots(region, accessKeyId, secretAccessKey, sessionToken, instanceId string) error {
	return DeleteEbsVolumesAndSnapshots(region, accessKeyId, secretAccessKey, sessionToken, instanceId)
}

func CleanupAllResources(cleanupMetadata *CleanupMetadata, resourceInfo *GeneratedResourceInfo) {
	/*
		policiesToDetach := []string{"arn:aws:iam::aws:policy/AmazonSSMFullAccess", "arn:aws:iam::aws:policy/service-role/AmazonEC2RoleforSSM", "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore"}
		if err := CleanupInstance(cleanupMetadata.CredsInfo.Region, cleanupMetadata.CredsInfo.AccessKeyId, cleanupMetadata.CredsInfo.SecretAccessKey, cleanupMetadata.CredsInfo.SessionToken, cleanupMetadata.InstanceId); err != nil {
			log.Error(err)
		}
		time.Sleep(time.Second * 5)
		log.Info("Removing role from the instance profile")
		if err := dspmiam.RemoveRoleFromInstanceProfile(cleanupMetadata.CredsInfo, resourceInfo.RoleName, resourceInfo.InstanceProfileName); err != nil {
			log.Error(err)
		}
		time.Sleep(time.Second * 5)

		log.Info("Detaching the policies")
		for _, policyArn := range policiesToDetach {
			if err := dspmiam.DetachPolicyFromRole(cleanupMetadata.CredsInfo, resourceInfo.RoleName, policyArn); err != nil {
				log.Error(err)
			}
		}
		time.Sleep(5 * time.Second)
		log.Info("Deleting the role")
		if err := dspmiam.DeleteRole(cleanupMetadata.CredsInfo, resourceInfo.RoleName); err != nil {
			log.Error(err)
		}
	*/
	time.Sleep(time.Second * 5)
	log.Info("Deleting the instance profile")
	if err := dspmiam.DeleteInstanceProfile(cleanupMetadata.CredsInfo, resourceInfo.InstanceProfileName); err != nil {
		log.Error(err)
	}

}
