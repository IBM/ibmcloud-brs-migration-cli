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

package brsmigrationv1_test

import (
	"encoding/base64"
	"encoding/json"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/go-openapi/strfmt"
	. "github.com/onsi/gomega"
	"ibmcloud-brs-migration-cli/plugin/version"
	"ibmcloud-brs-migration-cli/testing_utilities"
)

// Fake senders for CreateMigration
type CreateMigrationMockSender struct{}

func (f CreateMigrationMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.CreateMigrationOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.Name).To(Equal(core.StringPtr("prod-classic-to-vpc")))
	Expect(createdOptions.BrsCrn).To(Equal(core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")))
	Expect(createdOptions.Description).To(Equal(core.StringPtr("Migrate production Classic workloads to VPC")))
	return testing_utilities.GetMockSuccessResponse()
}

type CreateMigrationErrorSender struct{}

func (f CreateMigrationErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListMigrations
type ListMigrationsMockSender struct{}

func (f ListMigrationsMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListMigrationsOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	Expect(createdOptions.State).To(Equal(core.StringPtr("active")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListMigrationsErrorSender struct{}

func (f ListMigrationsErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListInstanceMigrations
type ListInstanceMigrationsMockSender struct{}

func (f ListInstanceMigrationsMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListInstanceMigrationsOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	Expect(createdOptions.State).To(Equal(core.StringPtr("active")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListInstanceMigrationsErrorSender struct{}

func (f ListInstanceMigrationsErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetMigration
type GetMigrationMockSender struct{}

func (f GetMigrationMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetMigrationOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetMigrationErrorSender struct{}

func (f GetMigrationErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for UpdateMigration
type UpdateMigrationMockSender struct{}

func (f UpdateMigrationMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.UpdateMigrationOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.Name).To(Equal(core.StringPtr("prod-classic-to-vpc-v2")))
	Expect(createdOptions.Description).To(Equal(core.StringPtr("Updated migration description")))
	return testing_utilities.GetMockSuccessResponse()
}

type UpdateMigrationErrorSender struct{}

func (f UpdateMigrationErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for DeleteMigration
type DeleteMigrationMockSender struct{}

func (f DeleteMigrationMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.DeleteMigrationOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	return testing_utilities.GetMockSuccessResponse()
}

type DeleteMigrationErrorSender struct{}

func (f DeleteMigrationErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListHosts
type ListHostsMockSender struct{}

func (f ListHostsMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListHostsOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	Expect(createdOptions.Env).To(Equal(core.StringPtr("classic")))
	Expect(createdOptions.Type).To(Equal(core.StringPtr("virtual_server")))
	Expect(createdOptions.Migrated).To(Equal(core.BoolPtr(true)))
	return testing_utilities.GetMockSuccessResponse()
}

type ListHostsErrorSender struct{}

func (f ListHostsErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetHost
type GetHostMockSender struct{}

func (f GetHostMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetHostOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.HostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetHostErrorSender struct{}

func (f GetHostErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetHostStatus
type GetHostStatusMockSender struct{}

func (f GetHostStatusMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetHostStatusOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.HostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetHostStatusErrorSender struct{}

func (f GetHostStatusErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListVolumes
type ListVolumesMockSender struct{}

func (f ListVolumesMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListVolumesOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	Expect(createdOptions.Env).To(Equal(core.StringPtr("classic")))
	Expect(createdOptions.StorageType).To(Equal(core.StringPtr("block")))
	Expect(createdOptions.Migrated).To(Equal(core.BoolPtr(true)))
	return testing_utilities.GetMockSuccessResponse()
}

type ListVolumesErrorSender struct{}

func (f ListVolumesErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetVolume
type GetVolumeMockSender struct{}

func (f GetVolumeMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetVolumeOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.VolumeID).To(Equal(core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetVolumeErrorSender struct{}

func (f GetVolumeErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for UpdateVolume
type UpdateVolumeMockSender struct{}

func (f UpdateVolumeMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	// Construct an instance of the HostAttachment model
	hostAttachmentModel := new(brsmigrationv1.HostAttachment)
	hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
	hostAttachmentModel.Type = core.StringPtr("ext4")
	hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")

	createdOptions, ok := optionsModel.(*brsmigrationv1.UpdateVolumeOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.VolumeID).To(Equal(core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")))
	Expect(ResolveModel(createdOptions.HostAttachments)).To(Equal(ResolveModel([]brsmigrationv1.HostAttachment{*hostAttachmentModel})))
	return testing_utilities.GetMockSuccessResponse()
}

type UpdateVolumeErrorSender struct{}

func (f UpdateVolumeErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CreateWorkload
type CreateWorkloadMockSender struct{}

func (f CreateWorkloadMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	// Construct an instance of the DataPayload model
	dataPayloadModel := new(brsmigrationv1.DataPayload)
	dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
	dataPayloadModel.Type = core.StringPtr("ext4")
	dataPayloadModel.Path = core.StringPtr("/mnt/data")

	// Construct an instance of the DataSpec model
	dataSpecModel := new(brsmigrationv1.DataSpec)
	dataSpecModel.DataFormat = core.StringPtr("file_system")
	dataSpecModel.Source = dataPayloadModel
	dataSpecModel.Destination = dataPayloadModel

	// Construct an instance of the WorkloadPayloadMappingInput model
	workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
	workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
	workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

	createdOptions, ok := optionsModel.(*brsmigrationv1.CreateWorkloadOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(ResolveModel(createdOptions.Payloads)).To(Equal(ResolveModel([]brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel})))
	Expect(createdOptions.Name).To(Equal(core.StringPtr("prod-to-vpc-migration")))
	Expect(createdOptions.WorkloadType).To(Equal(core.StringPtr("classic_to_vpc")))
	return testing_utilities.GetMockSuccessResponse()
}

type CreateWorkloadErrorSender struct{}

func (f CreateWorkloadErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListWorkloads
type ListWorkloadsMockSender struct{}

func (f ListWorkloadsMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListWorkloadsOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListWorkloadsErrorSender struct{}

func (f ListWorkloadsErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetWorkload
type GetWorkloadMockSender struct{}

func (f GetWorkloadMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetWorkloadOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetWorkloadErrorSender struct{}

func (f GetWorkloadErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for DeleteWorkload
type DeleteWorkloadMockSender struct{}

func (f DeleteWorkloadMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.DeleteWorkloadOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type DeleteWorkloadErrorSender struct{}

func (f DeleteWorkloadErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CompleteWorkload
type CompleteWorkloadMockSender struct{}

func (f CompleteWorkloadMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.CompleteWorkloadOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.DeleteSourceResources).To(Equal(core.BoolPtr(false)))
	return testing_utilities.GetMockSuccessResponse()
}

type CompleteWorkloadErrorSender struct{}

func (f CompleteWorkloadErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListWorkloadHistory
type ListWorkloadHistoryMockSender struct{}

func (f ListWorkloadHistoryMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListWorkloadHistoryOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListWorkloadHistoryErrorSender struct{}

func (f ListWorkloadHistoryErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetWorkloadSchedule
type GetWorkloadScheduleMockSender struct{}

func (f GetWorkloadScheduleMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetWorkloadScheduleOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetWorkloadScheduleErrorSender struct{}

func (f GetWorkloadScheduleErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for SetWorkloadSchedule
type SetWorkloadScheduleMockSender struct{}

func (f SetWorkloadScheduleMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	// Construct an instance of the FrequencySchedule model
	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	// Construct an instance of the WeekSchedule model
	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday","monday","tuesday","wednesday","thursday","friday","saturday"}

	// Construct an instance of the MonthSchedule model
	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday","monday","tuesday","wednesday","thursday","friday","saturday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	// Construct an instance of the YearSchedule model
	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	// Construct an instance of the IncrementalSchedule model
	incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
	incrementalScheduleModel.Unit = core.StringPtr("days")
	incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
	incrementalScheduleModel.HourSchedule = frequencyScheduleModel
	incrementalScheduleModel.DaySchedule = frequencyScheduleModel
	incrementalScheduleModel.WeekSchedule = weekScheduleModel
	incrementalScheduleModel.MonthSchedule = monthScheduleModel
	incrementalScheduleModel.YearSchedule = yearScheduleModel

	// Construct an instance of the IncrementalBackupPolicy model
	incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
	incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

	// Construct an instance of the FullSchedule model
	fullScheduleModel := new(brsmigrationv1.FullSchedule)
	fullScheduleModel.Unit = core.StringPtr("weeks")
	fullScheduleModel.DaySchedule = frequencyScheduleModel
	fullScheduleModel.WeekSchedule = weekScheduleModel
	fullScheduleModel.MonthSchedule = monthScheduleModel
	fullScheduleModel.YearSchedule = yearScheduleModel

	// Construct an instance of the FullBackupPolicy model
	fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
	fullBackupPolicyModel.Schedule = fullScheduleModel

	// Construct an instance of the Retention model
	retentionModel := new(brsmigrationv1.Retention)
	retentionModel.Unit = core.StringPtr("days")
	retentionModel.Duration = core.Int64Ptr(int64(30))

	// Construct an instance of the RegularBackupPolicy model
	regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
	regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
	regularBackupPolicyModel.Full = fullBackupPolicyModel
	regularBackupPolicyModel.Retention = retentionModel

	// Construct an instance of the LogSchedule model
	logScheduleModel := new(brsmigrationv1.LogSchedule)
	logScheduleModel.Unit = core.StringPtr("minutes")
	logScheduleModel.MinuteSchedule = frequencyScheduleModel
	logScheduleModel.HourSchedule = frequencyScheduleModel

	// Construct an instance of the LogBackupPolicy model
	logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
	logBackupPolicyModel.Schedule = logScheduleModel

	// Construct an instance of the BackupPolicy model
	backupPolicyModel := new(brsmigrationv1.BackupPolicy)
	backupPolicyModel.Regular = regularBackupPolicyModel
	backupPolicyModel.Log = logBackupPolicyModel

	// Construct an instance of the TimeOfDay model
	timeOfDayModel := new(brsmigrationv1.TimeOfDay)
	timeOfDayModel.Hour = core.Int64Ptr(int64(0))
	timeOfDayModel.Minute = core.Int64Ptr(int64(0))
	timeOfDayModel.Timezone = core.StringPtr("America/New_York")

	// Construct an instance of the BlackoutWindow model
	blackoutWindowModel := new(brsmigrationv1.BlackoutWindow)
	blackoutWindowModel.Day = core.StringPtr("sunday")
	blackoutWindowModel.StartTime = timeOfDayModel
	blackoutWindowModel.EndTime = timeOfDayModel

	// Construct an instance of the ExtendedRetentionSchedule model
	extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
	extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
	extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))

	// Construct an instance of the ExtendedRetentionPolicy model
	extendedRetentionPolicyModel := new(brsmigrationv1.ExtendedRetentionPolicy)
	extendedRetentionPolicyModel.Schedule = extendedRetentionScheduleModel
	extendedRetentionPolicyModel.Retention = retentionModel
	extendedRetentionPolicyModel.RunType = core.StringPtr("regular")

	// Construct an instance of the RetryOptions model
	retryOptionsModel := new(brsmigrationv1.RetryOptions)
	retryOptionsModel.Retries = core.Int64Ptr(int64(0))
	retryOptionsModel.RetryIntervalMins = core.Int64Ptr(int64(1))

	createdOptions, ok := optionsModel.(*brsmigrationv1.SetWorkloadScheduleOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(ResolveModel(createdOptions.BackupPolicy)).To(Equal(ResolveModel(backupPolicyModel)))
	Expect(ResolveModel(createdOptions.BlackoutWindow)).To(Equal(ResolveModel([]brsmigrationv1.BlackoutWindow{*blackoutWindowModel})))
	Expect(ResolveModel(createdOptions.ExtendedRetention)).To(Equal(ResolveModel([]brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel})))
	Expect(createdOptions.Name).To(Equal(core.StringPtr("daily-incremental-weekly-full")))
	Expect(createdOptions.Description).To(Equal(core.StringPtr("Daily incremental with weekly full backup and 30-day retention")))
	Expect(ResolveModel(createdOptions.RetryOptions)).To(Equal(ResolveModel(retryOptionsModel)))
	return testing_utilities.GetMockSuccessResponse()
}

type SetWorkloadScheduleErrorSender struct{}

func (f SetWorkloadScheduleErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for DeleteWorkloadSchedule
type DeleteWorkloadScheduleMockSender struct{}

func (f DeleteWorkloadScheduleMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.DeleteWorkloadScheduleOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	return testing_utilities.GetMockSuccessResponse()
}

type DeleteWorkloadScheduleErrorSender struct{}

func (f DeleteWorkloadScheduleErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CreateWorkloadPayload
type CreateWorkloadPayloadMockSender struct{}

func (f CreateWorkloadPayloadMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	// Construct an instance of the DataPayload model
	dataPayloadModel := new(brsmigrationv1.DataPayload)
	dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
	dataPayloadModel.Type = core.StringPtr("ext4")
	dataPayloadModel.Path = core.StringPtr("/mnt/data")

	// Construct an instance of the DataSpec model
	dataSpecModel := new(brsmigrationv1.DataSpec)
	dataSpecModel.DataFormat = core.StringPtr("file_system")
	dataSpecModel.Source = dataPayloadModel
	dataSpecModel.Destination = dataPayloadModel

	createdOptions, ok := optionsModel.(*brsmigrationv1.CreateWorkloadPayloadOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.SourceHostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.DestinationHostID).To(Equal(core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")))
	Expect(ResolveModel(createdOptions.DataSpecs)).To(Equal(ResolveModel([]brsmigrationv1.DataSpec{*dataSpecModel})))
	return testing_utilities.GetMockSuccessResponse()
}

type CreateWorkloadPayloadErrorSender struct{}

func (f CreateWorkloadPayloadErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListWorkloadPayloads
type ListWorkloadPayloadsMockSender struct{}

func (f ListWorkloadPayloadsMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListWorkloadPayloadsOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListWorkloadPayloadsErrorSender struct{}

func (f ListWorkloadPayloadsErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for DeleteWorkloadPayload
type DeleteWorkloadPayloadMockSender struct{}

func (f DeleteWorkloadPayloadMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.DeleteWorkloadPayloadOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.PayloadID).To(Equal(core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")))
	return testing_utilities.GetMockSuccessResponse()
}

type DeleteWorkloadPayloadErrorSender struct{}

func (f DeleteWorkloadPayloadErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CreateWorkloadRun
type CreateWorkloadRunMockSender struct{}

func (f CreateWorkloadRunMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.CreateWorkloadRunOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.BackupType).To(Equal(core.StringPtr("full")))
	return testing_utilities.GetMockSuccessResponse()
}

type CreateWorkloadRunErrorSender struct{}

func (f CreateWorkloadRunErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListWorkloadRuns
type ListWorkloadRunsMockSender struct{}

func (f ListWorkloadRunsMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListWorkloadRunsOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	Expect(createdOptions.Status).To(Equal([]string{"accepted","running","canceling","canceled","succeeded","failed"}))
	Expect(createdOptions.RunType).To(Equal(core.StringPtr("scheduled")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListWorkloadRunsErrorSender struct{}

func (f ListWorkloadRunsErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetWorkloadRun
type GetWorkloadRunMockSender struct{}

func (f GetWorkloadRunMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetWorkloadRunOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.RunID).To(Equal(core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetWorkloadRunErrorSender struct{}

func (f GetWorkloadRunErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CancelWorkloadRun
type CancelWorkloadRunMockSender struct{}

func (f CancelWorkloadRunMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.CancelWorkloadRunOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
	Expect(createdOptions.RunID).To(Equal(core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")))
	return testing_utilities.GetMockSuccessResponse()
}

type CancelWorkloadRunErrorSender struct{}

func (f CancelWorkloadRunErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CreateDiscover
type CreateDiscoverMockSender struct{}

func (f CreateDiscoverMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	// Construct an instance of the DiscoverJobPrototypeCompute model
	discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
	discoverJobPrototypeComputeModel.Types = []string{"virtual_server","bare_metal"}

	// Construct an instance of the DiscoverJobPrototypeStorage model
	discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
	discoverJobPrototypeStorageModel.Types = []string{"block","file","san","local"}

	createdOptions, ok := optionsModel.(*brsmigrationv1.CreateDiscoverOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.Env).To(Equal(core.StringPtr("classic")))
	Expect(createdOptions.Location).To(Equal(core.StringPtr("us-south-1")))
	Expect(createdOptions.VpcID).To(Equal(core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")))
	Expect(createdOptions.CredentialsCrn).To(Equal(core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")))
	Expect(ResolveModel(createdOptions.Compute)).To(Equal(ResolveModel(discoverJobPrototypeComputeModel)))
	Expect(ResolveModel(createdOptions.Storage)).To(Equal(ResolveModel(discoverJobPrototypeStorageModel)))
	return testing_utilities.GetMockSuccessResponse()
}

type CreateDiscoverErrorSender struct{}

func (f CreateDiscoverErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for ListDiscover
type ListDiscoverMockSender struct{}

func (f ListDiscoverMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.ListDiscoverOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.Limit).To(Equal(core.Int64Ptr(int64(10))))
	Expect(createdOptions.Start).To(Equal(core.StringPtr("testString")))
	Expect(createdOptions.Env).To(Equal(core.StringPtr("classic")))
	Expect(createdOptions.State).To(Equal(core.StringPtr("pending")))
	return testing_utilities.GetMockSuccessResponse()
}

type ListDiscoverErrorSender struct{}

func (f ListDiscoverErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for GetDiscover
type GetDiscoverMockSender struct{}

func (f GetDiscoverMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.GetDiscoverOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.JobID).To(Equal(core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")))
	return testing_utilities.GetMockSuccessResponse()
}

type GetDiscoverErrorSender struct{}

func (f GetDiscoverErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}
// Fake senders for CancelDiscover
type CancelDiscoverMockSender struct{}

func (f CancelDiscoverMockSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	createdOptions, ok := optionsModel.(*brsmigrationv1.CancelDiscoverOptions)
	Expect(ok).To(Equal(true))
	Expect(createdOptions.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
	Expect(createdOptions.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
	Expect(createdOptions.JobID).To(Equal(core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")))
	return testing_utilities.GetMockSuccessResponse()
}

type CancelDiscoverErrorSender struct{}

func (f CancelDiscoverErrorSender) Send(optionsModel interface{}) (interface{}, *core.DetailedResponse, error) {
	return testing_utilities.GetMockErrorResponse()
}

//
// Utility functions used by the generated test code
//

func CheckServiceURL(serviceInstance *brsmigrationv1.BrsMigrationV1) {
	Expect(serviceInstance.GetServiceURL()).To(Equal("https://ibm.cloud.com/my-api"))
}

func CreateMockMap() map[string]interface{} {
	m := make(map[string]interface{})
	return m
}

func CreateMockByteArray(encodedString string) *[]byte {
	ba, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		panic(err)
	}
	return &ba
}

func CreateMockUUID(mockData string) *strfmt.UUID {
	uuid := strfmt.UUID(mockData)
	return &uuid
}

func CreateMockDate(mockData string) *strfmt.Date {
	d, err := core.ParseDate(mockData)
	if err != nil {
		return nil
	}
	return &d
}

func CreateMockDateTime(mockData string) *strfmt.DateTime {
	d, err := core.ParseDateTime(mockData)
	if err != nil {
		return nil
	}
	return &d
}

// convert struct instance to a generic map with resolved pointers, etc. for comparison
func ResolveModel(model interface{}) interface{} {
	buf, e := json.Marshal(model)
	if e != nil {
		panic(e)
	}

	var data interface{}

	e = json.Unmarshal(buf, &data)
	if e != nil {
		panic(e)
	}

	return data
}

func CheckAnalyticsHeader(serviceInstance *brsmigrationv1.BrsMigrationV1) {
	header := serviceInstance.Service.DefaultHeaders.Get("X-Original-User-Agent")
	Expect(header).To(Equal("ibmcloud-brs-migration-cli/"+version.GetPluginVersion().String()))
}
