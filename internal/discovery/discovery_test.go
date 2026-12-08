package discovery

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/assert"
)

func containerWithIP(ip string) types.Container {
	return types.Container{
		NetworkInterfaces: []types.NetworkInterface{{PrivateIpv4Address: aws.String(ip)}},
	}
}

func attachmentWithIP(ip string) types.Attachment {
	return types.Attachment{
		Type: aws.String("ElasticNetworkInterface"),
		Details: []types.KeyValuePair{
			{Name: aws.String("subnetId"), Value: aws.String("subnet-1")},
			{Name: aws.String("privateIPv4Address"), Value: aws.String(ip)},
		},
	}
}

func Test_TaskIP(t *testing.T) {
	tests := map[string]struct {
		task       types.Task
		expectedIP string
	}{
		"first container has an interface": {
			task: types.Task{
				Containers:  []types.Container{containerWithIP("10.0.0.1"), containerWithIP("10.0.0.2")},
				Attachments: []types.Attachment{attachmentWithIP("10.0.0.3")},
			},
			expectedIP: "10.0.0.1",
		},
		"first container empty, second has an interface": {
			task: types.Task{
				Containers:  []types.Container{{}, containerWithIP("10.0.0.2")},
				Attachments: []types.Attachment{attachmentWithIP("10.0.0.3")},
			},
			expectedIP: "10.0.0.2",
		},
		"all containers empty, only the attachment has an IP": {
			task: types.Task{
				Containers:  []types.Container{{}, {}},
				Attachments: []types.Attachment{attachmentWithIP("10.0.0.3")},
			},
			expectedIP: "10.0.0.3",
		},
		"attachment of another type is ignored": {
			task: types.Task{
				Containers: []types.Container{{}},
				Attachments: []types.Attachment{{
					Type:    aws.String("Volume"),
					Details: []types.KeyValuePair{{Name: aws.String("privateIPv4Address"), Value: aws.String("10.0.0.3")}},
				}},
			},
		},
		"no containers and no attachment": {
			task: types.Task{},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expectedIP, taskIP(tt.task))
		})
	}
}

func Test_TagsToLabelSet(t *testing.T) {
	tags := []types.Tag{
		{
			Key:   aws.String("key1"),
			Value: aws.String("value1"),
		},
		{
			Key:   aws.String("prometheus.io/scrape"),
			Value: aws.String("true"),
		},
		{
			Key:   aws.String("prometheus.io/port"),
			Value: aws.String("8080"),
		},
	}
	expectedLabels := model.LabelSet{
		model.LabelName("__meta_ecs_service_tag_key1"):                 model.LabelValue("value1"),
		model.LabelName("__meta_ecs_service_tag_prometheus_io_scrape"): model.LabelValue("true"),
		model.LabelName("__meta_ecs_service_tag_prometheus_io_port"):   model.LabelValue("8080"),
	}

	labels := tagsToLabelSet(tags)
	assert.Equal(t, expectedLabels, labels)
}
