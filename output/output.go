package output

import (
	"io"

	"github.com/olivierjm/vitals/skill"
)

// Renderer formats and writes skill results.
type Renderer interface {
	Render(w io.Writer, results []*skill.Result) error
}
