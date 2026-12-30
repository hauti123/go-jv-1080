package gui

import (
	"fmt"
	"image"
	"maps"
	"reflect"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
)

func patchMetricsContext(width int, scale float32) layout.Context {
	return layout.Context{
		Ops:         new(op.Ops),
		Constraints: layout.Exact(image.Pt(width, 40000)),
		Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
	}
}

func TestPatchEditorExactSectionMetricsMatchRealLayout(t *testing.T) {
	p, _ := newTestEditor()
	th := widget.DefaultTheme()
	contexts := []struct {
		name  string
		width int
		scale float32
	}{
		{name: "narrow-1x", width: 360, scale: 1},
		{name: "wide-175x", width: 780, scale: 1.75},
	}
	for _, tc := range contexts {
		for tab := 0; tab < 5; tab++ {
			for _, efxType := range []int{efxTypeStereoEQ, 1, efxTypeSpectrum} {
				name := fmt.Sprintf("%s/tab%d/efx%d", tc.name, tab, efxType)
				t.Run(name, func(t *testing.T) {
					p.tabs.Select(tab)
					p.applyEFXType(efxType)
					gtx := patchMetricsContext(tc.width, tc.scale)
					p.layoutContent(gtx, &th)
					if !p.metricsValid {
						t.Fatal("real layout rejected the measured section heights")
					}
					secs := p.content[tab]
					for i := range secs {
						if p.metricsHeights[i] != p.secH[i] {
							t.Errorf("section %d measured height = %d, real height = %d", i, p.metricsHeights[i], p.secH[i])
						}
					}
				})
			}
		}
	}
}

func TestPatchEditorMeasurementPreservesInteractionState(t *testing.T) {
	p, _ := newTestEditor()
	th := widget.DefaultTheme()
	p.tabs.Select(1)
	p.applyEFXType(1)
	p.now = time.Unix(100, 0)
	p.docKey = "sentinel-doc"
	p.hover = map[string]time.Time{"sentinel": time.Unix(200, 0)}
	p.itemTop = map[string]int{"sentinel": 300}
	p.hoverTags = map[string]*hoverTag{"sentinel": {key: "sentinel"}}
	p.secH = []int{11, 22}
	p.secTop = []int{33, 44}
	p.scrollPx = 55
	p.curBaseY = 66
	p.metricsGeneration = 7
	p.metricsValid = true
	dd := p.dds[efxTypeKey]
	dd.ViewH, dd.TopY = 77, 88
	wave := p.waves[1]
	wave.grp.ViewH, wave.grp.TopY = 99, 111
	wave.dd.ViewH, wave.dd.TopY = 122, 133

	beforeHover := maps.Clone(p.hover)
	beforeItemTop := maps.Clone(p.itemTop)
	beforeHoverTags := maps.Clone(p.hoverTags)
	beforeSecH := append([]int(nil), p.secH...)
	beforeSecTop := append([]int(nil), p.secTop...)
	beforeNow := p.now
	gtx := patchMetricsContext(780, 1.75)
	secs := p.content[p.tabs.Selected]
	heights := p.list.MeasureItemHeights(gtx, len(secs), func(mgtx layout.Context, i int) layout.Dimensions {
		return p.layoutSectionMode(mgtx, &th, secs[i], true)
	})
	if len(heights) != len(secs) {
		t.Fatalf("measured %d heights, want %d", len(heights), len(secs))
	}

	if !p.now.Equal(beforeNow) || p.docKey != "sentinel-doc" {
		t.Errorf("measurement changed doc state: now=%v docKey=%q", p.now, p.docKey)
	}
	if !reflect.DeepEqual(p.hover, beforeHover) || !reflect.DeepEqual(p.itemTop, beforeItemTop) || !reflect.DeepEqual(p.hoverTags, beforeHoverTags) {
		t.Error("measurement changed hover or overlay geometry maps")
	}
	if !reflect.DeepEqual(p.secH, beforeSecH) || !reflect.DeepEqual(p.secTop, beforeSecTop) {
		t.Error("measurement changed cached section geometry")
	}
	if p.scrollPx != 55 || p.curBaseY != 66 || p.metricsGeneration != 7 || !p.metricsValid {
		t.Error("measurement changed scroll or metrics-cache state")
	}
	if dd.ViewH != 77 || dd.TopY != 88 || wave.grp.ViewH != 99 || wave.grp.TopY != 111 || wave.dd.ViewH != 122 || wave.dd.TopY != 133 {
		t.Error("measurement changed dropdown overlay geometry")
	}
}

func TestPatchEditorMetricsMismatchRemeasures(t *testing.T) {
	p, _ := newTestEditor()
	th := widget.DefaultTheme()
	p.tabs.Select(0)
	gtx := patchMetricsContext(780, 1)
	p.layoutContent(gtx, &th)
	if !p.metricsValid {
		t.Fatal("initial metrics were not accepted")
	}

	// Corrupt the cache without changing its key. Real layout must reject it.
	p.metricsHeights[0]++
	p.layoutContent(gtx, &th)
	if p.metricsValid {
		t.Fatal("real layout accepted a deliberately corrupted height")
	}

	// The next frame must rebuild and verify the cache.
	p.layoutContent(gtx, &th)
	if !p.metricsValid {
		t.Fatal("metrics did not recover on the following frame")
	}
	for i := range p.content[0] {
		if p.metricsHeights[i] != p.secH[i] {
			t.Errorf("section %d height after recovery = %d, real %d", i, p.metricsHeights[i], p.secH[i])
		}
	}
}
