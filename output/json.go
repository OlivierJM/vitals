package output

import (
	"encoding/json"
	"io"

	"github.com/olivierjm/vitals/skill"
)

// JSONRenderer marshals results to JSON.
type JSONRenderer struct{}

func (j *JSONRenderer) Render(w io.Writer, results []*skill.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}
