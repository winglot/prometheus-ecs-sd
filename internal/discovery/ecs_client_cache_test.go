package discovery

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/go-kit/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type describeTasksClient struct {
	ecsClient
	tasks map[string]types.Task
	calls int
}

func (c *describeTasksClient) DescribeTasks(_ context.Context, params *ecs.DescribeTasksInput, _ ...func(*ecs.Options)) (*ecs.DescribeTasksOutput, error) {
	c.calls++
	out := &ecs.DescribeTasksOutput{}
	for _, arn := range params.Tasks {
		out.Tasks = append(out.Tasks, c.tasks[arn])
	}
	return out, nil
}

func Test_ECSClientCache_DescribeTasks_CachesOnlyTasksWithIP(t *testing.T) {
	withIP := types.Task{TaskArn: aws.String("with-ip"), Containers: []types.Container{containerWithIP("10.0.0.1")}}
	withoutIP := types.Task{TaskArn: aws.String("without-ip"), Containers: []types.Container{{}}}
	client := &describeTasksClient{tasks: map[string]types.Task{"with-ip": withIP, "without-ip": withoutIP}}
	cached := NewECSCacheClient(log.NewNopLogger(), client)
	input := func() *ecs.DescribeTasksInput {
		return &ecs.DescribeTasksInput{Tasks: []string{"with-ip", "without-ip"}}
	}

	_, err := cached.DescribeTasks(context.Background(), input())
	require.NoError(t, err)
	assert.Equal(t, 1, client.calls)

	out, err := cached.DescribeTasks(context.Background(), input())
	require.NoError(t, err)
	assert.Equal(t, 2, client.calls, "the task without an IP is described again")
	assert.Len(t, out.Tasks, 2)

	_, err = cached.DescribeTasks(context.Background(), &ecs.DescribeTasksInput{Tasks: []string{"with-ip"}})
	require.NoError(t, err)
	assert.Equal(t, 2, client.calls, "the task with an IP is served from the cache")
}
