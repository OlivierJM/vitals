package ssh

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Config holds SSH connection parameters.
type Config struct {
	Name     string
	Host     string
	Port     int
	User     string
	AuthType string // "password", "key", "agent"
	Password string
	KeyPath  string
}

// Provider implements provider.Provider over SSH.
type Provider struct {
	config Config
	client *gossh.Client
}

// New creates a new SSH provider from a Config.
func New(cfg Config) *Provider {
	if cfg.Port == 0 {
		cfg.Port = 22
	}
	if cfg.AuthType == "" {
		if cfg.KeyPath != "" {
			cfg.AuthType = "key"
		} else if cfg.Password != "" {
			cfg.AuthType = "password"
		} else {
			cfg.AuthType = "agent"
		}
	}
	return &Provider{config: cfg}
}

// NewFromMap creates an SSH provider from a string map (for the provider registry).
func NewFromMap(cfg map[string]string) (*Provider, error) {
	port := 22
	if p, ok := cfg["port"]; ok {
		_, err := fmt.Sscanf(p, "%d", &port)
		if err != nil {
			return nil, fmt.Errorf("invalid port: %s", p)
		}
	}
	return New(Config{
		Name:     cfg["name"],
		Host:     cfg["host"],
		Port:     port,
		User:     cfg["user"],
		AuthType: cfg["auth_type"],
		Password: cfg["password"],
		KeyPath:  cfg["key_path"],
	}), nil
}

func (p *Provider) Name() string {
	if p.config.Name != "" {
		return p.config.Name
	}
	return fmt.Sprintf("%s@%s:%d", p.config.User, p.config.Host, p.config.Port)
}

func (p *Provider) Connect(ctx context.Context) error {
	authMethods, err := p.buildAuth()
	if err != nil {
		return fmt.Errorf("auth setup failed: %w", err)
	}

	sshConfig := &gossh.ClientConfig{
		User:            p.config.User,
		Auth:            authMethods,
		HostKeyCallback: p.hostKeyCallback(),
		Timeout:         10 * time.Second,
	}

	address := fmt.Sprintf("%s:%d", p.config.Host, p.config.Port)

	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("failed to dial %s: %w", address, err)
	}

	sshConn, chans, reqs, err := gossh.NewClientConn(conn, address, sshConfig)
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to connect %s: %w", address, err)
	}

	p.client = gossh.NewClient(sshConn, chans, reqs)
	return nil
}

func (p *Provider) RunCommand(ctx context.Context, command string) (string, error) {
	if p.client == nil {
		return "", fmt.Errorf("not connected - call Connect() first")
	}

	session, err := p.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	// Prefix with LANG=C for consistent locale output
	cmd := "LANG=C " + command

	type result struct {
		output []byte
		err    error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := session.CombinedOutput(cmd)
		ch <- result{out, err}
	}()

	select {
	case <-ctx.Done():
		session.Signal(gossh.SIGKILL)
		return "", ctx.Err()
	case r := <-ch:
		if r.err != nil {
			return string(r.output), fmt.Errorf("command '%s' failed: %w", command, r.err)
		}
		return string(r.output), nil
	}
}

func (p *Provider) Close() error {
	if p.client != nil {
		return p.client.Close()
	}
	return nil
}

func (p *Provider) buildAuth() ([]gossh.AuthMethod, error) {
	switch p.config.AuthType {
	case "password":
		return []gossh.AuthMethod{gossh.Password(p.config.Password)}, nil

	case "key":
		keyPath := p.config.KeyPath
		if keyPath == "" {
			home, _ := os.UserHomeDir()
			keyPath = home + "/.ssh/id_rsa"
		}
		key, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("unable to read private key %s: %w", keyPath, err)
		}
		signer, err := gossh.ParsePrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("unable to parse private key %s: %w", keyPath, err)
		}
		return []gossh.AuthMethod{gossh.PublicKeys(signer)}, nil

	case "agent":
		sock := os.Getenv("SSH_AUTH_SOCK")
		if sock == "" {
			return nil, fmt.Errorf("SSH_AUTH_SOCK not set, cannot use agent auth")
		}
		conn, err := net.Dial("unix", sock)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to SSH agent: %w", err)
		}
		agentClient := agent.NewClient(conn)
		return []gossh.AuthMethod{gossh.PublicKeysCallback(agentClient.Signers)}, nil

	default:
		return nil, fmt.Errorf("unknown auth type: %s", p.config.AuthType)
	}
}

func (p *Provider) hostKeyCallback() gossh.HostKeyCallback {
	home, _ := os.UserHomeDir()
	knownHostsPath := home + "/.ssh/known_hosts"
	cb, err := knownhosts.New(knownHostsPath)
	if err != nil {
		// Fall back to insecure if known_hosts not available
		return gossh.InsecureIgnoreHostKey()
	}
	return cb
}
