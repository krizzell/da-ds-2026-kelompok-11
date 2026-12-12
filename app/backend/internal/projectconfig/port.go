package projectconfig

import (
	"errors"
	"strconv"
)

func Port(cfg map[string]string) (int, error) {
	value := cfg["HKBP_BACKEND_PORT"]
	if value == "" {
		return 8083, nil
	}
	port, err := strconv.Atoi(value)
	if err != nil || port < 1024 || port > 65535 || port == 8081 {
		return 0, errors.New("HKBP_BACKEND_PORT tidak valid")
	}
	return port, nil
}
