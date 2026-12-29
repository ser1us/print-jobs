// Package threemf reads the printable geometry out of 3MF files.
package threemf

import (
	"archive/zip"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	maxTriangles  = 3_000_000
	maxVertices   = 3_000_000
	maxXMLBytes   = 1 << 30
	maxObjects    = 20_000
	maxDepth      = 16
	maxSlots      = 32
	maxPaintDepth = 24
	rootModel     = "/3D/3dmodel.model"
)

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}`)

var ErrTooComplex = errors.New("threemf: the model is too large or complex")

// Model is the merged geometry of everything on the build plates, in millimetres.
type Model struct {
	// Triangles is grouped by slot, in the order of Slots.
	Triangles []float32
	Slots     []Slot
	Volume    float64
	Area      float64
	Size      [3]float64
	// Largest is the size of the biggest object on its own, with the longer side first.
	Largest [3]float64
	// SlicedGrams and SlicedSeconds are zero unless a slicer stored them in the file.
	SlicedGrams   float64
	SlicedSeconds float64
}

// Slot is one filament of the model, with its share of the material. Color is empty when the
// file doesn't name one.
type Slot struct {
	Color     string
	Triangles int
	Share     float64
}

func Read(file io.ReaderAt, size int64) (*Model, error) {
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return nil, fmt.Errorf("threemf: open archive: %w", err)
	}

	r := reader{
		files:     map[string]*zip.File{},
		parts:     map[string]*part{},
		skipped:   map[int]bool{},
		extruders: map[int]int{},
		remaining: maxXMLBytes,
	}
	for _, entry := range archive.File {
		r.files[partPath(entry.Name)] = entry
	}

	if err := r.readSlicerSettings(); err != nil {
		return nil, err
	}

	root, err := r.part(rootModel)
	if err != nil {
		return nil, err
	}

	b := builder{reader: &r, slots: map[int]*slotMesh{}}
	for _, item := range root.items {
		b.item = emptyBox()
		if err := b.add(cmpPath(item.path, rootModel), item.object, item.transform, 1, 0); err != nil {
			return nil, err
		}
		b.finishItem()
	}
	if b.count == 0 {
		return nil, errors.New("threemf: the file has no printable geometry")
	}

	model := b.measure()
	model.SlicedGrams, model.SlicedSeconds = r.sliceResult()
	b.group(model, r.colors())

	return model, nil
}

// WriteMesh writes the triangles as little-endian float32 positions, nine per triangle.
func (m *Model) WriteMesh(w io.Writer) error {
	return binary.Write(w, binary.LittleEndian, m.Triangles)
}

type matrix [12]float64

var identity = matrix{1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0}

func (m matrix) apply(v [3]float64) [3]float64 {
	return [3]float64{
		v[0]*m[0] + v[1]*m[3] + v[2]*m[6] + m[9],
		v[0]*m[1] + v[1]*m[4] + v[2]*m[7] + m[10],
		v[0]*m[2] + v[1]*m[5] + v[2]*m[8] + m[11],
	}
}

// then returns the transform that applies m first and next second.
func (m matrix) then(next matrix) matrix {
	var out matrix
	for row := range 4 {
		for col := range 3 {
			out[row*3+col] = m[row*3]*next[col] + m[row*3+1]*next[3+col] + m[row*3+2]*next[6+col]
			if row == 3 {
				out[row*3+col] += next[9+col]
			}
		}
	}

	return out
}

type reference struct {
	path      string
	object    int
	transform matrix
}

type object struct {
	printable bool
	vertices  [][3]float64
	triangles [][3]uint32
	// painted holds the slot painted on each triangle, or 0 for the object's own.
	painted    []uint8
	components []reference
}

type part struct {
	scale   float64
	objects map[int]*object
	items   []reference
}

type reader struct {
	files     map[string]*zip.File
	parts     map[string]*part
	skipped   map[int]bool
	extruders map[int]int
	remaining int64
	vertices  int
	triangles int
	objects   int
}

func (r *reader) open(name string) (io.ReadCloser, error) {
	file, ok := r.files[partPath(name)]
	if !ok {
		return nil, fmt.Errorf("threemf: %s is missing from the file", name)
	}

	return file.Open()
}

func (r *reader) part(name string) (*part, error) {
	name = partPath(name)
	if loaded, ok := r.parts[name]; ok {
		return loaded, nil
	}

	body, err := r.open(name)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	limited := &io.LimitedReader{R: body, N: r.remaining + 1}
	loaded, err := r.decode(limited)
	r.remaining = limited.N - 1
	if r.remaining < 0 {
		return nil, ErrTooComplex
	}
	if err != nil {
		return nil, fmt.Errorf("threemf: read %s: %w", name, err)
	}
	r.parts[name] = loaded

	return loaded, nil
}

func (r *reader) decode(body io.Reader) (*part, error) {
	loaded := &part{scale: 1, objects: map[int]*object{}}
	decoder := xml.NewDecoder(body)
	var current *object

	for {
		token, err := decoder.RawToken()
		if err == io.EOF {
			return loaded, nil
		}
		if err != nil {
			return nil, err
		}

		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		switch element.Name.Local {
		case "model":
			if loaded.scale, err = unitScale(attribute(element, "unit")); err != nil {
				return nil, err
			}
		case "object":
			id, err := strconv.Atoi(attribute(element, "id"))
			if err != nil {
				return nil, fmt.Errorf("object id: %w", err)
			}
			if r.objects++; r.objects > maxObjects {
				return nil, ErrTooComplex
			}
			kind := attribute(element, "type")
			current = &object{printable: kind == "" || kind == "model"}
			loaded.objects[id] = current
		case "vertex":
			if current == nil {
				continue
			}
			if r.vertices++; r.vertices > maxVertices {
				return nil, ErrTooComplex
			}
			var vertex [3]float64
			for axis, name := range [3]string{"x", "y", "z"} {
				if vertex[axis], err = finite(attribute(element, name)); err != nil {
					return nil, err
				}
			}
			current.vertices = append(current.vertices, vertex)
		case "triangle":
			if current == nil {
				continue
			}
			if r.triangles++; r.triangles > maxTriangles {
				return nil, ErrTooComplex
			}
			var corners [3]uint32
			for i, name := range [3]string{"v1", "v2", "v3"} {
				index, err := strconv.ParseUint(attribute(element, name), 10, 32)
				if err != nil {
					return nil, fmt.Errorf("triangle: %w", err)
				}
				corners[i] = uint32(index)
			}
			current.triangles = append(current.triangles, corners)
			current.painted = append(current.painted, paintedSlot(cmp.Or(
				attribute(element, "paint_color"), attribute(element, "mmu_segmentation"),
			)))
		case "component", "item":
			target, err := parseReference(element)
			if err != nil {
				return nil, err
			}
			if element.Name.Local == "item" {
				if attribute(element, "printable") != "0" {
					loaded.items = append(loaded.items, target)
				}
			} else if current != nil {
				current.components = append(current.components, target)
			}
		}
	}
}

// readSlicerSettings finds which filament each part uses, and the modifier, negative and support
// parts that Bambu Studio and OrcaSlicer store as ordinary objects but don't print.
func (r *reader) readSlicerSettings() error {
	current := 0

	return r.eachElement("/Metadata/model_settings.config", func(element xml.StartElement) {
		switch element.Name.Local {
		case "object", "part":
			current, _ = strconv.Atoi(attribute(element, "id"))
			if subtype := attribute(element, "subtype"); subtype != "" && subtype != "normal_part" {
				r.skipped[current] = true
			}
		case "plate":
			current = 0
		case "metadata":
			if attribute(element, "key") != "extruder" {
				return
			}
			if slot, err := strconv.Atoi(attribute(element, "value")); err == nil && slot > 0 && slot <= maxSlots {
				r.extruders[current] = slot
			}
		}
	})
}

// colors returns the project's filament colours, so slot 1 is the first.
func (r *reader) colors() []string {
	body, err := r.open("/Metadata/project_settings.config")
	if err != nil {
		return nil
	}
	defer body.Close()

	var settings struct {
		Colors []string `json:"filament_colour"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 8<<20)).Decode(&settings); err != nil {
		return nil
	}
	for i, color := range settings.Colors {
		settings.Colors[i] = hexColor.FindString(color)
	}

	return settings.Colors
}

func (r *reader) sliceResult() (grams, seconds float64) {
	_ = r.eachElement("/Metadata/slice_info.config", func(element xml.StartElement) {
		if element.Name.Local != "metadata" {
			return
		}
		value, err := finite(attribute(element, "value"))
		if err != nil || value < 0 {
			return
		}
		switch attribute(element, "key") {
		case "weight":
			grams += value
		case "prediction":
			seconds += value
		}
	})

	return grams, seconds
}

func (r *reader) eachElement(name string, visit func(xml.StartElement)) error {
	if _, ok := r.files[partPath(name)]; !ok {
		return nil
	}
	body, err := r.open(name)
	if err != nil {
		return err
	}
	defer body.Close()

	decoder := xml.NewDecoder(io.LimitReader(body, 32<<20))
	for {
		token, err := decoder.RawToken()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("threemf: read %s: %w", name, err)
		}
		if element, ok := token.(xml.StartElement); ok {
			visit(element)
		}
	}
}

type box struct{ low, high [3]float64 }

func emptyBox() box {
	inf := math.Inf(1)

	return box{low: [3]float64{inf, inf, inf}, high: [3]float64{-inf, -inf, -inf}}
}

func (b *box) include(point [3]float64) {
	for axis, value := range point {
		b.low[axis] = min(b.low[axis], value)
		b.high[axis] = max(b.high[axis], value)
	}
}

func (b *box) size() [3]float64 { return subtract(b.high, b.low) }

type slotMesh struct {
	triangles []float32
	material  float64
}

type builder struct {
	reader  *reader
	slots   map[int]*slotMesh
	count   int
	volume  float64
	area    float64
	bounds  box
	item    box
	largest [3]float64
	visited int
}

func (b *builder) add(name string, id int, transform matrix, slot, depth int) error {
	if b.visited++; depth > maxDepth || b.visited > maxObjects {
		return ErrTooComplex
	}

	source, err := b.reader.part(name)
	if err != nil {
		return err
	}
	target, ok := source.objects[id]
	if !ok {
		return fmt.Errorf("threemf: object %d is missing from %s", id, name)
	}
	if !target.printable {
		return nil
	}
	if own, ok := b.reader.extruders[id]; ok {
		slot = own
	}

	if err := b.addMesh(target, source.scale, transform, slot); err != nil {
		return err
	}
	for _, component := range target.components {
		if b.reader.skipped[component.object] {
			continue
		}
		if err := b.add(cmpPath(component.path, name), component.object, component.transform.then(transform), slot, depth+1); err != nil {
			return err
		}
	}

	return nil
}

func (b *builder) addMesh(target *object, scale float64, transform matrix, slot int) error {
	if b.count += len(target.triangles); b.count > maxTriangles {
		return ErrTooComplex
	}

	points := make([][3]float64, len(target.vertices))
	for i, vertex := range target.vertices {
		moved := transform.apply(vertex)
		for axis := range moved {
			moved[axis] *= scale
		}
		points[i] = moved
	}

	var volume, area float64
	areas := map[int]float64{}
	for i, corners := range target.triangles {
		for _, index := range corners {
			if int(index) >= len(points) {
				return errors.New("threemf: a triangle points at a missing vertex")
			}
		}
		p, q, s := points[corners[0]], points[corners[1]], points[corners[2]]
		volume += dot(p, cross(q, s)) / 6
		size := length(cross(subtract(q, p), subtract(s, p))) / 2

		used := slot
		if target.painted[i] > 0 {
			used = int(target.painted[i])
		}
		mesh, ok := b.slots[used]
		if !ok {
			mesh = &slotMesh{}
			b.slots[used] = mesh
		}
		area += size
		areas[used] += size

		for _, point := range [3][3]float64{p, q, s} {
			b.item.include(point)
			mesh.triangles = append(mesh.triangles, float32(point[0]), float32(point[1]), float32(point[2]))
		}
	}

	b.volume += math.Abs(volume)
	b.area += area
	for used, size := range areas {
		if area > 0 {
			b.slots[used].material += math.Abs(volume) * size / area
		}
	}

	return nil
}

func (b *builder) finishItem() {
	if b.item.low[0] > b.item.high[0] {
		return
	}
	if b.bounds == (box{}) {
		b.bounds = emptyBox()
	}
	b.bounds.include(b.item.low)
	b.bounds.include(b.item.high)

	size := b.item.size()
	b.largest[0] = max(b.largest[0], size[0], size[1])
	b.largest[1] = max(b.largest[1], min(size[0], size[1]))
	b.largest[2] = max(b.largest[2], size[2])
}

func (b *builder) measure() *Model {
	return &Model{Volume: b.volume, Area: b.area, Size: b.bounds.size(), Largest: b.largest}
}

// group lines the triangles up by slot. Painted surfaces only approximate each slot's share.
func (b *builder) group(model *Model, colors []string) {
	var material float64
	for _, mesh := range b.slots {
		material += mesh.material
	}

	model.Triangles = make([]float32, 0, b.count*9)
	for _, number := range slices.Sorted(maps.Keys(b.slots)) {
		mesh := b.slots[number]
		slot := Slot{Triangles: len(mesh.triangles) / 9, Share: 1 / float64(len(b.slots))}
		if material > 0 {
			slot.Share = mesh.material / material
		}
		if number <= len(colors) {
			slot.Color = colors[number-1]
		}
		model.Slots = append(model.Slots, slot)
		model.Triangles = append(model.Triangles, mesh.triangles...)
	}
}

// paintedSlot returns the slot that covers most of a painted triangle. Slicers store painting as
// a tree of hex digits, last digit first, which splits the triangle into smaller ones.
func paintedSlot(code string) uint8 {
	if code == "" {
		return 0
	}

	position := len(code)
	next := func() int {
		if position--; position < 0 {
			return 0
		}
		digit, err := strconv.ParseUint(code[position:position+1], 16, 8)
		if err != nil {
			return 0
		}

		return int(digit)
	}

	var weights [maxSlots + 1]float64
	var walk func(weight float64, depth int)
	walk = func(weight float64, depth int) {
		digit := next()
		if sides := digit & 3; sides > 0 && depth < maxPaintDepth && position > 0 {
			for range sides + 1 {
				walk(weight/float64(sides+1), depth+1)
			}

			return
		}
		slot := digit >> 2
		if slot == 3 {
			slot += next()
		}
		if slot <= maxSlots {
			weights[slot] += weight
		}
	}
	walk(1, 0)

	best := 0
	for slot, weight := range weights {
		if weight > weights[best] {
			best = slot
		}
	}

	return uint8(best)
}

func parseReference(element xml.StartElement) (reference, error) {
	id, err := strconv.Atoi(attribute(element, "objectid"))
	if err != nil {
		return reference{}, fmt.Errorf("object reference: %w", err)
	}

	target := reference{path: attribute(element, "path"), object: id, transform: identity}
	if text := attribute(element, "transform"); text != "" {
		fields := strings.Fields(text)
		if len(fields) != len(target.transform) {
			return reference{}, errors.New("a transform needs 12 numbers")
		}
		for i, field := range fields {
			if target.transform[i], err = finite(field); err != nil {
				return reference{}, err
			}
		}
	}

	return target, nil
}

func attribute(element xml.StartElement, name string) string {
	for _, attr := range element.Attr {
		if attr.Name.Local == name {
			return attr.Value
		}
	}

	return ""
}

func finite(text string) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(value) || math.Abs(value) > 1e9 {
		return 0, fmt.Errorf("%q is out of range", text)
	}

	return value, nil
}

func unitScale(unit string) (float64, error) {
	switch unit {
	case "", "millimeter":
		return 1, nil
	case "micron":
		return 0.001, nil
	case "centimeter":
		return 10, nil
	case "inch":
		return 25.4, nil
	case "foot":
		return 304.8, nil
	case "meter":
		return 1000, nil
	}

	return 0, fmt.Errorf("unknown unit %q", unit)
}

func partPath(name string) string {
	return strings.ToLower(path.Clean("/" + name))
}

func cmpPath(name, fallback string) string {
	if name == "" {
		return fallback
	}

	return name
}

func subtract(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func dot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func length(a [3]float64) float64 { return math.Sqrt(dot(a, a)) }
