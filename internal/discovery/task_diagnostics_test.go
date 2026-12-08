package discovery

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/stretchr/testify/assert"
)

func Test_TaskDiagnosticsJSON(t *testing.T) {
	createdAt := time.Date(2026, 12, 7, 14, 36, 46, 0, time.UTC)
	task := types.Task{
		TaskArn:       aws.String("arn:aws:ecs:eu-west-1:123456789012:task/search/abc"),
		LastStatus:    aws.String("PROVISIONING"),
		DesiredStatus: aws.String("RUNNING"),
		CreatedAt:     &createdAt,
		Containers: []types.Container{
			{Name: aws.String("app"), LastStatus: aws.String("PENDING")},
			{
				Name:       aws.String("guardduty"),
				LastStatus: aws.String("PENDING"),
				NetworkInterfaces: []types.NetworkInterface{
					{AttachmentId: aws.String("att-1"), PrivateIpv4Address: aws.String("10.0.0.2")},
				},
			},
		},
		Attachments: []types.Attachment{{
			Type:   aws.String("ElasticNetworkInterface"),
			Status: aws.String("PRECREATED"),
			Details: []types.KeyValuePair{
				{Name: aws.String("subnetId"), Value: aws.String("subnet-1")},
				{Name: aws.String("privateIPv4Address"), Value: aws.String("10.0.0.3")},
			},
		}},
		Overrides: &types.TaskOverride{
			ContainerOverrides: []types.ContainerOverride{{
				Environment: []types.KeyValuePair{{Name: aws.String("SECRET"), Value: aws.String("hunter2")}},
			}},
		},
	}

	expected := `{"taskArn":"arn:aws:ecs:eu-west-1:123456789012:task/search/abc",` +
		`"lastStatus":"PROVISIONING","desiredStatus":"RUNNING","createdAt":"2026-12-07T14:36:46Z",` +
		`"containers":[` +
		`{"name":"app","lastStatus":"PENDING","networkInterfaces":[]},` +
		`{"name":"guardduty","lastStatus":"PENDING","networkInterfaces":[{"attachmentId":"att-1","privateIpv4Address":"10.0.0.2"}]}],` +
		`"attachments":[{"type":"ElasticNetworkInterface","status":"PRECREATED","privateIpv4Address":"10.0.0.3"}]}`

	assert.Equal(t, expected, taskDiagnosticsJSON(task))
}
