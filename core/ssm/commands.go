package dspmssm

import (
	dspmiam "dspmspawner/core/iam"
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/ssm"
)

type SsmMetadata struct {
	CredsInfo *dspmiam.DefaultCredInfo;
	InstanceId string;
}

func (s *SsmMetadata) RunBashCommandsInEc2Instance(commands []*string) error {
	if(s.InstanceId == ""){
		return fmt.Errorf("error: valid instance id is required for running shell commands")
	}
	sess, err := dspmiam.NewSessionWithCredentials(s.CredsInfo.AccessKeyId, s.CredsInfo.SecretAccessKey, s.CredsInfo.SessionToken, s.CredsInfo.Region)
	if err != nil {
		return err
	}
	svc := ssm.New(sess)
	documentName := aws.String("AWS-RunShellScript")

	sendCmdInput := &ssm.SendCommandInput{
		DocumentName: documentName,
		InstanceIds: []*string{aws.String(s.InstanceId)},
		Parameters:map[string][]*string{
			"commands":commands,
		},
	}
	result, err := svc.SendCommand(sendCmdInput)
	if err != nil {
		return err
	}
	err = svc.WaitUntilCommandExecuted(&ssm.GetCommandInvocationInput{
		CommandId:  result.Command.CommandId,
		InstanceId: result.Command.InstanceIds[0],
	})
	if err != nil{
		return err
	}
	return nil
}
