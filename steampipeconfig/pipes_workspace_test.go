package steampipeconfig

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/turbot/pipe-fittings/v2/connection"
)

// failingConnectionStringProvider is a non-dynamic provider whose connection string holds a password
// and whose GetConnectionString fails with an error that repeats the connection string
type failingConnectionStringProvider struct {
	ConnectionString string
}

func (p failingConnectionStringProvider) GetConnectionString(...connection.ConnectionStringOpt) (string, error) {
	return "", errors.New("cannot use " + p.ConnectionString)
}

func TestIsPipesWorkspaceConnectionStringDoesNotLogConnectionString(t *testing.T) {
	const password = "s3cr3t-pa55word"
	csp := failingConnectionStringProvider{ConnectionString: "postgres://user:" + password + "@localhost:5432/db"}

	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	if IsPipesWorkspaceConnectionString(csp) {
		t.Fatal("expected false when the connection string cannot be retrieved")
	}

	logged := buf.String()
	if strings.Contains(logged, password) {
		t.Errorf("log output contains the password: %s", logged)
	}
	if !strings.Contains(logged, "failingConnectionStringProvider") {
		t.Errorf("log output does not name the provider type: %s", logged)
	}
}
