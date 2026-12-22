package user

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tidepool-org/platform/pointer"
	"github.com/tidepool-org/platform/structure"
)

type migrationStatus int

var (
	nonLetters = regexp.MustCompile(`[^A-Za-z]`)
)

const (
	MigrationUnmigrated migrationStatus = iota
	MigrationCompleted
	MigrationInProgress
	MigrationError

	MaxProfileFieldLen = 255
)

func IsMigrationCompleted(status migrationStatus) bool {
	return status == MigrationCompleted
}

func IsMigrationInProgress(status migrationStatus) bool {
	return status == MigrationInProgress
}

const (
	DiagnosisTypeType1         = "type1"
	DiagnosisTypeType2         = "type2"
	DiagnosisTypeType3c        = "type3c"
	DiagnosisTypeGestational   = "gestational"
	DiagnosisTypePrediabetes   = "prediabetes"
	DiagnosisTypeLada          = "lada"
	DiagnosisTypeMody          = "mody"
	DiagnosisTypeOther         = "other"
	DiagnosisTypeNotApplicable = "notApplicable"
)

var (
	DiagnosisTypes = []string{
		DiagnosisTypeType1,
		DiagnosisTypeType2,
		DiagnosisTypeType3c,
		DiagnosisTypeGestational,
		DiagnosisTypePrediabetes,
		DiagnosisTypeLada,
		DiagnosisTypeMody,
		DiagnosisTypeOther,
		DiagnosisTypeNotApplicable,
	}
)

// Date is a string of type YYYY-mm-dd, the reason this isn't just a type definition
// of a time.Time is to ignore timezones when marshaling.
type Date string

// Profile represents the modifiable user profile attributes of a user.
type Profile struct {
	FullName       string   `json:"fullName,omitempty"` // Name of the patient, fake child, or clinician
	Birthday       Date     `json:"birthday,omitempty"`
	DiagnosisDate  Date     `json:"diagnosisDate,omitempty"`
	DiagnosisType  string   `json:"diagnosisType,omitempty"`
	TargetDevices  []string `json:"targetDevices,omitempty"`
	TargetTimezone string   `json:"targetTimezone,omitempty"`
	About          string   `json:"about,omitempty"`
	MRN            string   `json:"mrn,omitempty"`
	BiologicalSex  string   `json:"biologicalSex,omitempty"`

	Custodian *Custodian `json:"custodian,omitempty"`
	// The PRESENCE of a clinic object in a profile is used by blip to determine which page to show so this needs to be returned in the response.
	// There are clinicians/legacy clinics with completely empty values within the clinic object but are still clinicians/clinics.
	Clinic *ClinicProfile `json:"clinic,omitempty"`
}

// RelaxedProfile is a temporary type that is the same as a Profile except it
// does NOT validate the birthdate nor diagnosis date, i.e., it allows any
// value for dates and is used only within the temporary profile update route
// that is only available during migration and will be removed afterwards.
// TODO: Remove this structure and the route that references once all profiles are migrated.
type RelaxedProfile Profile

type ClinicProfile struct {
	Name      *string `json:"name,omitempty"` // Refers to the name of the clinic, not clinician
	Role      *string `json:"role,omitempty"`
	Telephone *string `json:"telephone,omitempty"`
	NPI       *string `json:"npi,omitempty"`
}

type Custodian struct {
	FullName string `json:"fullName"`
}

func HasPatientRole(roles []string) bool {
	return slices.Contains(roles, RolePatient)
}

func HasClinicOrClinicianRole(roles []string) bool {
	return slices.Contains(roles, RoleClinician) || slices.Contains(roles, RoleClinic)
}

// IsPatientProfile returns true if the profile is associated with a patient - note that this is not mutually exclusive w/ a clinician, as some users have both.
func (up *Profile) IsPatientProfile(roles []string) bool {
	return HasPatientRole(roles) || up.hasPatientFields() || !HasClinicOrClinicianRole(roles)
}

func (up *Profile) hasPatientFields() bool {
	return up.DiagnosisDate != "" || up.DiagnosisType != "" || len(up.TargetDevices) > 0 || up.MRN != "" || up.About != "" || up.BiologicalSex != "" || up.Birthday != "" || up.Custodian != nil
}

// IsClinicianProfile returns true if the profile is associated with a clinician - note that this is not mutually exclusive w/ a patient, as some users have both
func (up *Profile) IsClinicianProfile(roles []string) bool {
	return up.Clinic != nil || HasClinicOrClinicianRole(roles)
}

func (up *Profile) ToLegacyProfile(roles []string, patientEmail string) *LegacyUserProfile {
	legacyProfile := &LegacyUserProfile{
		FullName:        up.FullName,
		MigrationStatus: MigrationCompleted, // If we have a non legacy UserProfile, then that means the legacy version has been migrated from seagull (or it never existed which is equivalent for the new user profile purposes)
	}

	if up.IsClinicianProfile(roles) {
		legacyProfile.Clinic = up.Clinic
		// Frontend uses the PRESENCE of a clinic object in some of its logic to
		// determine what pages to show so if this is a clinician so if there are
		// no actual clinician fields in the profile (No clinician role (such as
		// clinic_manager, endocrinologist, etc), npi, telephone etc), make an
		// empty, non-nil object.
		if legacyProfile.Clinic == nil {
			legacyProfile.Clinic = &ClinicProfile{}
		}
	}

	if up.IsPatientProfile(roles) {
		legacyProfile.Patient = &LegacyPatientProfile{
			Birthday:       up.Birthday,
			DiagnosisDate:  up.DiagnosisDate,
			DiagnosisType:  up.DiagnosisType,
			TargetDevices:  up.TargetDevices,
			TargetTimezone: up.TargetTimezone,
			About:          up.About,
			MRN:            up.MRN,
			BiologicalSex:  up.BiologicalSex,
		}
		patientEmail = strings.TrimSpace(patientEmail)
		if patientEmail != "" && !IsUnclaimedCustodialEmail(patientEmail) {
			legacyProfile.Emails = []string{patientEmail}
			legacyProfile.Patient.Email = patientEmail
		}
	}
	// only custodiaL fake child accounts have Patient.FullName set
	if up.Custodian != nil {
		legacyProfile.Patient.IsOtherPerson = true
		// Handle case where Custodian user (contains fake child) and one of the FullName's is empty.
		legacyProfile.FullName = cmp.Or(up.Custodian.FullName, up.FullName)
		legacyProfile.Patient.FullName = pointer.FromString(cmp.Or(up.FullName, up.Custodian.FullName))
	}
	return legacyProfile
}

func (p *LegacyUserProfile) ToUserProfile() *Profile {
	up := &Profile{
		FullName: p.FullName,
		Clinic:   p.Clinic,
	}

	if p.Patient != nil {
		// The new profiles FullName refer to the true "owner" of the profile - which
		// may be the "fake child" so set it to the FullName within the Patient Object if it exists.
		up.FullName = cmp.Or(pointer.ToString(p.Patient.FullName), p.FullName)
		// Only users with isOtherPerson set has a patient.fullName field set so these users
		// also have a custodian
		if p.Patient.IsOtherPerson {
			// Handle the few cases where one of either the fake child fullName or the profile fullName is empty (neither are both empty)
			// The custodian's name would be the the profile.fullName field in the legacy
			// format. But there are few cases where it's empty so set it to profile.patient.fullName if it exists
			up.Custodian = &Custodian{
				FullName: cmp.Or(p.FullName, pointer.ToString(p.Patient.FullName)),
			}
		}
		up.Birthday = p.Patient.Birthday
		up.DiagnosisDate = p.Patient.DiagnosisDate
		up.DiagnosisType = p.Patient.DiagnosisType
		up.TargetDevices = p.Patient.TargetDevices
		up.TargetTimezone = p.Patient.TargetTimezone
		up.About = p.Patient.About
		up.MRN = p.Patient.MRN
		up.BiologicalSex = p.Patient.BiologicalSex
	}
	if p.Clinic != nil {
		up.Clinic = &ClinicProfile{
			Name:      pointer.CloneString(p.Clinic.Name),
			Role:      pointer.CloneString(p.Clinic.Role),
			Telephone: pointer.CloneString(p.Clinic.Telephone),
			NPI:       pointer.CloneString(p.Clinic.NPI),
		}
	}
	return up

}

func (p *Profile) Sanitize() {
	// Clear out patient fields
	p.Birthday = ""
	p.DiagnosisDate = ""
	p.DiagnosisType = ""
	p.TargetDevices = nil
	p.TargetTimezone = ""
	p.About = ""
	p.MRN = ""
	p.BiologicalSex = ""
}

// LegacyUserProfile represents the old seagull format for a profile.
type LegacyUserProfile struct {
	FullName        string                `json:"fullName,omitempty"` // string pointer because some old profiles have empty string as full name
	Patient         *LegacyPatientProfile `json:"patient,omitempty"`
	Clinic          *ClinicProfile        `json:"clinic,omitempty"`
	MigrationStatus migrationStatus       `json:"-"`
	// Emails is a read-only field that is populated at retrieval time from the
	// user object. It is used in various places in blip. Unmigrated seagull
	// profiles will ignore any existing value and instead supply the user's
	// current email.
	Emails []string `json:"emails,omitempty"`
}

type LegacyPatientProfile struct {
	FullName       *string  `json:"fullName,omitempty"` // This is only non-empty if the user is also a fake child (has the patient.isOtherPerson field set - there are cases where it is an empty string but the field exists)
	Birthday       Date     `json:"birthday,omitempty"`
	DiagnosisDate  Date     `json:"diagnosisDate,omitempty"`
	DiagnosisType  string   `json:"diagnosisType,omitempty"`
	TargetDevices  []string `json:"targetDevices,omitempty"`
	TargetTimezone string   `json:"targetTimezone,omitempty"`
	About          string   `json:"about,omitempty"`
	IsOtherPerson  jsonBool `json:"isOtherPerson,omitempty"`
	MRN            string   `json:"mrn,omitempty"`
	BiologicalSex  string   `json:"biologicalSex,omitempty"`
	// Email is a read-only field, like [LegacyPatientProfile.Emails] and will be populated on reads. It is used by uploader heance the need for the redundant [LegacyUserProfile.Emails] and [LegacyPatientProfile.Email]
	Email string `json:"email,omitempty"`
}

func (l *LegacyPatientProfile) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}

	// Handle some old seagull fields that contained an empty string for the patient field, return an empty object in that case
	dataStr := string(data)
	if dataStr == `""` {
		return nil
	}

	// Create a new type definition w/ same underlying type as
	// LegacyPatientProfile so we can use the "default" UnmarshalJSON of
	// LegacyPatientProfile as if it didn't implement json.Unmarshaler (to
	// prevent an infinite loop)
	type tempType LegacyPatientProfile
	return json.Unmarshal(data, (*tempType)(l))
}

// jsonBool is a bool type that can be marshaled from string fields - this is only in support of legacy seagull profiles.
// Once all seagull profiles have been migrated over, LegacyProfile along w/ jsonBool will be removed
type jsonBool bool

func (b *jsonBool) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	dataStr := string(data)
	boolStr := strings.ToLower(nonLetters.ReplaceAllString(dataStr, ""))
	if boolStr == "true" {
		*b = true
	} else {
		*b = false
	}
	return nil
}

// WriteAttributes modifies the source atttributes with user profile fields, adding
// and removing the profile fields where necessary.
func (up *Profile) WriteAttributes(attributes map[string][]string) {
	if up.FullName != "" {
		setAttribute(attributes, "full_name", up.FullName)
	} else {
		delete(attributes, "full_name")
	}
	if up.Custodian != nil && up.Custodian.FullName != "" {
		setAttribute(attributes, "custodian_full_name", up.Custodian.FullName)
		// The "has_custodian" attribute is only added so that filtering on users is simpler via the keycloak API - because
		// there is a way to filter by custom attribute values but not by the presence of one.
		setAttribute(attributes, "has_custodian", "true")
	}
	if string(up.Birthday) != "" {
		setAttribute(attributes, "birthday", string(up.Birthday))
	} else {
		delete(attributes, "birthday")
	}
	if string(up.DiagnosisDate) != "" {
		setAttribute(attributes, "diagnosis_date", string(up.DiagnosisDate))
	} else {
		delete(attributes, "diagnosis_date")
	}
	if up.DiagnosisType != "" {
		setAttribute(attributes, "diagnosis_type", up.DiagnosisType)
	} else {
		delete(attributes, "diagnosis_type")
	}
	setAttributes(attributes, "target_devices", up.TargetDevices...)
	if up.TargetTimezone != "" {
		setAttribute(attributes, "target_timezone", up.TargetTimezone)
	} else {
		delete(attributes, "target_timezone")
	}
	if up.About != "" {
		setAttribute(attributes, "about", up.About)
	} else {
		delete(attributes, "about")
	}
	if up.MRN != "" {
		setAttribute(attributes, "mrn", up.MRN)
	} else {
		delete(attributes, "mrn")
	}
	if up.BiologicalSex != "" {
		setAttribute(attributes, "biological_sex", up.BiologicalSex)
	} else {
		delete(attributes, "biological_sex")
	}

	if up.Clinic != nil {
		if val := pointer.ToString(up.Clinic.Name); val != "" {
			setAttribute(attributes, "clinic_name", val)
		} else {
			delete(attributes, "clinic_name")
		}
		if val := pointer.ToString(up.Clinic.Role); val != "" {
			setAttribute(attributes, "clinic_role", val)
		} else {
			delete(attributes, "clinic_role")
		}
		if val := pointer.ToString(up.Clinic.Telephone); val != "" {
			setAttribute(attributes, "clinic_telephone", val)
		} else {
			delete(attributes, "clinic_telephone")
		}
		if val := pointer.ToString(up.Clinic.NPI); val != "" {
			setAttribute(attributes, "clinic_npi", val)
		} else {
			delete(attributes, "clinic_npi")
		}
	}
}

// ProfileFromAttributes returns a [Profile] if there exists at least one
// profile attribute in the supplied attributes. Otherwise it returns nil.
func ProfileFromAttributes(username string, attributes map[string][]string, roles []string) *Profile {
	up := &Profile{}
	foundAnyProfileAttr := false
	if val := getAttribute(attributes, "full_name"); val != "" {
		up.FullName = val
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "custodian_full_name"); val != "" {
		up.Custodian = &Custodian{
			FullName: val,
		}
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "birthday"); val != "" {
		up.Birthday = Date(val)
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "diagnosis_date"); val != "" {
		up.DiagnosisDate = Date(val)
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "diagnosis_type"); val != "" {
		up.DiagnosisType = val
		foundAnyProfileAttr = true
	}
	if vals := getAttributes(attributes, "target_devices"); len(vals) > 0 {
		up.TargetDevices = vals
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "target_timezone"); val != "" {
		up.TargetTimezone = val
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "about"); val != "" {
		up.About = val
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "mrn"); val != "" {
		up.MRN = val
		foundAnyProfileAttr = true
	}
	if val := getAttribute(attributes, "biological_sex"); val != "" {
		up.BiologicalSex = val
		foundAnyProfileAttr = true
	}

	var clinicProfile ClinicProfile
	// A clinic may have all empty fields but still needs a clinic object
	// returned so check both the presence of the clinic / clinician role and
	// individual clinic properties - It may be enough to just check the roles
	hasClinicProfile := HasClinicOrClinicianRole(roles)
	if val := getAttribute(attributes, "clinic_name"); val != "" {
		clinicProfile.Name = pointer.FromString(val)
		hasClinicProfile = true
	}
	if val := getAttribute(attributes, "clinic_role"); val != "" {
		clinicProfile.Role = pointer.FromString(val)
		hasClinicProfile = true
	}
	if val := getAttribute(attributes, "clinic_telephone"); val != "" {
		clinicProfile.Telephone = pointer.FromString(val)
		hasClinicProfile = true
	}
	if val := getAttribute(attributes, "clinic_npi"); val != "" {
		clinicProfile.NPI = pointer.FromString(val)
		hasClinicProfile = true
	}
	if hasClinicProfile {
		up.Clinic = &clinicProfile
		foundAnyProfileAttr = true
	}

	if foundAnyProfileAttr {
		return up
	}
	return nil
}

// setAttribute sets a single value for a single-value attribute. If any value
// already exists for the attribute, it will be overwritten.
func setAttribute(attributes map[string][]string, attribute, value string) {
	attributes[attribute] = []string{value}
}

// setAttributes sets the values for a multi-valued attribute.
func setAttributes(attributes map[string][]string, attribute string, values ...string) {
	attributes[attribute] = slices.Clone(values)
}

func getAttribute(attributes map[string][]string, attribute string) string {
	if len(attributes[attribute]) > 0 {
		return attributes[attribute][0]
	}
	return ""
}

func getAttributes(attributes map[string][]string, attribute string) []string {
	return attributes[attribute]
}

func (d *Date) Validate(v structure.Validator) {
	if d == nil || *d == "" {
		return
	}
	str := string(*d)
	v.String("date", &str).AsTime(time.DateOnly)
}

func (d *Date) Normalize(normalizer structure.Normalizer) {
	if d == nil || *d == "" {
		return
	}
	*d = Date(strings.TrimSpace(string(*d)))
}

func (up *Profile) Validate(v structure.Validator) {
	v.String("fullName", &up.FullName).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("diagnosisType", &up.DiagnosisType).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("targetTimezone", &up.TargetTimezone).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("about", &up.About).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("mrn", &up.MRN).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("biologicalSex", &up.BiologicalSex).LengthLessThanOrEqualTo(MaxProfileFieldLen)

	up.Birthday.Validate(v.WithReference("birthday"))
	up.DiagnosisDate.Validate(v.WithReference("diagnosisDate"))
	if up.DiagnosisType != "" {
		v.String("diagnosisType", &up.DiagnosisType).OneOf(DiagnosisTypes...)
	}
	if up.Clinic != nil {
		up.Clinic.Validate(v.WithReference("clinic"))
	}
}

// Validate satisfies [structure.Validatable]'s Validate method and is the
// exact same as [Profile.Validate] except it does NOT validate the birthdate
// or diagnosis date.
func (up *RelaxedProfile) Validate(v structure.Validator) {
	v.String("fullName", &up.FullName).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("diagnosisType", &up.DiagnosisType).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("targetTimezone", &up.TargetTimezone).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("about", &up.About).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("mrn", &up.MRN).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("biologicalSex", &up.BiologicalSex).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	if up.DiagnosisType != "" {
		v.String("diagnosisType", &up.DiagnosisType).OneOf(DiagnosisTypes...)
	}
	if up.Clinic != nil {
		up.Clinic.Validate(v.WithReference("clinic"))
	}
}

func (up *Profile) Normalize(normalizer structure.Normalizer) {
	up.FullName = strings.TrimSpace(up.FullName)
	up.DiagnosisType = strings.TrimSpace(up.DiagnosisType)
	up.TargetTimezone = strings.TrimSpace(up.TargetTimezone)
	up.About = strings.TrimSpace(up.About)
	up.MRN = strings.TrimSpace(up.MRN)
	up.BiologicalSex = strings.TrimSpace(up.BiologicalSex)

	up.Birthday.Normalize(normalizer.WithReference("birthday"))
	up.DiagnosisDate.Normalize(normalizer.WithReference("diagnosisDate"))
	if up.Clinic != nil {
		up.Clinic.Normalize(normalizer.WithReference("clinic"))
	}
}

func (p *ClinicProfile) Normalize(normalizer structure.Normalizer) {
	if p.Name != nil {
		*p.Name = strings.TrimSpace(*p.Name)
	}
	if p.Role != nil {
		*p.Role = strings.TrimSpace(*p.Role)
	}
	if p.Telephone != nil {
		*p.Telephone = strings.TrimSpace(*p.Telephone)
	}
	if p.NPI != nil {
		*p.NPI = strings.TrimSpace(*p.NPI)
	}
}

func (up *LegacyUserProfile) Validate(v structure.Validator) {
	if up.Patient != nil {
		up.Patient.Validate(v.WithReference("patient"))
	}
	v.String("fullName", &up.FullName).LengthLessThanOrEqualTo(MaxProfileFieldLen)
}

func (up *LegacyUserProfile) Normalize(normalizer structure.Normalizer) {
	up.FullName = strings.TrimSpace(up.FullName)
	if up.Patient != nil {
		up.Patient.Normalize(normalizer.WithReference("patient"))
	}
	if up.Clinic != nil {
		up.Clinic.Normalize(normalizer.WithReference("clinic"))
	}
	// Email and Emails are read-only so they are ignored in normalizing / validation
}

func (pp *LegacyPatientProfile) Validate(v structure.Validator) {
	pp.Birthday.Validate(v.WithReference("birthday"))
	pp.DiagnosisDate.Validate(v.WithReference("diagnosisDate"))

	v.String("fullName", pp.FullName).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("targetTimezone", &pp.TargetTimezone).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("about", &pp.About).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("mrn", &pp.MRN).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("biologicalSex", &pp.BiologicalSex).LengthLessThanOrEqualTo(MaxProfileFieldLen)

	if pp.DiagnosisType != "" {
		v.String("diagnosisType", &pp.DiagnosisType).OneOf(DiagnosisTypes...)
	}
}

func (pp *LegacyPatientProfile) Normalize(normalizer structure.Normalizer) {
	pp.Birthday.Normalize(normalizer.WithReference("birthday"))
	pp.DiagnosisDate.Normalize(normalizer.WithReference("diagnosisDate"))

	if pp.FullName != nil {
		pp.FullName = pointer.FromString(strings.TrimSpace(pointer.ToString(pp.FullName)))
	}
	pp.DiagnosisType = strings.TrimSpace(pp.DiagnosisType)
	if pp.TargetTimezone != "" {
		pp.TargetTimezone = strings.TrimSpace(pp.TargetTimezone)
	}
	pp.About = strings.TrimSpace(pp.About)
	pp.MRN = strings.TrimSpace(pp.MRN)
	pp.BiologicalSex = strings.TrimSpace(pp.BiologicalSex)
}

func (p *LegacyUserProfile) Sanitize() {
	// Clear out all fields except FullName
	p.Patient = nil
	p.Clinic = nil
	p.Emails = nil

}

func (p *ClinicProfile) Validate(v structure.Validator) {
	v.String("name", p.Name).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("role", p.Role).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("telephone", p.Telephone).LengthLessThanOrEqualTo(MaxProfileFieldLen)
	v.String("npi", p.NPI).LengthLessThanOrEqualTo(MaxProfileFieldLen)
}
