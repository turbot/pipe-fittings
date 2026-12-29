package querydisplay

import (
	"testing"

	"github.com/turbot/pipe-fittings/v2/queryresult"
)

func TestColumnValueAsStringJSONDoesNotHTMLEscape(t *testing.T) {
	val := map[string]any{
		"url": "https://a.io/?x=1&y=2",
		"tag": "<b>",
	}
	want := `{"tag":"<b>","url":"https://a.io/?x=1&y=2"}`
	for _, dataType := range []string{"JSON", "JSONB"} {
		t.Run(dataType, func(t *testing.T) {
			got, err := ColumnValueAsString(val, &queryresult.ColumnDef{
				Name:     "doc",
				DataType: dataType,
			})
			if err != nil {
				t.Fatalf("ColumnValueAsString: %v", err)
			}
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}
