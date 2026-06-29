package main

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sync"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// Client wraps the SSH and SFTP client connections.
type Client struct {
	username string
	password string
	address  string
	workDir  string
	mu       sync.Mutex
	conn     *Conn
}

type Conn struct {
	sftpClient *sftp.Client
	sshClient  *ssh.Client
	workDir    string
}

func NewFTPClient(username, password, address, workDir string) *Client {
	return &Client{
		username: username,
		password: password,
		address:  address,
		workDir:  workDir,
	}
}

// connect opens an SFTP connection using username and password.
func (c *Client) connect(addr string) (*Conn, error) {
	config := &ssh.ClientConfig{
		User:            c.username,
		Auth:            []ssh.AuthMethod{ssh.Password(c.password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Simplifies host key verification
	}

	sshConn, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("ssh dial failed: %w", err)
	}

	sftpConn, err := sftp.NewClient(sshConn)
	if err != nil {
		sshConn.Close()
		return nil, fmt.Errorf("sftp client creation failed: %w", err)
	}

	return &Conn{
		sftpClient: sftpConn,
		sshClient:  sshConn,
		workDir:    c.workDir,
	}, nil
}

// getConn retrieves the existing active connection or establishes a new one if needed.
func (c *Client) getConn() (*Conn, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		// Test connection health by performing a Stat on the current working directory
		_, err := c.conn.sftpClient.Stat(".")
		if err == nil {
			return c.conn, nil
		}
		// Connection is dead, close it and clean up
		c.conn.Close()
		c.conn = nil
	}

	conn, err := c.connect(c.address)
	if err != nil {
		return nil, err
	}
	c.conn = conn
	return conn, nil
}

func (c *Conn) Close() error {
	return errors.Join(c.sftpClient.Close(), c.sshClient.Close())
}

func (c *Client) Read(path string) ([]byte, error) {
	conn, err := c.getConn()
	if err != nil {
		return nil, err
	}

	np := filepath.Join(conn.workDir, path)
	file, err := conn.sftpClient.Open(np)
	if err != nil {
		return nil, fmt.Errorf("path %s: %w", np, err)
	}
	defer file.Close()

	return io.ReadAll(file)
}

// ReadStream retrieves a file read stream from the SFTP server.
func (c *Client) ReadStream(path string) (io.ReadCloser, error) {
	conn, err := c.getConn()
	if err != nil {
		return nil, err
	}

	np := filepath.Join(conn.workDir, path)
	file, err := conn.sftpClient.Open(np)
	if err != nil {
		return nil, fmt.Errorf("path %s: %w", np, err)
	}

	return file, nil
}
