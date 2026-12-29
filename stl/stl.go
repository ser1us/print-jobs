// Package stl reads STL files, both binary and text. STL has no units or colours, so everything
// is taken as millimetres and one filament.
package stl

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"app/threemf"
)

const (
	maxTriangles = 3_000_000
	headerBytes  = 84
	facetBytes   = 50
)

var ErrTooComplex = errors.New("stl: the model is too large or complex")

type vector [3]float64

func Read(file io.ReaderAt, size int64) (*threemf.Model, error) {
	m := newMeasurer()
	body := io.NewSectionReader(file, 0, size)

	var header [headerBytes]byte
	count := int64(0)
	if _, err := file.ReadAt(header[:], 0); err == nil {
		count = int64(binary.LittleEndian.Uint32(header[80:]))
	}
	// Some binary files start with "solid" like text ones do, so the length decides.
	read := readText
	if count > 0 && size >= headerBytes+count*facetBytes {
		read = func(body io.Reader, m *measurer) error { return readBinary(body, count, m) }
	}
	if err := read(body, m); err != nil {
		return nil, err
	}

	return m.model()
}

func readBinary(body io.Reader, count int64, m *measurer) error {
	if count > maxTriangles {
		return ErrTooComplex
	}
	buffered := bufio.NewReaderSize(body, 1<<16)
	if _, err := buffered.Discard(headerBytes); err != nil {
		return fmt.Errorf("stl: read header: %w", err)
	}

	m.triangles = make([]float32, 0, count*9)
	var facet [facetBytes]byte
	for range count {
		if _, err := io.ReadFull(buffered, facet[:]); err != nil {
			return fmt.Errorf("stl: read facet: %w", err)
		}
		var corners [3]vector
		for i := range 9 {
			// The first 12 bytes are the normal, which the corners already give.
			bits := binary.LittleEndian.Uint32(facet[12+i*4:])
			corners[i/3][i%3] = float64(math.Float32frombits(bits))
		}
		if err := m.add(corners); err != nil {
			return err
		}
	}

	return nil
}

func readText(body io.Reader, m *measurer) error {
	lines := bufio.NewScanner(body)
	if !lines.Scan() || !strings.HasPrefix(strings.ToLower(strings.TrimSpace(lines.Text())), "solid") {
		return errors.New("stl: not an STL file")
	}

	var corners [3]vector
	seen, closed := 0, false
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 0 {
			continue
		}
		switch strings.ToLower(fields[0]) {
		case "solid":
			closed = false
		case "endsolid":
			closed = true
		case "vertex":
			if len(fields) != 4 || seen == 3 {
				return errors.New("stl: malformed vertex")
			}
			for axis, field := range fields[1:] {
				value, err := strconv.ParseFloat(field, 64)
				if err != nil {
					return fmt.Errorf("stl: vertex: %w", err)
				}
				corners[seen][axis] = value
			}
			seen++
		case "endfacet":
			if seen != 3 {
				return errors.New("stl: a facet needs three corners")
			}
			if err := m.add(corners); err != nil {
				return err
			}
			seen = 0
		}
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("stl: read text: %w", err)
	}
	if seen != 0 || !closed {
		return errors.New("stl: the file is cut off")
	}

	return nil
}

type measurer struct {
	triangles    []float32
	volume, area float64
	low, high    vector
	origin       vector
}

func newMeasurer() *measurer {
	inf := math.Inf(1)

	return &measurer{low: vector{inf, inf, inf}, high: vector{-inf, -inf, -inf}}
}

func (m *measurer) add(corners [3]vector) error {
	if len(m.triangles) >= maxTriangles*9 {
		return ErrTooComplex
	}
	if len(m.triangles) == 0 {
		m.origin = corners[0]
	}

	for _, corner := range corners {
		for axis, value := range corner {
			if math.IsNaN(value) || math.Abs(value) > math.MaxFloat32 {
				return errors.New("stl: a coordinate isn't a usable number")
			}
			m.low[axis] = min(m.low[axis], value)
			m.high[axis] = max(m.high[axis], value)
			m.triangles = append(m.triangles, float32(value))
		}
	}

	p, q, s := corners[0].minus(m.origin), corners[1].minus(m.origin), corners[2].minus(m.origin)
	m.volume += p.dot(q.cross(s)) / 6
	normal := q.minus(p).cross(s.minus(p))
	m.area += math.Sqrt(normal.dot(normal)) / 2

	return nil
}

func (m *measurer) model() (*threemf.Model, error) {
	if m.area == 0 {
		return nil, errors.New("stl: the file has no printable geometry")
	}
	size := m.high.minus(m.low)

	return &threemf.Model{
		Triangles: m.triangles,
		Slots:     []threemf.Slot{{Triangles: len(m.triangles) / 9, Share: 1}},
		Volume:    math.Abs(m.volume),
		Area:      m.area,
		Size:      size,
		Largest:   [3]float64{max(size[0], size[1]), min(size[0], size[1]), size[2]},
	}, nil
}

func (v vector) minus(w vector) vector { return vector{v[0] - w[0], v[1] - w[1], v[2] - w[2]} }

func (v vector) dot(w vector) float64 { return v[0]*w[0] + v[1]*w[1] + v[2]*w[2] }

func (v vector) cross(w vector) vector {
	return vector{v[1]*w[2] - v[2]*w[1], v[2]*w[0] - v[0]*w[2], v[0]*w[1] - v[1]*w[0]}
}
