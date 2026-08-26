package journal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"sync"
	"time"
)

type RecordWriter struct {
	writer io.Writer
	mu     sync.Mutex
}

type DoseLedger struct {
	mu     sync.Mutex
	stream io.ReadWriteSeeker
	writer *RecordWriter
	closer io.Closer
	once   sync.Once
}

func NewDoseLedger(stream io.ReadWriteSeeker) *DoseLedger {
	ledger := &DoseLedger{stream: stream, writer: NewRecordWriter(stream)}
	if closer, ok := stream.(io.Closer); ok {
		ledger.closer = closer
	}
	return ledger
}

func (l *DoseLedger) Append(feederID string, rate float64, at time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := l.stream.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	return l.writer.WriteRecord(EncodeDose(feederID, rate, at))
}

func (l *DoseLedger) Recover() ([]DoseRecord, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := l.stream.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	records, err := ReadRecords(l.stream)
	if _, seekErr := l.stream.Seek(0, io.SeekEnd); seekErr != nil {
		return records, errors.Join(err, seekErr)
	}
	return records, err
}

func (l *DoseLedger) Close() error {
	var result error
	l.once.Do(func() {
		if l.closer != nil {
			result = l.closer.Close()
		}
	})
	return result
}

func NewRecordWriter(writer io.Writer) *RecordWriter {
	return &RecordWriter{writer: writer}
}

func (w *RecordWriter) WriteRecord(payload []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(payload)))
	framed := append(header, payload...)
	for len(framed) > 0 {
		written, err := w.writer.Write(framed)
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
		framed = framed[written:]
	}
	return nil
}

func EncodeDose(feederID string, rate float64, at time.Time) []byte {
	buffer := bytes.NewBuffer(make([]byte, 0, 64))
	binary.Write(buffer, binary.BigEndian, uint16(len(feederID)))
	buffer.WriteString(feederID)
	binary.Write(buffer, binary.BigEndian, math.Float64bits(rate))
	binary.Write(buffer, binary.BigEndian, at.UTC().UnixNano())
	return buffer.Bytes()
}

type DoseRecord struct {
	FeederID string    `json:"feeder_id"`
	Rate     float64   `json:"rate"`
	At       time.Time `json:"at"`
}

func DecodeDose(payload []byte) (DoseRecord, error) {
	reader := bytes.NewReader(payload)
	var size uint16
	if err := binary.Read(reader, binary.BigEndian, &size); err != nil {
		return DoseRecord{}, err
	}
	name := make([]byte, size)
	if _, err := io.ReadFull(reader, name); err != nil {
		return DoseRecord{}, err
	}
	var rateBits uint64
	if err := binary.Read(reader, binary.BigEndian, &rateBits); err != nil {
		return DoseRecord{}, err
	}
	var timestamp int64
	if err := binary.Read(reader, binary.BigEndian, &timestamp); err != nil {
		return DoseRecord{}, err
	}
	if reader.Len() != 0 {
		return DoseRecord{}, fmt.Errorf("dose record has %d trailing bytes", reader.Len())
	}
	return DoseRecord{FeederID: string(name), Rate: math.Float64frombits(rateBits), At: time.Unix(0, timestamp).UTC()}, nil
}

func ReadRecords(reader io.Reader) ([]DoseRecord, error) {
	result := make([]DoseRecord, 0)
	for {
		header := make([]byte, 4)
		_, err := io.ReadFull(reader, header)
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		if err != nil {
			return result, fmt.Errorf("reagent record truncated: %w", err)
		}
		size := binary.BigEndian.Uint32(header)
		if size > 1024*1024 {
			return result, fmt.Errorf("reagent record too large: %d", size)
		}
		payload := make([]byte, size)
		if _, err := io.ReadFull(reader, payload); err != nil {
			return result, fmt.Errorf("reagent record truncated: %w", err)
		}
		record, err := DecodeDose(payload)
		if err != nil {
			return result, err
		}
		result = append(result, record)
	}
}
