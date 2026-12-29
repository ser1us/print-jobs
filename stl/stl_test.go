package stl

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"
)

// tetrahedron has a volume of 36000 mm³ and sits away from the origin.
var tetrahedron = func() [][3][3]float32 {
	a, b, c, d := [3]float32{100, 100, 5}, [3]float32{160, 100, 5}, [3]float32{100, 160, 5}, [3]float32{100, 100, 65}

	return [][3][3]float32{{a, c, b}, {a, b, d}, {a, d, c}, {b, c, d}}
}()

func binaryFile(header string, count int) []byte {
	var out bytes.Buffer
	out.WriteString(header + strings.Repeat(" ", 80-len(header)))
	_ = binary.Write(&out, binary.LittleEndian, uint32(count))
	for _, facet := range tetrahedron {
		_ = binary.Write(&out, binary.LittleEndian, [3]float32{})
		_ = binary.Write(&out, binary.LittleEndian, facet)
		out.Write([]byte{0, 0})
	}

	return out.Bytes()
}

func textFile() []byte {
	var out strings.Builder
	out.WriteString("solid tetra\r\n")
	for _, facet := range tetrahedron {
		out.WriteString("  facet normal 0 0 0\r\n    outer loop\r\n")
		for _, v := range facet {
			fmt.Fprintf(&out, "      vertex %e %g %g\r\n", v[0], v[1], v[2])
		}
		out.WriteString("    endloop\r\n  endfacet\r\n")
	}
	out.WriteString("endsolid tetra\r\n")

	return []byte(out.String())
}

func TestReadsBinaryAndText(t *testing.T) {
	for name, file := range map[string][]byte{
		"binary":                     binaryFile("exported", 4),
		"binary that says solid":     binaryFile("solid tetra", 4),
		"binary with trailing bytes": append(binaryFile("exported", 4), 1, 2, 3),
		"text":                       textFile(),
	} {
		model, err := Read(bytes.NewReader(file), int64(len(file)))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if math.Abs(model.Volume-36000) > 0.01 || model.Size != [3]float64{60, 60, 60} {
			t.Errorf("%s: volume %v, size %v", name, model.Volume, model.Size)
		}
		if len(model.Triangles) != 36 || len(model.Slots) != 1 || model.Slots[0].Triangles != 4 {
			t.Errorf("%s: %d numbers, slots %+v", name, len(model.Triangles), model.Slots)
		}
	}
}

func TestRejectsBrokenFiles(t *testing.T) {
	notANumber := binaryFile("exported", 4)
	binary.LittleEndian.PutUint32(notANumber[96:], math.Float32bits(float32(math.NaN())))

	for name, file := range map[string][]byte{
		"empty":         {},
		"other":         []byte("hello"),
		"cut off":       binaryFile("exported", 4)[:200],
		"huge count":    binaryFile("exported", math.MaxInt32),
		"not a number":  notANumber,
		"no triangles":  []byte("solid nothing\nendsolid nothing\n"),
		"text cut off":  textFile()[:180],
		"infinite text": bytes.Replace(textFile(), []byte("1.000000e+02"), []byte("inf"), 1),
	} {
		if _, err := Read(bytes.NewReader(file), int64(len(file))); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
