package model

import (
	"fmt"

	"github.com/google/uuid"
)

type ID string

func NewID(prefix string) ID {
	return ID(prefix + "-" + uuid.NewString())
}

func ParseID(value string) (ID, error) {
	if len(value) < 38 {
		return "", fmt.Errorf("invalid identifier %q", value)
	}
	return ID(value), nil
}

func (id ID) String() string {
	return string(id)
}
