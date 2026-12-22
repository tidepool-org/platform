package user

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tidepool-org/platform/pointer"

	"github.com/tidepool-org/platform/id"
	"github.com/tidepool-org/platform/permission"
	"github.com/tidepool-org/platform/request"
	"github.com/tidepool-org/platform/structure"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
)

//go:generate mockgen -source=user.go -destination=test/user_mocks.go -package=test -typed

const (
	RoleBrokered         = "brokered"
	RoleCarePartner      = "care_partner"
	RoleClinic           = "clinic"
	RoleClinician        = "clinician"
	RoleCustodialAccount = "custodial_account"
	RoleDemo             = "demo"
	RolePatient          = "patient"
)

var (
	rolesMap = map[string]any{
		RoleBrokered:         struct{}{},
		RoleCarePartner:      struct{}{},
		RoleClinic:           struct{}{},
		RoleClinician:        struct{}{},
		RoleCustodialAccount: struct{}{},
		RoleDemo:             struct{}{},
		RolePatient:          struct{}{},
	}

	IdExpression           = regexp.MustCompile(`^([0-9a-f]{10}|[0-9a-f]{8}\-[0-9a-f]{4}\-[0-9a-f]{4}\-[0-9a-f]{4}\-[0-9a-f]{12})$`)
	custodialAccountRegexp = regexp.MustCompile(`(?i)^unclaimed-custodial-automation\+\d+@tidepool\.org$`)
)

func Roles() []string {
	return []string{
		RoleBrokered,
		RoleCarePartner,
		RoleClinic,
		RoleClinician,
		RoleCustodialAccount,
		RoleDemo,
		RolePatient,
	}
}

type Client interface {
	Get(ctx context.Context, id string) (*User, error)
}

type User struct {
	UserID        *string             `json:"userid,omitempty"`
	Username      *string             `json:"username,omitempty"`
	EmailVerified *bool               `json:"emailVerified,omitempty"`
	TermsAccepted *string             `json:"termsAccepted,omitempty"`
	Roles         *[]string           `json:"roles,omitempty"`
	Enabled       bool                `json:"-"`
	Profile       *Profile            `json:"profile,omitempty"`
	Attributes    map[string][]string `json:"-"`
}

// TrustUser is the user object returned for the /v1/users/:userId/users route.
type TrustUser struct {
	User
	Emails []string `json:"emails,omitempty"`
	// Profile for a TrustUser is in the legacy format to conform to the current seagull API. Since it is "shallower" than the embedded User's [User.Profile] field, it will take priority over [User.Profile] and will be returned in the JSON response.
	Profile *LegacyUserProfile `json:"profile,omitempty"`
	TrustPermissions
}

func (u *User) ToTrustUser(legacyProfile *LegacyUserProfile, perms TrustPermissions) *TrustUser {
	tu := TrustUser{
		User:             *u,
		TrustPermissions: perms,
		Profile:          legacyProfile,
	}
	if email := u.Email(); email != "" && !IsUnclaimedCustodialEmail(email) {
		tu.Emails = []string{email}
	}
	return &tu
}

type TrustUserArray []*TrustUser

type TrustPermissions struct {
	TrusteePermissions *permission.Permission `json:"trusteePermissions,omitempty"`
	TrustorPermissions *permission.Permission `json:"trustorPermissions,omitempty"`
}

func (u *User) Parse(parser structure.ObjectParser) {
	u.UserID = parser.String("userid")
	u.Username = parser.String("username")
	u.EmailVerified = parser.Bool("emailVerified")
	u.TermsAccepted = parser.String("termsAccepted")
	u.Roles = parser.StringArray("roles")
	if u.Roles != nil {
		u.Roles = pointer.FromAny(slices.DeleteFunc(*u.Roles, func(role string) bool {
			_, validRole := rolesMap[role]
			return !validRole
		}))
	}
	parser.Bool("passwordExists")
	parser.StringArray("emails")
}

func (u *User) Validate(validator structure.Validator) {
	validator.String("userid", u.UserID).Exists().Using(IDValidator)
	validator.String("username", u.Username).NotEmpty()
	validator.String("termsAccepted", u.TermsAccepted).AsTime(time.RFC3339Nano).NotZero()
	validator.StringArray("roles", u.Roles).EachOneOf(Roles()...).EachUnique()
}

func (u *User) HasRole(role string) bool {
	if u.Roles != nil {
		return slices.Contains(*u.Roles, role)
	}
	return false
}

func (u *User) IsPatient() bool {
	if u.Roles == nil || len(*u.Roles) == 0 || u.HasRole(RolePatient) {
		return true
	}
	return false
}

func IsUnclaimedCustodialEmail(email string) bool {
	return custodialAccountRegexp.MatchString(email)
}

func (u *User) Sanitize(details request.AuthDetails) error {
	if (details == nil || !details.IsService()) && u.Username != nil && IsUnclaimedCustodialEmail(*u.Username) {
		u.Username = nil
	}

	if details == nil || (!details.IsService() && (u.UserID == nil || details.UserID() != *u.UserID)) {
		u.Username = nil
		u.EmailVerified = nil
		u.TermsAccepted = nil
		u.Roles = nil
	}
	return nil
}

func (u *User) Email() string {
	if u.Username != nil {
		return strings.ToLower(*u.Username)
	}
	return ""
}

func (u *TrustUser) Sanitize(details request.AuthDetails) error {
	if (details == nil || !details.IsService()) && u.Username != nil && IsUnclaimedCustodialEmail(*u.Username) {
		u.Username = nil
	}
	if details == nil || (!details.IsService() && details.UserID() != *u.UserID) {
		// Note that a TrustUser includes some fields in the user that
		// [User.Sanitize] wouldn't so it is not called directly as it may clear
		// out those fields such as EmailVerified.

		if u.TrustorPermissions == nil || len(*u.TrustorPermissions) == 0 {
			if u.User.Profile != nil {

				u.User.Profile.Sanitize()
			}
			if u.Profile != nil {
				u.Profile.Sanitize()
			}
		}
	}
	return nil
}

func (us TrustUserArray) Sanitize(details request.AuthDetails) error {
	for _, u := range us {
		if err := u.Sanitize(details); err != nil {
			return err
		}
	}
	return nil
}

type UserArray []*User

func (u UserArray) Sanitize(details request.AuthDetails) error {
	for _, datum := range u {
		if err := datum.Sanitize(details); err != nil {
			return err
		}
	}
	return nil
}

func NewID() string {
	return id.Must(id.New(5))
}

func IsValidID(value string) bool {
	return ValidateID(value) == nil
}

func IDValidator(value string, errorReporter structure.ErrorReporter) {
	errorReporter.ReportError(ValidateID(value))
}

func ValidateID(value string) error {
	if value == "" {
		return structureValidator.ErrorValueEmpty()
	} else if !IdExpression.MatchString(value) {
		return ErrorValueStringAsIDNotValid(value)
	}
	return nil
}

// IsValidUserID return true if the string is in a human readable uuid hex 8-4-4-4-12 format or legacy alphanumeric 10 characters
func IsValidUserID(id string) bool {
	return IdExpression.MatchString(id)
}
