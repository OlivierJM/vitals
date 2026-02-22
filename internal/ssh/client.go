package ssh

import (
	"fmt"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

type SSHConfig struct {
	Host     string
	Port     int
	User     string
	Password string //  will ssk key support later

}

type SSHClient struct {
	config SSHConfig
	client *gossh.Client
}

func NewSSHClient(config SSHConfig) *SSHClient {
	return &SSHClient{
		config: config,
	}
}

func (c *SSHClient) Connect() error {
	sshConfig := &gossh.ClientConfig{
		User: c.config.User,
		Auth: []gossh.AuthMethod{
			gossh.Password(c.config.Password),
		},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	// Build an ssh address something 198.168.1.1:22
	address := fmt.Sprintf("%s:%d", c.config.Host, c.config.Port)

	// Execute a handshake with the ssh server
	client, err := gossh.Dial("tcp", address, sshConfig)

	if err != nil {
		return fmt.Errorf("failed to connect %s: %w", address, err)
	}

	c.client = client
	return nil

}

func (c *SSHClient) RunCommand(command string) (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("not connected - call Connect() first")
	}
	session, err := c.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		return "", fmt.Errorf("command '%s' failed: %w", command, err)
	}

	return string(output), nil
}

func (c *SSHClient) Close() {
	if c.client != nil {
		c.client.Close()
	}
}
