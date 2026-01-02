package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// SSHClient wraps the SSH connection and provides helper methods.
type SSHClient struct {
	Client  *ssh.Client
	Verbose bool
}

// Connect creates a new SSH connection based on the provided configuration.
func Connect(host string, port int, user, password string, verbose bool) (*SSHClient, error) {
	if verbose {
		fmt.Printf("[DEBUG] Dialing SSH at %s:%d as %s...\n", host, port, user)
	}
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // For demonstration; in production use a better callback.
	}

	address := fmt.Sprintf("%s:%d", host, port)
	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return nil, fmt.Errorf("failed to dial: %w", err)
	}

	if verbose {
		fmt.Println("[DEBUG] SSH Connection established.")
	}
	return &SSHClient{Client: client, Verbose: verbose}, nil
}

// Close closes the underlying SSH connection.
func (c *SSHClient) Close() error {
	return c.Client.Close()
}

// RunCommand executes a command on the remote server and streams output to stdout/stderr.
func (c *SSHClient) RunCommand(command string) error {
	session, err := c.Client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	session.Stdout = os.Stdout
	session.Stderr = os.Stderr

	err = session.Run(command)
	if err != nil {
		return fmt.Errorf("command failed: %w", err)
	}

	return nil
}

// Upload handles both file and recursive directory upload.
func (c *SSHClient) Upload(localPath, remotePath string) error {
	if c.Verbose {
		fmt.Printf("[DEBUG] Checking local path: %s\n", localPath)
	}
	info, err := os.Stat(localPath)
	if err != nil {
		return fmt.Errorf("failed to stat local path: %w", err)
	}

	if info.IsDir() {
		if c.Verbose {
			fmt.Printf("[DEBUG] Path is a directory. Starting recursive upload to %s...\n", remotePath)
		}
		return c.UploadDir(localPath, remotePath)
	}
	return c.UploadFile(localPath, remotePath)
}

// UploadDir recursively uploads a directory to the remote server using SFTP.
func (c *SSHClient) UploadDir(localPath, remotePath string) error {
	sftpClient, err := sftp.NewClient(c.Client)
	if err != nil {
		return fmt.Errorf("failed to create sftp client: %w", err)
	}
	defer sftpClient.Close()

	return filepath.Walk(localPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate relative path to maintain structure
		relPath, err := filepath.Rel(localPath, path)
		if err != nil {
			return err
		}
		remoteFilePath := filepath.ToSlash(filepath.Join(remotePath, relPath))

		if info.IsDir() {
			return sftpClient.MkdirAll(remoteFilePath)
		}

		return c.uploadFileWithClient(sftpClient, path, remoteFilePath)
	})
}

// uploadFileWithClient is a helper to upload a single file using an existing sftp client.
func (c *SSHClient) uploadFileWithClient(sftpClient *sftp.Client, localPath, remotePath string) error {
	if c.Verbose {
		fmt.Printf("[DEBUG] Uploading file: %s -> %s\n", localPath, remotePath)
	}
	// Ensure the remote directory exists
	remoteDir := filepath.ToSlash(filepath.Dir(remotePath))
	err := sftpClient.MkdirAll(remoteDir)
	if err != nil {
		return fmt.Errorf("failed to create remote directory: %w", err)
	}

	srcFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// UploadFile uploads a single local file to the remote server using SFTP.
func (c *SSHClient) UploadFile(localPath, remotePath string) error {
	sftpClient, err := sftp.NewClient(c.Client)
	if err != nil {
		return fmt.Errorf("failed to create sftp client: %w", err)
	}
	defer sftpClient.Close()

	return c.uploadFileWithClient(sftpClient, localPath, remotePath)
}
