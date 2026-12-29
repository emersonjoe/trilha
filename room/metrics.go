package room

import (
	"time"

	"github.com/emersonjoe/trilha"
)

// metrics are the series of one hub. A nil one counts nothing: a hub works
// without an app. No label carries a room's key, which would be a series per
// match, forever.
type metrics struct {
	open, in   *trilha.Gauge
	lost, late *trilha.Counter
	step       *trilha.Histogram
}

func newMetrics(m *trilha.Metrics, hub string) *metrics {
	return &metrics{
		open: m.Gauge("trilha_rooms_open", "Rooms open right now, by hub.", "hub").With(hub),
		in:   m.Gauge("trilha_room_members", "Members in all the rooms of a hub.", "hub").With(hub),
		lost: m.Counter("trilha_room_dropped_total", "Messages a full queue dropped, by hub.", "hub").With(hub),
		late: m.Counter("trilha_room_steps_skipped_total", "Steps a loop forgave because the machine could not keep up, by hub.", "hub").With(hub),
		step: m.Histogram("trilha_room_step_seconds", "Duration of a step of Room.Loop, in seconds, by hub.",
			[]float64{.0005, .001, .0025, .005, .01, .02, .033, .05, .1, .25}, "hub").With(hub),
	}
}

func (m *metrics) rooms(n float64) {
	if m != nil {
		m.open.Add(n)
	}
}

func (m *metrics) members(n float64) {
	if m != nil {
		m.in.Add(n)
	}
}

func (m *metrics) dropped() {
	if m != nil {
		m.lost.Inc()
	}
}

func (m *metrics) skipped(n int) {
	if m != nil {
		m.late.Add(float64(n))
	}
}

func (m *metrics) took(d time.Duration) {
	if m != nil {
		m.step.Observe(d.Seconds())
	}
}
