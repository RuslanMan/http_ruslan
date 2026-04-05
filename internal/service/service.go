package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DecodeFunc(input string) (string, error) {
	for _, obj := range input {
		switch obj {
		case '.', '-', ' ', '/':
			continue
		default:
			return morse.ToMorse(input), nil
		}
	}
	return morse.ToText(input), nil
}
