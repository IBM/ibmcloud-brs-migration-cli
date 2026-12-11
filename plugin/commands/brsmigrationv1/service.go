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

package brsmigrationv1

import (
	"github.com/IBM-Cloud/ibm-cloud-cli-sdk/bluemix/terminal"
	"github.com/IBM-Cloud/ibm-cloud-cli-sdk/plugin"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	translation "ibmcloud-brs-migration-cli/i18n"
	"io"
)

type Utilities interface {
	HandleError(error, string)
	PrintError(error, string)
	ConfirmRunningCommand(string)
	GetServiceURL(func(string) (string, error)) string
	ProcessResponse(*core.DetailedResponse, error)
	ProcessEmptyResponse(*core.DetailedResponse, error)
	ProcessBinaryResponse(*core.DetailedResponse, error, string)
	ExposeOutputFormatVar() *string
	ExposeJMESQueryVar() *string
	SetJMESQuery(string)
	GetJMESQuery() string
	SetJMESQueries(interface{}) error
	SetMaxExplodeLevel(int)
	SetTableHeaderOrder([]string)
	SetAcronyms([]string)
	SetHiddenTableFields([]string)
	SetColorizedTableFields([]string)
	SetOperationMetadata(interface{}) error
	SetExcludedResponseFields([]string)
	CheckResponseForError(*core.DetailedResponse, error) (bool, interface{})
	NonZeroExit()
	Verbose(string)
	Print(string)
	Warn(string)
	Ok()
	Prompt(string, *terminal.PromptOptions) *terminal.Prompt
	ConfirmDelete(bool) bool
	ConfirmExecution(string, bool) bool
	WriteFile(interface{}, string) error
	PrintOutput(interface{}, io.Writer)
	OutputIsNotMachineReadable() bool
	GetAuthenticator(string) (core.Authenticator, error)
	GetRegionFromContext() string
	IsPrivateEndpointEnabled() bool
	PostProcessServiceConfiguration(*core.BaseService, string) error
	InitializeLogger(bool)
	ValidateRequiredFlags([]string, *pflag.FlagSet, string) error
	CreateErrorWithMessage(error, string) error
	SetServiceErrorMessages(map[string]string)
	// Deprecated: GetPluginConfig is deprecated and will be removed in the future.
	// Use GetPluginContext().PluginConfig() instead.
	GetPluginConfig() plugin.PluginConfig
	GetPluginContext() plugin.PluginContext
	ValidateJSON(string, string) ([]string, error)
}

var ServiceInstance *brsmigrationv1.BrsMigrationV1

type BrsMigrationV1CommandHelper struct {
	ServiceURL string
	RequiredFlags []string
	utils Utilities
}

type ServiceCommandHelper interface {
	InitializeServiceInstance(*pflag.FlagSet)
}

var Service ServiceCommandHelper

var serviceErrors = map[string]string{
	"badURL": translation.T("backup-recovery-migration-bad-url-error-message"),
}

// add a function to return the super-command
func GetBrsMigrationV1Command(utils Utilities) *cobra.Command {
	InitializeService(utils)

	configureTableDisplay(utils)
	localService := Service.(*BrsMigrationV1CommandHelper) // convert variable for local use

	serviceCommands := []*cobra.Command{
		GetMigrationGroup(utils),
		GetHostGroup(utils),
		GetVolumeGroup(utils),
		GetWorkloadGroup(utils),
		GetWorkloadScheduleGroup(utils),
		GetWorkloadPayloadGroup(utils),
		GetWorkloadRunGroup(utils),
		GetDiscoverGroup(utils),
		GetConfigCommand(NewConfigCommandRunner(utils)),
	}

	brsMigrationCommand := &cobra.Command{
		Use: "backup-recovery-migration COMMAND [OPTIONS]",
		Short:                 translation.T("backup-recovery-migration-short-description"),
		Long:                  translation.T("backup-recovery-migration-long-description"),
		DisableFlagsInUseLine: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// ignore the error passed here - it just checks for a faulty implementation of the quiet flag
			quiet, _ := cmd.Flags().GetBool("quiet")
			utils.InitializeLogger(quiet)

			// these must only be set once the service command is actually executed
			utils.SetServiceErrorMessages(serviceErrors)
		},
	}

	// these flags pertain to all commands
	brsMigrationCommand.PersistentFlags().StringVar(utils.ExposeOutputFormatVar(), "output", "table", translation.T("output-global-flag-description"))
	brsMigrationCommand.PersistentFlags().StringVarP(utils.ExposeJMESQueryVar(), "jmes-query", "j", "", translation.T("jmes-query-global-flag-description"))
	brsMigrationCommand.PersistentFlags().StringVar(&localService.ServiceURL, "service-url", "", translation.T("service-url-global-flag-description"))
	brsMigrationCommand.PersistentFlags().BoolP("quiet", "q", false, translation.T("quiet-global-flag-description"))

	brsMigrationCommand.AddCommand(serviceCommands...)

	return brsMigrationCommand
}

func configureTableDisplay(utils Utilities) {
	// configure the maximum explode level in table output
	utils.SetMaxExplodeLevel(2)

	// configure which fields to hide in table output
	utils.SetHiddenTableFields([]string{
		"url",
		"crn",
	})

	// configure the header fields that will be uppercase in table output
	utils.SetAcronyms([]string{"acl", "cidr", "crn", "csv", "html", "http", "https", "ibm", "id", "ip", "json", "pdf", "tcp", "ttl", "udp", "uri", "url", "utf", "uuid", "vpc", "vpn", "xml", "api", "ascii", "cpu", "css", "dns", "eof", "guid", "lhs", "qps", "ram", "rhs", "rpc", "sla", "smtp", "sql", "ssh", "tls", "ui", "uid", "utf8", "vm", "xmpp", "xsrf", "xss"})
}

func InitializeService(utils Utilities) {
	Service = &BrsMigrationV1CommandHelper{utils: utils}
}
