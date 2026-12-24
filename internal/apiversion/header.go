// SPDX-License-Identifier: MIT
// Shared Go SDK component. See LICENSE.

package apiversion

import "time"

const (
	Header  = "Ukku-Version"
	Initial = "2026-12-12"
)

func Valid(value string) bool {
	day, err := time.Parse(time.DateOnly, value)
	return err == nil && day.Format(time.DateOnly) == value
}
