package ui

import "time"

// Wake only when the earliest abandoned keystore preparation expires.
func (o *orchardLink) scheduleExpiry() {
	if o.expiry != nil {
		o.expiry.Stop()
		o.expiry = nil
	}
	var next time.Time
	for _, entry := range o.imports {
		if next.IsZero() || entry.expires.Before(next) {
			next = entry.expires
		}
	}
	if next.IsZero() || o.root.app == nil {
		return
	}
	o.expiry = time.AfterFunc(time.Until(next), func() {
		o.root.app.Post(func() { o.expire(time.Now()) })
	})
}

func (o *orchardLink) expire(now time.Time) {
	o.dropExpiredImports(now)
	o.scheduleExpiry()
}
