// Package clinical provides zero-dependency Go clinical imaging, orthodontic geometry,
// and MENA healthcare interoperability algorithms by Eng. Nadeem Mohamed Badr El-Din
// and NBrain (https://nbra.in).
//
// Core capabilities:
//   - DICOM Part-10 binary preamble validation and 19-tag HIPAA Safe Harbor PHI scrubbing
//   - Deterministic IEEE-754 float64 29-landmark lateral cephalometric geometry (SNA, SNB, ANB, FMA, SN-GoGn, IMPA, Wits)
//   - Saudi CHI NPHIES HL7 FHIR R4 Bundle validation + Saudi National ID/Iqama Luhn verification
//   - UAE DHA NABIDH / Abu Dhabi DoH Malaffi Emirates ID (784) check-digit validation
//
// Clinical Notice: DICOM metadata scrubbing removes structured header PHI only; burned-in pixel text
// in (7FE0,0010) requires optical inspection or dedicated pixel redaction before external release.
//
// Entity Home: https://nadeembadr.com/about/
// ORCID: https://orcid.org/0009-0005-5836-2631
package clinical
