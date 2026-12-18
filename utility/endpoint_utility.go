package utility

import (
	"fmt"
	"net"
	"strconv"
)

func GetEndpoint(bindEndpoint string) (string, int, error) {
	_, portStr, err := net.SplitHostPort(bindEndpoint)
	if err != nil {
		return "", 0, err
	}

	// 将端口字符串转为整数
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, err
	}

	ip, err := GetIntranetIP()
	if err != nil {
		return "", 0, err
	}
	return ip, port, nil
}

func GetIntranetIP() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range ifaces {
		// 网卡未启用，跳过
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		// 回环网卡，跳过
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil {
				continue
			}
			if ip.IsLoopback() {
				continue
			}
			return ip.String(), nil
		}
	}

	return "", fmt.Errorf("The internal network IP could not be found at present.")
}
