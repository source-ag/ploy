package engine

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
)

func TestUpsertContainerEnv(t *testing.T) {
	t.Parallel()

	t.Run("appends when the key is missing", func(t *testing.T) {
		t.Parallel()
		got := upsertContainerEnv(
			[]types.KeyValuePair{{Name: aws.String("DD_SERVICE"), Value: aws.String("bff")}},
			"DD_VERSION",
			"abc123",
		)
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2", len(got))
		}
		if *got[1].Name != "DD_VERSION" || *got[1].Value != "abc123" {
			t.Fatalf("got %+v", got[1])
		}
	})

	t.Run("replaces an existing key in place", func(t *testing.T) {
		t.Parallel()
		got := upsertContainerEnv(
			[]types.KeyValuePair{
				{Name: aws.String("DD_SERVICE"), Value: aws.String("bff")},
				{Name: aws.String("DD_VERSION"), Value: aws.String("old")},
			},
			"DD_VERSION",
			"new",
		)
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2", len(got))
		}
		if *got[1].Name != "DD_VERSION" || *got[1].Value != "new" {
			t.Fatalf("got %+v", got[1])
		}
	})

	t.Run("drops duplicate keys left by older appends", func(t *testing.T) {
		t.Parallel()
		got := upsertContainerEnv(
			[]types.KeyValuePair{
				{Name: aws.String("DD_VERSION"), Value: aws.String("first")},
				{Name: aws.String("DD_SERVICE"), Value: aws.String("bff")},
				{Name: aws.String("DD_VERSION"), Value: aws.String("second")},
			},
			"DD_VERSION",
			"third",
		)
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2: %+v", len(got), got)
		}
		if *got[0].Name != "DD_VERSION" || *got[0].Value != "third" {
			t.Fatalf("first pair = %+v", got[0])
		}
		if *got[1].Name != "DD_SERVICE" {
			t.Fatalf("second pair = %+v", got[1])
		}
	})
}

func TestGenerateRegisterTaskDefinitionInputSetsVersionEnv(t *testing.T) {
	t.Parallel()

	input := generateRegisterTaskDefinitionInput(
		&types.TaskDefinition{
			Family: aws.String("backend-for-frontend"),
			ContainerDefinitions: []types.ContainerDefinition{
				{
					Name:  aws.String("backend-for-frontend"),
					Image: aws.String("084973803638.dkr.ecr.eu-central-1.amazonaws.com/backend-for-frontend:old"),
					Environment: []types.KeyValuePair{
						{Name: aws.String("DD_SERVICE"), Value: aws.String("backend-for-frontend")},
					},
				},
			},
		},
		"aef3b58f3999f4d3b185e22c881992cd8e0d7944",
		"DD_VERSION",
	)

	img := *input.ContainerDefinitions[0].Image
	wantImg := "084973803638.dkr.ecr.eu-central-1.amazonaws.com/backend-for-frontend:aef3b58f3999f4d3b185e22c881992cd8e0d7944"
	if img != wantImg {
		t.Fatalf("image = %s, want %s", img, wantImg)
	}

	env := input.ContainerDefinitions[0].Environment
	var version string
	for _, kv := range env {
		if kv.Name != nil && *kv.Name == "DD_VERSION" {
			version = *kv.Value
		}
	}
	if version != "aef3b58f3999f4d3b185e22c881992cd8e0d7944" {
		t.Fatalf("DD_VERSION = %q, want full SHA", version)
	}
}
