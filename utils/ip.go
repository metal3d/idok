package utils

import (
	"errors"
	"net"
	"strconv"
)

// return the local ip that the system uses to reach kodi
// "Dialing" in UDP only makes a route lookup, no packet is sent.
// IPv4 only, as the local server listens on 0.0.0.0
func GetLocalInterfaceIP() (string, error) {
	addr := net.JoinHostPort(GlobalConfig.Target, strconv.Itoa(GlobalConfig.Targetport))
	conn, err := net.Dial("udp4", addr)
	if err != nil {
		return "", errors.New("Unable to get local ip: " + err.Error())
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String(), nil
}
