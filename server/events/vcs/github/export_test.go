// Copyright 2026 The Atlantis Authors
// SPDX-License-Identifier: Apache-2.0

package github

import "time"

// SetMergeAsyncPollInterval sets the interval between polls of an asynchronous
// merge and returns a function that restores it.
func SetMergeAsyncPollInterval(interval time.Duration) func() {
	previous := mergeAsyncPollInterval
	mergeAsyncPollInterval = interval
	return func() { mergeAsyncPollInterval = previous }
}
