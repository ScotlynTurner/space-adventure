package storyurl

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
)

// Reference encodes a database ID as a URL segment.
func Reference(id int16) string {
	var data [2]byte
	binary.BigEndian.PutUint16(data[:], uint16(id))
	return base64.RawURLEncoding.EncodeToString(data[:])
}

// ParseReference accepts only canonical references for positive IDs.
func ParseReference(ref string) (int16, error) {
	data, err := base64.RawURLEncoding.Strict().DecodeString(ref)
	if err == nil && len(ref) == 3 && len(data) == 2 {
		id := int16(binary.BigEndian.Uint16(data))
		if id > 0 {
			return id, nil
		}
	}
	return 0, errors.New("invalid story URL reference")
}
