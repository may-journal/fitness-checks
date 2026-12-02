package textfile

import (
	"bytes"
	"encoding/binary"
	"unicode/utf16"
)

// utf16Order returns the byte order of data when it opens with a UTF-16 byte order mark, else nil.
func utf16Order(data []byte) binary.ByteOrder {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return binary.BigEndian
	}
	return nil
}

// asUTF8 returns data as UTF-8 when a byte order mark says it is UTF-16, the old default of `.strings` files.
func asUTF8(data []byte) []byte {
	order := utf16Order(data)
	if order == nil {
		return data
	}
	units := make([]uint16, 0, len(data)/2)
	for i := 2; i+1 < len(data); i += 2 {
		units = append(units, order.Uint16(data[i:]))
	}
	return []byte(string(utf16.Decode(units)))
}
