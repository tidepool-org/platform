package v1_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	gomock "go.uber.org/mock/gomock"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ant0ine/go-json-rest/rest"

	authServiceApiV1 "github.com/tidepool-org/platform/auth/service/api/v1"
	serviceTest "github.com/tidepool-org/platform/auth/service/test"
	authTest "github.com/tidepool-org/platform/auth/test"
	"github.com/tidepool-org/platform/errors"
	errorsTest "github.com/tidepool-org/platform/errors/test"
	"github.com/tidepool-org/platform/log"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/permission"
	"github.com/tidepool-org/platform/pointer"
	"github.com/tidepool-org/platform/request"
	testRest "github.com/tidepool-org/platform/test/rest"
	"github.com/tidepool-org/platform/user"
	userTest "github.com/tidepool-org/platform/user/test"
)

var _ = Describe("Router", func() {
	var ctrl *gomock.Controller
	var svc *serviceTest.Service
	var userAccessor *user.MockUserAccessor
	var profileAccessor *user.MockProfileAccessor
	var permsClient *permission.MockClient

	BeforeEach(func() {
		ctrl = gomock.NewController(GinkgoT())
		svc, userAccessor, profileAccessor, permsClient = serviceTest.NewMockedService(ctrl)
	})

	Context("NewRouter", func() {
		It("returns an error if context is missing", func() {
			rtr, err := authServiceApiV1.NewRouter(nil)
			errorsTest.ExpectEqual(err, errors.New("service is missing"))
			Expect(rtr).To(BeNil())
		})

		It("returns successfully", func() {
			rtr, err := authServiceApiV1.NewRouter(svc)
			Expect(err).ToNot(HaveOccurred())
			Expect(rtr).ToNot(BeNil())
		})
	})

	Context("with new router", func() {
		var rtr *authServiceApiV1.Router

		BeforeEach(func() {
			var err error
			rtr, err = authServiceApiV1.NewRouter(svc)
			Expect(err).ToNot(HaveOccurred())
			Expect(rtr).ToNot(BeNil())
		})

		Context("Routes", func() {
			It("returns the expected routes", func() {
				Expect(rtr.Routes()).ToNot(BeEmpty())
			})

			Context("Profile", func() {
				var res *testRest.ResponseWriter
				var req *rest.Request
				var ctx context.Context
				var handlerFunc rest.HandlerFunc
				var userID string
				var details request.AuthDetails
				var userProfile *user.Profile
				var userRoles []string
				var userDetails *user.User

				JustBeforeEach(func() {
					app, err := rest.MakeRouter(rtr.Routes()...)
					Expect(err).ToNot(HaveOccurred())
					Expect(app).ToNot(BeNil())
					handlerFunc = app.AppFunc()
				})

				BeforeEach(func() {
					userID = userTest.RandomUserID()
					res = testRest.NewResponseWriter()
					res.HeaderOutput = &http.Header{}
					req = testRest.NewRequest()
					ctx = log.NewContextWithLogger(req.Context(), logTest.NewLogger())
					req.Request = req.WithContext(ctx)

					userProfile = &user.Profile{
						FullName:      "Some User Profile",
						Birthday:      "2001-02-03",
						DiagnosisDate: "2002-03-04",
						About:         "About me",
						MRN:           "11223344",
					}
					userDetails = &user.User{
						UserID:   pointer.FromString(userID),
						Username: pointer.FromString("dev@tidepool.org"),
					}
					userRoles = []string{user.RolePatient}

					userAccessor.EXPECT().
						Get(gomock.Any(), userID).
						Return(userDetails, nil).AnyTimes()
				})

				Context("Legacy Profiles", func() {
					Context("GetProfile", func() {
						BeforeEach(func() {
							req.Method = http.MethodGet
							req.URL.Path = fmt.Sprintf("/v1/users/legacy/%s/profile", userID)
						})
						BeforeEach(func() {
							res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}
						})
						AfterEach(func() {
							res.AssertOutputsEmpty()
						})

						Context("as service", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								permsClient.EXPECT().
									UsersHaveSharingRelationship(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
							})

							It("it succeeds if the profile exists", func() {
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"), nil)

								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"))).To(MatchJSON(res.WriteInputs[0]))
							})

							It("it includes the clinician object if user is a clinic", func() {
								userProfile = &user.Profile{
									FullName: "Some Clinician",
								}
								userRoles = []string{user.RoleClinic}
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(userProfile.ToLegacyProfile(userRoles, "clinician@tidepool.org"), nil)
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userProfile.ToLegacyProfile(userRoles, "clinician@tidepool.org"))).To(MatchJSON(res.WriteInputs[0]))
								Expect(userProfile.ToLegacyProfile(userRoles, "clinician@tidepool.org").Clinic).NotTo(BeNil())
							})
						})

						Context("as user", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodSessionToken, userID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
							})

							It("retrieves user's own profile", func() {
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"), nil)
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"))).To(MatchJSON(res.WriteInputs[0]))
							})

							Context("other persons profile", func() {
								var otherPersonID string
								var otherProfile *user.LegacyUserProfile
								var sanitizedOtherProfile *user.LegacyUserProfile
								var otherDetails *user.User
								BeforeEach(func() {
									otherPersonID = userTest.RandomUserID()
									req.URL.Path = fmt.Sprintf("/v1/users/legacy/%s/profile", otherPersonID)
									otherProfile = &user.LegacyUserProfile{
										FullName: "Someone Else's Profile",
										Patient: &user.LegacyPatientProfile{
											Birthday:      "2002-03-04",
											DiagnosisDate: "2003-04-05",
											About:         "Not about me",
											MRN:           "11223346",
										},
									}
									sanitizedOtherProfile = &user.LegacyUserProfile{
										FullName: "Someone Else's Profile",
										Patient:  nil, // Expect no patient object
									}
									otherDetails = &user.User{
										UserID:   pointer.FromString(otherPersonID),
										Username: pointer.FromString("dev+other@tidepool.org"),
									}
								})
								It("fails to retrieve another person's profile if user does not have access", func() {
									permsClient.EXPECT().
										UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
										Return(false, nil).AnyTimes()
									handlerFunc(res, req)
									Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusUnauthorized}))
									res.WriteOutputs = nil
								})
								Context("with trustor permissions", func() {
									It("retrieves another person's profile if user has access", func() {
										permsClient.EXPECT().
											UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
											Return(true, nil).AnyTimes()
										permsClient.EXPECT().
											GetUserPermissions(gomock.Any(), userID, otherPersonID).
											Return(permission.Permissions{
												permission.Read: permission.Permission{},
											}, nil).AnyTimes()
										profileAccessor.EXPECT().
											FindLegacyUserProfile(gomock.Any(), otherPersonID).
											Return(otherProfile, nil).AnyTimes()
										userAccessor.EXPECT().
											Get(gomock.Any(), otherPersonID).
											Return(otherDetails, nil).AnyTimes()
										handlerFunc(res, req)
										Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
										Expect(json.Marshal(otherProfile)).To(MatchJSON(res.WriteInputs[0]))
									})
								})
								Context("without trustor permissions", func() {
									It("retrieves another person's sanitized profile if user does not have trustor permissions", func() {
										permsClient.EXPECT().
											UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
											Return(true, nil).AnyTimes()
										permsClient.EXPECT().
											GetUserPermissions(gomock.Any(), userID, otherPersonID).
											Return(nil, nil).AnyTimes()
										profileAccessor.EXPECT().
											FindLegacyUserProfile(gomock.Any(), otherPersonID).
											Return(otherProfile, nil).AnyTimes()
										userAccessor.EXPECT().
											Get(gomock.Any(), otherPersonID).
											Return(otherDetails, nil).AnyTimes()
										handlerFunc(res, req)
										Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
										Expect(json.Marshal(sanitizedOtherProfile)).To(MatchJSON(res.WriteInputs[0]))
									})
									It("retrieves another person's sanitized profile if user does not have trustor permissions and permissions client returns unauthorized", func() {
										permsClient.EXPECT().
											UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
											Return(true, nil).AnyTimes()
										permsClient.EXPECT().
											GetUserPermissions(gomock.Any(), userID, otherPersonID).
											Return(nil, request.ErrorUnauthorized()).AnyTimes()
										profileAccessor.EXPECT().
											FindLegacyUserProfile(gomock.Any(), otherPersonID).
											Return(otherProfile, nil).AnyTimes()
										userAccessor.EXPECT().
											Get(gomock.Any(), otherPersonID).
											Return(otherDetails, nil).AnyTimes()
										handlerFunc(res, req)
										Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
										Expect(json.Marshal(sanitizedOtherProfile)).To(MatchJSON(res.WriteInputs[0]))
									})
								})
							})
						})
					})

					Context("UpdateLegacyProfile", func() {
						var updatedProfile *user.LegacyUserProfile
						BeforeEach(func() {
							req.Method = http.MethodPost
							req.URL.Path = fmt.Sprintf("/v1/users/legacy/%s/profile", userID)

							updatedProfile = &user.LegacyUserProfile{
								FullName: "Updated User Profile",
								Patient: &user.LegacyPatientProfile{
									Birthday:      "2000-01-02",
									DiagnosisDate: "2001-02-03",
									About:         "Updated info",
									MRN:           "11223345",
								},
							}
							bites, err := json.Marshal(updatedProfile)

							Expect(err).ToNot(HaveOccurred())
							req.Body = io.NopCloser(bytes.NewReader(bites))
							res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}
						})
						AfterEach(func() {
							res.AssertOutputsEmpty()
						})

						Context("as service", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								permsClient.EXPECT().
									UsersHaveSharingRelationship(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
								profileAccessor.EXPECT().
									UpdateLegacyUserProfile(gomock.Any(), userID, gomock.Any()).
									Return(nil)
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(updatedProfile, nil)
							})

							It("succeeds", func() {
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(updatedProfile)).To(MatchJSON(res.WriteInputs[0]))
							})
						})

						Context("as user", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodSessionToken, userID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
							})

							It("successfully updates own profile", func() {
								profileAccessor.EXPECT().
									UpdateLegacyUserProfile(gomock.Any(), userID, gomock.Any()).
									Return(nil)
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(updatedProfile, nil)
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(updatedProfile)).To(MatchJSON(res.WriteInputs[0]))
							})

							It("fails to update another person's profile that the user does not have custodian access to", func() {
								otherPersonID := userTest.RandomUserID()
								req.URL.Path = fmt.Sprintf("/v1/users/legacy/%s/profile", otherPersonID)
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), userID, gomock.Not(userID)).
									Return(false, nil).AnyTimes()
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusUnauthorized}))
								res.WriteOutputs = nil
							})
						})
					})
				})

				Context("Non-legacy Profiles", func() {
					Context("GetProfile", func() {
						BeforeEach(func() {
							req.Method = http.MethodGet
							req.URL.Path = fmt.Sprintf("/v1/users/%s/profile", userID)
						})
						BeforeEach(func() {
							res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}
						})
						AfterEach(func() {
							res.AssertOutputsEmpty()
						})

						Context("as service", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								permsClient.EXPECT().
									UsersHaveSharingRelationship(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
							})

							It("it succeeds if the profile exists", func() {
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"), nil)
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userProfile)).To(MatchJSON(res.WriteInputs[0]))
							})
						})

						Context("as user", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodSessionToken, userID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
							})

							It("retrieves user's own profile", func() {
								profileAccessor.EXPECT().
									FindLegacyUserProfile(gomock.Any(), userID).
									Return(userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"), nil)
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userProfile)).To(MatchJSON(res.WriteInputs[0]))
							})

							Context("other persons profile", func() {
								var otherPersonID string
								var otherProfile *user.Profile
								var sanitizedOtherProfile *user.Profile
								var otherRoles []string
								var otherDetails *user.User
								BeforeEach(func() {
									otherPersonID = userTest.RandomUserID()
									req.URL.Path = fmt.Sprintf("/v1/users/%s/profile", otherPersonID)
									otherProfile = &user.Profile{
										FullName:      "Someone Else's Profile",
										Birthday:      "2002-03-04",
										DiagnosisDate: "2003-04-05",
										About:         "Not about me",
										MRN:           "11223346",
									}
									sanitizedOtherProfile = &user.Profile{
										FullName: "Someone Else's Profile",
									}
									otherDetails = &user.User{
										UserID:   pointer.FromString(otherPersonID),
										Username: pointer.FromString("dev+other@tidepool.org"),
									}
									otherRoles = []string{user.RolePatient}
								})
								It("fails to retrieve another person's profile if user does not have access", func() {
									permsClient.EXPECT().
										UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
										Return(false, nil).AnyTimes()
									handlerFunc(res, req)
									Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusUnauthorized}))
									res.WriteOutputs = nil
								})
								Context("with trustor permissions", func() {
									It("retrieves another person's profile if user has access", func() {
										permsClient.EXPECT().
											UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
											Return(true, nil).AnyTimes()
										permsClient.EXPECT().
											GetUserPermissions(gomock.Any(), userID, otherPersonID).
											Return(permission.Permissions{
												permission.Read: permission.Permission{},
											}, nil).AnyTimes()
										profileAccessor.EXPECT().
											FindLegacyUserProfile(gomock.Any(), otherPersonID).
											Return(otherProfile.ToLegacyProfile(otherRoles, "other@tidepool.org"), nil).AnyTimes()
										userAccessor.EXPECT().
											Get(gomock.Any(), otherPersonID).
											Return(otherDetails, nil).AnyTimes()
										handlerFunc(res, req)
										Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
										Expect(json.Marshal(otherProfile)).To(MatchJSON(res.WriteInputs[0]))
									})
								})
								Context("without trustor permissions", func() {
									It("retrieves another person's profile if user has access", func() {
										permsClient.EXPECT().
											UsersHaveSharingRelationship(gomock.Any(), userID, otherPersonID).
											Return(true, nil).AnyTimes()
										permsClient.EXPECT().
											GetUserPermissions(gomock.Any(), userID, otherPersonID).
											Return(nil, nil).AnyTimes()
										profileAccessor.EXPECT().
											FindLegacyUserProfile(gomock.Any(), otherPersonID).
											Return(otherProfile.ToLegacyProfile(otherRoles, "other@tidepool.org"), nil).AnyTimes()
										userAccessor.EXPECT().
											Get(gomock.Any(), otherPersonID).
											Return(otherDetails, nil).AnyTimes()
										handlerFunc(res, req)
										Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
										Expect(json.Marshal(sanitizedOtherProfile)).To(MatchJSON(res.WriteInputs[0]))
									})
								})
							})
						})
					})

					Context("UpdateProfile", func() {
						var updatedProfile *user.Profile
						BeforeEach(func() {
							req.Method = http.MethodPost
							req.URL.Path = fmt.Sprintf("/v1/users/%s/profile", userID)

							updatedProfile = &user.Profile{
								FullName:      "Updated User Profile",
								Birthday:      "2000-01-02",
								DiagnosisDate: "2001-02-03",
								About:         "Updated info",
								MRN:           "11223345",
							}

							bites, err := json.Marshal(updatedProfile)

							Expect(err).ToNot(HaveOccurred())
							req.Body = io.NopCloser(bytes.NewReader(bites))
							res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}
						})
						AfterEach(func() {
							res.AssertOutputsEmpty()
						})

						Context("as service", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								permsClient.EXPECT().
									UsersHaveSharingRelationship(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()

								profileAccessor.EXPECT().
									UpdateUserProfile(gomock.Any(), userID, updatedProfile).
									Return(nil).AnyTimes()
							})

							It("succeeds", func() {
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(updatedProfile)).To(MatchJSON(res.WriteInputs[0]))
							})
						})

						Context("as user", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodSessionToken, userID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								profileAccessor.EXPECT().
									UpdateUserProfile(gomock.Any(), userID, updatedProfile).
									Return(nil).AnyTimes()
							})

							It("successfully updates own profile", func() {
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(updatedProfile)).To(MatchJSON(res.WriteInputs[0]))
							})
							It("fails to update another person's profile that the user does not have custodian access to", func() {
								otherPersonID := userTest.RandomUserID()
								req.URL.Path = fmt.Sprintf("/v1/users/%s/profile", otherPersonID)
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), userID, gomock.Not(userID)).
									Return(false, nil).AnyTimes()
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusUnauthorized}))
								res.WriteOutputs = nil
							})
						})
					})
				})
			})

			Context("users/:userId/users", func() {
				var res *testRest.ResponseWriter
				var req *rest.Request
				var ctx context.Context
				var handlerFunc rest.HandlerFunc
				var userID string
				var details request.AuthDetails

				JustBeforeEach(func() {
					app, err := rest.MakeRouter(rtr.Routes()...)
					Expect(err).ToNot(HaveOccurred())
					Expect(app).ToNot(BeNil())
					handlerFunc = app.AppFunc()
				})

				Context("unclaimed custodial account", func() {
					var unclaimedCustodialUserID string
					var unclaimedCustodialProfile user.Profile
					var unclaimedCustodialLegacyProfile user.LegacyUserProfile
					var unclaimedCustodialDetails *user.User
					var sanitizedUnclaimedCustodialDetails *user.User
					var unclaimedRoles []string
					var clinicianUserID string
					var clinicianProfile user.Profile
					var clinicianDetails *user.User
					var clinicianRoles []string
					BeforeEach(func() {
						clinicianUserID = userTest.RandomUserID()
						unclaimedCustodialUserID = userTest.RandomUserID()
						res = testRest.NewResponseWriter()
						res.HeaderOutput = &http.Header{}
						req = testRest.NewRequest()
						ctx = log.NewContextWithLogger(req.Context(), logTest.NewLogger())
						req.Request = req.WithContext(ctx)
						req.Method = http.MethodGet
						req.URL.Path = fmt.Sprintf("/users/%s/users", clinicianUserID)
						res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}

						unclaimedCustodialProfile = user.Profile{
							FullName:      "Unclaimed Custodial",
							Birthday:      "2001-02-03",
							DiagnosisDate: "2002-03-04",
							About:         "About me",
							MRN:           "11223344",
						}
						unclaimedCustodialLegacyProfile = user.LegacyUserProfile{
							FullName: "Unclaimed Custodial",
							Patient: &user.LegacyPatientProfile{
								Birthday:      "2001-02-03",
								DiagnosisDate: "2002-03-04",
								About:         "About me",
								MRN:           "11223344",
							},
						}
						unclaimedRoles = []string{user.RolePatient}
						unclaimedCustodialDetails = &user.User{
							UserID:        pointer.FromString(unclaimedCustodialUserID),
							Username:      pointer.FromString("unclaimed-custodial-automation+999@tidepool.org"),
							EmailVerified: pointer.FromBool(false),
							Roles:         &unclaimedRoles,
							Profile:       &unclaimedCustodialProfile,
						}
						sanitizedUnclaimedCustodialDetails = &user.User{
							UserID:        pointer.FromString(unclaimedCustodialUserID),
							Username:      nil,
							EmailVerified: pointer.FromBool(false),
							Roles:         &unclaimedRoles,
							Profile:       &unclaimedCustodialProfile,
						}

						clinicianRoles = []string{user.RoleClinic}
						clinicianProfile = user.Profile{
							FullName: "Mr. Clinician",
							Clinic:   &user.ClinicProfile{},
						}
						clinicianDetails = &user.User{
							UserID:        pointer.FromString(clinicianUserID),
							Username:      pointer.FromString("clinician@tidepool.org"),
							EmailVerified: pointer.FromBool(true),
							Roles:         &clinicianRoles,
							Profile:       &clinicianProfile,
						}

						var s string
						userAccessor.EXPECT().
							Get(gomock.Any(), gomock.AssignableToTypeOf(s)).
							DoAndReturn(
								func(ctx context.Context, id string) (*user.User, error) {
									switch id {
									case clinicianUserID:
										return clinicianDetails, nil
									case unclaimedCustodialUserID:
										return unclaimedCustodialDetails, nil
									}
									return nil, user.ErrUserNotFound
								}).AnyTimes()

						profileAccessor.EXPECT().
							FindLegacyUserProfile(gomock.Any(), gomock.AssignableToTypeOf(s)).
							DoAndReturn(
								func(ctx context.Context, id string) (*user.LegacyUserProfile, error) {
									switch id {
									case clinicianUserID:
										return clinicianProfile.ToLegacyProfile(clinicianRoles, "clinician@tidepool.org"), nil
									case unclaimedCustodialUserID:
										return unclaimedCustodialProfile.ToLegacyProfile(unclaimedRoles, "unclaimed-custodial-automation+999@tidepool.org"), nil
									}
									return nil, user.ErrUserProfileNotFound
								}).AnyTimes()

						permsClient.EXPECT().
							HasCustodianPermissions(gomock.Any(), clinicianUserID, unclaimedCustodialUserID).
							Return(true, nil).AnyTimes()
						permsClient.EXPECT().
							PermissionsGrantedToUser(gomock.Any(), clinicianUserID).
							Return(permission.Permissions{
								clinicianUserID: permission.Permission{
									permission.Owner: map[string]any{},
								},
								unclaimedCustodialUserID: permission.Permission{
									permission.Custodian: map[string]any{},
								},
							}, nil).AnyTimes()
						permsClient.EXPECT().
							PermissionsGrantedByUser(gomock.Any(), unclaimedCustodialUserID).
							Return(permission.Permissions{
								unclaimedCustodialUserID: permission.Permission{
									permission.Owner: map[string]any{},
								},
								clinicianUserID: permission.Permission{
									permission.Custodian: map[string]any{},
								},
							}, nil).AnyTimes()
						permsClient.EXPECT().
							PermissionsGrantedByUser(gomock.Any(), clinicianUserID).
							Return(permission.Permissions{
								clinicianUserID: permission.Permission{
									permission.Owner: map[string]any{},
								},
							}, nil).AnyTimes()
					})

					Context("as clinician with custodial permissions", func() {
						BeforeEach(func() {
							details = request.NewAuthDetails(request.MethodSessionToken, clinicianUserID, authTest.NewSessionToken())
							req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
							var s string
							permsClient.EXPECT().
								HasCustodianPermissions(gomock.Any(), gomock.AssignableToTypeOf(s), gomock.AssignableToTypeOf(s)).
								DoAndReturn(
									func(ctx context.Context, granteeID, grantorID string) (bool, error) {
										return granteeID == grantorID || (grantorID == unclaimedCustodialUserID && granteeID == clinicianUserID), nil
									}).AnyTimes()
						})
						It("returns custodial profile w/o the unclaimed email", func() {
							userResults := []user.TrustUser{
								{
									User:    *sanitizedUnclaimedCustodialDetails,
									Profile: &unclaimedCustodialLegacyProfile,
									TrustPermissions: user.TrustPermissions{
										TrustorPermissions: &permission.Permission{
											permission.Custodian: struct{}{},
										},
									},
								},
							}
							handlerFunc(res, req)
							Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
							Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
						})
					})

					Context("as service", func() {
						BeforeEach(func() {
							details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
							req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
							permsClient.EXPECT().
								HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
								Return(true, nil).AnyTimes()
						})
						It("returns custodial profile without the unclaimed custodial email", func() {
							userResults := []user.TrustUser{
								{
									User:    *unclaimedCustodialDetails,
									Profile: &unclaimedCustodialLegacyProfile,
									TrustPermissions: user.TrustPermissions{
										TrustorPermissions: &permission.Permission{
											permission.Custodian: map[string]any{},
										},
									},
								},
							}
							handlerFunc(res, req)
							Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
							Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
						})
					})
				})

				Context("claimed accounts", func() {
					var userProfile user.Profile
					var userLegacyProfile *user.LegacyUserProfile
					var userRoles []string
					var userDetails *user.User
					var sanitizedUserDetails *user.User
					var shareeUserID string
					var shareeRoles []string
					var shareeProfile *user.Profile
					var limitedShareeLegacyProfile *user.LegacyUserProfile
					var shareeDetails *user.User
					var limitedShareeDetails *user.User
					BeforeEach(func() {
						userID = userTest.RandomUserID()
						shareeUserID = userTest.RandomUserID()
						res = testRest.NewResponseWriter()
						res.HeaderOutput = &http.Header{}
						req = testRest.NewRequest()
						ctx = log.NewContextWithLogger(req.Context(), logTest.NewLogger())
						req.Request = req.WithContext(ctx)
						req.Method = http.MethodGet
						req.URL.Path = fmt.Sprintf("/users/%s/users", shareeUserID)
						res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}

						userProfile = user.Profile{
							FullName:      "Some User Profile",
							Birthday:      "2001-02-03",
							DiagnosisDate: "2002-03-04",
							About:         "About me",
							MRN:           "11223344",
						}
						userLegacyProfile = &user.LegacyUserProfile{
							FullName: "Some User Profile",
							Patient: &user.LegacyPatientProfile{
								Birthday:      "2001-02-03",
								DiagnosisDate: "2002-03-04",
								About:         "About me",
								MRN:           "11223344",
								Email:         "dev@tidepool.org",
							},
							Emails: []string{"dev@tidepool.org"},
						}

						userRoles = []string{user.RolePatient}
						userDetails = &user.User{
							UserID:        pointer.FromString(userID),
							Username:      pointer.FromString("dev@tidepool.org"),
							EmailVerified: pointer.FromBool(true),
							Roles:         &userRoles,
							Profile:       &userProfile,
						}
						sanitizedUserDetails = &user.User{
							UserID:        pointer.FromString(userID),
							Username:      pointer.FromString("dev@tidepool.org"),
							EmailVerified: pointer.FromBool(true),
							Roles:         &userRoles,
							Profile:       &userProfile,
						}
						shareeProfile = &user.Profile{
							FullName:      "Someone Else's Profile",
							Birthday:      "2002-03-04",
							DiagnosisDate: "2003-04-05",
							About:         "Not about me",
							MRN:           "11223346",
						}
						limitedShareeLegacyProfile = &user.LegacyUserProfile{
							FullName: "Someone Else's Profile",
						}
						shareeRoles = []string{user.RolePatient}
						shareeDetails = &user.User{
							UserID:        pointer.FromString(shareeUserID),
							Username:      pointer.FromString("sharee@tidepool.org"),
							EmailVerified: pointer.FromBool(true),
							Roles:         &shareeRoles,
							Profile:       shareeProfile,
						}
						limitedShareeDetails = &user.User{
							UserID:        pointer.FromString(shareeUserID),
							Username:      pointer.FromString("sharee@tidepool.org"),
							EmailVerified: pointer.FromBool(true),
							Roles:         &shareeRoles,
						}

						var s string
						userAccessor.EXPECT().
							Get(gomock.Any(), gomock.AssignableToTypeOf(s)).
							DoAndReturn(
								func(ctx context.Context, id string) (*user.User, error) {
									switch id {
									case userID:
										return userDetails, nil
									case shareeUserID:
										return shareeDetails, nil
									}
									return nil, user.ErrUserNotFound
								}).AnyTimes()

						profileAccessor.EXPECT().
							FindLegacyUserProfile(gomock.Any(), gomock.AssignableToTypeOf(s)).
							DoAndReturn(
								func(ctx context.Context, id string) (*user.LegacyUserProfile, error) {
									switch id {
									case userID:
										return userProfile.ToLegacyProfile(userRoles, "dev@tidepool.org"), nil
									case shareeUserID:
										return shareeProfile.ToLegacyProfile(shareeRoles, "dev@tidepool.org"), nil
									}
									return nil, user.ErrUserProfileNotFound
								}).AnyTimes()

						permsClient.EXPECT().
							HasCustodianPermissions(gomock.Any(), shareeUserID, userID).
							Return(true, nil).AnyTimes()

					})
					AfterEach(func() {
						res.AssertOutputsEmpty()
					})

					Context("with trustor permissions", func() {
						BeforeEach(func() {
							permsClient.EXPECT().
								PermissionsGrantedToUser(gomock.Any(), userID).
								Return(permission.Permissions{
									userID: permission.Permission{
										permission.Owner: map[string]any{},
									},
								}, nil).AnyTimes()
							permsClient.EXPECT().
								PermissionsGrantedToUser(gomock.Any(), shareeUserID).
								Return(permission.Permissions{
									shareeUserID: permission.Permission{
										permission.Owner: map[string]any{},
									},
									userID: permission.Permission{
										permission.Read: map[string]any{},
									},
								}, nil).AnyTimes()

							permsClient.EXPECT().
								PermissionsGrantedByUser(gomock.Any(), userID).
								Return(permission.Permissions{
									userID: permission.Permission{
										permission.Owner: map[string]any{},
									},
								}, nil).AnyTimes()
							permsClient.EXPECT().
								PermissionsGrantedByUser(gomock.Any(), shareeUserID).
								Return(permission.Permissions{
									shareeUserID: permission.Permission{
										permission.Owner: map[string]any{},
									},
								}, nil).AnyTimes()
						})
						Context("as service", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
							})
							It("returns sharer's user info w/ sharee.", func() {
								userResults := []user.TrustUser{
									{
										User:    *userDetails,
										Profile: userLegacyProfile,
										Emails:  []string{"dev@tidepool.org"},
										TrustPermissions: user.TrustPermissions{
											TrustorPermissions: &permission.Permission{
												permission.Read: map[string]any{},
											},
										},
									},
								}
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
							})
						})

						Context("as user", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodSessionToken, shareeUserID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								var s string
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.AssignableToTypeOf(s), gomock.AssignableToTypeOf(s)).
									DoAndReturn(
										func(ctx context.Context, granteeID, grantorID string) (bool, error) {
											return granteeID == grantorID || (grantorID == userID && granteeID == shareeUserID), nil
										}).AnyTimes()
							})
							It("returns sharer's full user info w/ sharee.", func() {
								userResults := []user.TrustUser{
									{
										User:    *sanitizedUserDetails,
										Profile: userLegacyProfile,
										Emails:  []string{"dev@tidepool.org"},
										TrustPermissions: user.TrustPermissions{
											TrustorPermissions: &permission.Permission{
												permission.Read: struct{}{},
											},
										},
									},
								}
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
							})
							It("excludes self and returns empty if nothing shared.", func() {
								req.Method = http.MethodGet
								req.URL.Path = fmt.Sprintf("/users/%s/users", userID)
								res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}

								userResults := []user.TrustUser{}
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
							})
						})
					})

					Context("with trustee permissions", func() {
						BeforeEach(func() {
							permsClient.EXPECT().
								PermissionsGrantedToUser(gomock.Any(), userID).
								Return(permission.Permissions{
									userID: permission.Permission{
										permission.Owner: map[string]any{},
									},
								}, nil).AnyTimes()
							permsClient.EXPECT().
								PermissionsGrantedToUser(gomock.Any(), shareeUserID).
								Return(permission.Permissions{
									shareeUserID: permission.Permission{
										permission.Owner: map[string]any{},
									},
									userID: permission.Permission{
										permission.Read: map[string]any{},
									},
								}, nil).AnyTimes()

							permsClient.EXPECT().
								PermissionsGrantedByUser(gomock.Any(), userID).
								Return(permission.Permissions{
									userID: permission.Permission{
										permission.Owner: map[string]any{},
									},
									shareeUserID: permission.Permission{
										permission.Read: map[string]any{},
									},
								}, nil).AnyTimes()
							permsClient.EXPECT().
								PermissionsGrantedByUser(gomock.Any(), shareeUserID).
								Return(permission.Permissions{
									shareeUserID: permission.Permission{
										permission.Owner: map[string]any{},
									},
								}, nil).AnyTimes()
						})
						Context("as service", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodServiceSecret, "", authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.Any(), gomock.Any()).
									Return(true, nil).AnyTimes()
							})
							It("returns full sharer details if service", func() {
								userResults := []user.TrustUser{
									{
										User:    *userDetails,
										Emails:  []string{"dev@tidepool.org"},
										Profile: userLegacyProfile,
										TrustPermissions: user.TrustPermissions{
											TrustorPermissions: &permission.Permission{
												permission.Read: struct{}{},
											},
										},
									},
								}
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
							})
						})

						Context("as user", func() {
							BeforeEach(func() {
								details = request.NewAuthDetails(request.MethodSessionToken, shareeUserID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								var s string
								permsClient.EXPECT().
									HasCustodianPermissions(gomock.Any(), gomock.AssignableToTypeOf(s), gomock.AssignableToTypeOf(s)).
									DoAndReturn(
										func(ctx context.Context, granteeID, grantorID string) (bool, error) {
											return granteeID == grantorID || (grantorID == userID && granteeID == shareeUserID), nil
										}).AnyTimes()
							})
							It("returns sharer's sanitized user info along with profile w/ sharee", func() {
								userResults := []user.TrustUser{
									{
										User:    *sanitizedUserDetails,
										Profile: userLegacyProfile,
										Emails:  []string{"dev@tidepool.org"},
										TrustPermissions: user.TrustPermissions{
											TrustorPermissions: &permission.Permission{
												permission.Read: struct{}{},
											},
										},
									},
								}
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
							})
							It("returns limited profile info of users if only has trusteePermissions", func() {
								req.Method = http.MethodGet
								req.URL.Path = fmt.Sprintf("/users/%s/users", userID)
								details = request.NewAuthDetails(request.MethodSessionToken, userID, authTest.NewSessionToken())
								req.Request = req.WithContext(request.NewContextWithAuthDetails(req.Context(), details))
								res.WriteOutputs = []testRest.WriteOutput{{BytesWritten: 0, Error: nil}}

								userResults := []user.TrustUser{
									{
										User:    *limitedShareeDetails,
										Emails:  []string{"sharee@tidepool.org"},
										Profile: limitedShareeLegacyProfile,
										TrustPermissions: user.TrustPermissions{
											TrusteePermissions: &permission.Permission{
												permission.Read: struct{}{},
											},
										},
									},
								}
								handlerFunc(res, req)
								Expect(res.WriteHeaderInputs).To(Equal([]int{http.StatusOK}))
								Expect(json.Marshal(userResults)).To(MatchJSON(res.WriteInputs[0]))
							})
						})
					})
				})
			})
		})
	})
})
