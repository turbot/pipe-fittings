package connection

import (
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/turbot/pipe-fittings/v2/backend"
)

// tailpipe connect reads --index and --partition as string slice flags
func TestTailpipeConnectArgsMultipleFilters(t *testing.T) {
	filters := &backend.DatabaseFilters{
		Indexes:    []string{"123456789012", "210987654321"},
		Partitions: []string{"aws_cloudtrail_log.prod", "aws_cloudtrail_log.dev"},
	}
	args := tailpipeConnectArgs(filters)

	flags := pflag.NewFlagSet("connect", pflag.ContinueOnError)
	flags.String("output", "", "")
	indexes := flags.StringSlice("index", nil, "")
	partitions := flags.StringSlice("partition", nil, "")
	assert.NoError(t, flags.Parse(args[1:]))

	assert.Equal(t, filters.Indexes, *indexes)
	assert.Equal(t, filters.Partitions, *partitions)
}
