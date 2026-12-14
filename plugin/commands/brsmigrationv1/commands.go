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

/*
 * IBM OpenAPI SDK Code Generator Version: 3.117.3-3e91ab11-20261028-182643
 */

package brsmigrationv1

import (
	"errors"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	translation "ibmcloud-brs-migration-cli/i18n"
	"ibmcloud-brs-migration-cli/plugin/version"
	"ibmcloud-brs-migration-cli/utils"
	"ibmcloud-brs-migration-cli/utils/deserialize"
	"net/http"
	"reflect"
	"strings"
)

var serviceName string = "brs_migration"

func (r *BrsMigrationV1CommandHelper) GetAuthenticatorAndURL() (core.Authenticator, string) {
	authenticator, err := r.utils.GetAuthenticator(serviceName)
	r.utils.HandleError(err, translation.T("credentials-error"))

	serviceURL := r.utils.GetServiceURL(brsmigrationv1.GetServiceURLForRegion)

	return authenticator, serviceURL
}

func (r *BrsMigrationV1CommandHelper) CreateServiceInstance(options brsmigrationv1.BrsMigrationV1Options) {
	configurationErrorMessage := translation.T("config-error")

	brsMigration, brsMigrationErr := brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(&options)
	r.utils.HandleError(brsMigrationErr, configurationErrorMessage)

	// The CLI differs from the SDK on configuration priority
	// so ensure the correct priority is being used:
	// 1. Values passed to the running command via flags
	// 2. Externally set values, like environment variables or the credentials file
	// 3. Values set in the plugin configuration.
	configErr := r.utils.PostProcessServiceConfiguration(brsMigration.Service, serviceName)
	r.utils.HandleError(configErr, configurationErrorMessage)

	var externalVars map[string]string
	externalVars, configErr = core.GetServiceProperties(serviceName)
	r.utils.HandleError(configErr, configurationErrorMessage)

	config := r.utils.GetPluginConfig()
	if r.ServiceURL != "" {
		configErr = brsMigration.SetServiceURL(r.ServiceURL)
		r.utils.HandleError(configErr, configurationErrorMessage)
	} else if url, ok := externalVars[core.PROPNAME_SVC_URL]; ok && url != "" {
		configErr = brsMigration.SetServiceURL(url)
		r.utils.HandleError(configErr, configurationErrorMessage)
	} else if  config.Exists(serviceName + "-service-url") {
		url, err := config.GetString(serviceName + "-service-url")
		if err != nil {
			core.GetLogger().Warn(translation.T("config-reading-read-error", getConfigCmdNameMap("service-url")))
			core.GetLogger().Info(err.Error())
		} else {
			configErr = brsMigration.SetServiceURL(url)
			r.utils.HandleError(configErr, configurationErrorMessage)
		}
	}

	// set custom analytics header for the CLI
	customHeaders := http.Header{}
	customHeaders.Add("X-Original-User-Agent", "ibmcloud-brs-migration-cli/" + version.GetPluginVersion().String())
	brsMigration.SetDefaultHeaders(customHeaders)

	ServiceInstance = brsMigration
}

func (r *BrsMigrationV1CommandHelper) InitializeServiceInstance(parentFlags *pflag.FlagSet) {
	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, parentFlags, serviceName); err != nil {
		r.utils.HandleError(err, translation.T("root-command-error"))
	}

	authenticator, serviceURL := r.GetAuthenticatorAndURL()
	options := brsmigrationv1.BrsMigrationV1Options{
		Authenticator: authenticator,
		// default to the contextual url, it may be overridden by an environment variable
		URL: serviceURL,
	}

	r.CreateServiceInstance(options)
}

type RequestSender interface {
	Send(interface{}) (interface{}, *core.DetailedResponse, error)
}

func GetMigrationGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetCreateMigrationCommand(NewCreateMigrationCommandRunner(utils, CreateMigrationRequestSender{})),
		GetListMigrationsCommand(NewListMigrationsCommandRunner(utils, ListMigrationsRequestSender{}, ListMigrationsAllPagesRequestSender{})),
		GetListInstanceMigrationsCommand(NewListInstanceMigrationsCommandRunner(utils, ListInstanceMigrationsRequestSender{}, ListInstanceMigrationsAllPagesRequestSender{})),
		GetGetMigrationCommand(NewGetMigrationCommandRunner(utils, GetMigrationRequestSender{})),
		GetUpdateMigrationCommand(NewUpdateMigrationCommandRunner(utils, UpdateMigrationRequestSender{})),
		GetDeleteMigrationCommand(NewDeleteMigrationCommandRunner(utils, DeleteMigrationRequestSender{})),
	}

	command := &cobra.Command{
		Use: "migration [action]",
		Short: translation.T("backup-recovery-migration-migration-group-short-description"),
		Long: translation.T("backup-recovery-migration-migration-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for CreateMigration command
type CreateMigrationRequestSender struct{}

func (s CreateMigrationRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.CreateMigration(optionsModel.(*brsmigrationv1.CreateMigrationOptions))
}

// Command Runner for CreateMigration command
func NewCreateMigrationCommandRunner(utils Utilities, sender RequestSender) *CreateMigrationCommandRunner {
	return &CreateMigrationCommandRunner{utils: utils, sender: sender}
}

type CreateMigrationCommandRunner struct {
	Name string
	BrsCrn string
	Description string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: migration create, GetCreateMigrationCommand
func GetCreateMigrationCommand(r *CreateMigrationCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "create --name NAME --brs-crn BRS-CRN [--description DESCRIPTION] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-migration-create-command-short-description"),
		Long: translation.T("backup-recovery-migration-migration-create-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `migration`,
			"x-cli-command": `create`,
		},
		Example: `  ibmcloud backup-recovery-migration migration create \
    --name prod-classic-to-vpc \
    --brs-crn crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789:: \
    --description 'Migrate production Classic workloads to VPC'`,
	}

	cmd.Flags().StringVarP(&r.Name, "name", "", "", translation.T("backup-recovery-migration-migration-create-name-flag-description"))
	cmd.Flags().StringVarP(&r.BrsCrn, "brs-crn", "", "", translation.T("backup-recovery-migration-migration-create-brs-crn-flag-description"))
	cmd.Flags().StringVarP(&r.Description, "description", "", "", translation.T("backup-recovery-migration-migration-create-description-flag-description"))
	r.RequiredFlags = []string{
		"name",
		"brs-crn",
	}

	return cmd
}

// Primary logic for running CreateMigration
func (r *CreateMigrationCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-migration-create-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CreateMigrationOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "name" {
			OptionsModel.SetName(r.Name)
		}
		if flag.Name == "brs-crn" {
			OptionsModel.SetBrsCrn(r.BrsCrn)
		}
		if flag.Name == "description" {
			OptionsModel.SetDescription(r.Description)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CreateMigrationCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CreateMigrationOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CreateMigrationOptions.Name": "name",
			"CreateMigrationOptions.BrsCrn": "brs-crn",
			"CreateMigrationOptions.Description": "description",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"name",
		"brs_crn",
		"crn",
		"state",
		"description",
		"created_at",
		"updated_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListMigrations command
type ListMigrationsRequestSender struct{}

func (s ListMigrationsRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListMigrations(optionsModel.(*brsmigrationv1.ListMigrationsOptions))
}

type ListMigrationsAllPagesRequestSender struct{}

func (s ListMigrationsAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListMigrationsOptions)

	pager, err := ServiceInstance.NewMigrationsPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"migrations": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListMigrations command
func NewListMigrationsCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListMigrationsCommandRunner {
	return &ListMigrationsCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListMigrationsCommandRunner struct {
	Limit int64
	Start string
	State string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: migration list, GetListMigrationsCommand
func GetListMigrationsCommand(r *ListMigrationsCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list [--limit LIMIT] [--start START | --all-pages] [--state (active | completed | deleted)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-migration-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-migration-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `migration`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration migration list \
    --limit 10 \
    --start exampleString \
    --state active`,
	}

	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-migration-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-migration-list-start-flag-description"))
	cmd.Flags().StringVarP(&r.State, "state", "", "", translation.T("backup-recovery-migration-migration-list-state-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-migration-list-all-pages-flag-description"))

	return cmd
}

// Primary logic for running ListMigrations
func (r *ListMigrationsCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-migration-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListMigrationsOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "state" {
			OptionsModel.SetState(r.State)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListMigrationsCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListMigrationsOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "migrations",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListMigrationsOptions.Limit": "limit",
			"ListMigrationsOptions.Start": "start",
			"ListMigrationsOptions.State": "state",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"migrations",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListInstanceMigrations command
type ListInstanceMigrationsRequestSender struct{}

func (s ListInstanceMigrationsRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListInstanceMigrations(optionsModel.(*brsmigrationv1.ListInstanceMigrationsOptions))
}

type ListInstanceMigrationsAllPagesRequestSender struct{}

func (s ListInstanceMigrationsAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListInstanceMigrationsOptions)

	pager, err := ServiceInstance.NewInstanceMigrationsPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"migrations": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListInstanceMigrations command
func NewListInstanceMigrationsCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListInstanceMigrationsCommandRunner {
	return &ListInstanceMigrationsCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListInstanceMigrationsCommandRunner struct {
	BrsInstance string
	Limit int64
	Start string
	State string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: migration list-instance, GetListInstanceMigrationsCommand
func GetListInstanceMigrationsCommand(r *ListInstanceMigrationsCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list-instance --brs-instance BRS-INSTANCE [--limit LIMIT] [--start START | --all-pages] [--state (active | completed | deleted)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-migration-list-instance-command-short-description"),
		Long: translation.T("backup-recovery-migration-migration-list-instance-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `migration`,
			"x-cli-command": `list-instance`,
		},
		Example: `  ibmcloud backup-recovery-migration migration list-instance \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --limit 10 \
    --start exampleString \
    --state active`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-migration-list-instance-brs-instance-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-migration-list-instance-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-migration-list-instance-start-flag-description"))
	cmd.Flags().StringVarP(&r.State, "state", "", "", translation.T("backup-recovery-migration-migration-list-instance-state-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-migration-list-instance-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
	}

	return cmd
}

// Primary logic for running ListInstanceMigrations
func (r *ListInstanceMigrationsCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-migration-list-instance-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListInstanceMigrationsOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "state" {
			OptionsModel.SetState(r.State)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListInstanceMigrationsCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListInstanceMigrationsOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "migrations",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListInstanceMigrationsOptions.BrsInstance": "brs-instance",
			"ListInstanceMigrationsOptions.Limit": "limit",
			"ListInstanceMigrationsOptions.Start": "start",
			"ListInstanceMigrationsOptions.State": "state",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"migrations",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetMigration command
type GetMigrationRequestSender struct{}

func (s GetMigrationRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetMigration(optionsModel.(*brsmigrationv1.GetMigrationOptions))
}

// Command Runner for GetMigration command
func NewGetMigrationCommandRunner(utils Utilities, sender RequestSender) *GetMigrationCommandRunner {
	return &GetMigrationCommandRunner{utils: utils, sender: sender}
}

type GetMigrationCommandRunner struct {
	BrsInstance string
	MigrationID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: migration get, GetGetMigrationCommand
func GetGetMigrationCommand(r *GetMigrationCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-migration-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-migration-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `migration`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration migration get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-migration-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-migration-get-migration-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running GetMigration
func (r *GetMigrationCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-migration-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetMigrationOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetMigrationCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetMigrationOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetMigrationOptions.BrsInstance": "brs-instance",
			"GetMigrationOptions.MigrationID": "migration-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"name",
		"brs_crn",
		"crn",
		"state",
		"description",
		"created_at",
		"updated_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for UpdateMigration command
type UpdateMigrationRequestSender struct{}

func (s UpdateMigrationRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.UpdateMigration(optionsModel.(*brsmigrationv1.UpdateMigrationOptions))
}

// Command Runner for UpdateMigration command
func NewUpdateMigrationCommandRunner(utils Utilities, sender RequestSender) *UpdateMigrationCommandRunner {
	return &UpdateMigrationCommandRunner{utils: utils, sender: sender}
}

type UpdateMigrationCommandRunner struct {
	BrsInstance string
	MigrationID string
	Name string
	Description string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: migration update, GetUpdateMigrationCommand
func GetUpdateMigrationCommand(r *UpdateMigrationCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "update --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--name NAME] [--description DESCRIPTION] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-migration-update-command-short-description"),
		Long: translation.T("backup-recovery-migration-migration-update-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `migration`,
			"x-cli-command": `update`,
		},
		Example: `  ibmcloud backup-recovery-migration migration update \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --name prod-classic-to-vpc-v2 \
    --description 'Updated migration description'`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-migration-update-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-migration-update-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.Name, "name", "", "", translation.T("backup-recovery-migration-migration-update-name-flag-description"))
	cmd.Flags().StringVarP(&r.Description, "description", "", "", translation.T("backup-recovery-migration-migration-update-description-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running UpdateMigration
func (r *UpdateMigrationCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-migration-update-command-in-progress-message"))
	OptionsModel := brsmigrationv1.UpdateMigrationOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "name" {
			OptionsModel.SetName(r.Name)
		}
		if flag.Name == "description" {
			OptionsModel.SetDescription(r.Description)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *UpdateMigrationCommandRunner) MakeRequest(OptionsModel brsmigrationv1.UpdateMigrationOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPUpdate,
		SDKStructFieldToCLIFlag: map[string]string{
			"UpdateMigrationOptions.BrsInstance": "brs-instance",
			"UpdateMigrationOptions.MigrationID": "migration-id",
			"UpdateMigrationOptions.Name": "name",
			"UpdateMigrationOptions.Description": "description",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"name",
		"brs_crn",
		"crn",
		"state",
		"description",
		"created_at",
		"updated_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for DeleteMigration command
type DeleteMigrationRequestSender struct{}

func (s DeleteMigrationRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.DeleteMigration(optionsModel.(*brsmigrationv1.DeleteMigrationOptions))
	// DeleteMigration returns an empty response body
	return nil, res, err
}

// Command Runner for DeleteMigration command
func NewDeleteMigrationCommandRunner(utils Utilities, sender RequestSender) *DeleteMigrationCommandRunner {
	return &DeleteMigrationCommandRunner{utils: utils, sender: sender}
}

type DeleteMigrationCommandRunner struct {
	BrsInstance string
	MigrationID string
	ForceExecuteWithoutConfirm bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: migration delete, GetDeleteMigrationCommand
func GetDeleteMigrationCommand(r *DeleteMigrationCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-migration-delete-command-short-description"),
		Long: translation.T("backup-recovery-migration-migration-delete-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `migration`,
			"x-cli-command": `delete`,
		},
		Example: `  ibmcloud backup-recovery-migration migration delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-migration-delete-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-migration-delete-migration-id-flag-description"))
	cmd.Flags().BoolVarP(&r.ForceExecuteWithoutConfirm, "force", "f", false, translation.T("force-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running DeleteMigration
func (r *DeleteMigrationCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	if !r.utils.ConfirmDelete(r.ForceExecuteWithoutConfirm) {
		// Confirm to execute, exit otherwise.
		return
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-migration-delete-command-in-progress-message"))
	OptionsModel := brsmigrationv1.DeleteMigrationOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *DeleteMigrationCommandRunner) MakeRequest(OptionsModel brsmigrationv1.DeleteMigrationOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPDelete,
		SDKStructFieldToCLIFlag: map[string]string{
			"DeleteMigrationOptions.BrsInstance": "brs-instance",
			"DeleteMigrationOptions.MigrationID": "migration-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

func GetHostGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetListHostsCommand(NewListHostsCommandRunner(utils, ListHostsRequestSender{}, ListHostsAllPagesRequestSender{})),
		GetGetHostCommand(NewGetHostCommandRunner(utils, GetHostRequestSender{})),
		GetGetHostStatusCommand(NewGetHostStatusCommandRunner(utils, GetHostStatusRequestSender{})),
	}

	command := &cobra.Command{
		Use: "host [action]",
		Short: translation.T("backup-recovery-migration-host-group-short-description"),
		Long: translation.T("backup-recovery-migration-host-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for ListHosts command
type ListHostsRequestSender struct{}

func (s ListHostsRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListHosts(optionsModel.(*brsmigrationv1.ListHostsOptions))
}

type ListHostsAllPagesRequestSender struct{}

func (s ListHostsAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListHostsOptions)

	pager, err := ServiceInstance.NewHostsPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"hosts": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListHosts command
func NewListHostsCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListHostsCommandRunner {
	return &ListHostsCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListHostsCommandRunner struct {
	BrsInstance string
	MigrationID string
	Limit int64
	Start string
	Env string
	Type string
	Migrated bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: host list, GetListHostsCommand
func GetListHostsCommand(r *ListHostsCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [--env (classic | vpc)] [--type (virtual_server | bare_metal)] [--migrated=MIGRATED] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-host-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-host-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `host`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration host list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString \
    --env classic \
    --type virtual_server \
    --migrated=true`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-host-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-host-list-migration-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-host-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-host-list-start-flag-description"))
	cmd.Flags().StringVarP(&r.Env, "env", "", "", translation.T("backup-recovery-migration-host-list-env-flag-description"))
	cmd.Flags().StringVarP(&r.Type, "type", "", "", translation.T("backup-recovery-migration-host-list-type-flag-description"))
	cmd.Flags().BoolVarP(&r.Migrated, "migrated", "", false, translation.T("backup-recovery-migration-host-list-migrated-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-host-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running ListHosts
func (r *ListHostsCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-host-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListHostsOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "env" {
			OptionsModel.SetEnv(r.Env)
		}
		if flag.Name == "type" {
			OptionsModel.SetType(r.Type)
		}
		if flag.Name == "migrated" {
			OptionsModel.SetMigrated(r.Migrated)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListHostsCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListHostsOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "hosts",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListHostsOptions.BrsInstance": "brs-instance",
			"ListHostsOptions.MigrationID": "migration-id",
			"ListHostsOptions.Limit": "limit",
			"ListHostsOptions.Start": "start",
			"ListHostsOptions.Env": "env",
			"ListHostsOptions.Type": "type",
			"ListHostsOptions.Migrated": "migrated",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"hosts",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetHost command
type GetHostRequestSender struct{}

func (s GetHostRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetHost(optionsModel.(*brsmigrationv1.GetHostOptions))
}

// Command Runner for GetHost command
func NewGetHostCommandRunner(utils Utilities, sender RequestSender) *GetHostCommandRunner {
	return &GetHostCommandRunner{utils: utils, sender: sender}
}

type GetHostCommandRunner struct {
	BrsInstance string
	MigrationID string
	HostID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: host get, GetGetHostCommand
func GetGetHostCommand(r *GetHostCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --host-id HOST-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-host-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-host-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `host`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration host get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --host-id host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-host-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-host-get-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.HostID, "host-id", "", "", translation.T("backup-recovery-migration-host-get-host-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"host-id",
	}

	return cmd
}

// Primary logic for running GetHost
func (r *GetHostCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-host-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetHostOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "host-id" {
			OptionsModel.SetHostID(r.HostID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetHostCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetHostOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetHostOptions.BrsInstance": "brs-instance",
			"GetHostOptions.MigrationID": "migration-id",
			"GetHostOptions.HostID": "host-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"type",
		"env",
		"compute",
		"volume_attachments",
		"migrated",
		"workload_id",
		"registered_at",
		"agent",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetHostStatus command
type GetHostStatusRequestSender struct{}

func (s GetHostStatusRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetHostStatus(optionsModel.(*brsmigrationv1.GetHostStatusOptions))
}

// Command Runner for GetHostStatus command
func NewGetHostStatusCommandRunner(utils Utilities, sender RequestSender) *GetHostStatusCommandRunner {
	return &GetHostStatusCommandRunner{utils: utils, sender: sender}
}

type GetHostStatusCommandRunner struct {
	BrsInstance string
	MigrationID string
	HostID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: host status, GetGetHostStatusCommand
func GetGetHostStatusCommand(r *GetHostStatusCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "status --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --host-id HOST-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-host-status-command-short-description"),
		Long: translation.T("backup-recovery-migration-host-status-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `host`,
			"x-cli-command": `status`,
		},
		Example: `  ibmcloud backup-recovery-migration host status \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --host-id host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-host-status-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-host-status-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.HostID, "host-id", "", "", translation.T("backup-recovery-migration-host-status-host-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"host-id",
	}

	return cmd
}

// Primary logic for running GetHostStatus
func (r *GetHostStatusCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-host-status-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetHostStatusOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "host-id" {
			OptionsModel.SetHostID(r.HostID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetHostStatusCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetHostStatusOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetHostStatusOptions.BrsInstance": "brs-instance",
			"GetHostStatusOptions.MigrationID": "migration-id",
			"GetHostStatusOptions.HostID": "host-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"type",
		"env",
		"compute",
		"volume_attachments",
		"migrated",
		"workload_id",
		"registered_at",
		"agent",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

func GetVolumeGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetListVolumesCommand(NewListVolumesCommandRunner(utils, ListVolumesRequestSender{}, ListVolumesAllPagesRequestSender{})),
		GetGetVolumeCommand(NewGetVolumeCommandRunner(utils, GetVolumeRequestSender{})),
		GetUpdateVolumeCommand(NewUpdateVolumeCommandRunner(utils, UpdateVolumeRequestSender{})),
	}

	command := &cobra.Command{
		Use: "volume [action]",
		Short: translation.T("backup-recovery-migration-volume-group-short-description"),
		Long: translation.T("backup-recovery-migration-volume-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for ListVolumes command
type ListVolumesRequestSender struct{}

func (s ListVolumesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListVolumes(optionsModel.(*brsmigrationv1.ListVolumesOptions))
}

type ListVolumesAllPagesRequestSender struct{}

func (s ListVolumesAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListVolumesOptions)

	pager, err := ServiceInstance.NewVolumesPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"volumes": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListVolumes command
func NewListVolumesCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListVolumesCommandRunner {
	return &ListVolumesCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListVolumesCommandRunner struct {
	BrsInstance string
	MigrationID string
	Limit int64
	Start string
	Env string
	StorageType string
	Migrated bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: volume list, GetListVolumesCommand
func GetListVolumesCommand(r *ListVolumesCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [--env (classic | vpc)] [--storage-type (block | file | san | local)] [--migrated=MIGRATED] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-volume-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-volume-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `volume`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration volume list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString \
    --env classic \
    --storage-type block \
    --migrated=true`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-volume-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-volume-list-migration-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-volume-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-volume-list-start-flag-description"))
	cmd.Flags().StringVarP(&r.Env, "env", "", "", translation.T("backup-recovery-migration-volume-list-env-flag-description"))
	cmd.Flags().StringVarP(&r.StorageType, "storage-type", "", "", translation.T("backup-recovery-migration-volume-list-storage-type-flag-description"))
	cmd.Flags().BoolVarP(&r.Migrated, "migrated", "", false, translation.T("backup-recovery-migration-volume-list-migrated-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-volume-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running ListVolumes
func (r *ListVolumesCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-volume-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListVolumesOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "env" {
			OptionsModel.SetEnv(r.Env)
		}
		if flag.Name == "storage-type" {
			OptionsModel.SetStorageType(r.StorageType)
		}
		if flag.Name == "migrated" {
			OptionsModel.SetMigrated(r.Migrated)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListVolumesCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListVolumesOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "volumes",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListVolumesOptions.BrsInstance": "brs-instance",
			"ListVolumesOptions.MigrationID": "migration-id",
			"ListVolumesOptions.Limit": "limit",
			"ListVolumesOptions.Start": "start",
			"ListVolumesOptions.Env": "env",
			"ListVolumesOptions.StorageType": "storage-type",
			"ListVolumesOptions.Migrated": "migrated",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"volumes",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetVolume command
type GetVolumeRequestSender struct{}

func (s GetVolumeRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetVolume(optionsModel.(*brsmigrationv1.GetVolumeOptions))
}

// Command Runner for GetVolume command
func NewGetVolumeCommandRunner(utils Utilities, sender RequestSender) *GetVolumeCommandRunner {
	return &GetVolumeCommandRunner{utils: utils, sender: sender}
}

type GetVolumeCommandRunner struct {
	BrsInstance string
	MigrationID string
	VolumeID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: volume get, GetGetVolumeCommand
func GetGetVolumeCommand(r *GetVolumeCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --volume-id VOLUME-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-volume-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-volume-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `volume`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration volume get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --volume-id vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-volume-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-volume-get-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.VolumeID, "volume-id", "", "", translation.T("backup-recovery-migration-volume-get-volume-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"volume-id",
	}

	return cmd
}

// Primary logic for running GetVolume
func (r *GetVolumeCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-volume-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetVolumeOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "volume-id" {
			OptionsModel.SetVolumeID(r.VolumeID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetVolumeCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetVolumeOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetVolumeOptions.BrsInstance": "brs-instance",
			"GetVolumeOptions.MigrationID": "migration-id",
			"GetVolumeOptions.VolumeID": "volume-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"env",
		"storage_type",
		"attachment_state",
		"storage",
		"host_attachments",
		"migrated",
		"workload_id",
		"registered_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for UpdateVolume command
type UpdateVolumeRequestSender struct{}

func (s UpdateVolumeRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.UpdateVolume(optionsModel.(*brsmigrationv1.UpdateVolumeOptions))
}

// Command Runner for UpdateVolume command
func NewUpdateVolumeCommandRunner(utils Utilities, sender RequestSender) *UpdateVolumeCommandRunner {
	return &UpdateVolumeCommandRunner{utils: utils, sender: sender}
}

type UpdateVolumeCommandRunner struct {
	BrsInstance string
	MigrationID string
	VolumeID string
	HostAttachments string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: volume update, GetUpdateVolumeCommand
func GetUpdateVolumeCommand(r *UpdateVolumeCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "update --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --volume-id VOLUME-ID --host-attachments (HOST-ATTACHMENTS | @HOST-ATTACHMENTS-FILE) [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-volume-update-command-short-description"),
		Long: translation.T("backup-recovery-migration-volume-update-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `volume`,
			"x-cli-command": `update`,
		},
		Example: `  ibmcloud backup-recovery-migration volume update \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --volume-id vol-b1c2d3e4-f5a6-7890-bcde-f01234567890 \
    --host-attachments '[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]'`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-volume-update-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-volume-update-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.VolumeID, "volume-id", "", "", translation.T("backup-recovery-migration-volume-update-volume-id-flag-description"))
	cmd.Flags().StringVarP(&r.HostAttachments, "host-attachments", "", "", translation.T("backup-recovery-migration-volume-update-host-attachments-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"volume-id",
		"host-attachments",
	}

	return cmd
}

// Primary logic for running UpdateVolume
func (r *UpdateVolumeCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-volume-update-command-in-progress-message"))
	OptionsModel := brsmigrationv1.UpdateVolumeOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "volume-id" {
			OptionsModel.SetVolumeID(r.VolumeID)
		}
		if flag.Name == "host-attachments" {
			var HostAttachments []brsmigrationv1.HostAttachment
			msg, err := deserialize.ModelSlice(
				r.HostAttachments,
				"host-attachments",
				"HostAttachment",
				brsmigrationv1.UnmarshalHostAttachment,
				&HostAttachments,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetHostAttachments(HostAttachments)
			extraFieldPaths, err := r.utils.ValidateJSON(r.HostAttachments, `{"fields":["mount_path","type","block_device","host_id"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "host-attachments",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "host-attachments",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "host-attachments",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *UpdateVolumeCommandRunner) MakeRequest(OptionsModel brsmigrationv1.UpdateVolumeOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPUpdate,
		SDKStructFieldToCLIFlag: map[string]string{
			"UpdateVolumeOptions.BrsInstance": "brs-instance",
			"UpdateVolumeOptions.MigrationID": "migration-id",
			"UpdateVolumeOptions.VolumeID": "volume-id",
			"UpdateVolumeOptions.HostAttachments": "host-attachments",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"env",
		"storage_type",
		"attachment_state",
		"storage",
		"host_attachments",
		"migrated",
		"workload_id",
		"registered_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

func GetWorkloadGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetCreateWorkloadCommand(NewCreateWorkloadCommandRunner(utils, CreateWorkloadRequestSender{})),
		GetListWorkloadsCommand(NewListWorkloadsCommandRunner(utils, ListWorkloadsRequestSender{}, ListWorkloadsAllPagesRequestSender{})),
		GetGetWorkloadCommand(NewGetWorkloadCommandRunner(utils, GetWorkloadRequestSender{})),
		GetDeleteWorkloadCommand(NewDeleteWorkloadCommandRunner(utils, DeleteWorkloadRequestSender{})),
		GetCompleteWorkloadCommand(NewCompleteWorkloadCommandRunner(utils, CompleteWorkloadRequestSender{})),
		GetListWorkloadHistoryCommand(NewListWorkloadHistoryCommandRunner(utils, ListWorkloadHistoryRequestSender{}, ListWorkloadHistoryAllPagesRequestSender{})),
	}

	command := &cobra.Command{
		Use: "workload [action]",
		Short: translation.T("backup-recovery-migration-workload-group-short-description"),
		Long: translation.T("backup-recovery-migration-workload-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for CreateWorkload command
type CreateWorkloadRequestSender struct{}

func (s CreateWorkloadRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.CreateWorkload(optionsModel.(*brsmigrationv1.CreateWorkloadOptions))
}

// Command Runner for CreateWorkload command
func NewCreateWorkloadCommandRunner(utils Utilities, sender RequestSender) *CreateWorkloadCommandRunner {
	return &CreateWorkloadCommandRunner{utils: utils, sender: sender}
}

type CreateWorkloadCommandRunner struct {
	BrsInstance string
	MigrationID string
	Payloads string
	Name string
	WorkloadType string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload create, GetCreateWorkloadCommand
func GetCreateWorkloadCommand(r *CreateWorkloadCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --payloads (PAYLOADS | @PAYLOADS-FILE) [--name NAME] [--workload-type (classic_to_vpc | vpc_to_vpc)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-create-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-create-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload`,
			"x-cli-command": `create`,
		},
		Example: `  ibmcloud backup-recovery-migration workload create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --payloads '[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]' \
    --name prod-to-vpc-migration \
    --workload-type classic_to_vpc`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-create-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-create-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.Payloads, "payloads", "", "", translation.T("backup-recovery-migration-workload-create-payloads-flag-description"))
	cmd.Flags().StringVarP(&r.Name, "name", "", "", translation.T("backup-recovery-migration-workload-create-name-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadType, "workload-type", "", "", translation.T("backup-recovery-migration-workload-create-workload-type-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"payloads",
	}

	return cmd
}

// Primary logic for running CreateWorkload
func (r *CreateWorkloadCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-create-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CreateWorkloadOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "payloads" {
			var Payloads []brsmigrationv1.WorkloadPayloadMappingInput
			msg, err := deserialize.ModelSlice(
				r.Payloads,
				"payloads",
				"WorkloadPayloadMappingInput",
				brsmigrationv1.UnmarshalWorkloadPayloadMappingInput,
				&Payloads,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetPayloads(Payloads)
			extraFieldPaths, err := r.utils.ValidateJSON(r.Payloads, `{"schemas":{"DataPayload":["volume_id","type","path"],"DataSpec":["data_format","source#DataPayload","destination#DataPayload"]},"fields":["source_host_id","data_specs#DataSpec","destination_host_id"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "payloads",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "payloads",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "payloads",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "name" {
			OptionsModel.SetName(r.Name)
		}
		if flag.Name == "workload-type" {
			OptionsModel.SetWorkloadType(r.WorkloadType)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CreateWorkloadCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CreateWorkloadOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CreateWorkloadOptions.BrsInstance": "brs-instance",
			"CreateWorkloadOptions.MigrationID": "migration-id",
			"CreateWorkloadOptions.Payloads": "payloads",
			"CreateWorkloadOptions.Name": "name",
			"CreateWorkloadOptions.WorkloadType": "workload-type",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"name",
		"volume_ownership_map",
		"state",
		"payloads",
		"schedule",
		"scheduling_error",
		"created_at",
		"updated_at",
		"completed_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListWorkloads command
type ListWorkloadsRequestSender struct{}

func (s ListWorkloadsRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListWorkloads(optionsModel.(*brsmigrationv1.ListWorkloadsOptions))
}

type ListWorkloadsAllPagesRequestSender struct{}

func (s ListWorkloadsAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListWorkloadsOptions)

	pager, err := ServiceInstance.NewWorkloadsPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"workloads": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListWorkloads command
func NewListWorkloadsCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListWorkloadsCommandRunner {
	return &ListWorkloadsCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListWorkloadsCommandRunner struct {
	BrsInstance string
	MigrationID string
	Limit int64
	Start string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: workload list, GetListWorkloadsCommand
func GetListWorkloadsCommand(r *ListWorkloadsCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration workload list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-list-migration-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-workload-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-workload-list-start-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-workload-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running ListWorkloads
func (r *ListWorkloadsCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListWorkloadsOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListWorkloadsCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListWorkloadsOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "workloads",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListWorkloadsOptions.BrsInstance": "brs-instance",
			"ListWorkloadsOptions.MigrationID": "migration-id",
			"ListWorkloadsOptions.Limit": "limit",
			"ListWorkloadsOptions.Start": "start",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"workloads",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetWorkload command
type GetWorkloadRequestSender struct{}

func (s GetWorkloadRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetWorkload(optionsModel.(*brsmigrationv1.GetWorkloadOptions))
}

// Command Runner for GetWorkload command
func NewGetWorkloadCommandRunner(utils Utilities, sender RequestSender) *GetWorkloadCommandRunner {
	return &GetWorkloadCommandRunner{utils: utils, sender: sender}
}

type GetWorkloadCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload get, GetGetWorkloadCommand
func GetGetWorkloadCommand(r *GetWorkloadCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration workload get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-get-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-get-workload-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running GetWorkload
func (r *GetWorkloadCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetWorkloadOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetWorkloadCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetWorkloadOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetWorkloadOptions.BrsInstance": "brs-instance",
			"GetWorkloadOptions.MigrationID": "migration-id",
			"GetWorkloadOptions.WorkloadID": "workload-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"name",
		"volume_ownership_map",
		"state",
		"payloads",
		"schedule",
		"scheduling_error",
		"created_at",
		"updated_at",
		"completed_at",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for DeleteWorkload command
type DeleteWorkloadRequestSender struct{}

func (s DeleteWorkloadRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.DeleteWorkload(optionsModel.(*brsmigrationv1.DeleteWorkloadOptions))
	// DeleteWorkload returns an empty response body
	return nil, res, err
}

// Command Runner for DeleteWorkload command
func NewDeleteWorkloadCommandRunner(utils Utilities, sender RequestSender) *DeleteWorkloadCommandRunner {
	return &DeleteWorkloadCommandRunner{utils: utils, sender: sender}
}

type DeleteWorkloadCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	ForceExecuteWithoutConfirm bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload delete, GetDeleteWorkloadCommand
func GetDeleteWorkloadCommand(r *DeleteWorkloadCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-delete-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-delete-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload`,
			"x-cli-command": `delete`,
		},
		Example: `  ibmcloud backup-recovery-migration workload delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-delete-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-delete-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-delete-workload-id-flag-description"))
	cmd.Flags().BoolVarP(&r.ForceExecuteWithoutConfirm, "force", "f", false, translation.T("force-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running DeleteWorkload
func (r *DeleteWorkloadCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	if !r.utils.ConfirmDelete(r.ForceExecuteWithoutConfirm) {
		// Confirm to execute, exit otherwise.
		return
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-delete-command-in-progress-message"))
	OptionsModel := brsmigrationv1.DeleteWorkloadOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *DeleteWorkloadCommandRunner) MakeRequest(OptionsModel brsmigrationv1.DeleteWorkloadOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPDelete,
		SDKStructFieldToCLIFlag: map[string]string{
			"DeleteWorkloadOptions.BrsInstance": "brs-instance",
			"DeleteWorkloadOptions.MigrationID": "migration-id",
			"DeleteWorkloadOptions.WorkloadID": "workload-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

// RequestSender for CompleteWorkload command
type CompleteWorkloadRequestSender struct{}

func (s CompleteWorkloadRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.CompleteWorkload(optionsModel.(*brsmigrationv1.CompleteWorkloadOptions))
	// CompleteWorkload returns an empty response body
	return nil, res, err
}

// Command Runner for CompleteWorkload command
func NewCompleteWorkloadCommandRunner(utils Utilities, sender RequestSender) *CompleteWorkloadCommandRunner {
	return &CompleteWorkloadCommandRunner{utils: utils, sender: sender}
}

type CompleteWorkloadCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	DeleteSourceResources bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload mark-complete, GetCompleteWorkloadCommand
func GetCompleteWorkloadCommand(r *CompleteWorkloadCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "mark-complete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--delete-source-resources=DELETE-SOURCE-RESOURCES] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-mark-complete-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-mark-complete-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload`,
			"x-cli-command": `mark-complete`,
		},
		Example: `  ibmcloud backup-recovery-migration workload mark-complete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --delete-source-resources=false`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-mark-complete-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-mark-complete-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-mark-complete-workload-id-flag-description"))
	cmd.Flags().BoolVarP(&r.DeleteSourceResources, "delete-source-resources", "", false, translation.T("backup-recovery-migration-workload-mark-complete-delete-source-resources-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running CompleteWorkload
func (r *CompleteWorkloadCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-mark-complete-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CompleteWorkloadOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "delete-source-resources" {
			OptionsModel.SetDeleteSourceResources(r.DeleteSourceResources)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CompleteWorkloadCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CompleteWorkloadOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CompleteWorkloadOptions.BrsInstance": "brs-instance",
			"CompleteWorkloadOptions.MigrationID": "migration-id",
			"CompleteWorkloadOptions.WorkloadID": "workload-id",
			"CompleteWorkloadOptions.DeleteSourceResources": "delete-source-resources",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListWorkloadHistory command
type ListWorkloadHistoryRequestSender struct{}

func (s ListWorkloadHistoryRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListWorkloadHistory(optionsModel.(*brsmigrationv1.ListWorkloadHistoryOptions))
}

type ListWorkloadHistoryAllPagesRequestSender struct{}

func (s ListWorkloadHistoryAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListWorkloadHistoryOptions)

	pager, err := ServiceInstance.NewWorkloadHistoryPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"history": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListWorkloadHistory command
func NewListWorkloadHistoryCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListWorkloadHistoryCommandRunner {
	return &ListWorkloadHistoryCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListWorkloadHistoryCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	Limit int64
	Start string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: workload history-list, GetListWorkloadHistoryCommand
func GetListWorkloadHistoryCommand(r *ListWorkloadHistoryCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "history-list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--limit LIMIT] [--start START | --all-pages] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-history-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-history-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload`,
			"x-cli-command": `history-list`,
		},
		Example: `  ibmcloud backup-recovery-migration workload history-list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --limit 10 \
    --start exampleString`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-history-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-history-list-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-history-list-workload-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-workload-history-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-workload-history-list-start-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-workload-history-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running ListWorkloadHistory
func (r *ListWorkloadHistoryCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-history-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListWorkloadHistoryOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListWorkloadHistoryCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListWorkloadHistoryOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "history",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListWorkloadHistoryOptions.BrsInstance": "brs-instance",
			"ListWorkloadHistoryOptions.MigrationID": "migration-id",
			"ListWorkloadHistoryOptions.WorkloadID": "workload-id",
			"ListWorkloadHistoryOptions.Limit": "limit",
			"ListWorkloadHistoryOptions.Start": "start",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"history",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

func GetWorkloadScheduleGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetGetWorkloadScheduleCommand(NewGetWorkloadScheduleCommandRunner(utils, GetWorkloadScheduleRequestSender{})),
		GetSetWorkloadScheduleCommand(NewSetWorkloadScheduleCommandRunner(utils, SetWorkloadScheduleRequestSender{})),
		GetDeleteWorkloadScheduleCommand(NewDeleteWorkloadScheduleCommandRunner(utils, DeleteWorkloadScheduleRequestSender{})),
	}

	command := &cobra.Command{
		Use: "workload-schedule [action]",
		Short: translation.T("backup-recovery-migration-workload-schedule-group-short-description"),
		Long: translation.T("backup-recovery-migration-workload-schedule-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for GetWorkloadSchedule command
type GetWorkloadScheduleRequestSender struct{}

func (s GetWorkloadScheduleRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetWorkloadSchedule(optionsModel.(*brsmigrationv1.GetWorkloadScheduleOptions))
}

// Command Runner for GetWorkloadSchedule command
func NewGetWorkloadScheduleCommandRunner(utils Utilities, sender RequestSender) *GetWorkloadScheduleCommandRunner {
	return &GetWorkloadScheduleCommandRunner{utils: utils, sender: sender}
}

type GetWorkloadScheduleCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-schedule get, GetGetWorkloadScheduleCommand
func GetGetWorkloadScheduleCommand(r *GetWorkloadScheduleCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-schedule-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-schedule-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-schedule`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-schedule get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-schedule-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-schedule-get-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-schedule-get-workload-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running GetWorkloadSchedule
func (r *GetWorkloadScheduleCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-schedule-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetWorkloadScheduleOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetWorkloadScheduleCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetWorkloadScheduleOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetWorkloadScheduleOptions.BrsInstance": "brs-instance",
			"GetWorkloadScheduleOptions.MigrationID": "migration-id",
			"GetWorkloadScheduleOptions.WorkloadID": "workload-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"name",
		"description",
		"backup_policy",
		"blackout_window",
		"extended_retention",
		"retry_options",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for SetWorkloadSchedule command
type SetWorkloadScheduleRequestSender struct{}

func (s SetWorkloadScheduleRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.SetWorkloadSchedule(optionsModel.(*brsmigrationv1.SetWorkloadScheduleOptions))
	// SetWorkloadSchedule returns an empty response body
	return nil, res, err
}

// Command Runner for SetWorkloadSchedule command
func NewSetWorkloadScheduleCommandRunner(utils Utilities, sender RequestSender) *SetWorkloadScheduleCommandRunner {
	return &SetWorkloadScheduleCommandRunner{utils: utils, sender: sender}
}

type SetWorkloadScheduleCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	BlackoutWindow string
	ExtendedRetention string
	BackupPolicy string
	Name string
	Description string
	RetryOptions string
	BackupPolicyRegular string
	BackupPolicyLog string
	RetryOptionsRetries int64
	RetryOptionsRetryIntervalMins int64
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-schedule set, GetSetWorkloadScheduleCommand
func GetSetWorkloadScheduleCommand(r *SetWorkloadScheduleCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "set --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --blackout-window (BLACKOUT-WINDOW | @BLACKOUT-WINDOW-FILE) --extended-retention (EXTENDED-RETENTION | @EXTENDED-RETENTION-FILE) (--backup-policy (BACKUP-POLICY | @BACKUP-POLICY-FILE) | --backup-policy-regular (BACKUP-POLICY-REGULAR | @BACKUP-POLICY-REGULAR-FILE) --backup-policy-log (BACKUP-POLICY-LOG | @BACKUP-POLICY-LOG-FILE)) [--name NAME] [--description DESCRIPTION] [--retry-options (RETRY-OPTIONS | @RETRY-OPTIONS-FILE) | --retry-options-retries RETRY-OPTIONS-RETRIES --retry-options-retry-interval-mins RETRY-OPTIONS-RETRY-INTERVAL-MINS] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-schedule-set-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-schedule-set-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-schedule`,
			"x-cli-command": `set`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-schedule set \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --backup-policy '{"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}' \
    --blackout-window '[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]' \
    --extended-retention '[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]' \
    --name daily-incremental-weekly-full \
    --description 'Daily incremental with weekly full backup and 30-day retention' \
    --retry-options '{"retries": 0, "retry_interval_mins": 1}'`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-schedule-set-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-schedule-set-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-schedule-set-workload-id-flag-description"))
	cmd.Flags().StringVarP(&r.BlackoutWindow, "blackout-window", "", "", translation.T("backup-recovery-migration-workload-schedule-set-blackout-window-flag-description"))
	cmd.Flags().StringVarP(&r.ExtendedRetention, "extended-retention", "", "", translation.T("backup-recovery-migration-workload-schedule-set-extended-retention-flag-description"))
	cmd.Flags().StringVarP(&r.BackupPolicy, "backup-policy", "", "", translation.T("backup-recovery-migration-workload-schedule-set-backup-policy-flag-description"))
	cmd.Flags().StringVarP(&r.Name, "name", "", "", translation.T("backup-recovery-migration-workload-schedule-set-name-flag-description"))
	cmd.Flags().StringVarP(&r.Description, "description", "", "", translation.T("backup-recovery-migration-workload-schedule-set-description-flag-description"))
	cmd.Flags().StringVarP(&r.RetryOptions, "retry-options", "", "", translation.T("backup-recovery-migration-workload-schedule-set-retry-options-flag-description"))
	cmd.Flags().StringVarP(&r.BackupPolicyRegular, "backup-policy-regular", "", "", translation.T("backup-recovery-migration-workload-schedule-set-backup-policy-regular-flag-description"))
	cmd.Flags().StringVarP(&r.BackupPolicyLog, "backup-policy-log", "", "", translation.T("backup-recovery-migration-workload-schedule-set-backup-policy-log-flag-description"))
	cmd.Flags().Int64VarP(&r.RetryOptionsRetries, "retry-options-retries", "", 0, translation.T("backup-recovery-migration-workload-schedule-set-retry-options-retries-flag-description"))
	cmd.Flags().Int64VarP(&r.RetryOptionsRetryIntervalMins, "retry-options-retry-interval-mins", "", 0, translation.T("backup-recovery-migration-workload-schedule-set-retry-options-retry-interval-mins-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
		"blackout-window",
		"extended-retention",
	}

	return cmd
}

// Primary logic for running SetWorkloadSchedule
func (r *SetWorkloadScheduleCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil || cmd.Flags().NFlag() == 0 {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-schedule-set-command-in-progress-message"))
	OptionsModel := brsmigrationv1.SetWorkloadScheduleOptions{}
	BackupPolicyHelper := &brsmigrationv1.BackupPolicy{}
	RetryOptionsHelper := &brsmigrationv1.RetryOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "blackout-window" {
			var BlackoutWindow []brsmigrationv1.BlackoutWindow
			msg, err := deserialize.ModelSlice(
				r.BlackoutWindow,
				"blackout-window",
				"BlackoutWindow",
				brsmigrationv1.UnmarshalBlackoutWindow,
				&BlackoutWindow,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetBlackoutWindow(BlackoutWindow)
			extraFieldPaths, err := r.utils.ValidateJSON(r.BlackoutWindow, `{"schemas":{"TimeOfDay":["hour","minute","timezone"]},"fields":["end_time#TimeOfDay","start_time#TimeOfDay","day"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "blackout-window",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "blackout-window",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "blackout-window",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "extended-retention" {
			var ExtendedRetention []brsmigrationv1.ExtendedRetentionPolicy
			msg, err := deserialize.ModelSlice(
				r.ExtendedRetention,
				"extended-retention",
				"ExtendedRetentionPolicy",
				brsmigrationv1.UnmarshalExtendedRetentionPolicy,
				&ExtendedRetention,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetExtendedRetention(ExtendedRetention)
			extraFieldPaths, err := r.utils.ValidateJSON(r.ExtendedRetention, `{"schemas":{"ExtendedRetentionSchedule":["unit","frequency"],"Retention":["unit","duration"]},"fields":["schedule#ExtendedRetentionSchedule","retention#Retention","run_type"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "extended-retention",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "extended-retention",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "extended-retention",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "backup-policy" {
			var BackupPolicy *brsmigrationv1.BackupPolicy
			msg, err := deserialize.Model(
				r.BackupPolicy,
				"backup-policy",
				"BackupPolicy",
				brsmigrationv1.UnmarshalBackupPolicy,
				&BackupPolicy,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetBackupPolicy(BackupPolicy)
			extraFieldPaths, err := r.utils.ValidateJSON(r.BackupPolicy, `{"schemas":{"WeekSchedule":["day_of_week"],"FrequencySchedule":["frequency"],"LogBackupPolicy":["schedule#LogSchedule"],"IncrementalBackupPolicy":["schedule#IncrementalSchedule"],"Retention":["unit","duration"],"FullBackupPolicy":["schedule#FullSchedule"],"FullSchedule":["unit","day_schedule#FrequencySchedule","week_schedule#WeekSchedule","month_schedule#MonthSchedule","year_schedule#YearSchedule"],"RegularBackupPolicy":["incremental#IncrementalBackupPolicy","full#FullBackupPolicy","retention#Retention"],"IncrementalSchedule":["unit","minute_schedule#FrequencySchedule","hour_schedule#FrequencySchedule","day_schedule#FrequencySchedule","week_schedule#WeekSchedule","month_schedule#MonthSchedule","year_schedule#YearSchedule"],"LogSchedule":["unit","minute_schedule#FrequencySchedule","hour_schedule#FrequencySchedule"],"MonthSchedule":["day_of_week","week_of_month","day_of_month"],"YearSchedule":["day_of_year"]},"fields":["log#LogBackupPolicy","regular#RegularBackupPolicy"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "backup-policy",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "backup-policy",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "backup-policy",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "name" {
			OptionsModel.SetName(r.Name)
		}
		if flag.Name == "description" {
			OptionsModel.SetDescription(r.Description)
		}
		if flag.Name == "retry-options" {
			var RetryOptions *brsmigrationv1.RetryOptions
			msg, err := deserialize.Model(
				r.RetryOptions,
				"retry-options",
				"RetryOptions",
				brsmigrationv1.UnmarshalRetryOptions,
				&RetryOptions,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetRetryOptions(RetryOptions)
			extraFieldPaths, err := r.utils.ValidateJSON(r.RetryOptions, `{"fields":["retries","retry_interval_mins"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "retry-options",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "retry-options",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "retry-options",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "backup-policy-regular" {
			var BackupPolicyRegular *brsmigrationv1.RegularBackupPolicy
			msg, err := deserialize.Model(
				r.BackupPolicyRegular,
				"backup-policy-regular",
				"RegularBackupPolicy",
				brsmigrationv1.UnmarshalRegularBackupPolicy,
				&BackupPolicyRegular,
			)
			r.utils.HandleError(err, msg)
			BackupPolicyHelper.Regular = BackupPolicyRegular
			extraFieldPaths, err := r.utils.ValidateJSON(r.BackupPolicyRegular, `{"schemas":{"FullSchedule":["unit","day_schedule#FrequencySchedule","week_schedule#WeekSchedule","month_schedule#MonthSchedule","year_schedule#YearSchedule"],"IncrementalSchedule":["unit","minute_schedule#FrequencySchedule","hour_schedule#FrequencySchedule","day_schedule#FrequencySchedule","week_schedule#WeekSchedule","month_schedule#MonthSchedule","year_schedule#YearSchedule"],"WeekSchedule":["day_of_week"],"FrequencySchedule":["frequency"],"IncrementalBackupPolicy":["schedule#IncrementalSchedule"],"Retention":["unit","duration"],"MonthSchedule":["day_of_week","week_of_month","day_of_month"],"FullBackupPolicy":["schedule#FullSchedule"],"YearSchedule":["day_of_year"]},"fields":["incremental#IncrementalBackupPolicy","retention#Retention","full#FullBackupPolicy"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "backup-policy-regular",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "backup-policy-regular",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "backup-policy-regular",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "backup-policy-log" {
			var BackupPolicyLog *brsmigrationv1.LogBackupPolicy
			msg, err := deserialize.Model(
				r.BackupPolicyLog,
				"backup-policy-log",
				"LogBackupPolicy",
				brsmigrationv1.UnmarshalLogBackupPolicy,
				&BackupPolicyLog,
			)
			r.utils.HandleError(err, msg)
			BackupPolicyHelper.Log = BackupPolicyLog
			extraFieldPaths, err := r.utils.ValidateJSON(r.BackupPolicyLog, `{"schemas":{"FrequencySchedule":["frequency"],"LogSchedule":["unit","minute_schedule#FrequencySchedule","hour_schedule#FrequencySchedule"]},"fields":["schedule#LogSchedule"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "backup-policy-log",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "backup-policy-log",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "backup-policy-log",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "retry-options-retries" {
			RetryOptionsHelper.Retries = core.Int64Ptr(r.RetryOptionsRetries)
		}
		if flag.Name == "retry-options-retry-interval-mins" {
			RetryOptionsHelper.RetryIntervalMins = core.Int64Ptr(r.RetryOptionsRetryIntervalMins)
		}
	})

	// Since helper structures may change later, we need to save the
	// current state to properly validate mutually exclusive fields.
	backupPolicyEmpty := core.IsNil(OptionsModel.BackupPolicy)
	retryOptionsEmpty := core.IsNil(OptionsModel.RetryOptions)

	if !reflect.ValueOf(*BackupPolicyHelper).IsZero() {
		if backupPolicyEmpty {
			OptionsModel.SetBackupPolicy(BackupPolicyHelper)
		} else {
			flagErr := errors.New(translation.T("mutually-exclusive-fields", map[string]interface{}{
				"FLAG_NAME": "backup-policy",
			}))
			r.utils.HandleError(flagErr, "")
		}
	}
	if !reflect.ValueOf(*RetryOptionsHelper).IsZero() {
		if retryOptionsEmpty {
			OptionsModel.SetRetryOptions(RetryOptionsHelper)
		} else {
			flagErr := errors.New(translation.T("mutually-exclusive-fields", map[string]interface{}{
				"FLAG_NAME": "retry-options",
			}))
			r.utils.HandleError(flagErr, "")
		}
	}

	r.MakeRequest(OptionsModel)
}

func (r *SetWorkloadScheduleCommandRunner) MakeRequest(OptionsModel brsmigrationv1.SetWorkloadScheduleOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"SetWorkloadScheduleOptions.BrsInstance": "brs-instance",
			"SetWorkloadScheduleOptions.MigrationID": "migration-id",
			"SetWorkloadScheduleOptions.WorkloadID": "workload-id",
			"SetWorkloadScheduleOptions.BlackoutWindow": "blackout-window",
			"SetWorkloadScheduleOptions.ExtendedRetention": "extended-retention",
			"SetWorkloadScheduleOptions.BackupPolicy": "backup-policy",
			"SetWorkloadScheduleOptions.Name": "name",
			"SetWorkloadScheduleOptions.Description": "description",
			"SetWorkloadScheduleOptions.RetryOptions": "retry-options",
			"SetWorkloadScheduleOptions.BackupPolicy.Regular": "backup-policy-regular",
			"SetWorkloadScheduleOptions.BackupPolicy.Log": "backup-policy-log",
			"SetWorkloadScheduleOptions.RetryOptions.Retries": "retry-options-retries",
			"SetWorkloadScheduleOptions.RetryOptions.RetryIntervalMins": "retry-options-retry-interval-mins",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

// RequestSender for DeleteWorkloadSchedule command
type DeleteWorkloadScheduleRequestSender struct{}

func (s DeleteWorkloadScheduleRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.DeleteWorkloadSchedule(optionsModel.(*brsmigrationv1.DeleteWorkloadScheduleOptions))
	// DeleteWorkloadSchedule returns an empty response body
	return nil, res, err
}

// Command Runner for DeleteWorkloadSchedule command
func NewDeleteWorkloadScheduleCommandRunner(utils Utilities, sender RequestSender) *DeleteWorkloadScheduleCommandRunner {
	return &DeleteWorkloadScheduleCommandRunner{utils: utils, sender: sender}
}

type DeleteWorkloadScheduleCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	ForceExecuteWithoutConfirm bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-schedule delete, GetDeleteWorkloadScheduleCommand
func GetDeleteWorkloadScheduleCommand(r *DeleteWorkloadScheduleCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-schedule-delete-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-schedule-delete-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-schedule`,
			"x-cli-command": `delete`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-schedule delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-schedule-delete-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-schedule-delete-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-schedule-delete-workload-id-flag-description"))
	cmd.Flags().BoolVarP(&r.ForceExecuteWithoutConfirm, "force", "f", false, translation.T("force-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running DeleteWorkloadSchedule
func (r *DeleteWorkloadScheduleCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	if !r.utils.ConfirmDelete(r.ForceExecuteWithoutConfirm) {
		// Confirm to execute, exit otherwise.
		return
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-schedule-delete-command-in-progress-message"))
	OptionsModel := brsmigrationv1.DeleteWorkloadScheduleOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *DeleteWorkloadScheduleCommandRunner) MakeRequest(OptionsModel brsmigrationv1.DeleteWorkloadScheduleOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPDelete,
		SDKStructFieldToCLIFlag: map[string]string{
			"DeleteWorkloadScheduleOptions.BrsInstance": "brs-instance",
			"DeleteWorkloadScheduleOptions.MigrationID": "migration-id",
			"DeleteWorkloadScheduleOptions.WorkloadID": "workload-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

func GetWorkloadPayloadGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetCreateWorkloadPayloadCommand(NewCreateWorkloadPayloadCommandRunner(utils, CreateWorkloadPayloadRequestSender{})),
		GetListWorkloadPayloadsCommand(NewListWorkloadPayloadsCommandRunner(utils, ListWorkloadPayloadsRequestSender{}, ListWorkloadPayloadsAllPagesRequestSender{})),
		GetDeleteWorkloadPayloadCommand(NewDeleteWorkloadPayloadCommandRunner(utils, DeleteWorkloadPayloadRequestSender{})),
	}

	command := &cobra.Command{
		Use: "workload-payload [action]",
		Short: translation.T("backup-recovery-migration-workload-payload-group-short-description"),
		Long: translation.T("backup-recovery-migration-workload-payload-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for CreateWorkloadPayload command
type CreateWorkloadPayloadRequestSender struct{}

func (s CreateWorkloadPayloadRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.CreateWorkloadPayload(optionsModel.(*brsmigrationv1.CreateWorkloadPayloadOptions))
}

// Command Runner for CreateWorkloadPayload command
func NewCreateWorkloadPayloadCommandRunner(utils Utilities, sender RequestSender) *CreateWorkloadPayloadCommandRunner {
	return &CreateWorkloadPayloadCommandRunner{utils: utils, sender: sender}
}

type CreateWorkloadPayloadCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	SourceHostID string
	DestinationHostID string
	DataSpecs string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-payload create, GetCreateWorkloadPayloadCommand
func GetCreateWorkloadPayloadCommand(r *CreateWorkloadPayloadCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --source-host-id SOURCE-HOST-ID --destination-host-id DESTINATION-HOST-ID --data-specs (DATA-SPECS | @DATA-SPECS-FILE) [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-payload-create-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-payload-create-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-payload`,
			"x-cli-command": `create`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-payload create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --source-host-id host-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --destination-host-id host-b2c3d4e5-f6a7-8901-bcde-f01234567890 \
    --data-specs '[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]'`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-payload-create-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-payload-create-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-payload-create-workload-id-flag-description"))
	cmd.Flags().StringVarP(&r.SourceHostID, "source-host-id", "", "", translation.T("backup-recovery-migration-workload-payload-create-source-host-id-flag-description"))
	cmd.Flags().StringVarP(&r.DestinationHostID, "destination-host-id", "", "", translation.T("backup-recovery-migration-workload-payload-create-destination-host-id-flag-description"))
	cmd.Flags().StringVarP(&r.DataSpecs, "data-specs", "", "", translation.T("backup-recovery-migration-workload-payload-create-data-specs-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
		"source-host-id",
		"destination-host-id",
		"data-specs",
	}

	return cmd
}

// Primary logic for running CreateWorkloadPayload
func (r *CreateWorkloadPayloadCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-payload-create-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CreateWorkloadPayloadOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "source-host-id" {
			OptionsModel.SetSourceHostID(r.SourceHostID)
		}
		if flag.Name == "destination-host-id" {
			OptionsModel.SetDestinationHostID(r.DestinationHostID)
		}
		if flag.Name == "data-specs" {
			var DataSpecs []brsmigrationv1.DataSpec
			msg, err := deserialize.ModelSlice(
				r.DataSpecs,
				"data-specs",
				"DataSpec",
				brsmigrationv1.UnmarshalDataSpec,
				&DataSpecs,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetDataSpecs(DataSpecs)
			extraFieldPaths, err := r.utils.ValidateJSON(r.DataSpecs, `{"schemas":{"DataPayload":["volume_id","type","path"]},"fields":["data_format","source#DataPayload","destination#DataPayload"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "data-specs",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "data-specs",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "data-specs",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CreateWorkloadPayloadCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CreateWorkloadPayloadOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CreateWorkloadPayloadOptions.BrsInstance": "brs-instance",
			"CreateWorkloadPayloadOptions.MigrationID": "migration-id",
			"CreateWorkloadPayloadOptions.WorkloadID": "workload-id",
			"CreateWorkloadPayloadOptions.SourceHostID": "source-host-id",
			"CreateWorkloadPayloadOptions.DestinationHostID": "destination-host-id",
			"CreateWorkloadPayloadOptions.DataSpecs": "data-specs",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"source_host_id",
		"destination_host_id",
		"data_specs",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListWorkloadPayloads command
type ListWorkloadPayloadsRequestSender struct{}

func (s ListWorkloadPayloadsRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListWorkloadPayloads(optionsModel.(*brsmigrationv1.ListWorkloadPayloadsOptions))
}

type ListWorkloadPayloadsAllPagesRequestSender struct{}

func (s ListWorkloadPayloadsAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListWorkloadPayloadsOptions)

	pager, err := ServiceInstance.NewWorkloadPayloadsPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"payloads": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListWorkloadPayloads command
func NewListWorkloadPayloadsCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListWorkloadPayloadsCommandRunner {
	return &ListWorkloadPayloadsCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListWorkloadPayloadsCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	Limit int64
	Start string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: workload-payload list, GetListWorkloadPayloadsCommand
func GetListWorkloadPayloadsCommand(r *ListWorkloadPayloadsCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--limit LIMIT] [--start START | --all-pages] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-payload-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-payload-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-payload`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-payload list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --limit 10 \
    --start exampleString`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-payload-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-payload-list-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-payload-list-workload-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-workload-payload-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-workload-payload-list-start-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-workload-payload-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running ListWorkloadPayloads
func (r *ListWorkloadPayloadsCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-payload-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListWorkloadPayloadsOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListWorkloadPayloadsCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListWorkloadPayloadsOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "payloads",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListWorkloadPayloadsOptions.BrsInstance": "brs-instance",
			"ListWorkloadPayloadsOptions.MigrationID": "migration-id",
			"ListWorkloadPayloadsOptions.WorkloadID": "workload-id",
			"ListWorkloadPayloadsOptions.Limit": "limit",
			"ListWorkloadPayloadsOptions.Start": "start",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"payloads",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for DeleteWorkloadPayload command
type DeleteWorkloadPayloadRequestSender struct{}

func (s DeleteWorkloadPayloadRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.DeleteWorkloadPayload(optionsModel.(*brsmigrationv1.DeleteWorkloadPayloadOptions))
	// DeleteWorkloadPayload returns an empty response body
	return nil, res, err
}

// Command Runner for DeleteWorkloadPayload command
func NewDeleteWorkloadPayloadCommandRunner(utils Utilities, sender RequestSender) *DeleteWorkloadPayloadCommandRunner {
	return &DeleteWorkloadPayloadCommandRunner{utils: utils, sender: sender}
}

type DeleteWorkloadPayloadCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	PayloadID string
	ForceExecuteWithoutConfirm bool
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-payload delete, GetDeleteWorkloadPayloadCommand
func GetDeleteWorkloadPayloadCommand(r *DeleteWorkloadPayloadCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --payload-id PAYLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-payload-delete-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-payload-delete-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-payload`,
			"x-cli-command": `delete`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-payload delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --payload-id pl-c3d4e5f6-a7b8-9012-cdef-012345678901`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-payload-delete-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-payload-delete-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-payload-delete-workload-id-flag-description"))
	cmd.Flags().StringVarP(&r.PayloadID, "payload-id", "", "", translation.T("backup-recovery-migration-workload-payload-delete-payload-id-flag-description"))
	cmd.Flags().BoolVarP(&r.ForceExecuteWithoutConfirm, "force", "f", false, translation.T("force-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
		"payload-id",
	}

	return cmd
}

// Primary logic for running DeleteWorkloadPayload
func (r *DeleteWorkloadPayloadCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	if !r.utils.ConfirmDelete(r.ForceExecuteWithoutConfirm) {
		// Confirm to execute, exit otherwise.
		return
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-payload-delete-command-in-progress-message"))
	OptionsModel := brsmigrationv1.DeleteWorkloadPayloadOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "payload-id" {
			OptionsModel.SetPayloadID(r.PayloadID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *DeleteWorkloadPayloadCommandRunner) MakeRequest(OptionsModel brsmigrationv1.DeleteWorkloadPayloadOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPDelete,
		SDKStructFieldToCLIFlag: map[string]string{
			"DeleteWorkloadPayloadOptions.BrsInstance": "brs-instance",
			"DeleteWorkloadPayloadOptions.MigrationID": "migration-id",
			"DeleteWorkloadPayloadOptions.WorkloadID": "workload-id",
			"DeleteWorkloadPayloadOptions.PayloadID": "payload-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

func GetWorkloadRunGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetCreateWorkloadRunCommand(NewCreateWorkloadRunCommandRunner(utils, CreateWorkloadRunRequestSender{})),
		GetListWorkloadRunsCommand(NewListWorkloadRunsCommandRunner(utils, ListWorkloadRunsRequestSender{}, ListWorkloadRunsAllPagesRequestSender{})),
		GetGetWorkloadRunCommand(NewGetWorkloadRunCommandRunner(utils, GetWorkloadRunRequestSender{})),
		GetCancelWorkloadRunCommand(NewCancelWorkloadRunCommandRunner(utils, CancelWorkloadRunRequestSender{})),
	}

	command := &cobra.Command{
		Use: "workload-run [action]",
		Short: translation.T("backup-recovery-migration-workload-run-group-short-description"),
		Long: translation.T("backup-recovery-migration-workload-run-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for CreateWorkloadRun command
type CreateWorkloadRunRequestSender struct{}

func (s CreateWorkloadRunRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.CreateWorkloadRun(optionsModel.(*brsmigrationv1.CreateWorkloadRunOptions))
}

// Command Runner for CreateWorkloadRun command
func NewCreateWorkloadRunCommandRunner(utils Utilities, sender RequestSender) *CreateWorkloadRunCommandRunner {
	return &CreateWorkloadRunCommandRunner{utils: utils, sender: sender}
}

type CreateWorkloadRunCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	BackupType string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-run create, GetCreateWorkloadRunCommand
func GetCreateWorkloadRunCommand(r *CreateWorkloadRunCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --backup-type (full | incremental) [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-run-create-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-run-create-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-run`,
			"x-cli-command": `create`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-run create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --backup-type full`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-run-create-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-run-create-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-run-create-workload-id-flag-description"))
	cmd.Flags().StringVarP(&r.BackupType, "backup-type", "", "", translation.T("backup-recovery-migration-workload-run-create-backup-type-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
		"backup-type",
	}

	return cmd
}

// Primary logic for running CreateWorkloadRun
func (r *CreateWorkloadRunCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-run-create-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CreateWorkloadRunOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "backup-type" {
			OptionsModel.SetBackupType(r.BackupType)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CreateWorkloadRunCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CreateWorkloadRunOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CreateWorkloadRunOptions.BrsInstance": "brs-instance",
			"CreateWorkloadRunOptions.MigrationID": "migration-id",
			"CreateWorkloadRunOptions.WorkloadID": "workload-id",
			"CreateWorkloadRunOptions.BackupType": "backup-type",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"workload_id",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListWorkloadRuns command
type ListWorkloadRunsRequestSender struct{}

func (s ListWorkloadRunsRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListWorkloadRuns(optionsModel.(*brsmigrationv1.ListWorkloadRunsOptions))
}

type ListWorkloadRunsAllPagesRequestSender struct{}

func (s ListWorkloadRunsAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListWorkloadRunsOptions)

	pager, err := ServiceInstance.NewWorkloadRunsPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"runs": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListWorkloadRuns command
func NewListWorkloadRunsCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListWorkloadRunsCommandRunner {
	return &ListWorkloadRunsCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListWorkloadRunsCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	Limit int64
	Start string
	Status string
	RunType string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: workload-run list, GetListWorkloadRunsCommand
func GetListWorkloadRunsCommand(r *ListWorkloadRunsCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--limit LIMIT] [--start START | --all-pages] [--status accepted,running,canceling,canceled,succeeded,failed] [--run-type (scheduled | on_demand)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-run-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-run-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-run`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-run list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --limit 10 \
    --start exampleString \
    --status accepted,running,canceling,canceled,succeeded,failed \
    --run-type scheduled`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-run-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-run-list-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-run-list-workload-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-workload-run-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-workload-run-list-start-flag-description"))
	cmd.Flags().StringVarP(&r.Status, "status", "", "", translation.T("backup-recovery-migration-workload-run-list-status-flag-description"))
	cmd.Flags().StringVarP(&r.RunType, "run-type", "", "", translation.T("backup-recovery-migration-workload-run-list-run-type-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-workload-run-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
	}

	return cmd
}

// Primary logic for running ListWorkloadRuns
func (r *ListWorkloadRunsCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-run-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListWorkloadRunsOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "status" {
			var Status []string
			msg, err := deserialize.List(r.Status, "status", "JSON", &Status)
			r.utils.HandleError(err, msg)
			OptionsModel.SetStatus(Status)
		}
		if flag.Name == "run-type" {
			OptionsModel.SetRunType(r.RunType)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListWorkloadRunsCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListWorkloadRunsOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "runs",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListWorkloadRunsOptions.BrsInstance": "brs-instance",
			"ListWorkloadRunsOptions.MigrationID": "migration-id",
			"ListWorkloadRunsOptions.WorkloadID": "workload-id",
			"ListWorkloadRunsOptions.Limit": "limit",
			"ListWorkloadRunsOptions.Start": "start",
			"ListWorkloadRunsOptions.Status": "status",
			"ListWorkloadRunsOptions.RunType": "run-type",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"runs",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetWorkloadRun command
type GetWorkloadRunRequestSender struct{}

func (s GetWorkloadRunRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetWorkloadRun(optionsModel.(*brsmigrationv1.GetWorkloadRunOptions))
}

// Command Runner for GetWorkloadRun command
func NewGetWorkloadRunCommandRunner(utils Utilities, sender RequestSender) *GetWorkloadRunCommandRunner {
	return &GetWorkloadRunCommandRunner{utils: utils, sender: sender}
}

type GetWorkloadRunCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	RunID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-run get, GetGetWorkloadRunCommand
func GetGetWorkloadRunCommand(r *GetWorkloadRunCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --run-id RUN-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-run-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-run-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-run`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-run get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --run-id run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-run-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-run-get-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-run-get-workload-id-flag-description"))
	cmd.Flags().StringVarP(&r.RunID, "run-id", "", "", translation.T("backup-recovery-migration-workload-run-get-run-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
		"run-id",
	}

	return cmd
}

// Primary logic for running GetWorkloadRun
func (r *GetWorkloadRunCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-run-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetWorkloadRunOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "run-id" {
			OptionsModel.SetRunID(r.RunID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetWorkloadRunCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetWorkloadRunOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetWorkloadRunOptions.BrsInstance": "brs-instance",
			"GetWorkloadRunOptions.MigrationID": "migration-id",
			"GetWorkloadRunOptions.WorkloadID": "workload-id",
			"GetWorkloadRunOptions.RunID": "run-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"workload_id",
		"run_type",
		"backup_type",
		"status",
		"started_at",
		"completed_at",
		"duration_seconds",
		"message",
		"stats",
		"payload_results",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for CancelWorkloadRun command
type CancelWorkloadRunRequestSender struct{}

func (s CancelWorkloadRunRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.CancelWorkloadRun(optionsModel.(*brsmigrationv1.CancelWorkloadRunOptions))
	// CancelWorkloadRun returns an empty response body
	return nil, res, err
}

// Command Runner for CancelWorkloadRun command
func NewCancelWorkloadRunCommandRunner(utils Utilities, sender RequestSender) *CancelWorkloadRunCommandRunner {
	return &CancelWorkloadRunCommandRunner{utils: utils, sender: sender}
}

type CancelWorkloadRunCommandRunner struct {
	BrsInstance string
	MigrationID string
	WorkloadID string
	RunID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: workload-run cancel, GetCancelWorkloadRunCommand
func GetCancelWorkloadRunCommand(r *CancelWorkloadRunCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "cancel --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --run-id RUN-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-workload-run-cancel-command-short-description"),
		Long: translation.T("backup-recovery-migration-workload-run-cancel-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `workload-run`,
			"x-cli-command": `cancel`,
		},
		Example: `  ibmcloud backup-recovery-migration workload-run cancel \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --run-id run-e5f6a7b8-c9d0-1234-ef01-234567890123`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-workload-run-cancel-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-workload-run-cancel-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.WorkloadID, "workload-id", "", "", translation.T("backup-recovery-migration-workload-run-cancel-workload-id-flag-description"))
	cmd.Flags().StringVarP(&r.RunID, "run-id", "", "", translation.T("backup-recovery-migration-workload-run-cancel-run-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"workload-id",
		"run-id",
	}

	return cmd
}

// Primary logic for running CancelWorkloadRun
func (r *CancelWorkloadRunCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-workload-run-cancel-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CancelWorkloadRunOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "workload-id" {
			OptionsModel.SetWorkloadID(r.WorkloadID)
		}
		if flag.Name == "run-id" {
			OptionsModel.SetRunID(r.RunID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CancelWorkloadRunCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CancelWorkloadRunOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CancelWorkloadRunOptions.BrsInstance": "brs-instance",
			"CancelWorkloadRunOptions.MigrationID": "migration-id",
			"CancelWorkloadRunOptions.WorkloadID": "workload-id",
			"CancelWorkloadRunOptions.RunID": "run-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}

func GetDiscoverGroup(utils Utilities) *cobra.Command {
	commands := []*cobra.Command{
		GetCreateDiscoverCommand(NewCreateDiscoverCommandRunner(utils, CreateDiscoverRequestSender{})),
		GetListDiscoverCommand(NewListDiscoverCommandRunner(utils, ListDiscoverRequestSender{}, ListDiscoverAllPagesRequestSender{})),
		GetGetDiscoverCommand(NewGetDiscoverCommandRunner(utils, GetDiscoverRequestSender{})),
		GetCancelDiscoverCommand(NewCancelDiscoverCommandRunner(utils, CancelDiscoverRequestSender{})),
	}

	command := &cobra.Command{
		Use: "discover [action]",
		Short: translation.T("backup-recovery-migration-discover-group-short-description"),
		Long: translation.T("backup-recovery-migration-discover-group-long-description"),
		DisableFlagsInUseLine: true,
	}

	command.AddCommand(commands...)

	return command
}

// RequestSender for CreateDiscover command
type CreateDiscoverRequestSender struct{}

func (s CreateDiscoverRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.CreateDiscover(optionsModel.(*brsmigrationv1.CreateDiscoverOptions))
}

// Command Runner for CreateDiscover command
func NewCreateDiscoverCommandRunner(utils Utilities, sender RequestSender) *CreateDiscoverCommandRunner {
	return &CreateDiscoverCommandRunner{utils: utils, sender: sender}
}

type CreateDiscoverCommandRunner struct {
	BrsInstance string
	MigrationID string
	Env string
	Location string
	VpcID string
	CredentialsCrn string
	Compute string
	Storage string
	ComputeTypes string
	StorageTypes string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: discover create, GetCreateDiscoverCommand
func GetCreateDiscoverCommand(r *CreateDiscoverCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --env (classic | vpc) --location LOCATION [--vpc-id VPC-ID] [--credentials-crn CREDENTIALS-CRN] [--compute (COMPUTE | @COMPUTE-FILE) | --compute-types virtual_server,bare_metal] [--storage (STORAGE | @STORAGE-FILE) | --storage-types block,file,san,local] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-discover-create-command-short-description"),
		Long: translation.T("backup-recovery-migration-discover-create-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `discover`,
			"x-cli-command": `create`,
		},
		Example: `  ibmcloud backup-recovery-migration discover create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --env classic \
    --location us-south-1 \
    --vpc-id r134-abcdef01-2345-6789-abcd-ef0123456789 \
    --credentials-crn crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567 \
    --compute '{"types": ["virtual_server","bare_metal"]}' \
    --storage '{"types": ["block","file","san","local"]}'`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-discover-create-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-discover-create-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.Env, "env", "", "", translation.T("backup-recovery-migration-discover-create-env-flag-description"))
	cmd.Flags().StringVarP(&r.Location, "location", "", "", translation.T("backup-recovery-migration-discover-create-location-flag-description"))
	cmd.Flags().StringVarP(&r.VpcID, "vpc-id", "", "", translation.T("backup-recovery-migration-discover-create-vpc-id-flag-description"))
	cmd.Flags().StringVarP(&r.CredentialsCrn, "credentials-crn", "", "", translation.T("backup-recovery-migration-discover-create-credentials-crn-flag-description"))
	cmd.Flags().StringVarP(&r.Compute, "compute", "", "", translation.T("backup-recovery-migration-discover-create-compute-flag-description"))
	cmd.Flags().StringVarP(&r.Storage, "storage", "", "", translation.T("backup-recovery-migration-discover-create-storage-flag-description"))
	cmd.Flags().StringVarP(&r.ComputeTypes, "compute-types", "", "", translation.T("backup-recovery-migration-discover-create-compute-types-flag-description"))
	cmd.Flags().StringVarP(&r.StorageTypes, "storage-types", "", "", translation.T("backup-recovery-migration-discover-create-storage-types-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"env",
		"location",
	}

	return cmd
}

// Primary logic for running CreateDiscover
func (r *CreateDiscoverCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-discover-create-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CreateDiscoverOptions{}
	ComputeHelper := &brsmigrationv1.DiscoverJobPrototypeCompute{}
	StorageHelper := &brsmigrationv1.DiscoverJobPrototypeStorage{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "env" {
			OptionsModel.SetEnv(r.Env)
		}
		if flag.Name == "location" {
			OptionsModel.SetLocation(r.Location)
		}
		if flag.Name == "vpc-id" {
			OptionsModel.SetVpcID(r.VpcID)
		}
		if flag.Name == "credentials-crn" {
			OptionsModel.SetCredentialsCrn(r.CredentialsCrn)
		}
		if flag.Name == "compute" {
			var Compute *brsmigrationv1.DiscoverJobPrototypeCompute
			msg, err := deserialize.Model(
				r.Compute,
				"compute",
				"DiscoverJobPrototypeCompute",
				brsmigrationv1.UnmarshalDiscoverJobPrototypeCompute,
				&Compute,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetCompute(Compute)
			extraFieldPaths, err := r.utils.ValidateJSON(r.Compute, `{"fields":["types"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "compute",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "compute",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "compute",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "storage" {
			var Storage *brsmigrationv1.DiscoverJobPrototypeStorage
			msg, err := deserialize.Model(
				r.Storage,
				"storage",
				"DiscoverJobPrototypeStorage",
				brsmigrationv1.UnmarshalDiscoverJobPrototypeStorage,
				&Storage,
			)
			r.utils.HandleError(err, msg)
			OptionsModel.SetStorage(Storage)
			extraFieldPaths, err := r.utils.ValidateJSON(r.Storage, `{"fields":["types"]}`)
			if err != nil {
				r.utils.HandleError(err, translation.T("json-parsing-error", map[string]interface{}{
					"FLAG_NAME": "storage",
				}))
			} else if len(extraFieldPaths) == 1 {
				r.utils.Warn(translation.T("extraneous-json-field", map[string]interface{}{
					"FLAG_NAME":  "storage",
					"FIELD_PATH": extraFieldPaths[0],
				}))
			} else if len(extraFieldPaths) > 1 {
				r.utils.Warn(translation.T("extraneous-json-fields", map[string]interface{}{
					"FLAG_NAME":  "storage",
					"FIELD_PATH": strings.Join(extraFieldPaths, ", "),
				}))
			}
		}
		if flag.Name == "compute-types" {
			var ComputeTypes []string
			msg, err := deserialize.List(r.ComputeTypes, "compute-types", "JSON", &ComputeTypes)
			r.utils.HandleError(err, msg)
			ComputeHelper.Types = ComputeTypes
		}
		if flag.Name == "storage-types" {
			var StorageTypes []string
			msg, err := deserialize.List(r.StorageTypes, "storage-types", "JSON", &StorageTypes)
			r.utils.HandleError(err, msg)
			StorageHelper.Types = StorageTypes
		}
	})

	// Since helper structures may change later, we need to save the
	// current state to properly validate mutually exclusive fields.
	computeEmpty := core.IsNil(OptionsModel.Compute)
	storageEmpty := core.IsNil(OptionsModel.Storage)

	if !reflect.ValueOf(*ComputeHelper).IsZero() {
		if computeEmpty {
			OptionsModel.SetCompute(ComputeHelper)
		} else {
			flagErr := errors.New(translation.T("mutually-exclusive-fields", map[string]interface{}{
				"FLAG_NAME": "compute",
			}))
			r.utils.HandleError(flagErr, "")
		}
	}
	if !reflect.ValueOf(*StorageHelper).IsZero() {
		if storageEmpty {
			OptionsModel.SetStorage(StorageHelper)
		} else {
			flagErr := errors.New(translation.T("mutually-exclusive-fields", map[string]interface{}{
				"FLAG_NAME": "storage",
			}))
			r.utils.HandleError(flagErr, "")
		}
	}

	r.MakeRequest(OptionsModel)
}

func (r *CreateDiscoverCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CreateDiscoverOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CreateDiscoverOptions.BrsInstance": "brs-instance",
			"CreateDiscoverOptions.MigrationID": "migration-id",
			"CreateDiscoverOptions.Env": "env",
			"CreateDiscoverOptions.Location": "location",
			"CreateDiscoverOptions.VpcID": "vpc-id",
			"CreateDiscoverOptions.CredentialsCrn": "credentials-crn",
			"CreateDiscoverOptions.Compute": "compute",
			"CreateDiscoverOptions.Storage": "storage",
			"CreateDiscoverOptions.Compute.Types": "compute-types",
			"CreateDiscoverOptions.Storage.Types": "storage-types",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"env",
		"state",
		"location",
		"vpc_id",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for ListDiscover command
type ListDiscoverRequestSender struct{}

func (s ListDiscoverRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.ListDiscover(optionsModel.(*brsmigrationv1.ListDiscoverOptions))
}

type ListDiscoverAllPagesRequestSender struct{}

func (s ListDiscoverAllPagesRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	options := optionsModel.(*brsmigrationv1.ListDiscoverOptions)

	pager, err := ServiceInstance.NewDiscoverPager(options)
	if err != nil {
		return nil, nil, err
	}

	allResults, err := pager.GetAll()
	if err != nil {
		return nil, nil, err
	}

	finalResponse := &core.DetailedResponse{}
	finalResponse.Result = map[string]interface{}{ // simulate structure of full response
		"discover": allResults,
	}

	return nil, finalResponse, nil
}

// Command Runner for ListDiscover command
func NewListDiscoverCommandRunner(utils Utilities, sender RequestSender, allPagesSender RequestSender) *ListDiscoverCommandRunner {
	return &ListDiscoverCommandRunner{utils: utils, sender: sender, allPagesSender: allPagesSender}
}

type ListDiscoverCommandRunner struct {
	BrsInstance string
	MigrationID string
	Limit int64
	Start string
	Env string
	State string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
	GetAllPages bool
	allPagesSender RequestSender
}

// Command mapping: discover list, GetListDiscoverCommand
func GetListDiscoverCommand(r *ListDiscoverCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [--env (classic | vpc)] [--state (pending | running | completed | failed | canceled)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-discover-list-command-short-description"),
		Long: translation.T("backup-recovery-migration-discover-list-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `discover`,
			"x-cli-command": `list`,
		},
		Example: `  ibmcloud backup-recovery-migration discover list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString \
    --env classic \
    --state pending`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-discover-list-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-discover-list-migration-id-flag-description"))
	cmd.Flags().Int64VarP(&r.Limit, "limit", "", 0, translation.T("backup-recovery-migration-discover-list-limit-flag-description"))
	cmd.Flags().StringVarP(&r.Start, "start", "", "", translation.T("backup-recovery-migration-discover-list-start-flag-description"))
	cmd.Flags().StringVarP(&r.Env, "env", "", "", translation.T("backup-recovery-migration-discover-list-env-flag-description"))
	cmd.Flags().StringVarP(&r.State, "state", "", "", translation.T("backup-recovery-migration-discover-list-state-flag-description"))
	cmd.Flags().Bool("all-pages", false, translation.T("backup-recovery-migration-discover-list-all-pages-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
	}

	return cmd
}

// Primary logic for running ListDiscover
func (r *ListDiscoverCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-discover-list-command-in-progress-message"))
	OptionsModel := brsmigrationv1.ListDiscoverOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "limit" {
			OptionsModel.SetLimit(r.Limit)
		}
		if flag.Name == "start" {
			OptionsModel.SetStart(r.Start)
		}
		if flag.Name == "env" {
			OptionsModel.SetEnv(r.Env)
		}
		if flag.Name == "state" {
			OptionsModel.SetState(r.State)
		}
		if flag.Name == "all-pages" {
			r.GetAllPages = true
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *ListDiscoverCommandRunner) MakeRequest(OptionsModel brsmigrationv1.ListDiscoverOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPList,
		ListPropertyName: "discover",
		NextPageProp: "next",
		QueryParam: "start",
		UseHref: true,
		InResponseBody: false,
		SDKStructFieldToCLIFlag: map[string]string{
			"ListDiscoverOptions.BrsInstance": "brs-instance",
			"ListDiscoverOptions.MigrationID": "migration-id",
			"ListDiscoverOptions.Limit": "limit",
			"ListDiscoverOptions.Start": "start",
			"ListDiscoverOptions.Env": "env",
			"ListDiscoverOptions.State": "state",
		},
	})
	r.utils.HandleError(err, "")

	var sender RequestSender

	if r.GetAllPages {
		sender = r.allPagesSender
	} else {
		sender = r.sender
	}

	_, DetailedResponse, ResponseErr := sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"discover",
		"limit",
		"first",
		"next",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for GetDiscover command
type GetDiscoverRequestSender struct{}

func (s GetDiscoverRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return ServiceInstance.GetDiscover(optionsModel.(*brsmigrationv1.GetDiscoverOptions))
}

// Command Runner for GetDiscover command
func NewGetDiscoverCommandRunner(utils Utilities, sender RequestSender) *GetDiscoverCommandRunner {
	return &GetDiscoverCommandRunner{utils: utils, sender: sender}
}

type GetDiscoverCommandRunner struct {
	BrsInstance string
	MigrationID string
	JobID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: discover get, GetGetDiscoverCommand
func GetGetDiscoverCommand(r *GetDiscoverCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --job-id JOB-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-discover-get-command-short-description"),
		Long: translation.T("backup-recovery-migration-discover-get-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `discover`,
			"x-cli-command": `get`,
		},
		Example: `  ibmcloud backup-recovery-migration discover get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --job-id job-12345678-abcd-ef01-2345-678901234567`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-discover-get-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-discover-get-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.JobID, "job-id", "", "", translation.T("backup-recovery-migration-discover-get-job-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"job-id",
	}

	return cmd
}

// Primary logic for running GetDiscover
func (r *GetDiscoverCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-discover-get-command-in-progress-message"))
	OptionsModel := brsmigrationv1.GetDiscoverOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "job-id" {
			OptionsModel.SetJobID(r.JobID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *GetDiscoverCommandRunner) MakeRequest(OptionsModel brsmigrationv1.GetDiscoverOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPRead,
		SDKStructFieldToCLIFlag: map[string]string{
			"GetDiscoverOptions.BrsInstance": "brs-instance",
			"GetDiscoverOptions.MigrationID": "migration-id",
			"GetDiscoverOptions.JobID": "job-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)

	r.utils.SetTableHeaderOrder([]string{
		"id",
		"env",
		"state",
		"location",
		"vpc_id",
		"start_time",
		"end_time",
		"message",
		"summary",
	})

	r.utils.ProcessResponse(DetailedResponse, ResponseErr)
}

// RequestSender for CancelDiscover command
type CancelDiscoverRequestSender struct{}

func (s CancelDiscoverRequestSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	res, err := ServiceInstance.CancelDiscover(optionsModel.(*brsmigrationv1.CancelDiscoverOptions))
	// CancelDiscover returns an empty response body
	return nil, res, err
}

// Command Runner for CancelDiscover command
func NewCancelDiscoverCommandRunner(utils Utilities, sender RequestSender) *CancelDiscoverCommandRunner {
	return &CancelDiscoverCommandRunner{utils: utils, sender: sender}
}

type CancelDiscoverCommandRunner struct {
	BrsInstance string
	MigrationID string
	JobID string
	RequiredFlags []string
	sender RequestSender
	utils Utilities
}

// Command mapping: discover cancel, GetCancelDiscoverCommand
func GetCancelDiscoverCommand(r *CancelDiscoverCommandRunner) *cobra.Command {
	cmd := &cobra.Command{
		Use: "cancel --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --job-id JOB-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]",
		Short: translation.T("backup-recovery-migration-discover-cancel-command-short-description"),
		Long: translation.T("backup-recovery-migration-discover-cancel-command-long-description"),
		Run: r.Run,
		DisableFlagsInUseLine: true,
		Annotations: map[string]string{
			"x-cli-command-group": `discover`,
			"x-cli-command": `cancel`,
		},
		Example: `  ibmcloud backup-recovery-migration discover cancel \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --job-id job-12345678-abcd-ef01-2345-678901234567`,
	}

	cmd.Flags().StringVarP(&r.BrsInstance, "brs-instance", "", "", translation.T("backup-recovery-migration-discover-cancel-brs-instance-flag-description"))
	cmd.Flags().StringVarP(&r.MigrationID, "migration-id", "", "", translation.T("backup-recovery-migration-discover-cancel-migration-id-flag-description"))
	cmd.Flags().StringVarP(&r.JobID, "job-id", "", "", translation.T("backup-recovery-migration-discover-cancel-job-id-flag-description"))
	r.RequiredFlags = []string{
		"brs-instance",
		"migration-id",
		"job-id",
	}

	return cmd
}

// Primary logic for running CancelDiscover
func (r *CancelDiscoverCommandRunner) Run(cmd *cobra.Command, args []string) {
	Service.InitializeServiceInstance(cmd.Flags())

	if err := r.utils.ValidateRequiredFlags(r.RequiredFlags, cmd.Flags(), serviceName); err != nil {
		r.utils.PrintError(err, translation.T("root-command-error"))
		_ = cmd.Help()
		r.utils.NonZeroExit()
	}

	r.utils.ConfirmRunningCommand(translation.T("backup-recovery-migration-discover-cancel-command-in-progress-message"))
	OptionsModel := brsmigrationv1.CancelDiscoverOptions{}

	// optional params should only be set when they are explicitly passed by the user
	// otherwise, the default type values will be sent to the service
	flagSet := cmd.Flags()
	flagSet.Visit(func(flag *pflag.Flag) {
		if flag.Name == "brs-instance" {
			OptionsModel.SetBrsInstance(r.BrsInstance)
		}
		if flag.Name == "migration-id" {
			OptionsModel.SetMigrationID(r.MigrationID)
		}
		if flag.Name == "job-id" {
			OptionsModel.SetJobID(r.JobID)
		}
	})

	r.MakeRequest(OptionsModel)
}

func (r *CancelDiscoverCommandRunner) MakeRequest(OptionsModel brsmigrationv1.CancelDiscoverOptions) {

	// Set the operation metadata that will be passed to the utils package to help handling the response more correctly.
	err := r.utils.SetOperationMetadata(utils.OperationMetadata{
		OperationType: utils.OPCreate,
		SDKStructFieldToCLIFlag: map[string]string{
			"CancelDiscoverOptions.BrsInstance": "brs-instance",
			"CancelDiscoverOptions.MigrationID": "migration-id",
			"CancelDiscoverOptions.JobID": "job-id",
		},
	})
	r.utils.HandleError(err, "")

	_, DetailedResponse, ResponseErr := r.sender.Send(&OptionsModel)
	r.utils.ProcessEmptyResponse(DetailedResponse, ResponseErr)
}
