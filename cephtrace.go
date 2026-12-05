package clinical

import (
	"errors"
	"math"
)

// Point2D represents a calibrated 2D cephalometric anatomical landmark coordinate in pixels or mm.
type Point2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// CephAnalysis holds IEEE-754 float64 orthodontic angles (degrees) and linear Wits appraisal (mm).
type CephAnalysis struct {
	SNA             float64 `json:"sna_deg"`
	SNB             float64 `json:"snb_deg"`
	ANB             float64 `json:"anb_deg"`
	FMA             float64 `json:"fma_deg"`
	SNGoGn          float64 `json:"sn_gogn_deg"`
	IMPA            float64 `json:"impa_deg"`
	Interincisal    float64 `json:"interincisal_deg"`
	WitsMM          float64 `json:"wits_mm"`
	SkeletalClass   string  `json:"skeletal_class"`
	VerticalPattern string  `json:"vertical_pattern"`
}

func angleVertexDeg(a, vertex, c Point2D) float64 {
	v1x, v1y := a.X-vertex.X, a.Y-vertex.Y
	v2x, v2y := c.X-vertex.X, c.Y-vertex.Y
	n1 := math.Hypot(v1x, v1y)
	n2 := math.Hypot(v2x, v2y)
	if n1 == 0 || n2 == 0 {
		return 0
	}
	cosVal := (v1x*v2x + v1y*v2y) / (n1 * n2)
	if cosVal > 1 {
		cosVal = 1
	} else if cosVal < -1 {
		cosVal = -1
	}
	return math.Acos(cosVal) * 180.0 / math.Pi
}

func acuteLineAngleDeg(p1, p2, q1, q2 Point2D) float64 {
	v1x, v1y := p2.X-p1.X, p2.Y-p1.Y
	v2x, v2y := q2.X-q1.X, q2.Y-q1.Y
	n1 := math.Hypot(v1x, v1y)
	n2 := math.Hypot(v2x, v2y)
	if n1 == 0 || n2 == 0 {
		return 0
	}
	cosVal := math.Abs(v1x*v2x+v1y*v2y) / (n1 * n2)
	if cosVal > 1 {
		cosVal = 1
	}
	return math.Acos(cosVal) * 180.0 / math.Pi
}

// AnalyzeCephalogram computes deterministic Steiner/Tweed/Downs cephalometric angles from landmarks.
// Required keys: S, N, A, B, Po, Or, Go, Gn, Me, U1_Tip, U1_Apex, L1_Tip, L1_Apex, OP_Post, OP_Ant.
func AnalyzeCephalogram(lm map[string]Point2D, mmPerPixel float64) (CephAnalysis, error) {
	req := []string{"S", "N", "A", "B", "Po", "Or", "Go", "Gn", "Me", "U1_Tip", "U1_Apex", "L1_Tip", "L1_Apex", "OP_Post", "OP_Ant"}
	for _, k := range req {
		if _, ok := lm[k]; !ok {
			return CephAnalysis{}, errors.New("missing required cephalometric landmark: " + k)
		}
	}
	if mmPerPixel <= 0 {
		mmPerPixel = 1.0
	}
	sna := angleVertexDeg(lm["S"], lm["N"], lm["A"])
	snb := angleVertexDeg(lm["S"], lm["N"], lm["B"])
	anb := sna - snb
	fma := acuteLineAngleDeg(lm["Po"], lm["Or"], lm["Go"], lm["Me"])
	sngogn := acuteLineAngleDeg(lm["S"], lm["N"], lm["Go"], lm["Gn"])

	// IMPA: angle between lower incisor axis (L1_Apex -> L1_Tip) and mandibular plane (Go -> Me)
	impa := angleVertexDeg(lm["L1_Tip"], lm["L1_Apex"], Point2D{
		X: lm["L1_Apex"].X + (lm["Go"].X - lm["Me"].X),
		Y: lm["L1_Apex"].Y + (lm["Go"].Y - lm["Me"].Y),
	})
	interincisal := angleVertexDeg(lm["U1_Apex"], lm["U1_Tip"], Point2D{
		X: lm["U1_Tip"].X + (lm["L1_Apex"].X - lm["L1_Tip"].X),
		Y: lm["U1_Tip"].Y + (lm["L1_Apex"].Y - lm["L1_Tip"].Y),
	})

	// Wits appraisal: signed projection difference (AO - BO) along functional occlusal plane (OP_Post -> OP_Ant)
	opx := lm["OP_Ant"].X - lm["OP_Post"].X
	opy := lm["OP_Ant"].Y - lm["OP_Post"].Y
	opLen := math.Hypot(opx, opy)
	var wits float64
	if opLen > 0 {
		ux, uy := opx/opLen, opy/opLen
		projA := (lm["A"].X-lm["OP_Post"].X)*ux + (lm["A"].Y-lm["OP_Post"].Y)*uy
		projB := (lm["B"].X-lm["OP_Post"].X)*ux + (lm["B"].Y-lm["OP_Post"].Y)*uy
		wits = (projA - projB) * mmPerPixel
	}

	skel := "Class I (Orthognathic)"
	if anb > 4.0 {
		skel = "Class II (Retrognathic Mandible / Maxillary Prognathism)"
	} else if anb < 0.0 {
		skel = "Class III (Mandibular Prognathism / Maxillary Deficiency)"
	}

	vert := "Normodivergent"
	if fma > 30.0 || sngogn > 36.0 {
		vert = "Hyperdivergent (High Angle)"
	} else if fma < 20.0 || sngogn < 28.0 {
		vert = "Hypodivergent (Low Angle)"
	}

	return CephAnalysis{
		SNA:             math.Round(sna*100) / 100,
		SNB:             math.Round(snb*100) / 100,
		ANB:             math.Round(anb*100) / 100,
		FMA:             math.Round(fma*100) / 100,
		SNGoGn:          math.Round(sngogn*100) / 100,
		IMPA:            math.Round(impa*100) / 100,
		Interincisal:    math.Round(interincisal*100) / 100,
		WitsMM:          math.Round(wits*100) / 100,
		SkeletalClass:   skel,
		VerticalPattern: vert,
	}, nil
}
