package threemf

import (
	"archive/zip"
	"bytes"
	"math"
	"strings"
	"testing"
)

const cube = `<mesh><vertices>
<vertex x="0" y="0" z="0"/><vertex x="10" y="0" z="0"/><vertex x="10" y="10" z="0"/><vertex x="0" y="10" z="0"/>
<vertex x="0" y="0" z="10"/><vertex x="10" y="0" z="10"/><vertex x="10" y="10" z="10"/><vertex x="0" y="10" z="10"/>
</vertices><triangles>
<triangle v1="0" v2="2" v3="1"/><triangle v1="0" v2="3" v3="2"/><triangle v1="4" v2="5" v3="6"/><triangle v1="4" v2="6" v3="7"/>
<triangle v1="0" v2="1" v3="5"/><triangle v1="0" v2="5" v3="4"/><triangle v1="1" v2="2" v3="6"/><triangle v1="1" v2="6" v3="5"/>
<triangle v1="2" v2="3" v3="7"/><triangle v1="2" v2="7" v3="6"/><triangle v1="3" v2="0" v3="4"/><triangle v1="3" v2="4" v3="7"/>
</triangles></mesh>`

func read(t *testing.T, files map[string]string) (*Model, error) {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for name, content := range files {
		w, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	return Read(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
}

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.001 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestReadsACube(t *testing.T) {
	model, err := read(t, map[string]string{"3D/3dmodel.model": `<model unit="millimeter"><resources><object id="1">` + cube +
		`</object></resources><build><item objectid="1" transform="2 0 0 0 1 0 0 0 1 100 50 0"/></build></model>`})
	if err != nil {
		t.Fatal(err)
	}

	near(t, "volume", model.Volume, 2000)
	near(t, "area", model.Area, 1000)
	near(t, "width", model.Size[0], 20)
	near(t, "depth", model.Size[1], 10)
	if len(model.Triangles) != 12*9 {
		t.Errorf("got %d floats", len(model.Triangles))
	}
}

func TestReadsSlicerProjects(t *testing.T) {
	model, err := read(t, map[string]string{
		"3D/3dmodel.model": `<model unit="millimeter" xmlns:p="p"><resources><object id="9"><components>
			<component p:path="/3D/Objects/a.model" objectid="1" transform="0 1 0 -1 0 0 0 0 1 0 0 0"/>
			<component p:path="/3D/Objects/a.model" objectid="2"/></components></object></resources>
			<build><item objectid="9" transform="1 0 0 0 1 0 0 0 1 30 0 0"/><item objectid="9" printable="0"/></build></model>`,
		"3D/Objects/a.model":             `<model unit="millimeter"><resources><object id="1">` + cube + `</object><object id="2">` + cube + `</object></resources></model>`,
		"Metadata/model_settings.config": `<config><object id="9"><part id="1" subtype="normal_part"/><part id="2" subtype="modifier_part"/></object></config>`,
		"Metadata/slice_info.config":     `<config><plate><metadata key="weight" value="12.5"/><metadata key="prediction" value="3600"/></plate></config>`,
	})
	if err != nil {
		t.Fatal(err)
	}

	near(t, "volume", model.Volume, 1000)
	near(t, "sliced grams", model.SlicedGrams, 12.5)
	near(t, "sliced seconds", model.SlicedSeconds, 3600)
	near(t, "first x", float64(min(model.Triangles[0], model.Triangles[3])), 20)
}

func TestRejectsBrokenFiles(t *testing.T) {
	self := `<model><resources><object id="1"><components><component objectid="1"/></components></object></resources><build><item objectid="1"/></build></model>`
	index := `<model><resources><object id="1"><mesh><triangles><triangle v1="0" v2="1" v3="2"/></triangles></mesh></object></resources><build><item objectid="1"/></build></model>`

	for name, files := range map[string]map[string]string{
		"no model":       {"readme.txt": "hi"},
		"recursive":      {"3D/3dmodel.model": self},
		"missing vertex": {"3D/3dmodel.model": index},
		"empty":          {"3D/3dmodel.model": `<model><build/></model>`},
	} {
		if _, err := read(t, files); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, err := Read(bytes.NewReader([]byte("not a zip")), 9); err == nil {
		t.Error("expected an error for a file that isn't a zip")
	}
}

func TestSplitsColours(t *testing.T) {
	painted := strings.Replace(cube, `<triangle v1="0" v2="2" v3="1"/>`, `<triangle v1="0" v2="2" v3="1" paint_color="0C"/>`, 1)
	model, err := read(t, map[string]string{
		"3D/3dmodel.model": `<model><resources><object id="1">` + painted + `</object><object id="2">` + cube + `</object>
			<object id="9"><components><component objectid="1"/><component objectid="2" transform="1 0 0 0 1 0 0 0 1 20 0 0"/></components></object></resources>
			<build><item objectid="9"/><item objectid="2" transform="1 0 0 0 1 0 0 0 1 200 0 0"/></build></model>`,
		"Metadata/model_settings.config":   `<config><object id="9"><metadata key="extruder" value="1"/><part id="1"/><part id="2"><metadata key="extruder" value="2"/></part></object></config>`,
		"Metadata/project_settings.config": `{"filament_colour": ["#FFFFFF", "#00FF00FF", "oops"]}`,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(model.Slots) != 3 || model.Slots[0].Color != "#FFFFFF" || model.Slots[1].Color != "#00FF00" || model.Slots[2].Color != "" {
		t.Fatalf("unexpected slots %+v", model.Slots)
	}
	if model.Slots[0].Triangles != 11 || model.Slots[1].Triangles != 24 || model.Slots[2].Triangles != 1 {
		t.Errorf("unexpected triangle counts %+v", model.Slots)
	}
	near(t, "shares", model.Slots[0].Share+model.Slots[1].Share+model.Slots[2].Share, 1)
	near(t, "second share", model.Slots[1].Share, 2.0/3)
	near(t, "largest", model.Largest[0], 30)
	near(t, "size", model.Size[0], 210)
}

func TestReadsPaint(t *testing.T) {
	for code, want := range map[string]uint8{"": 0, "4": 1, "8": 2, "0C": 3, "1C": 4, "88843": 2, "zz": 0, "3333333333": 0} {
		if got := paintedSlot(code); got != want {
			t.Errorf("paintedSlot(%q) = %d, want %d", code, got, want)
		}
	}
}
