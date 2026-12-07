package preview

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// SeedMidSeason creates the local users fixture and converges the requested
// mid-season preview table through the real seed command.
func SeedMidSeason(t testing.TB, endpoint, table string) {
	t.Helper()
	RequireLoopbackEndpoint(t, endpoint)

	ctx := context.Background()
	db, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", endpoint)
	require.NoError(t, err)
	ensureUsers(t, db)

	_, source, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(source), "../../../..")
	command := exec.Command("python3", "-B", filepath.Join(root, "scripts/seed_season_scenarios.py"),
		"--scenario", "mid-season", "--table", table, "--endpoint-url", endpoint, "--apply")
	command.Dir = root
	command.Env = commandEnv()
	output, runErr := command.CombinedOutput()
	require.NoError(t, runErr, string(output))
}

// RequireLoopbackEndpoint fails unless endpoint is a bare HTTP loopback
// DynamoDB endpoint. It is shared by every preview fixture that writes local
// tables so a misconfigured environment cannot redirect fixture writes.
func RequireLoopbackEndpoint(t testing.TB, endpoint string) {
	t.Helper()
	parsed, err := url.Parse(endpoint)
	require.NoError(t, err)
	require.Equal(t, "http", parsed.Scheme)
	require.Contains(t, []string{"localhost", "127.0.0.1", "::1"}, parsed.Hostname())
	require.NotEmpty(t, parsed.Port())
	require.Empty(t, parsed.User)
	require.Empty(t, parsed.Path)
	require.Empty(t, parsed.RawQuery)
	require.Empty(t, parsed.Fragment)
}

func commandEnv() []string {
	allowed := map[string]bool{
		"PATH": true, "HOME": true, "TMPDIR": true,
		"LANG": true, "LC_ALL": true, "LC_CTYPE": true,
		"PYTHONPATH": true, "PYTHONHOME": true,
	}
	env := make([]string, 0, len(allowed)+4)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if allowed[key] {
			env = append(env, entry)
		}
	}
	return append(env, "AWS_ACCESS_KEY_ID=test", "AWS_SECRET_ACCESS_KEY=test",
		"AWS_EC2_METADATA_DISABLED=true", "AWS_DEFAULT_REGION=us-east-1")
}

func ensureUsers(t testing.TB, client *missiondynamo.DynamoDBClient) {
	t.Helper()
	ctx := context.Background()
	_, err := client.Client().CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String("hbk-users"),
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		var exists *types.ResourceInUseException
		if !errors.As(err, &exists) {
			require.NoError(t, err)
		}
	}
	waiter := dynamodb.NewTableExistsWaiter(client.Client())
	require.NoError(t, waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String("hbk-users")}, time.Minute))
	for _, id := range []string{"preview-test-1", "preview-test-2", "preview-test-3", "preview-test-4"} {
		_, err = client.Client().PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String("hbk-users"),
			Item: map[string]types.AttributeValue{
				"PK":          &types.AttributeValueMemberS{Value: "USER#" + id},
				"SK":          &types.AttributeValueMemberS{Value: "METADATA#" + id},
				"Status":      &types.AttributeValueMemberS{Value: "active"},
				"HandlerName": &types.AttributeValueMemberS{Value: id},
			},
		})
		require.NoError(t, err)
	}
}
