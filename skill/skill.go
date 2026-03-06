package skill

import (
	"context"

	"github.com/olivierjm/vitals/provider"
)

// Skill represents a capability that collects and analyzes server data.
type Skill interface {
	Name() string
	Description() string
	Run(ctx context.Context, cmd provider.Commander, opts Options) (*Result, error)
}

// Options configures how a skill runs.
type Options struct {
	ServerName string
}

// Result holds the output of a skill run.
type Result struct {
	SkillName  string
	ServerName string
	Data       any               // skill-specific structured data
	Summary    string            // human-readable summary
	Warnings   []Warning         // things needing attention
	Raw        map[string]string // raw command outputs keyed by command
}

// Warning represents an issue detected during skill execution.
type Warning struct {
	Level   string // "info", "warning", "critical"
	Message string
}

// Registry holds available skills keyed by name.
type Registry struct {
	skills map[string]Skill
}

// NewRegistry creates an empty skill registry.
func NewRegistry() *Registry {
	return &Registry{skills: make(map[string]Skill)}
}

// Register adds a skill to the registry.
func (r *Registry) Register(s Skill) {
	r.skills[s.Name()] = s
}

// Get returns a skill by name, or nil if not found.
func (r *Registry) Get(name string) Skill {
	return r.skills[name]
}

// List returns all registered skill names.
func (r *Registry) List() []Skill {
	skills := make([]Skill, 0, len(r.skills))
	for _, s := range r.skills {
		skills = append(skills, s)
	}
	return skills
}
