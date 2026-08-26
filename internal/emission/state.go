package emission

import "time"

type Sample interface {
	Timestamp() time.Time
	SequenceNumber() uint64
	BatchID() string
}

type Reading struct {
	Sequence   uint64    `json:"sequence"`
	Batch      string    `json:"batch"`
	CapturedAt time.Time `json:"captured_at"`
	ReceivedAt time.Time `json:"received_at"`
	SO2        float64   `json:"so2"`
	NOx        float64   `json:"nox"`
	Dust       float64   `json:"dust"`
}

func (r *Reading) Timestamp() time.Time {
	return r.CapturedAt
}

func (r *Reading) SequenceNumber() uint64 {
	return r.Sequence
}

func (r *Reading) BatchID() string {
	return r.Batch
}

type AnalyzerFrame struct {
	Heartbeat bool
	Sequence  uint64
	Batch     string
	Captured  time.Time
	Received  time.Time
	SO2       float64
	NOx       float64
	Dust      float64
}

func Decode(frame AnalyzerFrame) Sample {
	if frame.Heartbeat {
		var reading *Reading
		return reading
	}
	return &Reading{
		Sequence:   frame.Sequence,
		Batch:      frame.Batch,
		CapturedAt: frame.Captured.UTC(),
		ReceivedAt: frame.Received.UTC(),
		SO2:        frame.SO2,
		NOx:        frame.NOx,
		Dust:       frame.Dust,
	}
}
