package tunnel

import (
	"os"

	"golang.org/x/crypto/ssh"
)

// Parse local ssh private key to get signer
func parseSSHKeys(keyfile string) (ssh.Signer, error) {
	content, err := os.ReadFile(keyfile)
	if err != nil {
		return nil, err
	}
	return ssh.ParsePrivateKey(content)
}
