package discovery

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
)

type taskDiagnostics struct {
	TaskArn       string                  `json:"taskArn"`
	LastStatus    string                  `json:"lastStatus"`
	DesiredStatus string                  `json:"desiredStatus"`
	CreatedAt     *time.Time              `json:"createdAt,omitempty"`
	StartedAt     *time.Time              `json:"startedAt,omitempty"`
	Containers    []containerDiagnostics  `json:"containers"`
	Attachments   []attachmentDiagnostics `json:"attachments"`
}

type containerDiagnostics struct {
	Name              string                        `json:"name"`
	LastStatus        string                        `json:"lastStatus"`
	NetworkInterfaces []networkInterfaceDiagnostics `json:"networkInterfaces"`
}

type networkInterfaceDiagnostics struct {
	AttachmentID       string `json:"attachmentId"`
	PrivateIPv4Address string `json:"privateIpv4Address"`
}

type attachmentDiagnostics struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	PrivateIPv4Address string `json:"privateIpv4Address"`
}

// taskDiagnosticsJSON describes the network state of a task as one JSON string, so the logger can print it.
// It leaves out the task's overrides, because they can hold environment values.
func taskDiagnosticsJSON(task types.Task) string {
	diagnostics := taskDiagnostics{
		TaskArn:       aws.ToString(task.TaskArn),
		LastStatus:    aws.ToString(task.LastStatus),
		DesiredStatus: aws.ToString(task.DesiredStatus),
		CreatedAt:     task.CreatedAt,
		StartedAt:     task.StartedAt,
		Containers:    make([]containerDiagnostics, 0, len(task.Containers)),
		Attachments:   make([]attachmentDiagnostics, 0, len(task.Attachments)),
	}

	for _, container := range task.Containers {
		networkInterfaces := make([]networkInterfaceDiagnostics, 0, len(container.NetworkInterfaces))
		for _, networkInterface := range container.NetworkInterfaces {
			networkInterfaces = append(networkInterfaces, networkInterfaceDiagnostics{
				AttachmentID:       aws.ToString(networkInterface.AttachmentId),
				PrivateIPv4Address: aws.ToString(networkInterface.PrivateIpv4Address),
			})
		}
		diagnostics.Containers = append(diagnostics.Containers, containerDiagnostics{
			Name:              aws.ToString(container.Name),
			LastStatus:        aws.ToString(container.LastStatus),
			NetworkInterfaces: networkInterfaces,
		})
	}

	for _, attachment := range task.Attachments {
		diagnostics.Attachments = append(diagnostics.Attachments, attachmentDiagnostics{
			Type:               aws.ToString(attachment.Type),
			Status:             aws.ToString(attachment.Status),
			PrivateIPv4Address: attachmentIP(attachment),
		})
	}

	encoded, err := json.Marshal(diagnostics)
	if err != nil {
		return fmt.Sprintf("cannot encode task: %v", err)
	}
	return string(encoded)
}
