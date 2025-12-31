package pcd

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

const (
	BinPointDataLen = 4 * 4
)

var (
	ErrInvalidDataFormat = errors.New("invalid data format")
	ErrInvalidPointCount = errors.New("invalid point count")
)

type Bin struct {
	PointCloud
}

func DecodeBin(r io.Reader) (bin *Bin, err error) {
	bin = &Bin{
		PointCloud: PointCloud{
			Points: make([]Point, 0),
		},
	}

	data := make([]byte, BinPointDataLen)
	pointCount := 0

	for {
		n, err := io.ReadFull(r, data)
		if err != nil {
			if err == io.EOF {
				break
			}
			if err == io.ErrUnexpectedEOF {
				if pointCount == 0 {
					return nil, fmt.Errorf("%w: incomplete point data", ErrInvalidDataFormat)
				}
				break
			}
			return nil, fmt.Errorf("failed to read point data: %w", err)
		}

		if n != BinPointDataLen {
			return nil, fmt.Errorf("%w: expected %d bytes, got %d", ErrInvalidDataFormat, BinPointDataLen, n)
		}

		pointFloats := ByteSliceAsFloat32Slice(data)
		if len(pointFloats) != 4 {
			return nil, fmt.Errorf("%w: expected 4 float values", ErrInvalidDataFormat)
		}

		pt := Point{
			X: pointFloats[0],
			Y: pointFloats[1],
			Z: pointFloats[2],
			R: pointFloats[3],
		}

		if !isValidPoint(pt) {
			return nil, fmt.Errorf("%w: invalid point values at index %d", ErrInvalidDataFormat, pointCount)
		}

		bin.AddPoint(pt)
		pointCount++
	}

	if pointCount == 0 {
		return nil, fmt.Errorf("%w: no valid points found", ErrInvalidDataFormat)
	}

	return bin, nil
}

func isValidPoint(pt Point) bool {
	return !(isNan(pt.X) || isNan(pt.Y) || isNan(pt.Z) || isNan(pt.R) ||
		isInf(pt.X) || isInf(pt.Y) || isInf(pt.Z) || isInf(pt.R))
}

func isNan(f float32) bool {
	return f != f
}

func isInf(f float32) bool {
	return f > 3.4028234663852886e+38 || f < -3.4028234663852886e+38
}

func (bin *Bin) Encode(w io.Writer) error {
	if bin == nil {
		return errors.New("bin is nil")
	}

	if len(bin.Points) == 0 {
		return ErrInvalidPointCount
	}

	for _, pt := range bin.Points {
		data := make([]byte, BinPointDataLen)
		binary.LittleEndian.PutUint32(data[0:4], math.Float32bits(pt.X))
		binary.LittleEndian.PutUint32(data[4:8], math.Float32bits(pt.Y))
		binary.LittleEndian.PutUint32(data[8:12], math.Float32bits(pt.Z))
		binary.LittleEndian.PutUint32(data[12:16], math.Float32bits(pt.R))

		if _, err := w.Write(data); err != nil {
			return fmt.Errorf("failed to write point data: %w", err)
		}
	}

	return nil
}

func (bin *Bin) ToPcd() (*Pcd, error) {
	if bin == nil {
		return nil, errors.New("bin is nil")
	}

	if len(bin.Points) == 0 {
		return nil, ErrInvalidPointCount
	}

	return &Pcd{
		PointCloud: bin.PointCloud,
	}, nil
}

func (bin *Bin) Clone() *Bin {
	if bin == nil {
		return nil
	}

	return &Bin{
		PointCloud: PointCloud{
			Points: append([]Point{}, bin.Points...),
		},
	}
}

func (bin *Bin) IsValid() bool {
	return bin != nil && len(bin.Points) > 0
}

func (bin *Bin) SaveToFile(filename string) error {
	if bin == nil {
		return errors.New("bin is nil")
	}

	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	return bin.Encode(f)
}

func LoadBinFromFile(filename string) (*Bin, error) {
	if filename == "" {
		return nil, errors.New("filename cannot be empty")
	}

	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	bin, err := DecodeBin(f)
	if err != nil {
		return nil, fmt.Errorf("failed to decode bin file: %w", err)
	}

	return bin, nil
}

func (bin *Bin) GetPointCount() int {
	if bin == nil {
		return 0
	}
	return len(bin.Points)
}

func (bin *Bin) GetDataSize() int {
	return len(bin.Points) * BinPointDataLen
}
