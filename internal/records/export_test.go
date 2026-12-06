package records

import "time"

// SetLeaseClock sets the clock l reads, for a test that runs a lease's time out.
func SetLeaseClock(l *Lease, now func() time.Time) { l.now = now }
