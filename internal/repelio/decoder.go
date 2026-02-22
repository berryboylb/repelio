package repelio

import (
	"encoding/base64"
	"errors"
)

func decodeBase64(content string) (string, error) {
	// decode the content
	decodedContent, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return "", errors.New("Error decoding content: " + err.Error())
	}

	// return data
	return string(decodedContent), nil
}

func decodeContent(content string, encoding string) (string, error) {

	switch encoding {
	case "base64":
		return decodeBase64(content)
	default:
		return "", errors.New("Unknown encoding")
	}

}
