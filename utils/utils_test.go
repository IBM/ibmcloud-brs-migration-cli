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

package utils_test

import (
	"encoding/json"
	"errors"
	"github.com/IBM-Cloud/ibm-cloud-cli-sdk/plugin"
	"github.com/IBM-Cloud/ibm-cloud-cli-sdk/testhelpers/terminal"
	"github.com/IBM/go-sdk-core/v5/core"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	u "ibmcloud-brs-migration-cli/utils"
	"io"
	"os"
	"reflect"
	"strings"
)

// set up a temporary directory to hold test files
var _ = BeforeSuite(func() {
	// create a temp mock directory
	defer GinkgoRecover()
	dirErr := os.Mkdir("tempdir", 0755)
	if dirErr != nil {
		Fail(dirErr.Error())
	}
})

// cleanup test file directory
var _ = AfterSuite(func() {
	defer GinkgoRecover()
	err := os.RemoveAll("tempdir")
	if err != nil {
		Fail(err.Error())
	}
})

// Test suite
var _ = Describe("Utils", func() {
	Describe("PrintOutput", func() {
		obj := map[string]interface{}{"foo": 1, "bar": "info"}

		yamlOutput := "bar: info\nfoo: 1\n\n"
		jsonOutput := "{\n  \"bar\": \"info\",\n  \"foo\": 1\n}\n"

		It("Should process the JMESPath", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetJMESQuery("foo")
			utils.SetOutputFormat("json")

			// using json as output format to simplify the output
			utils.PrintOutput(obj, ui.Writer())
			Expect(ui.Outputs()).To(Equal("1\n"))
		})

		It("Should marshal YAML", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("yaml")
			utils.PrintOutput(obj, ui.Writer())
			Expect(ui.Outputs()).To(Equal(yamlOutput))
		})

		It("Should marshal JSON", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")
			utils.PrintOutput(obj, ui.Writer())
			Expect(ui.Outputs()).To(Equal(jsonOutput))
		})

		It("Should default to the table", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.PrintOutput(obj, ui.Writer())

			// just check that the fields are printed and that the format isnt yaml or json
			// we can test the actual table output elsewhere
			Expect(strings.Contains(ui.Outputs(), "Foo")).To(Equal(true))
			Expect(strings.Contains(ui.Outputs(), "Bar")).To(Equal(true))
			Expect(ui.Outputs()).NotTo(Equal(jsonOutput))
			Expect(ui.Outputs()).NotTo(Equal(yamlOutput))
		})

		// the response processers may call PrintOutput with an empty string
		// verify that it handles that
		It("Should print an empty string for JSON", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")
			utils.PrintOutput(u.EmptyString, ui.Writer())
			Expect(ui.Outputs()).To(Equal("\"\"\n"))
		})

		It("Should print an empty string for YAML", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("yaml")
			utils.PrintOutput(u.EmptyString, ui.Writer())
			Expect(ui.Outputs()).To(Equal("\"\"\n\n"))
		})
	})

	Describe("ConfirmRunningCommand", func() {
		It("Should print something if output format is not 'json' or 'yaml'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.ConfirmRunningCommand("...")
			Expect(ui.Outputs()).To(Equal("...\n"))
		})

		It("Should print the message to stderr, not stdout, if output format is 'json'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")
			utils.ConfirmRunningCommand("...")
			Expect(ui.Outputs()).To(Equal(""))
			Expect(ui.Errors()).To(ContainSubstring("..."))
		})

		It("Should print the message to stderr, not stdout, if output format is 'yaml'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("yaml")
			utils.ConfirmRunningCommand("...")
			Expect(ui.Outputs()).To(Equal(""))
			Expect(ui.Errors()).To(ContainSubstring("..."))
		})

		It("Should not print the message in quiet mode if output format is 'json'", func() {
			ui := terminal.NewFakeUI()
			ui.SetQuiet(true)
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")
			utils.ConfirmRunningCommand("...")
			Expect(ui.Outputs()).To(Equal(""))
			Expect(ui.Errors()).To(Equal(""))
		})
	})

	Describe("ReadAsFile", func() {
		It("Should return true if the first character of the input is @", func() {
			result := u.ReadAsFile("@path/to/file.txt")
			Expect(result).To(Equal(true))
		})

		It("Should return false is the first character of the input is not @", func() {
			result := u.ReadAsFile("some json string")
			Expect(result).To(Equal(false))
		})
	})

	Describe("Ok", func() {
		It("Should print 'Ok' when output format is not json/yaml", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.Ok()
			Expect(ui.Outputs()).To(Equal("OK\n"))
		})

		It("Should print 'Ok' to stderr, not stdout, when output format is json/yaml", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")
			utils.Ok()
			Expect(ui.Outputs()).To(Equal(u.EmptyString))
			Expect(ui.Errors()).To(ContainSubstring("OK"))
		})
	})

	Describe("Verbose", func() {
		It("should print nothing in quiet mode", func() {
			ui := terminal.NewFakeUI()
			ui.SetQuiet(true)
			utils := u.NewUtils(ui)
			str := "test string"
			utils.Verbose(str)
			Expect(ui.Outputs()).To(Equal(""))
		})

		It("should print to the stdout in non quiet mode", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			str := "test string"
			utils.Verbose(str)
			Expect(ui.Outputs()).To(Equal(str + "\n"))
		})
	})

	Describe("Print", func() {
		It("should print to the stdout in quiet mode", func() {
			ui := terminal.NewFakeUI()
			ui.SetQuiet(true)
			utils := u.NewUtils(ui)
			str := "test string"
			utils.Print(str)
			Expect(ui.Outputs()).To(Equal(str + "\n"))
		})

		It("should print to the stdout in non quiet mode", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			str := "test string"
			utils.Print(str)
			Expect(ui.Outputs()).To(Equal(str + "\n"))
		})
	})

	It("Warn", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)
		str := "test warning"
		utils.Warn(str)
		Expect(ui.Errors()).To(Equal(str + "\n"))
	})

	It("Failed", func() {
		ui := terminal.NewFakeUI()
		str := "test fail"
		ui.Failed("%s", str)
		Expect(ui.Errors()).To(Equal("FAILED\n" + str + "\n\n"))
	})

	Describe("WriteFile", func() {
		It("Should write data to a new file", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			message := "This is a mock file."
			filepath := "tempdir/new-file.txt"
			err := utils.WriteFile(io.NopCloser(strings.NewReader(message)), filepath)
			Expect(err).To(BeNil())

			_, fileDoesntExist := os.Stat(filepath)
			Expect(fileDoesntExist).To(BeNil())
		})

		It("Should return an error if file cannot be created", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			message := "This is a mock file."
			filepath := "tempdir/not-here/negative-test.txt"

			err := utils.WriteFile(io.NopCloser(strings.NewReader(message)), filepath)
			Expect(err).NotTo(BeNil())
		})

		It("Should return an error if data given is not binary", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			err := utils.WriteFile("not binary data", "tempdir/negative-test.txt")
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(Equal("interface conversion: file argument is not io.ReadCloser"))
		})
	})

	Describe("GetJSONStringAsBytes", func() {
		jsonString := `{"foo": "bar", "baz": 123, "true": false, "nested": [{"prop1": 1}, {"prop2": 2}]}`
		yamlString := "foo: bar\nbaz: 123\ntrue: false\nnested:\n- prop1: 1\n- prop2: 2"

		It("Should read string from file and return byte array value of contents", func() {
			// create a file to read from
			message := []byte("This is a mock file.")
			fileErr := os.WriteFile("tempdir/test-file.txt", message, 0644)
			if fileErr != nil {
				Fail(fileErr.Error())
			}

			result, msg, err := u.GetJSONStringAsBytes("@tempdir/test-file.txt")
			Expect(result).To(Equal([]byte(message)))
			Expect(err).To(BeNil())
			Expect(msg).To(Equal(""))
		})

		It("Should return byte array value of string", func() {
			string := "some json string"
			result, msg, err := u.GetJSONStringAsBytes(string)
			Expect(result).To(Equal([]byte(string)))
			Expect(err).To(BeNil())
			Expect(msg).To(Equal(""))
		})

		It("Should return the unmodified JSON", func() {
			result, msg, err := u.GetJSONStringAsBytes(jsonString)
			Expect(result).To(Equal([]byte(jsonString)))
			Expect(err).To(BeNil())
			Expect(msg).To(Equal(""))
		})

		It("Should return the converted JSON", func() {
			result, msg, err := u.GetJSONStringAsBytes(yamlString)
			Expect(result).To(MatchJSON(jsonString))
			Expect(err).To(BeNil())
			Expect(msg).To(Equal(""))
		})
	})

	Describe("MakeResultGeneric", func() {
		type TestStruct struct {
			Foo string `json:"foo,omitempty"`
			Bar string `json:"bar,omitempty"`
		}

		It("Should convert a struct instance to an interface of type 'map'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			testInstance := TestStruct{
				Foo: "one",
				Bar: "two",
			}

			Expect(reflect.ValueOf(testInstance).Kind()).To(Equal(reflect.Struct))

			data := utils.MakeResultGeneric(testInstance)
			value := reflect.ValueOf(data)
			Expect(value.Kind()).To(Equal(reflect.Map))
		})

		It("Should preserve large int64 values without precision loss", func() {
			type LargeIntStruct struct {
				BytesUsed int64 `json:"bytes_used"`
				HardQuota int64 `json:"hard_quota"`
			}

			// Values exceeding IEEE 754 float64 exact integer precision (2^53)
			testInstance := LargeIntStruct{
				BytesUsed: 10995116277760,
				HardQuota: 1099511627776000,
			}

			result, err := u.MakeResultGeneric(testInstance)
			Expect(err).To(BeNil())

			resultMap, ok := result.(map[string]interface{})
			Expect(ok).To(BeTrue())
			bytesUsed, ok := resultMap["bytes_used"].(json.Number)
			Expect(ok).To(BeTrue())
			Expect(bytesUsed.String()).To(Equal("10995116277760"))
			hardQuota, ok := resultMap["hard_quota"].(json.Number)
			Expect(ok).To(BeTrue())
			Expect(hardQuota.String()).To(Equal("1099511627776000"))
		})
	})

	Describe("GetResult", func() {
		It("Should return response body if the response is successful", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			res := new(core.DetailedResponse)
			res.Result = "success body"
			result, errBody, err := utils.GetResult(res, nil)

			Expect(err).To(BeNil())
			Expect(errBody).To(BeNil())
			Expect(result).To(Equal("success body"))
		})

		It("Should return all nils if the response is successful but empty", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			res := new(core.DetailedResponse)
			result, errBody, err := utils.GetResult(res, nil)

			Expect(err).To(BeNil())
			Expect(errBody).To(BeNil())
			Expect(result).To(BeNil())
		})

		It("Should return error body and print 'FAILED' if error result is present", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			res := new(core.DetailedResponse)
			res.Result = "error body"
			resErr := errors.New("error message")
			result, errBody, err := utils.GetResult(res, resErr)

			Expect(err).To(BeNil())
			Expect(result).To(BeNil())
			Expect(errBody).To(Equal("error body"))
			Expect(strings.Contains(ui.Errors(), "FAILED")).To(Equal(true))
			Expect(strings.Contains(ui.Errors(), "error message")).To(Equal(true))
		})

		It("Should only return the error object if one exists but the response is empty", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			resErr := errors.New("error message")
			result, errBody, err := utils.GetResult(nil, resErr)

			Expect(result).To(BeNil())
			Expect(errBody).To(BeNil())
			Expect(err).To(Equal(resErr))
		})

		It("Should only return the error object if one exists but the result is empty", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			res := new(core.DetailedResponse)
			resErr := errors.New("error message")
			result, errBody, err := utils.GetResult(res, resErr)

			Expect(result).To(BeNil())
			Expect(errBody).To(BeNil())
			Expect(err).To(Equal(resErr))
		})

		It("Should return an error when response and error are both nil", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			result, errBody, err := utils.GetResult(nil, nil)

			expectedError := errors.New("No information was returned from the service")

			Expect(result).To(BeNil())
			Expect(errBody).To(BeNil())
			Expect(err).To(Equal(expectedError))
		})

		It("Should return raw response and print 'FAILED' if body result is not present but raw result is", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			rawResultAsString := "request is missing something"

			res := new(core.DetailedResponse)
			res.RawResult = []byte(rawResultAsString)

			// response errors always accompany the raw result
			resErr := errors.New("error message")

			result, errBody, err := utils.GetResult(res, resErr)

			Expect(result).To(BeNil())
			Expect(errBody).To(Equal(rawResultAsString))
			Expect(err).To(BeNil())
			Expect(strings.Contains(ui.Errors(), "FAILED")).To(Equal(true))
			Expect(strings.Contains(ui.Errors(), "error message")).To(Equal(true))
		})
	})

	Describe("OutputIsNotMachineReadable", func() {
		It("Should return true if output format is not 'json' or 'yaml'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			result := utils.OutputIsNotMachineReadable()
			Expect(result).To(Equal(true))
		})

		It("Should return false if output format is 'json'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")
			result := utils.OutputIsNotMachineReadable()
			Expect(result).To(Equal(false))
		})

		It("Should return false if output format is 'yaml'", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("yaml")
			result := utils.OutputIsNotMachineReadable()
			Expect(result).To(Equal(false))
		})
	})

	Describe("Expose Property Pointers", func() {
		It("Should return a pointer to the utils OutputFormat property", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			pointer := utils.ExposeOutputFormatVar()

			// expect to be string pointer type
			value := reflect.ValueOf(pointer)
			Expect(value.Kind()).To(Equal(reflect.Pointer))
			Expect(value.Elem().Kind()).To(Equal(reflect.String))

			*pointer = "string"
			Expect(utils.OutputFormat).To(Equal("string"))
		})

		It("Should return a pointer to the utils JMESQuery property", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			pointer := utils.ExposeJMESQueryVar()

			// expect to be string pointer type
			value := reflect.ValueOf(pointer)
			Expect(value.Kind()).To(Equal(reflect.Pointer))
			Expect(value.Elem().Kind()).To(Equal(reflect.String))

			*pointer = "string"
			Expect(utils.JMESQuery).To(Equal("string"))
		})
	})

	Describe("Property Setters", func() {
		It("Should set the OutputFormat property", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			utils.SetOutputFormat("string")

			Expect(utils.OutputFormat).To(Equal("string"))
		})

		It("Should set the JMESQuery property", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)

			utils.SetJMESQuery("string")

			Expect(utils.JMESQuery).To(Equal("string"))
		})
	})

	Describe("Property Getters", func() {
		It("Should get the OutputFormat property", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.OutputFormat = "string"

			Expect(utils.GetOutputFormat()).To(Equal("string"))
		})

		It("Should get the JMESQuery property", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.JMESQuery = "string"

			Expect(utils.GetJMESQuery()).To(Equal("string"))
		})
	})

	Describe("ValidateRequiredFlags", func() {
		context := plugin.InitPluginContext("test")
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)
		utils.SetContext(context)
		name := "test"

		// create a flag set
		flags := pflag.NewFlagSet("test", 0)
		flags.AddFlag(&pflag.Flag{
			Name: "foo",
			// the changed property is how we determine if a flag is set or not
			Changed: true,
		})

		It("Should not error if there are no required flags", func() {
			required := []string{}
			err := utils.ValidateRequiredFlags(required, flags, name)
			Expect(err).To(BeNil())
		})

		It("Should not error if all required flags are present", func() {
			required := []string{
				"foo",
			}

			err := utils.ValidateRequiredFlags(required, flags, name)
			Expect(err).To(BeNil())
		})

		It("Should error if not all required flags are present", func() {
			required := []string{
				"foo",
				"bar",
			}

			err := utils.ValidateRequiredFlags(required, flags, name)
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(Equal("required flag(s) \"bar\" not set"))
		})
	})

	Describe("CreateErrorWithMessage", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)

		message := "descriptive info"
		originalError := errors.New("error message")

		It("Should return nil when the error is nil", func() {
			err := utils.CreateErrorWithMessage(nil, message)
			Expect(err).To(BeNil())
		})

		It("Should add the message as a prefix to the error message", func() {
			err := utils.CreateErrorWithMessage(originalError, message)
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(Equal("descriptive info:\nerror message"))
		})
	})

	Describe("Get/Set Command Name", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)

		It("Should not fail or set a command name if args are empty", func() {
			var args []string
			utils.SetCommandName(args)
			Expect(utils.GetCommandName()).To(Equal(""))
		})

		It("Should set name to first element in args, then give access through getter", func() {
			args := []string{"regions", "--cloud-id", "03219"}
			utils.SetCommandName(args)
			name := utils.GetCommandName()
			Expect(name).To(Equal("regions"))
		})
	})

	Describe("ValidateJSON", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)

		It("Should pass and return an empty slice", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": "baz"}`
			validator := `{"fields": ["prop1","prop2","prop3"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(0))
		})

		It("Should pass on extraneous fields due to additional properties (simple)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": "baz"}`
			validator := `{"fields": ["#hasAdditionalProperties"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(0))
		})

		It("Should pass on extraneous fields due to additional properties (nested map)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": {"prop4": {"prop5": 111, "prop6": 222}}}`
			validator := `{"schemas": {"Prop3Schema": ["prop4#PROP4"], "PROP4": ["#hasAdditionalProperties"]}, "fields": ["prop1","prop2","prop3#Prop3Schema"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(0))
		})

		It("Should pass on extraneous fields due to inner additional properties (nested map)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": {"prop4": {"prop5": 111, "prop6": 222, "extraField": 999}}}`
			validator := `{"schemas": {"prop3": ["prop4#PROP3"], "PROP3": ["prop5", "#hasAdditionalProperties"]}, "fields": ["prop1","prop2","prop3#prop3"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(0))
		})

		It("Should found an extraneous field and return a slice with a single element (simple)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": "baz"}`
			validator := `{"fields": ["prop1","prop2","prop"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(1))
			Expect(result).To(ContainElement("#.prop3"))
		})

		It("Should found multiple extraneous fields and return a slice with 2 elements (simple)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": "baz", "prop4": "foobar"}`
			validator := `{"fields": ["prop1","prop2","prop"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(2))
			Expect(result).To(ContainElements("#.prop3", "#.prop4"))
		})

		It("Should found multiple extraneous fields and return a slice with 2 elements (simple)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": "baz", "prop4": {"prop5": "lorem", "prop6": "ipsum"}}`
			validator := `{"fields": ["prop1","prop2","prop"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(2))
			Expect(result).To(ContainElements("#.prop3", "#.prop4"))
		})

		It("Should found extraneous fields and return a slice with a single element (nested map)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": {"prop4": {"prop5": 111, "prop6": 222}}}`
			validator := `{"schemas": {"prop3schema": ["prop4#PROP4"], "PROP4": ["prop5"]}, "fields": ["prop1","prop2","prop3#prop3schema"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(1))
			Expect(result).To(ContainElement("#.prop3.prop4.prop6"))
		})

		It("Should found extraneous fields and return a slice with a single element (nested array)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": [{"prop4": 0}, {"prop4": [{"prop5": 111, "prop6": 222}]}]}`
			validator := `{"schemas": {"prop3": ["prop4#prop4"], "prop4": ["prop5"]}, "fields": ["prop1","prop2","prop3#prop3"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(1))
			Expect(result).To(ContainElement("#.prop3.[1].prop4.[0].prop6"))
		})

		It("Should found extraneous fields and return a slice with multiple elements (nested array)", func() {
			input := `{"prop1": "foo", "prop2": "bar", "prop3": [{"prop4": 0}, {"prop4": [{"prop5": 111, "prop6": 222, "prop7": 333}], "prop8": 444}]}`
			validator := `{"schemas": {"prop3": ["prop4#prop4"], "prop4": ["prop5"]}, "fields": ["prop1","prop2","prop3#prop3"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(3))
			Expect(result).To(ContainElements("#.prop3.[1].prop8", "#.prop3.[1].prop4.[0].prop6", "#.prop3.[1].prop4.[0].prop7"))
		})

		It("Should found extraneous fields and return a slice with a single element (nested map, additional properties)", func() {
			// Note that the additional properties are enabled on the top level, but we have an extra field in an inner map.
			input := `{"prop1": "foo", "prop2": "bar", "prop3": {"prop4": {"prop5": 111, "prop6": 222}}, "prop7": 333}`
			validator := `{"schemas": {"prop3": ["prop4#PROP3"], "PROP3": ["prop5"]}, "fields": ["prop1","prop2","prop3#prop3", "#hasAdditionalProperties"]}`
			result, err := utils.ValidateJSON(input, validator)
			Expect(err).To(BeNil())
			Expect(result).To(HaveLen(1))
			Expect(result).To(ContainElement("#.prop3.prop4.prop6"))
		})
	})

	Describe("Set operation metadata", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)

		It("Should not fail if the correct type used", func() {
			data := u.OperationMetadata{}
			err := utils.SetOperationMetadata(data)
			Expect(err).To(BeNil())
		})

		It("Should fail if incorrect type used", func() {
			data := map[string]interface{}{}
			err := utils.SetOperationMetadata(data)
			Expect(err).ToNot(BeNil())
		})
	})

	Describe("Set JMESPath queries", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)

		It("Should not fail if the correct type used", func() {
			data := u.JMESQueries{}
			err := utils.SetJMESQueries(data)
			Expect(err).To(BeNil())
		})

		It("Should fail if incorrect type used", func() {
			data := "clouds[*].name"
			err := utils.SetJMESQueries(data)
			Expect(err).ToNot(BeNil())
		})
	})

	Describe("ProcessResponse", func() {
		ui := terminal.NewFakeUI()
		utils := u.NewUtils(ui)

		AfterEach(func() {
			utils.SetJMESQuery("")
		})

		Context("Success response", func() {
			response := new(core.DetailedResponse)
			response.StatusCode = 200
			response.Result = `{"clouds": []}`

			It("Should set the correct JMESPath query - no `all-pages`, table output", func() {
				utils.SetOutputFormat("table")
				err := utils.SetOperationMetadata(u.OperationMetadata{})
				Expect(err).To(BeNil())

				data := u.JMESQueries{
					Success: u.JMESQuery{
						Default: "clouds",
						Table:   "clouds[*].Name",
					},
				}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.Success.Table))

				// Reset.
				utils.SetJMESQuery("")
				// Remove the `table` query to make sure the default is used.
				data.Success.Table = ""
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.Success.Default))
			})

			It("Should set the correct JMESPath query - no `all-pages`, JSON output", func() {
				utils.SetOutputFormat("json")
				err := utils.SetOperationMetadata(u.OperationMetadata{})
				Expect(err).To(BeNil())

				data := u.JMESQueries{
					Success: u.JMESQuery{
						Default: "clouds",
						Table:   "clouds[*].Name",
					},
				}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.Success.Default))
			})

			It("Should set the correct JMESPath query - `all-pages`, table output", func() {
				utils.SetOutputFormat("table")
				err := utils.SetOperationMetadata(u.OperationMetadata{AllPages: true})
				Expect(err).To(BeNil())

				data := u.JMESQueries{
					Success: u.JMESQuery{
						Default: "clouds",
						Table:   "clouds[*].name",
					},
					AllPages: u.JMESQuery{
						Default: "clouds.allpages",
						Table:   "clouds[*].allpages",
					},
				}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.AllPages.Table))

				// Reset.
				utils.SetJMESQuery("")
				// Remove the `table` query to make sure the default is used.
				data.AllPages.Table = ""
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.AllPages.Default))

				// Reset.
				utils.SetJMESQuery("")
				// Remove the all `AllPages` queries to use the `Success` as the default.
				data.AllPages = u.JMESQuery{}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.Success.Table))
			})

			It("Should set the correct JMESPath query - `all-pages`, JSON output", func() {
				utils.SetOutputFormat("json")
				err := utils.SetOperationMetadata(u.OperationMetadata{AllPages: true})
				Expect(err).To(BeNil())

				data := u.JMESQueries{
					Success: u.JMESQuery{
						Default: "clouds",
						Table:   "clouds[*].name",
					},
					AllPages: u.JMESQuery{
						Default: "clouds.allpages",
						Table:   "clouds[*].allpages",
					},
				}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.AllPages.Default))

				// Reset.
				utils.SetJMESQuery("")
				// Remove the all `AllPages` queries to use the `Success` as the default.
				data.AllPages = u.JMESQuery{}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, nil)
				Expect(utils.GetJMESQuery()).To(Equal(data.Success.Default))
			})
		})

		Context("Error response", func() {
			response := new(core.DetailedResponse)
			response.StatusCode = 403
			response.Result = "You have no permission to view this resource. Get out!"
			responseErr := errors.New("forbidden")

			u.ExitFunction = func() {}

			It("Should set the correct JMESPath query - no `all-pages`, table output", func() {
				utils.SetOutputFormat("table")
				err := utils.SetOperationMetadata(u.OperationMetadata{})
				Expect(err).To(BeNil())

				data := u.JMESQueries{
					Error: u.JMESQuery{
						Default: "errors",
						Table:   "errors[*].reason",
					},
				}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, responseErr)
				Expect(utils.GetJMESQuery()).To(Equal(data.Error.Table))

				// Reset.
				utils.SetJMESQuery("")
				// Remove the `table` query to make sure the default is used.
				data.Error.Table = ""
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, responseErr)
				Expect(utils.GetJMESQuery()).To(Equal(data.Error.Default))
			})

			It("Should set the correct JMESPath query - `all-pages`, JSON output", func() {
				utils.SetOutputFormat("json")
				err := utils.SetOperationMetadata(u.OperationMetadata{AllPages: true})
				Expect(err).To(BeNil())

				data := u.JMESQueries{
					Error: u.JMESQuery{
						Default: "errors",
						Table:   "errors[*].reason",
					},
				}
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, responseErr)
				// Should be table, regardless the output.
				Expect(utils.GetJMESQuery()).To(Equal(data.Error.Table))

				// Reset.
				utils.SetJMESQuery("")
				// Remove the `table` query to make sure the default is used.
				data.Error.Table = ""
				err = utils.SetJMESQueries(data)
				Expect(err).To(BeNil())

				utils.ProcessResponse(response, responseErr)
				Expect(utils.GetJMESQuery()).To(Equal(data.Error.Default))
			})
		})
	})
	Describe("ExcludeFields", func() {
		It("Should exclude simple field from JSON output", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"name":  "John",
				"email": "john@example.com",
				"age":   30,
			}

			utils.SetExcludedResponseFields([]string{"email"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("John"))
			Expect(output).NotTo(ContainSubstring("john@example.com"))
			Expect(output).To(ContainSubstring("30"))
		})

		It("Should exclude nested field from JSON output", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"user": map[string]interface{}{
					"name":  "John",
					"email": "john@example.com",
					"address": map[string]interface{}{
						"street": "123 Main St",
						"city":   "Boston",
					},
				},
			}

			utils.SetExcludedResponseFields([]string{"user.email"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("John"))
			Expect(output).NotTo(ContainSubstring("john@example.com"))
			Expect(output).To(ContainSubstring("Boston"))
		})

		It("Should exclude fields from all array elements", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{
						"id":    1,
						"name":  "Item 1",
						"price": 10.99,
					},
					map[string]interface{}{
						"id":    2,
						"name":  "Item 2",
						"price": 20.99,
					},
				},
			}

			utils.SetExcludedResponseFields([]string{"items.price"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("Item 1"))
			Expect(output).To(ContainSubstring("Item 2"))
			Expect(output).NotTo(ContainSubstring("10.99"))
			Expect(output).NotTo(ContainSubstring("20.99"))
			Expect(output).NotTo(ContainSubstring("price"))
		})

		It("Should exclude multiple fields", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"user": map[string]interface{}{
					"name":     "John",
					"email":    "john@example.com",
					"username": "john123",
					"age":      30,
				},
			}

			utils.SetExcludedResponseFields([]string{"user.email", "user.username"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("John"))
			Expect(output).To(ContainSubstring("30"))
			Expect(output).NotTo(ContainSubstring("john@example.com"))
			Expect(output).NotTo(ContainSubstring("john123"))
		})
	})

	Describe("PrintOutput with JMES Query Alias Exclusion", func() {
		It("Should exclude aliased field from map result after JMES query", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"user": map[string]interface{}{
					"name":  "John",
					"email": "john@example.com",
					"age":   30,
				},
			}

			// Set JMES query with alias and exclude the original field
			utils.SetJMESQuery("user.{Name: name, Email: email, Age: age}")
			utils.SetExcludedResponseFields([]string{"user.email"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("John"))
			Expect(output).To(ContainSubstring("30"))
			// The aliased field "Email" should be excluded
			Expect(output).NotTo(ContainSubstring("Email"))
			Expect(output).NotTo(ContainSubstring("john@example.com"))
		})

		It("Should exclude aliased field from array result after JMES query", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{
						"id":    1,
						"name":  "Item 1",
						"price": 10.99,
					},
					map[string]interface{}{
						"id":    2,
						"name":  "Item 2",
						"price": 20.99,
					},
				},
			}

			// Set JMES query with alias and exclude the original field
			utils.SetJMESQuery("items[].{ID: id, Name: name, Price: price}")
			utils.SetExcludedResponseFields([]string{"items.price"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("Item 1"))
			Expect(output).To(ContainSubstring("Item 2"))
			// The aliased field "Price" should be excluded from all array items
			Expect(output).NotTo(ContainSubstring("Price"))
			Expect(output).NotTo(ContainSubstring("10.99"))
			Expect(output).NotTo(ContainSubstring("20.99"))
		})

		It("Should handle multiple aliased exclusions from map result", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"resource": map[string]interface{}{
					"id":   "res-123",
					"name": "MyResource",
					"note": "note-value",
					"hint": "hint123",
				},
			}

			utils.SetJMESQuery("resource.{ID: id, Name: name, Note: note, Hint: hint}")
			utils.SetExcludedResponseFields([]string{"resource.note", "resource.hint"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("res-123"))
			Expect(output).To(ContainSubstring("MyResource"))
			Expect(output).NotTo(ContainSubstring("Note"))
			Expect(output).NotTo(ContainSubstring("Hint"))
			Expect(output).NotTo(ContainSubstring("note-value"))
			Expect(output).NotTo(ContainSubstring("hint123"))
		})

		It("Should handle exclusion when alias is not found", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"user": map[string]interface{}{
					"name": "John",
					"age":  30,
				},
			}

			// Set JMES query without alias for the excluded field
			utils.SetJMESQuery("user.{Name: name, Age: age}")
			utils.SetExcludedResponseFields([]string{"user.nonexistent"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			// Should still print normally when alias is not found
			Expect(output).To(ContainSubstring("John"))
			Expect(output).To(ContainSubstring("30"))
		})

		It("Should handle nested array items with aliased exclusions", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"resources": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name":  "Resource1",
							"label": "label1",
						},
					},
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name":  "Resource2",
							"label": "label2",
						},
					},
				},
			}

			utils.SetJMESQuery("resources[].{Meta: metadata.name, Label: metadata.label}")
			utils.SetExcludedResponseFields([]string{"resources.metadata.label"})
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("Resource1"))
			Expect(output).To(ContainSubstring("Resource2"))
			Expect(output).NotTo(ContainSubstring("Label"))
			Expect(output).NotTo(ContainSubstring("label1"))
			Expect(output).NotTo(ContainSubstring("label2"))
		})

		It("Should not affect result when no exclusions are set", func() {
			ui := terminal.NewFakeUI()
			utils := u.NewUtils(ui)
			utils.SetOutputFormat("json")

			data := map[string]interface{}{
				"user": map[string]interface{}{
					"name":  "John",
					"email": "john@example.com",
				},
			}

			utils.SetJMESQuery("user.{Name: name, Email: email}")
			// No exclusions set
			utils.PrintOutput(data, ui.Writer())

			output := ui.Outputs()
			Expect(output).To(ContainSubstring("John"))
			Expect(output).To(ContainSubstring("Email"))
			Expect(output).To(ContainSubstring("john@example.com"))
		})
	})

	Describe("GetJMESPathAlias", func() {
		It("Should return the correct alias for a matching JSONPath", func() {
			query := "resources[0].{META: metadata, NAME: name, taggy: resource_tags[].category.name}"
			jsonPath := "resources.resource_tags.category"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("taggy"))
		})

		It("Should return empty string when no match is found", func() {
			query := "resources[0].{META: metadata, NAME: name}"
			jsonPath := "resources.nonexistent.field"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal(""))
		})

		It("Should handle simple field matching", func() {
			query := "{id: resource_id, name: resource_name}"
			jsonPath := "resource_id"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("id"))
		})

		It("Should normalize underscores in path segments", func() {
			query := "{alias: some_field_name}"
			jsonPath := "somefieldname"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("alias"))
		})

		It("Should be case insensitive", func() {
			query := "{MyAlias: SomeField}"
			jsonPath := "somefield"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("MyAlias"))
		})

		It("Should handle nested structures with brackets", func() {
			query := "items[].{id: item_id, tags: metadata[].tags}"
			jsonPath := "items.metadata.tags"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("tags"))
		})

		It("Should handle nested structures with quotes and asterisks", func() {
			query := `items[*].{Name: name, Family: family, Bandwidth: bandwidth.default, "Architecture": architecture.value, "Memory": RAM[*].modules}`
			jsonPath := "items.RAM"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("Memory"))
		})

		It("Should skip root context when matching", func() {
			query := "{data: root.nested.field}"
			jsonPath := "nested.field"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("data"))
		})

		It("Should handle array notation in JSONPath", func() {
			query := "{items: resources[0].items}"
			jsonPath := "resources[0].items"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("items"))
		})

		It("Should return empty string for malformed query without braces", func() {
			query := "resources[0].metadata"
			jsonPath := "resources.metadata"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal(""))
		})

		It("Should handle multiple aliases and return the correct one", func() {
			query := "{first: field1, second: field2, third: field3}"
			jsonPath := "field2"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("second"))
		})

		It("Should handle deeply nested paths", func() {
			query := "{deep: level1.level2.level3.level4}"
			jsonPath := "level1.level2.level3.level4"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("deep"))
		})

		It("Should handle contiguous segment matching", func() {
			query := "{alias: root.middle.target.end}"
			jsonPath := "middle.target"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("alias"))
		})

		It("Should return empty string for empty query", func() {
			query := ""
			jsonPath := "some.path"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal(""))
		})

		It("Should return empty string for empty JSONPath", func() {
			query := "{alias: field}"
			jsonPath := ""
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal(""))
		})

		It("Should handle complex nested structures with commas", func() {
			query := "{id: item_id, tags: tag_list[]}"
			jsonPath := "tag_list"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("tags"))
		})

		It("Should handle whitespace in key-value pairs", func() {
			query := "{ alias : field_name }"
			jsonPath := "fieldname"
			result := u.GetJMESPathAlias(query, jsonPath)
			Expect(result).To(Equal("alias"))
		})
	})

	Describe("HideCommandOption", func() {
		newCmd := func(use, example string) *cobra.Command {
			cmd := &cobra.Command{Use: use, Example: example}
			cmd.Flags().String("target", "", "")
			cmd.Flags().String("other", "", "")
			return cmd
		}

		It("Should return error when command is nil", func() {
			err := u.HideCommandOption(nil, "target")
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("command cannot be nil"))
		})

		It("Should return error when flag does not exist", func() {
			cmd := &cobra.Command{Use: "cmd"}
			err := u.HideCommandOption(cmd, "nonexistent")
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("flag 'nonexistent' not found"))
		})

		It("Should mark the flag as hidden", func() {
			cmd := newCmd("cmd [--target TARGET] [--other OTHER]", "")
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Flags().Lookup("target").Hidden).To(BeTrue())
			Expect(cmd.Flags().Lookup("other").Hidden).To(BeFalse())
		})

		It("Should remove the option from Use string wrapped in brackets", func() {
			cmd := newCmd("cmd [--target TARGET] [--other OTHER]", "")
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Use).To(Equal("cmd [--other OTHER]"))
		})

		It("Should remove the option from Use string with pipe before", func() {
			cmd := newCmd("cmd [--other OTHER | --target TARGET]", "")
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Use).To(Equal("cmd [--other OTHER]"))
		})

		It("Should remove the option from Use string with pipe after", func() {
			// --other is in its own bracket group; --target sits in a separate piped group
			cmd := newCmd("cmd [--target TARGET | --alt ALT] [--other OTHER]", "")
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Use).To(Equal("cmd [--alt ALT] [--other OTHER]"))
		})

		It("Should handle empty Use string without error", func() {
			cmd := newCmd("", "")
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})

		It("Should remove matching lines from Example string", func() {
			example := "ibmcloud svc create --other foo \\\n  --target bar"
			cmd := newCmd("cmd [--target TARGET] [--other OTHER]", example)
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Use).To(Equal("cmd [--other OTHER]"))
			Expect(cmd.Example).To(Equal("ibmcloud svc create --other foo"))
		})

		It("Should handle empty Example string without error", func() {
			cmd := newCmd("cmd [--target TARGET]", "")
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Example).To(Equal(""))
		})

		It("Should remove trailing backslash from last remaining example line", func() {
			example := "ibmcloud svc create --other foo \\\n  --target bar"
			cmd := newCmd("cmd", example)
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			// last kept line must not end with " \"
			lines := strings.Split(strings.TrimRight(cmd.Example, "\n"), "\n")
			lastLine := lines[len(lines)-1]
			Expect(strings.HasSuffix(lastLine, " \\")).To(BeFalse())
		})

		It("Should leave Use and Example unchanged when flag exists but option not present in strings", func() {
			cmd := newCmd("cmd do-stuff", "ibmcloud svc do-stuff")
			originalUse := cmd.Use
			originalExample := cmd.Example
			err := u.HideCommandOption(cmd, "target")
			Expect(err).To(BeNil())
			Expect(cmd.Use).To(Equal(originalUse))
			Expect(cmd.Example).To(Equal(originalExample))
		})

		It("Should remove bracket-wrapped option with piped values", func() {
			cmd := &cobra.Command{Use: "[--option opt1 | opt2]"}
			cmd.Flags().String("option", "", "")
			Expect(u.HideCommandOption(cmd, "option")).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})

		It("Should remove bare flag with piped values", func() {
			cmd := &cobra.Command{Use: "--option opt1 | opt2"}
			cmd.Flags().String("option", "", "")
			Expect(u.HideCommandOption(cmd, "option")).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})

		It("Should remove bracket-wrapped option with single value", func() {
			cmd := &cobra.Command{Use: "[--option opt1]"}
			cmd.Flags().String("option", "", "")
			Expect(u.HideCommandOption(cmd, "option")).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})

		It("Should remove bare flag with single value", func() {
			cmd := &cobra.Command{Use: "--option opt1"}
			cmd.Flags().String("option", "", "")
			Expect(u.HideCommandOption(cmd, "option")).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})

		It("Should remove bracket-wrapped option with parenthesised values", func() {
			use := "[--option (opt1 | @OPT-FILE)]"
			cmd := &cobra.Command{Use: use}
			cmd.Flags().String("option", "", "")
			Expect(u.HideCommandOption(cmd, "option")).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})

		It("Should remove bare option with parenthesised values", func() {
			use := "--option (opt1 | @OPT-FILE)"
			cmd := &cobra.Command{Use: use}
			cmd.Flags().String("option", "", "")
			Expect(u.HideCommandOption(cmd, "option")).To(BeNil())
			Expect(cmd.Use).To(Equal(""))
		})
	})
})
