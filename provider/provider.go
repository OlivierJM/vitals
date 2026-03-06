package provider

import "context"

// Commander can execute commands on a remote or local system.
type Commander interface {
	RunCommand(ctx context.Context, command string) (string, error)
}

// Provider represents a connection to a server that can run commands.
type Provider interface {
	Commander
	Connect(ctx context.Context) error
	Close() error
	Name() string
}

// Factory creates a Provider from a config map.
type Factory func(cfg map[string]string) (Provider, error)

// Registry holds provider factories keyed by type name.
type Registry struct {
	factories map[string]Factory
}

// NewRegistry creates an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{factories: make(map[string]Factory)}
}

// Register adds a provider factory under the given name.
func (r *Registry) Register(name string, f Factory) {
	r.factories[name] = f
}

// Create instantiates a provider by name using the given config.
func (r *Registry) Create(name string, cfg map[string]string) (Provider, error) {
	f, ok := r.factories[name]
	if !ok {
		return nil, &ErrUnknownProvider{Name: name}
	}
	return f(cfg)
}

// ErrUnknownProvider is returned when a provider name is not registered.
type ErrUnknownProvider struct {
	Name string
}

func (e *ErrUnknownProvider) Error() string {
	return "unknown provider: " + e.Name
}
