package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

const Letters string = "АБВГДЕЁЖЗИКЛМНОПРСТУФХЦШЩЪЬЫЭЮЯабвгдеёжзиклмнопрстуфхцшщъьэюя"

func CheckStr(str string) (string, error) {
	str = strings.TrimSpace(str)

	if str == "" {
		return "", errors.New("input an empty string")
	}

	textStr := strings.ContainsAny(str, Letters)
	morseStr := onlyMorse(str)

	if textStr && morseStr {
		return "", errors.New("mixed format")
	}

	if morseStr {
		return morse.ToText(str), nil
	}

	if textStr {
		return morse.ToMorse(str), nil
	}

	return "", errors.New("unknown format")

}

func onlyMorse(str string) bool {
	for _, symbol := range str {
		switch symbol {
		case '-', '.', ' ', '\n', '\t':
		default:
			return false
		}
	}

	return true
}
