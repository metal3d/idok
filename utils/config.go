package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	// target ip or hostname
	Target string

	// target jsonrpc port
	Targetport int

	// Kodi Username
	User string

	// Kodi password
	Password string

	// host url to jsonrpc
	JsonRPC string

	// Local port if computer should serve
	Localport int

	// SSH port
	Sshport int

	// SSH user
	Sshuser string

	// SSHPassord
	Sshpassword string

	// Use SSH to stream
	Ssh bool

	// Check for new release
	ReleaseCheck bool
}

var GlobalConfig *Config

// Set the target host, port and ssh jsonrpc user/pass
func SetTarget(conf *Config) {

	host := conf.Target
	// XBMC can be configured to have username/password
	if conf.User != "" {
		host = conf.User + ":" + conf.Password + "@" + conf.Target
	}

	conf.JsonRPC = fmt.Sprintf("http://%s:%d/jsonrpc", host, conf.Targetport)

	// assign package conf
	GlobalConfig = conf
}

// Try to get config files
func CheckLocalConfigFiles() (string, bool) {
	filelist := []string{"./idok.conf"}

	if home, err := os.UserHomeDir(); err == nil {
		filelist = append(filelist,
			filepath.Join(home, ".config", "idok", "idok.conf"),
			filepath.Join(home, ".local", "etc", "idok.conf"),
		)
	}
	filelist = append(filelist, "/etc/idok.conf")

	for _, file := range filelist {
		if _, err := os.Stat(file); err == nil {
			return file, true
		}
	}

	return "", false
}

func LoadLocalConfig(filename string, config *Config) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("unable to read configuration file %s: %w", filename, err)
	}
	return parseConfig(string(content), config)
}

func parseConfig(content string, config *Config) error {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Get key = value...
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("invalid configuration line: %q", line)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)

		switch key {
		case "target":
			config.Target = value
		case "targetport":
			if value == "" {
				continue
			}
			port, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("targetport in configuration file must be an integer: %w", err)
			}
			config.Targetport = port
		case "login":
			config.User = value
		case "password":
			config.Password = value
		case "localport":
			if value == "" {
				continue
			}
			port, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("localport in configuration file must be an integer: %w", err)
			}
			config.Localport = port
		case "sshuser":
			if value == "" {
				continue
			}
			config.Sshuser = value
		case "sshpass":
			config.Sshpassword = value
		case "sshport":
			if value == "" {
				continue
			}
			port, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("sshport in configuration file must be an integer: %w", err)
			}
			config.Sshport = port
		case "ssh":
			if value == "" {
				continue
			}
			b, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("ssh in configuration file must be a boolean: %w", err)
			}
			config.Ssh = b
		case "release-check":
			if value == "" {
				continue
			}
			b, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("release-check in configuration file must be a boolean: %w", err)
			}
			config.ReleaseCheck = b
		default:
			return fmt.Errorf("unknown key in configuration file: %q", key)
		}
	}
	return nil
}

func PrintExampleConfig() {

	fmt.Print(`# blank value means default
#
# Idok checks if that file exists in that order:
# - ./idok.conf
# - $HOME/.config/idok/idok.conf
# - $HOME/.local/etc/idok.conf
# - /etc/idok.conf
#
# If option is given, it override the configuration file corresponding option
#
# IP or hostname of Kodi/XBMC
# (-target)
target = 

# port to connect jsonrpc
# (-targetport)
targetport = 

# Kodi/XBMC jsonrpc username and password
# (-login -password)
login = 
password = 

# local port used to serve media (ignored if you use ssh)
# (-port)
localport =

# SSH user/password (user is needed for ssh even if you sent keypair)
# (-sshuser -sshpass)
sshuser =
sshpass =

# if you changed ssh port from 22 to other
# (-sshport)
sshport = 

# force ssh usage (true or false)
# (-ssh -nossh)
ssh = 

# check for new release
release-check = false
`)
}
