package init

import (
	"errors"
	"strings"
)

func isValidName(projectName *string) error {

	if projectName == nil {
		return errors.New("project name cannot be empty")
	}

	if strings.TrimSpace(*projectName) == "" {
		return errors.New("project name cannot be empty")
	}

	return nil
}

func isValidPort(portNumber int) error {

	if portNumber > 65535 || portNumber < 1 {
		return errors.New("port number must be between 1 and 65535")
	}

	return nil
}
