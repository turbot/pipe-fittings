package parse

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/turbot/pipe-fittings/v2/app_specific_connection"
	"github.com/turbot/pipe-fittings/v2/connection"
	"github.com/turbot/pipe-fittings/v2/schema"
	"github.com/turbot/pipe-fittings/v2/utils"
	"github.com/zclconf/go-cty/cty"
)

// A database naming a connection with credentials and no connection string is refused, and the warning
// names the connection by name and type without writing any credential to the log.
func TestResolveConnectionStringRefusedConnectionLogsNoCredentials(t *testing.T) {
	const (
		accessKey    = "test-access-key-856-do-not-log"
		secretKey    = "test-secret-key-856-do-not-log"
		sessionToken = "test-session-token-856-do-not-log"
	)

	// register the aws connection type for this test only
	prevRegistry := app_specific_connection.ConnectionTypeRegistry
	app_specific_connection.ConnectionTypeRegistry = nil
	app_specific_connection.RegisterConnections(connection.NewAwsConnection)
	t.Cleanup(func() { app_specific_connection.ConnectionTypeRegistry = prevRegistry })

	// capture the log through a JSON handler, which writes the values a *string field points at
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prevLogger) })

	conn := connection.NewAwsConnection("default", hcl.Range{}).(*connection.AwsConnection)
	conn.AccessKey = utils.ToPointer(accessKey)
	conn.SecretKey = utils.ToPointer(secretKey)
	conn.SessionToken = utils.ToPointer(sessionToken)
	connValue, err := conn.CtyValue()
	if err != nil {
		t.Fatal(err)
	}
	evalCtx := &hcl.EvalContext{Variables: map[string]cty.Value{
		"connection": cty.ObjectVal(map[string]cty.Value{
			"aws": cty.ObjectVal(map[string]cty.Value{"default": connValue}),
		}),
	}}

	body, diags := hclsyntax.ParseConfig([]byte("database = connection.aws.default\n"), "mod.sp", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatal(diags.Error())
	}
	content, _, diags := body.Body.PartialContent(&hcl.BodySchema{Attributes: []hcl.AttributeSchema{
		{Name: schema.AttributeTypeDatabase},
	}})
	if diags.HasErrors() {
		t.Fatal(diags.Error())
	}

	csp, _, _, diags := ResolveConnectionString(content, evalCtx)
	if !diags.HasErrors() {
		t.Fatal("want an error diagnostic for a connection with no connection string")
	}
	if !strings.Contains(diags.Error(), "only connections which implement GetConnectionString() are supported") {
		t.Fatalf("want the unsupported connection diagnostic, got %q", diags.Error())
	}
	if csp != nil {
		t.Fatalf("want no connection string provider, got %v", csp)
	}

	logged := logBuf.String()
	if !strings.Contains(logged, "connection does not support connection string") {
		t.Fatalf("want the refusal warning in the log, got %q", logged)
	}
	for _, want := range []string{`"connection":"aws.default"`, `"type":"aws"`} {
		if !strings.Contains(logged, want) {
			t.Errorf("want %s in the log, got %q", want, logged)
		}
	}
	for _, secret := range []string{accessKey, secretKey, sessionToken} {
		if strings.Contains(logged, secret) {
			t.Errorf("the log holds a credential %q: %q", secret, logged)
		}
	}
}
