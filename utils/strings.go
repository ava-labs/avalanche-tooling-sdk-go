// Copyright (C) 2025, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.
package utils

import (
	"strings"
)

// Removes the leading 0x/0X part of a hexadecimal string representation
func TrimHexa(s string) string {
	if after, ok := strings.CutPrefix(s, "0x"); ok {
		return after
	}
	if after, ok := strings.CutPrefix(s, "0X"); ok {
		return after
	}
	return s
}
