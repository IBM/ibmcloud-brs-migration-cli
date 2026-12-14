/**
 * (C) Copyright IBM Corp. 2026.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main_test

import (
	"fmt"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gexec"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
)

const credentialErrMsg = "Could not authenticate the plug-in.\nYou must either log in with 'ibmcloud login', export credentials as environment variables, or store them in a credentials file.\nFor more information, see https://github.com/IBM/ibm-cloud-sdk-common/blob/main/README.md#define-configuration-properties.\nError"

var testExecutable string

var _ = BeforeSuite(func() {
	defer GinkgoRecover()
	var err error
	testExecutable, err = Build("./main.go")
	Expect(err).To(BeNil())

	err = os.Mkdir("cleandir", 0755)
	Expect(err).To(BeNil())
})

var _ = AfterSuite(func() {
	defer GinkgoRecover()
	CleanupBuildArtifacts()

	err := os.RemoveAll("cleandir")
	Expect(err).To(BeNil())
})

var _ = Describe("backup-recovery-migration CLI plug-in", func() {
	var testServer *httptest.Server
	var testEnvironment []string

	runCmd := func(arguments, inputs []string) (*Session, error) {
		cmd := exec.Command(testExecutable, arguments...)
		cmd.Env = append(cmd.Env, testEnvironment...)
		// Prevent the service to create the authenticator from credentials file.
		cmd.Env = append(cmd.Env, "IBM_CREDENTIALS_FILE=''", "HOME=''", "USERPROFILE=''", "HOMEPATH=''")
		cmd.Dir = "cleandir"

		// Handle interactive mode.
		if inputs != nil {
			// Use the stdin of the subprocess to pass inputs to the command (interactively).
			stdin, err := cmd.StdinPipe()
			if err != nil {
				return nil, err
			}


			// Launch a separate thread which will send each input
			// into the subprocess. It's important to close the
			// `stdin` inside at the end of this block and not outside.
			go func() {
				defer stdin.Close()
				for _, input := range inputs {
					_, _ = io.WriteString(stdin, input+"\n")
				}
			}()
		}

		session, err := Start(cmd, GinkgoWriter, GinkgoWriter)
		// Timeout after 10 seconds.
		session.Wait(10)

		return session, err
	}

	Describe("Run the `migration create` command", func() {
		var (
			operationPath = "/migrations"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"create",
					`--name=prod-classic-to-vpc`,
					`--brs-crn=crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::`,
					`--description=Migrate production Classic workloads to VPC`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"create",
					`--name=prod-classic-to-vpc`,
					`--brs-crn=crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::`,
					`--description=Migrate production Classic workloads to VPC`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"create",
					`--name=prod-classic-to-vpc`,
					`--brs-crn=crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::`,
					`--description=Migrate production Classic workloads to VPC`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"migration",
					"create",
					`--name=prod-classic-to-vpc`,
					`--brs-crn=crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::`,
					`--description=Migrate production Classic workloads to VPC`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"migration",
					"create",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})
		})
	})

	Describe("Run the `migration list` command", func() {
		var (
			operationPath = "/migrations"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list",
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list",
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list",
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"migration",
					"list",
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})
		})
	})

	Describe("Run the `migration list-instance` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list-instance",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list-instance",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list-instance",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"migration",
					"list-instance",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--limit=10`,
					`--start=testString`,
					`--state=active`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"migration",
					"list-instance",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"list-instance",
					`--brs-instance`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
			})
		})
	})

	Describe("Run the `migration get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"migration",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"migration",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `migration update` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("PATCH"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--name=prod-classic-to-vpc-v2`,
					`--description=Updated migration description`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--name=prod-classic-to-vpc-v2`,
					`--description=Updated migration description`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("PATCH"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--name=prod-classic-to-vpc-v2`,
					`--description=Updated migration description`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"migration",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--name=prod-classic-to-vpc-v2`,
					`--description=Updated migration description`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"migration",
					"update",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"update",
					`--brs-instance`, "",
					`--migration-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `migration delete` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					requestCallback(req)
					res.WriteHeader(204)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--output=json`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--force`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"migration",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"migration",
					"delete",
					`--force`,
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"migration",
					"delete",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `host list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"hosts": [{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["testString"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "testString"}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--type=virtual_server`,
					`--migrated=true`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--type=virtual_server`,
					`--migrated=true`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"hosts": [{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["testString"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "testString"}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--type=virtual_server`,
					`--migrated=true`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"host",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--type=virtual_server`,
					`--migrated=true`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"host",
					"list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"list",
					`--brs-instance`, "",
					`--migration-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `host get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts/host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["testString"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "testString"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["testString"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "testString"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"host",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"host",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--host-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required host-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `host status` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts/host-a1b2c3d4-e5f6-7890-abcd-ef1234567890/status"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["testString"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "testString"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"status",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"status",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["testString"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "testString"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"status",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"host",
					"status",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"host",
					"status",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"host",
					"status",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--host-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required host-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `volume list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"volumes": [{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["testString"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--storage-type=block`,
					`--migrated=true`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--storage-type=block`,
					`--migrated=true`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"volumes": [{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["testString"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--storage-type=block`,
					`--migrated=true`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"volume",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--storage-type=block`,
					`--migrated=true`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"volume",
					"list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"list",
					`--brs-instance`, "",
					`--migration-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `volume get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes/vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["testString"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["testString"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"volume",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"volume",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--volume-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required volume-id option must not be empty."))
			})
		})
	})

	Describe("Run the `volume update` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes/vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("PATCH"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["testString"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--host-attachments=[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--host-attachments=[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["testString"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
			It("but there is a single extranous field", func() {
				args := []string{
					"volume",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--host-attachments=[{"host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","mount_path":"/mnt/data","type":"ext4","block_device":"/dev/xvdc","absolutelyExtraneousField1":null}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There is an unsupported field in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField1'\n`))
			})

			It("but there are multiple extranous fields", func() {
				args := []string{
					"volume",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--host-attachments=[{"host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","mount_path":"/mnt/data","type":"ext4","block_device":"/dev/xvdc","absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There are multiple unsupported fields in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField[12], #\.(\[0\]\.)?absolutelyExtraneousField[12]'\n`))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("PATCH"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--host-attachments=[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"volume",
					"update",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
					`--host-attachments=[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"volume",
					"update",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"volume",
					"update",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--volume-id`, "",
					`--host-attachments=[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required volume-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload create` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "testString"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--payloads=[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`,
					`--name=prod-to-vpc-migration`,
					`--workload-type=classic_to_vpc`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--payloads=[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`,
					`--name=prod-to-vpc-migration`,
					`--workload-type=classic_to_vpc`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "testString"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
			It("but there is a single extranous field", func() {
				args := []string{
					"workload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--payloads=[{"source_host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","destination_host_id":"host-b2c3d4e5-f6a7-8901-bcde-f01234567890","data_specs":[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"}}],"absolutelyExtraneousField1":null}]`,
					`--name=prod-to-vpc-migration`,
					`--workload-type=classic_to_vpc`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There is an unsupported field in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField1'\n`))
			})

			It("but there are multiple extranous fields", func() {
				args := []string{
					"workload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--payloads=[{"source_host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","destination_host_id":"host-b2c3d4e5-f6a7-8901-bcde-f01234567890","data_specs":[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"}}],"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}]`,
					`--name=prod-to-vpc-migration`,
					`--workload-type=classic_to_vpc`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There are multiple unsupported fields in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField[12], #\.(\[0\]\.)?absolutelyExtraneousField[12]'\n`))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--payloads=[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`,
					`--name=prod-to-vpc-migration`,
					`--workload-type=classic_to_vpc`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--payloads=[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`,
					`--name=prod-to-vpc-migration`,
					`--workload-type=classic_to_vpc`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload",
					"create",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"create",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--payloads=[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"workloads": [{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "testString"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"workloads": [{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "testString"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload",
					"list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"list",
					`--brs-instance`, "",
					`--migration-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "testString"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "testString"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload delete` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					requestCallback(req)
					res.WriteHeader(202)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--output=json`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--force`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload",
					"delete",
					`--force`,
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"delete",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload mark-complete` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/complete"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					res.WriteHeader(202)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"mark-complete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--delete-source-resources=false`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"mark-complete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--delete-source-resources=false`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"mark-complete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--delete-source-resources=false`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload",
					"mark-complete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--delete-source-resources=false`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload",
					"mark-complete",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"mark-complete",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload history-list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/history"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"history": [{"id": "hist-f6a7b8c9-d0e1-2345-f012-345678901234", "state": "canceled", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2024-06-15T14:32:00.000Z", "message": "Workload completed successfully."}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"history-list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"history-list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"history": [{"id": "hist-f6a7b8c9-d0e1-2345-f012-345678901234", "state": "canceled", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2024-06-15T14:32:00.000Z", "message": "Workload completed successfully."}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"history-list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload",
					"history-list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload",
					"history-list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload",
					"history-list",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-schedule get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-schedule",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-schedule",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-schedule set` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					res.WriteHeader(202)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-policy={"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}`,
					`--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`,
					`--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
					`--retry-options={"retries": 0, "retry_interval_mins": 1}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-policy={"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}`,
					`--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`,
					`--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
					`--retry-options={"retries": 0, "retry_interval_mins": 1}`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
			It("but there is a single extranous field", func() {
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-policy={"regular":{"incremental":{"schedule":{"unit":"days","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1},"day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]},"month_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"full":{"schedule":{"unit":"weeks","day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]},"month_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"retention":{"unit":"days","duration":30}},"log":{"schedule":{"unit":"minutes","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1}}},"absolutelyExtraneousField1":null}`,
					`--blackout-window=[{"day":"sunday","start_time":{"hour":0,"minute":0,"timezone":"America/New_York"},"end_time":{"hour":0,"minute":0,"timezone":"America/New_York"},"absolutelyExtraneousField1":null}]`,
					`--extended-retention=[{"schedule":{"unit":"runs","frequency":1},"retention":{"unit":"days","duration":30},"run_type":"regular","absolutelyExtraneousField1":null}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
					`--retry-options={"retries":0,"retry_interval_mins":1,"absolutelyExtraneousField1":null}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There is an unsupported field in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField1'\n`))
			})

			It("but there are multiple extranous fields", func() {
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-policy={"regular":{"incremental":{"schedule":{"unit":"days","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1},"day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]},"month_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"full":{"schedule":{"unit":"weeks","day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]},"month_schedule":{"day_of_week":["sunday","monday","tuesday","wednesday","thursday","friday","saturday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"retention":{"unit":"days","duration":30}},"log":{"schedule":{"unit":"minutes","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1}}},"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}`,
					`--blackout-window=[{"day":"sunday","start_time":{"hour":0,"minute":0,"timezone":"America/New_York"},"end_time":{"hour":0,"minute":0,"timezone":"America/New_York"},"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}]`,
					`--extended-retention=[{"schedule":{"unit":"runs","frequency":1},"retention":{"unit":"days","duration":30},"run_type":"regular","absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
					`--retry-options={"retries":0,"retry_interval_mins":1,"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There are multiple unsupported fields in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField[12], #\.(\[0\]\.)?absolutelyExtraneousField[12]'\n`))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-policy={"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}`,
					`--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`,
					`--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
					`--retry-options={"retries": 0, "retry_interval_mins": 1}`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-policy={"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}`,
					`--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`,
					`--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
					`--retry-options={"retries": 0, "retry_interval_mins": 1}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-schedule",
					"set",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`,
					`--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})

			It("because exploded options that are required by the SDK are missing", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"set",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`,
					`--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`,
					`--name=daily-incremental-weekly-full`,
					`--description=Daily incremental with weekly full backup and 30-day retention`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The backup-policy option is required."))
			})
		})
	})

	Describe("Run the `workload-schedule delete` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					requestCallback(req)
					res.WriteHeader(204)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--output=json`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--force`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-schedule",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-schedule",
					"delete",
					`--force`,
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-schedule",
					"delete",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-payload create` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`,
					`--data-specs=[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`,
					`--data-specs=[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
			It("but there is a single extranous field", func() {
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`,
					`--data-specs=[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"absolutelyExtraneousField1":null}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There is an unsupported field in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField1'\n`))
			})

			It("but there are multiple extranous fields", func() {
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`,
					`--data-specs=[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There are multiple unsupported fields in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField[12], #\.(\[0\]\.)?absolutelyExtraneousField[12]'\n`))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`,
					`--data-specs=[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`,
					`--data-specs=[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-payload",
					"create",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"create",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--source-host-id`, "",
					`--destination-host-id`, "",
					`--data-specs=[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-payload list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-payload",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-payload",
					"list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"list",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-payload delete` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads/pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					requestCallback(req)
					res.WriteHeader(204)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--payload-id=pl-c3d4e5f6-a7b8-9012-cdef-012345678901`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--payload-id=pl-c3d4e5f6-a7b8-9012-cdef-012345678901`,
					`--output=json`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("DELETE"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--payload-id=pl-c3d4e5f6-a7b8-9012-cdef-012345678901`,
					`--force`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-payload",
					"delete",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--payload-id=pl-c3d4e5f6-a7b8-9012-cdef-012345678901`,
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-payload",
					"delete",
					`--force`,
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-payload",
					"delete",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--payload-id`, "",
					`--force`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required payload-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-run create` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprintf(res, "%s", `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-type=full`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-type=full`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-type=full`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-run",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--backup-type=full`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-run",
					"create",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"create",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--backup-type`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-run list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"runs": [{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
					`--status=accepted,running,canceling,canceled,succeeded,failed`,
					`--run-type=scheduled`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
					`--status=accepted,running,canceling,canceled,succeeded,failed`,
					`--run-type=scheduled`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"runs": [{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
					`--status=accepted,running,canceling,canceled,succeeded,failed`,
					`--run-type=scheduled`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-run",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--limit=10`,
					`--start=testString`,
					`--status=accepted,running,canceling,canceled,succeeded,failed`,
					`--run-type=scheduled`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-run",
					"list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"list",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-run get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs/run-e5f6a7b8-c9d0-1234-ef01-234567890123"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-run",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-run",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--run-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required run-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `workload-run cancel` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs/run-e5f6a7b8-c9d0-1234-ef01-234567890123/cancel"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					res.WriteHeader(202)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"workload-run",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
					`--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"workload-run",
					"cancel",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"workload-run",
					"cancel",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--workload-id`, "",
					`--run-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required run-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required workload-id option must not be empty."))
			})
		})
	})

	Describe("Run the `discover create` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprintf(res, "%s", `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789"}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--env=classic`,
					`--location=us-south-1`,
					`--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`,
					`--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`,
					`--compute={"types": ["virtual_server","bare_metal"]}`,
					`--storage={"types": ["block","file","san","local"]}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--env=classic`,
					`--location=us-south-1`,
					`--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`,
					`--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`,
					`--compute={"types": ["virtual_server","bare_metal"]}`,
					`--storage={"types": ["block","file","san","local"]}`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789"}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
			It("but there is a single extranous field", func() {
				args := []string{
					"discover",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--env=classic`,
					`--location=us-south-1`,
					`--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`,
					`--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`,
					`--compute={"types":["virtual_server","bare_metal"],"absolutelyExtraneousField1":null}`,
					`--storage={"types":["block","file","san","local"],"absolutelyExtraneousField1":null}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There is an unsupported field in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField1'\n`))
			})

			It("but there are multiple extranous fields", func() {
				args := []string{
					"discover",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--env=classic`,
					`--location=us-south-1`,
					`--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`,
					`--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`,
					`--compute={"types":["virtual_server","bare_metal"],"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}`,
					`--storage={"types":["block","file","san","local"],"absolutelyExtraneousField1":null,"absolutelyExtraneousField2":null}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
				Expect(string(session.Err.Contents())).To(MatchRegexp(`^There are multiple unsupported fields in JSON flag '.+': '#\.(\[0\]\.)?absolutelyExtraneousField[12], #\.(\[0\]\.)?absolutelyExtraneousField[12]'\n`))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--env=classic`,
					`--location=us-south-1`,
					`--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`,
					`--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`,
					`--compute={"types": ["virtual_server","bare_metal"]}`,
					`--storage={"types": ["block","file","san","local"]}`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"discover",
					"create",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--env=classic`,
					`--location=us-south-1`,
					`--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`,
					`--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`,
					`--compute={"types": ["virtual_server","bare_metal"]}`,
					`--storage={"types": ["block","file","san","local"]}`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"discover",
					"create",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"create",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--env`, "",
					`--location`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `discover list` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"discover": [{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--state=pending`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--state=pending`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"discover": [{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--state=pending`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"discover",
					"list",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--limit=10`,
					`--start=testString`,
					`--env=classic`,
					`--state=pending`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"discover",
					"list",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"list",
					`--brs-instance`, "",
					`--migration-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `discover get` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover/job-12345678-abcd-ef01-2345-678901234567"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					requestCallback(req)
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}`)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				mockResponse := `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}`
				Expect(string(out)).To(MatchJSON(mockResponse))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("GET"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"discover",
					"get",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"discover",
					"get",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"get",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--job-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required job-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})

	Describe("Run the `discover cancel` command", func() {
		var (
			operationPath = "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover/job-12345678-abcd-ef01-2345-678901234567/cancel"
			requestCallback func(*http.Request)
		)

		Context("successfully", func() {
			BeforeEach(func() {
				// Initialize a no-op callback function.
				requestCallback = func(req *http.Request) {}

				// Create the mock server.
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					requestCallback(req)
					res.WriteHeader(202)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("with all flags", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))
				Expect(string(session.Out.Contents())).ToNot(BeNil())
			})

			It("with all flags (JSON output)", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
					`--output=json`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(0))

				out := session.Out.Contents()
				Expect(out).ToNot(BeNil())
				Expect(string(out)).To(Equal("\"\"\n"))
			})
		})

		Context("unsuccessfully", func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request.
					Expect(req.URL.EscapedPath()).To(Equal(operationPath))
					Expect(req.Method).To(Equal("POST"))
					// Set mock response
					res.WriteHeader(404)
				}))

				// Create the test environment.
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_URL="+testServer.URL)
				testEnvironment = append(testEnvironment, "BRS_MIGRATION_AUTH_TYPE=noAuth")
			})

			AfterEach(func() {
				testServer.Close()
				testEnvironment = []string{}
			})

			It("because authentication error", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
				}

				// Use the default authentication method to trigger an error.
				testEnvironment = []string{"BRS_MIGRATION_URL="+testServer.URL}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(credentialErrMsg))
			})

			It("because response error", func() {
				args := []string{
					"discover",
					"cancel",
					`--brs-instance=00000000-0000-4000-8000-000000000001`,
					`--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
					`--job-id=job-12345678-abcd-ef01-2345-678901234567`,
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(MatchRegexp("^FAILED\n.+\nNot Found\n\n$"))
			})

			It("because missing required flag", func() {
				args := []string{
					"discover",
					"cancel",
				}
				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("required flag(s)"))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not set"))
			})

			It("because required flag got an empty string", func() {
				// Put together mock arguments.
				args := []string{
					"discover",
					"cancel",
					`--brs-instance`, "",
					`--migration-id`, "",
					`--job-id`, "",
				}

				session, err := runCmd(args, nil)

				Expect(err).To(BeNil())
				Expect(session).To(Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required brs-instance option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required job-id option must not be empty."))
				Expect(string(session.Err.Contents())).To(ContainSubstring("The required migration-id option must not be empty."))
			})
		})
	})
})
