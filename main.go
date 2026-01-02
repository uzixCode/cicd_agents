package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
)

func runLocalCommand(command string) error {
	cmd := exec.Command("powershell", "-Command", command) // Using powershell since USER is on Windows
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func main() {
	configPath := flag.String("config", "", "Path to the configuration YAML file")
	verbose := flag.Bool("verbose", false, "Enable verbose logging")

	// Keep existing flags as overrides if needed, but prioritize config
	host := flag.String("host", "", "SSH server host (overrides config)")
	port := flag.Int("port", 0, "SSH server port (overrides config)")
	user := flag.String("user", "", "SSH username (overrides config)")
	password := flag.String("password", "", "SSH password (overrides config)")

	flag.Parse()

	var config *Config
	var err error

	if *configPath != "" {
		config, err = LoadConfig(*configPath)
		if err != nil {
			log.Fatalf("Error loading config: %v", err)
		}
	} else {
		config = &Config{}
	}

	// Flag overrides
	if *host != "" {
		config.SSH.Host = *host
	}
	if *port != 0 {
		config.SSH.Port = *port
	}
	if *user != "" {
		config.SSH.User = *user
	}
	if *password != "" {
		config.SSH.Password = *password
	}

	if config.SSH.Host == "" && len(config.Steps) == 0 {
		fmt.Println("Usage: cicd_agents -config <path.yaml> OR -host <host> -user <user> ...")
		flag.PrintDefaults()
		os.Exit(1)
	}

	var sshClient *SSHClient
	getSSHClient := func() (*SSHClient, error) {
		if sshClient != nil {
			return sshClient, nil
		}
		client, err := Connect(config.SSH.Host, config.SSH.Port, config.SSH.User, config.SSH.Password, *verbose)
		if err != nil {
			return nil, err
		}
		sshClient = client
		return sshClient, nil
	}

	for _, step := range config.Steps {
		fmt.Printf("\n[Step] %s (%s)\n", step.Name, step.Type)

		// Substitute variables in commands and paths
		cmdStr := config.Substitute(step.Command)
		srcStr := config.Substitute(step.Source)
		dstStr := config.Substitute(step.Dest)

		if *verbose {
			if cmdStr != "" {
				fmt.Printf("[DEBUG] Substituted Command: %s\n", cmdStr)
			}
			if srcStr != "" || dstStr != "" {
				fmt.Printf("[DEBUG] Substituted Source: %s, Dest: %s\n", srcStr, dstStr)
			}
		}

		var err error
		switch step.Type {
		case "local":
			err = runLocalCommand(cmdStr)
		case "remote":
			client, clientErr := getSSHClient()
			if clientErr != nil {
				log.Fatalf("Failed to connect for remote step: %v", clientErr)
			}
			err = client.RunCommand(cmdStr)
		case "upload":
			client, clientErr := getSSHClient()
			if clientErr != nil {
				log.Fatalf("Failed to connect for upload step: %v", clientErr)
			}
			fmt.Printf("Uploading %s to %s...\n", srcStr, dstStr)
			err = client.Upload(srcStr, dstStr)
		default:
			log.Fatalf("Unknown step type: %s", step.Type)
		}

		if err != nil {
			log.Fatalf("\n!!! Step '%s' failed: %v", step.Name, err)
		}
		fmt.Printf("--- Step '%s' completed successfully ---\n", step.Name)
	}

	if sshClient != nil {
		sshClient.Close()
	}

	// Handle old CLI behavior if no steps are defined (backward compatibility)
	if len(config.Steps) == 0 && config.SSH.Host != "" {
		fmt.Println("No steps defined in config. Use legacy flags or add steps to YAML.")
	}
}
