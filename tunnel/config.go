package tunnel

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// NewConfig returns an ssh.ClientConfig with the available authentication
// methods: private keys found in ~/.ssh and the provided password.
func NewConfig(username, password string) *ssh.ClientConfig {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("Unable to determine home directory: %v", err)
	}

	auth := []ssh.AuthMethod{}

	keys := []struct {
		name string
		path string
	}{
		{"ED25519", filepath.Join(home, ".ssh", "id_ed25519")},
		{"ECDSA", filepath.Join(home, ".ssh", "id_ecdsa")},
		{"RSA", filepath.Join(home, ".ssh", "id_rsa")},
		{"DSA", filepath.Join(home, ".ssh", "id_dsa")},
	}

	// Try to parse key pairs
	for _, key := range keys {
		if _, err := os.Stat(key.path); err != nil {
			continue
		}
		keypair, err := parseSSHKeys(key.path)
		if err != nil {
			log.Printf("Unable to use %s key %s: %v", key.name, key.path, err)
			continue
		}
		log.Printf("Added %s key", key.name)
		auth = append(auth, ssh.PublicKeys(keypair))
	}

	// add password method
	auth = append(auth, ssh.Password(password))

	// and set config
	return &ssh.ClientConfig{
		User:            username,
		Auth:            auth,
		HostKeyCallback: hostKeyCallback(home),
		Timeout:         30 * time.Second,
	}
}

func hostKeyCallback(home string) ssh.HostKeyCallback {
	knownHostsPath := filepath.Join(home, ".ssh", "known_hosts")
	callback, err := knownhosts.New(knownHostsPath)
	if err != nil {
		log.Printf("Unable to load SSH known_hosts file %s: %v; host key verification is disabled", knownHostsPath, err)
		return ssh.InsecureIgnoreHostKey()
	}
	return callback
}
