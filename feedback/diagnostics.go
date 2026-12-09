package feedback

import "time"

// The lines `agni serve --diagnostics` writes, one JSON object to a line (agni issue 2123). A team
// running agni serve sizes its pods from them without sending us a design. As in the Profile, every
// field is a count, a byte size, a duration, a number or a value from a fixed vocabulary here, so no
// design's text can get into a line however it is filled.

// DiagKind says which of the two lines a line is.
type DiagKind string

// An interval line is the whole server at the end of one interval. A design line is one design that
// a request touched during it.
const (
	DiagInterval DiagKind = "interval"
	DiagDesign   DiagKind = "design"
)

// IntervalLine is the server's memory and design cache at the end of one interval.
type IntervalLine struct {
	Kind DiagKind `json:"kind"`
	// Time is the end of the interval, in Unix seconds.
	Time int64 `json:"time"`
	// Interval is how long the interval ran, and Uptime how long the server has.
	Interval time.Duration `json:"interval_ns"`
	Uptime   time.Duration `json:"uptime_ns"`
	// IdleLive is the live heap as the server started, before it opened anything. Live is the heap
	// the last collection left, so it counts the idle server too.
	IdleLive int64 `json:"idle_live_bytes"`
	Live     int64 `json:"live_bytes"`
	// Peak is the most memory the runtime held from the OS at any sample in the interval, as a pod's
	// limit would count it.
	Peak int64 `json:"peak_bytes"`
	// CPU is the CPU time the process used over the interval, user and system together, as the OS
	// counts it, or 0 where it will not say (agni issue 2237).
	CPU time.Duration `json:"cpu_ns"`
	// CacheHeld is what the kept reads hold by estimate, against CacheBudget
	// (--design-cache-bytes). A budget of 0 bounds nothing.
	CacheHeld   int64 `json:"cache_held_bytes"`
	CacheBudget int64 `json:"cache_budget_bytes"`
	// PartsHeld is what the server's store of board parts holds in memory, measured (agni issue
	// 2237). It is apart from CacheHeld, and the budget does not count it.
	PartsHeld int64 `json:"parts_held_bytes"`
	// Evictions and Refusals count, over the interval, the kept reads dropped to make room and the
	// reads refused with resource_exhausted because they could not fit.
	Evictions int64 `json:"evictions"`
	Refusals  int64 `json:"refusals"`
	// Requests counts the interval's requests, and Designs the designs they touched, one design line
	// each.
	Requests int `json:"requests"`
	Designs  int `json:"designs"`
}

// DesignLine is one design over one interval: its shape, what the server keeps of it, and what its
// requests cost.
type DesignLine struct {
	Kind DiagKind `json:"kind"`
	Time int64    `json:"time"`
	// Design names the design by a keyed hash of where it lives, cut to 48 bits so any JSON reader
	// holds it exactly. Replicas given one key (--diagnostics-key-file) give a design one number, so
	// their lines join. Without the key the number says nothing about the design.
	Design uint64 `json:"design"`
	// FirstRead marks the interval in which this server first read the design.
	FirstRead bool `json:"first_read,omitempty"`
	// Inputs are the files the server's kept reads of the design touched, by tier. A tier not read
	// yet counts nothing.
	Inputs Inputs `json:"inputs"`
	// Sheets, Parts, Nets and Pins count the kept design read, zero until the server has read it.
	Sheets int `json:"sheets"`
	Parts  int `json:"parts"`
	Nets   int `json:"nets"`
	Pins   int `json:"pins"`
	// Board is the kept board read's shape, nil until the server has read the board.
	Board *BoardShape `json:"board,omitempty"`
	// Held is what the design's kept reads hold by estimate, the bytes the cache's budget counts and
	// evicts by.
	Held int64 `json:"held_bytes"`
	// Viewers counts the distinct snapshots that asked for the design in the interval.
	Viewers int        `json:"viewers"`
	Steps   []DiagStep `json:"steps"`
}

// DiagStep is one viewer step's requests for a design over one interval.
type DiagStep struct {
	Step     ViewerStep    `json:"step"`
	Requests int           `json:"requests"`
	Failed   int           `json:"failed"`
	Total    time.Duration `json:"total_ns"`
	Slowest  time.Duration `json:"slowest_ns"`
	// Built, Restored and Kept count the step's cached reads by the tier that answered them, as in a
	// ProfileStep.
	Built    int `json:"built"`
	Restored int `json:"restored"`
	Kept     int `json:"kept"`
	// BuiltLayers names the cache layers the step built, such as "parse" or "packedboardkeys", once
	// each in order (agni issue 2309). A layer outside CacheKindOf's list reads as "other", so the
	// line still names no design. A step that built nothing has none.
	BuiltLayers []CacheKind `json:"built_layers,omitempty"`
}
