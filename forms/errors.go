package forms

import (
	"encoding/json"
)

type ValidationMessages map[string]map[string]string

const DefaultMessage = "Something went wrong, please try again later"

func Translate(err error, messages ValidationMessages) string {
	if _, ok := err.(*json.UnmarshalTypeError); ok {
		return DefaultMessage
	}

	return "Invalid request"
}
