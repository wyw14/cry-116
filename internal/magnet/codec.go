package magnet

import (
	"encoding/binary"
	"errors"
	"math"
)

type ProtocolReadback struct {
	Name      string  `json:"name"`
	MilliAmps int32   `json:"milliamps"`
	Amps      float64 `json:"amps"`
}

func DecodeReadback(name string, frame []byte) (ProtocolReadback, error) {
	if name == "" {
		return ProtocolReadback{}, errors.New("magnet name is required")
	}
	if len(frame) != 4 {
		return ProtocolReadback{}, errors.New("invalid current frame")
	}
	raw := int32(binary.BigEndian.Uint32(frame))
	return ProtocolReadback{Name: name, MilliAmps: raw, Amps: float64(raw) / 1000}, nil
}

func EncodeReadback(milliAmps int32) []byte {
	frame := make([]byte, 4)
	binary.BigEndian.PutUint32(frame, uint32(milliAmps))
	return frame
}

func NormalizeReadbacks(frames map[string][]byte) (map[string]float64, error) {
	result := map[string]float64{}
	for name, frame := range frames {
		readback, err := DecodeReadback(name, frame)
		if err != nil {
			return nil, err
		}
		if math.IsNaN(readback.Amps) || math.IsInf(readback.Amps, 0) {
			return nil, errors.New("invalid normalized current")
		}
		result[name] = readback.Amps
	}
	return result, nil
}
