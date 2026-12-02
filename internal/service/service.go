package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func IdentifyString(data string) (string, error) {
	isNotMorse := func(r rune) bool {
		return r != '-' && r != '.' && r != ' ' && r != '\n' && r != '\r'
	}

	data = strings.TrimSpace(data)
	if len(data) == 0 {
		return "", errors.New("service: empty data")
	}

	if strings.ContainsFunc(data, isNotMorse) {
		return morse.ToMorse(data), nil
	}
	text := morse.ToText(data)
	return text, nil
}
