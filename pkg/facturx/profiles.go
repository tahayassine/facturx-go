package facturx

// Profile represents a Factur-X/ZUGFeRD conformance level.
// Higher profiles require more data fields.
type Profile int

const (
	ProfileMinimum Profile = iota
	ProfileBasicWL
	ProfileBasic
	ProfileEN16931
	ProfileExtended
)

// String returns the human-readable profile name.
func (p Profile) String() string {
	switch p {
	case ProfileMinimum:
		return "MINIMUM"
	case ProfileBasicWL:
		return "BASIC WL"
	case ProfileBasic:
		return "BASIC"
	case ProfileEN16931:
		return "EN 16931"
	case ProfileExtended:
		return "EXTENDED"
	default:
		return "UNKNOWN"
	}
}

// URN returns the specification identifier URN for this profile.
func (p Profile) URN() string {
	switch p {
	case ProfileMinimum:
		return "urn:factur-x.eu:1p0:minimum"
	case ProfileBasicWL:
		return "urn:factur-x.eu:1p0:basicwl"
	case ProfileBasic:
		return "urn:cen.eu:en16931:2017#compliant#urn:factur-x.eu:1p0:basic"
	case ProfileEN16931:
		return "urn:cen.eu:en16931:2017"
	case ProfileExtended:
		return "urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended"
	default:
		return ""
	}
}

// ProfileFromURN returns the Profile matching a specification identifier URN.
func ProfileFromURN(urn string) (Profile, bool) {
	switch urn {
	case "urn:factur-x.eu:1p0:minimum":
		return ProfileMinimum, true
	case "urn:factur-x.eu:1p0:basicwl":
		return ProfileBasicWL, true
	case "urn:cen.eu:en16931:2017#compliant#urn:factur-x.eu:1p0:basic":
		return ProfileBasic, true
	case "urn:cen.eu:en16931:2017":
		return ProfileEN16931, true
	case "urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended":
		return ProfileExtended, true
	default:
		return 0, false
	}
}

// XMPConformanceLevel returns the Factur-X conformance level string
// for XMP metadata embedding in PDF/A-3.
func (p Profile) XMPConformanceLevel() string {
	return p.String()
}
