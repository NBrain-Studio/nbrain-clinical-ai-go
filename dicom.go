package clinical

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// BurnedInPixelWarning documents the clinical boundary of metadata-only DICOM de-identification.
const BurnedInPixelWarning = "Metadata de-identification strips structured DICOM header PHI tags only; burned-in annotations inside PixelData (7FE0,0010) are not modified and require visual or OCR review."

// SafeHarborPHITags enumerates 19 high-risk HIPAA Safe Harbor DICOM (group<<16 | element) tags.
var SafeHarborPHITags = map[uint32]string{
	0x00080020: "StudyDate",
	0x00080021: "SeriesDate",
	0x00080023: "ContentDate",
	0x00080030: "StudyTime",
	0x00080050: "AccessionNumber",
	0x00080080: "InstitutionName",
	0x00080081: "InstitutionAddress",
	0x00080090: "ReferringPhysicianName",
	0x00081048: "PhysiciansOfRecord",
	0x00081070: "OperatorsName",
	0x00100010: "PatientName",
	0x00100020: "PatientID",
	0x00100030: "PatientBirthDate",
	0x00100032: "PatientBirthTime",
	0x00100040: "PatientSex",
	0x00101000: "OtherPatientIDs",
	0x00101040: "PatientAddress",
	0x00102154: "PatientTelephoneNumbers",
	0x00104000: "PatientComments",
}

// ScrubResult summarizes de-identification actions performed on a DICOM Part-10 binary stream.
type ScrubResult struct {
	Bytes         []byte
	TagsScrubbed  []string
	Warning       string
}

func isLongExplicitVR(vr string) bool {
	switch vr {
	case "OB", "OD", "OF", "OL", "OW", "SQ", "UC", "UN", "UR", "UT":
		return true
	default:
		return false
	}
}

// ScrubDICOMPart10 validates the Part-10 "DICM" preamble and masks 19 HIPAA Safe Harbor header tags in-place
// while preserving binary element lengths and leaving PixelData (7FE0,0010) intact.
func ScrubDICOMPart10(input []byte) (ScrubResult, error) {
	if len(input) < 132 || !bytes.Equal(input[128:132], []byte("DICM")) {
		return ScrubResult{}, errors.New("input is not a valid DICOM Part-10 file (missing DICM magic at offset 128)")
	}
	out := make([]byte, len(input))
	copy(out, input)
	var scrubbed []string

	pos := 132
	for pos+8 <= len(out) {
		group := binary.LittleEndian.Uint16(out[pos : pos+2])
		elem := binary.LittleEndian.Uint16(out[pos+2 : pos+4])
		tagID := (uint32(group) << 16) | uint32(elem)
		if tagID == 0x7FE00010 {
			break
		}
		vr := string(out[pos+4 : pos+6])
		var valLen int
		var valStart int
		if isLongExplicitVR(vr) {
			if pos+12 > len(out) {
				return ScrubResult{}, fmt.Errorf("truncated extended VR header at offset %d", pos)
			}
			rawLen := binary.LittleEndian.Uint32(out[pos+8 : pos+12])
			if rawLen == 0xFFFFFFFF {
				break
			}
			valLen = int(rawLen)
			valStart = pos + 12
		} else {
			valLen = int(binary.LittleEndian.Uint16(out[pos+6 : pos+8]))
			valStart = pos + 8
		}
		valEnd := valStart + valLen
		if valEnd > len(out) {
			return ScrubResult{}, fmt.Errorf("truncated DICOM value at offset %d", pos)
		}

		if name, isPHI := SafeHarborPHITags[tagID]; isPHI && valLen > 0 {
			var mask []byte
			if vr == "DA" {
				mask = []byte("19000101")
			} else if vr == "TM" {
				mask = []byte("000000")
			} else {
				mask = []byte("REDACTED")
			}
			for i := 0; i < valLen; i++ {
				if i < len(mask) {
					out[valStart+i] = mask[i]
				} else {
					out[valStart+i] = ' '
				}
			}
			scrubbed = append(scrubbed, name)
		}
		pos = valEnd
	}
	return ScrubResult{Bytes: out, TagsScrubbed: scrubbed, Warning: BurnedInPixelWarning}, nil
}
