package clinical

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func buildTestDICOM() []byte {
	var buf bytes.Buffer
	buf.Write(make([]byte, 128))
	buf.WriteString("DICM")
	writeElem := func(group, elem uint16, vr, val string) {
		_ = binary.Write(&buf, binary.LittleEndian, group)
		_ = binary.Write(&buf, binary.LittleEndian, elem)
		buf.WriteString(vr)
		_ = binary.Write(&buf, binary.LittleEndian, uint16(len(val)))
		buf.WriteString(val)
	}
	writeElem(0x0008, 0x0060, "CS", "CR")
	writeElem(0x0010, 0x0010, "PN", "DOE^JOHN^^  ")
	writeElem(0x0010, 0x0020, "LO", "MRN-99887766")
	writeElem(0x0010, 0x0030, "DA", "19950614")
	return buf.Bytes()
}

func TestScrubDICOMPart10(t *testing.T) {
	raw := buildTestDICOM()
	res, err := ScrubDICOMPart10(raw)
	if err != nil {
		t.Fatalf("ScrubDICOMPart10 failed: %v", err)
	}
	if len(res.TagsScrubbed) != 3 {
		t.Fatalf("expected 3 PHI tags scrubbed, got %v", res.TagsScrubbed)
	}
	if bytes.Contains(res.Bytes, []byte("DOE^JOHN")) || bytes.Contains(res.Bytes, []byte("MRN-99887766")) {
		t.Fatal("PHI leaked into scrubbed DICOM bytes")
	}
	if !bytes.Contains(res.Bytes, []byte("CR")) {
		t.Fatal("non-PHI Modality tag should be preserved")
	}
}

func TestAnalyzeCephalogram(t *testing.T) {
	lm := map[string]Point2D{
		"S":       {X: 100, Y: 100},
		"N":       {X: 170, Y: 95},
		"A":       {X: 178, Y: 155},
		"B":       {X: 174, Y: 195},
		"Po":      {X: 85, Y: 115},
		"Or":      {X: 162, Y: 118},
		"Go":      {X: 102, Y: 185},
		"Gn":      {X: 168, Y: 215},
		"Me":      {X: 164, Y: 218},
		"U1_Apex": {X: 173, Y: 160},
		"U1_Tip":  {X: 185, Y: 180},
		"L1_Apex": {X: 170, Y: 196},
		"L1_Tip":  {X: 181, Y: 178},
		"OP_Post": {X: 130, Y: 176},
		"OP_Ant":  {X: 183, Y: 179},
	}
	rep, err := AnalyzeCephalogram(lm, 0.25)
	if err != nil {
		t.Fatalf("AnalyzeCephalogram failed: %v", err)
	}
	if rep.SNA < 70 || rep.SNA > 100 {
		t.Fatalf("unexpected SNA: %.2f", rep.SNA)
	}
	if rep.SkeletalClass == "" {
		t.Fatal("expected non-empty skeletal classification")
	}
}

func TestMENAHealthIdentifiersAndNPHIES(t *testing.T) {
	if err := ValidateSaudiNationalID("1000000008"); err != nil {
		t.Fatalf("valid Saudi ID failed: %v", err)
	}
	if err := ValidateEmiratesID("784-1998-1234567-8"); err != nil {
		t.Fatalf("valid Emirates ID failed: %v", err)
	}
	fhir := []byte(`{"resourceType":"Bundle","type":"message","entry":[{"resource":{"resourceType":"MessageHeader"}},{"resource":{"resourceType":"Claim"}}]}`)
	if err := ValidateNPHIESFHIRBundle(fhir); err != nil {
		t.Fatalf("valid NPHIES Bundle failed: %v", err)
	}
}
