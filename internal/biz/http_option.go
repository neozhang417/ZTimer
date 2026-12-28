package biz

import "time"

type Option func(*JSONClient)

func WithTimeout(duration time.Duration) Option {
	if duration <= 0 {
		duration = defaultTimeoutDuration
	}
	return func(j *JSONClient) {
		j.timeoutDuration = duration
	}
}

func WithReadLimitBytes(limit int64) Option {
	if limit <= 0 {
		limit = defaultReadLimitBytes
	}

	return func(j *JSONClient) {
		j.readLimitBytes = limit
	}
}
