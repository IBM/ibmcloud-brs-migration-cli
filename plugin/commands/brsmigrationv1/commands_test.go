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
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
	"ibmcloud-brs-migration-cli/plugin/commands/brsmigrationv1"
	"ibmcloud-brs-migration-cli/testing_utilities"
	"os"
)

var positiveFakeUtils = testing_utilities.NewPositiveTestUtilities()
var negativeFakeUtils = testing_utilities.NewNegativeTestUtilities()

var _ = BeforeSuite(func() {
	// create a temp mock directory
	defer GinkgoRecover()
	dirErr := os.Mkdir("tempdir", 0755)
	if dirErr != nil {
		Fail(dirErr.Error())
	}
})

// cleanup mock files
var _ = AfterSuite(func() {
	defer GinkgoRecover()
	err := os.RemoveAll("tempdir")
	if err != nil {
		Fail(err.Error())
	}
})

// Test suite
var _ = Describe("BrsMigrationV1", func() {
	// Ensure the service instance is newly created during each test
	// and the environment is free from previously set variables.
	BeforeEach(func() {
		os.Clearenv()
		brsmigrationv1.ServiceInstance = nil
	})

	Describe("CreateMigration", func() {
		// put together mock arguments
		Name := `--name=prod-classic-to-vpc`
		BrsCrn := `--brs-crn=crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::`
		Description := `--description=Migrate production Classic workloads to VPC`

		args := []string{
			Name,
			BrsCrn,
			Description,
		}

		It("Puts together CreateMigration options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateMigrationCommandRunner(positiveFakeUtils, CreateMigrationMockSender{})
			command := brsmigrationv1.GetCreateMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CreateMigration", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateMigrationCommandRunner(negativeFakeUtils, CreateMigrationErrorSender{})
			command := brsmigrationv1.GetCreateMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListMigrations", func() {
		// put together mock arguments
		Limit := `--limit=10`
		Start := `--start=testString`
		State := `--state=active`

		args := []string{
			Limit,
			Start,
			State,
		}

		It("Puts together ListMigrations options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListMigrationsCommandRunner(positiveFakeUtils, ListMigrationsMockSender{}, nil)
			command := brsmigrationv1.GetListMigrationsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListMigrations when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListMigrationsCommandRunner(positiveFakeUtils, nil, ListMigrationsMockSender{})
			command := brsmigrationv1.GetListMigrationsCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListMigrations", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListMigrationsCommandRunner(negativeFakeUtils, ListMigrationsErrorSender{}, nil)
			command := brsmigrationv1.GetListMigrationsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListInstanceMigrations", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		Limit := `--limit=10`
		Start := `--start=testString`
		State := `--state=active`

		args := []string{
			BrsInstance,
			Limit,
			Start,
			State,
		}

		It("Puts together ListInstanceMigrations options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListInstanceMigrationsCommandRunner(positiveFakeUtils, ListInstanceMigrationsMockSender{}, nil)
			command := brsmigrationv1.GetListInstanceMigrationsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListInstanceMigrations when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListInstanceMigrationsCommandRunner(positiveFakeUtils, nil, ListInstanceMigrationsMockSender{})
			command := brsmigrationv1.GetListInstanceMigrationsCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListInstanceMigrations", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListInstanceMigrationsCommandRunner(negativeFakeUtils, ListInstanceMigrationsErrorSender{}, nil)
			command := brsmigrationv1.GetListInstanceMigrationsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetMigration", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`

		args := []string{
			BrsInstance,
			MigrationID,
		}

		It("Puts together GetMigration options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetMigrationCommandRunner(positiveFakeUtils, GetMigrationMockSender{})
			command := brsmigrationv1.GetGetMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetMigration", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetMigrationCommandRunner(negativeFakeUtils, GetMigrationErrorSender{})
			command := brsmigrationv1.GetGetMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("UpdateMigration", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Name := `--name=prod-classic-to-vpc-v2`
		Description := `--description=Updated migration description`

		args := []string{
			BrsInstance,
			MigrationID,
			Name,
			Description,
		}

		It("Puts together UpdateMigration options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewUpdateMigrationCommandRunner(positiveFakeUtils, UpdateMigrationMockSender{})
			command := brsmigrationv1.GetUpdateMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for UpdateMigration", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewUpdateMigrationCommandRunner(negativeFakeUtils, UpdateMigrationErrorSender{})
			command := brsmigrationv1.GetUpdateMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("DeleteMigration", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`

		args := []string{
			BrsInstance,
			MigrationID,
		}

		It("Puts together DeleteMigration options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteMigrationCommandRunner(positiveFakeUtils, DeleteMigrationMockSender{})
			command := brsmigrationv1.GetDeleteMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for DeleteMigration", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteMigrationCommandRunner(negativeFakeUtils, DeleteMigrationErrorSender{})
			command := brsmigrationv1.GetDeleteMigrationCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListHosts", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Limit := `--limit=10`
		Start := `--start=testString`
		Env := `--env=classic`
		Type := `--type=virtual_server`
		Migrated := `--migrated=true`

		args := []string{
			BrsInstance,
			MigrationID,
			Limit,
			Start,
			Env,
			Type,
			Migrated,
		}

		It("Puts together ListHosts options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListHostsCommandRunner(positiveFakeUtils, ListHostsMockSender{}, nil)
			command := brsmigrationv1.GetListHostsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListHosts when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListHostsCommandRunner(positiveFakeUtils, nil, ListHostsMockSender{})
			command := brsmigrationv1.GetListHostsCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListHosts", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListHostsCommandRunner(negativeFakeUtils, ListHostsErrorSender{}, nil)
			command := brsmigrationv1.GetListHostsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetHost", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		HostID := `--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			HostID,
		}

		It("Puts together GetHost options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetHostCommandRunner(positiveFakeUtils, GetHostMockSender{})
			command := brsmigrationv1.GetGetHostCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetHost", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetHostCommandRunner(negativeFakeUtils, GetHostErrorSender{})
			command := brsmigrationv1.GetGetHostCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetHostStatus", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		HostID := `--host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			HostID,
		}

		It("Puts together GetHostStatus options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetHostStatusCommandRunner(positiveFakeUtils, GetHostStatusMockSender{})
			command := brsmigrationv1.GetGetHostStatusCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetHostStatus", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetHostStatusCommandRunner(negativeFakeUtils, GetHostStatusErrorSender{})
			command := brsmigrationv1.GetGetHostStatusCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListVolumes", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Limit := `--limit=10`
		Start := `--start=testString`
		Env := `--env=classic`
		StorageType := `--storage-type=block`
		Migrated := `--migrated=true`

		args := []string{
			BrsInstance,
			MigrationID,
			Limit,
			Start,
			Env,
			StorageType,
			Migrated,
		}

		It("Puts together ListVolumes options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListVolumesCommandRunner(positiveFakeUtils, ListVolumesMockSender{}, nil)
			command := brsmigrationv1.GetListVolumesCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListVolumes when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListVolumesCommandRunner(positiveFakeUtils, nil, ListVolumesMockSender{})
			command := brsmigrationv1.GetListVolumesCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListVolumes", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListVolumesCommandRunner(negativeFakeUtils, ListVolumesErrorSender{}, nil)
			command := brsmigrationv1.GetListVolumesCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetVolume", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		VolumeID := `--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			VolumeID,
		}

		It("Puts together GetVolume options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetVolumeCommandRunner(positiveFakeUtils, GetVolumeMockSender{})
			command := brsmigrationv1.GetGetVolumeCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetVolume", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetVolumeCommandRunner(negativeFakeUtils, GetVolumeErrorSender{})
			command := brsmigrationv1.GetGetVolumeCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("UpdateVolume", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		VolumeID := `--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`
		HostAttachments := `--host-attachments=[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`

		args := []string{
			BrsInstance,
			MigrationID,
			VolumeID,
			HostAttachments,
		}

		It("Puts together UpdateVolume options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewUpdateVolumeCommandRunner(positiveFakeUtils, UpdateVolumeMockSender{})
			command := brsmigrationv1.GetUpdateVolumeCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Reads JSON strings from a file when argument starts with @ symbol", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewUpdateVolumeCommandRunner(positiveFakeUtils, UpdateVolumeMockSender{})
			command := brsmigrationv1.GetUpdateVolumeCommand(runner)

			// Set up files for all arguments that support reading a JSON string from a file.
			defer GinkgoRecover()
			HostAttachmentsContents := []byte(`[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]`)
			HostAttachmentsFileErr := os.WriteFile("tempdir/host-attachments.json", HostAttachmentsContents, 0644)
			if HostAttachmentsFileErr != nil {
				Fail(HostAttachmentsFileErr.Error())
			}

			BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
			MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
			VolumeID := `--volume-id=vol-b1c2d3e4-f5a6-7890-bcde-f01234567890`
			HostAttachments := `--host-attachments=@tempdir/host-attachments.json`

			argsWithFiles := []string{
				BrsInstance,
				MigrationID,
				VolumeID,
				HostAttachments,
			}
			command.SetArgs(argsWithFiles)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for UpdateVolume", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewUpdateVolumeCommandRunner(negativeFakeUtils, UpdateVolumeErrorSender{})
			command := brsmigrationv1.GetUpdateVolumeCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CreateWorkload", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Payloads := `--payloads=[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`
		Name := `--name=prod-to-vpc-migration`
		WorkloadType := `--workload-type=classic_to_vpc`

		args := []string{
			BrsInstance,
			MigrationID,
			Payloads,
			Name,
			WorkloadType,
		}

		It("Puts together CreateWorkload options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadCommandRunner(positiveFakeUtils, CreateWorkloadMockSender{})
			command := brsmigrationv1.GetCreateWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Reads JSON strings from a file when argument starts with @ symbol", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadCommandRunner(positiveFakeUtils, CreateWorkloadMockSender{})
			command := brsmigrationv1.GetCreateWorkloadCommand(runner)

			// Set up files for all arguments that support reading a JSON string from a file.
			defer GinkgoRecover()
			PayloadsContents := []byte(`[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]`)
			PayloadsFileErr := os.WriteFile("tempdir/payloads.json", PayloadsContents, 0644)
			if PayloadsFileErr != nil {
				Fail(PayloadsFileErr.Error())
			}

			BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
			MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
			Payloads := `--payloads=@tempdir/payloads.json`
			Name := `--name=prod-to-vpc-migration`
			WorkloadType := `--workload-type=classic_to_vpc`

			argsWithFiles := []string{
				BrsInstance,
				MigrationID,
				Payloads,
				Name,
				WorkloadType,
			}
			command.SetArgs(argsWithFiles)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CreateWorkload", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadCommandRunner(negativeFakeUtils, CreateWorkloadErrorSender{})
			command := brsmigrationv1.GetCreateWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListWorkloads", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Limit := `--limit=10`
		Start := `--start=testString`

		args := []string{
			BrsInstance,
			MigrationID,
			Limit,
			Start,
		}

		It("Puts together ListWorkloads options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadsCommandRunner(positiveFakeUtils, ListWorkloadsMockSender{}, nil)
			command := brsmigrationv1.GetListWorkloadsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListWorkloads when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadsCommandRunner(positiveFakeUtils, nil, ListWorkloadsMockSender{})
			command := brsmigrationv1.GetListWorkloadsCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListWorkloads", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadsCommandRunner(negativeFakeUtils, ListWorkloadsErrorSender{}, nil)
			command := brsmigrationv1.GetListWorkloadsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetWorkload", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
		}

		It("Puts together GetWorkload options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetWorkloadCommandRunner(positiveFakeUtils, GetWorkloadMockSender{})
			command := brsmigrationv1.GetGetWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetWorkload", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetWorkloadCommandRunner(negativeFakeUtils, GetWorkloadErrorSender{})
			command := brsmigrationv1.GetGetWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("DeleteWorkload", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
		}

		It("Puts together DeleteWorkload options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteWorkloadCommandRunner(positiveFakeUtils, DeleteWorkloadMockSender{})
			command := brsmigrationv1.GetDeleteWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for DeleteWorkload", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteWorkloadCommandRunner(negativeFakeUtils, DeleteWorkloadErrorSender{})
			command := brsmigrationv1.GetDeleteWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CompleteWorkload", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		DeleteSourceResources := `--delete-source-resources=false`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			DeleteSourceResources,
		}

		It("Puts together CompleteWorkload options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCompleteWorkloadCommandRunner(positiveFakeUtils, CompleteWorkloadMockSender{})
			command := brsmigrationv1.GetCompleteWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CompleteWorkload", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCompleteWorkloadCommandRunner(negativeFakeUtils, CompleteWorkloadErrorSender{})
			command := brsmigrationv1.GetCompleteWorkloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListWorkloadHistory", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		Limit := `--limit=10`
		Start := `--start=testString`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			Limit,
			Start,
		}

		It("Puts together ListWorkloadHistory options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadHistoryCommandRunner(positiveFakeUtils, ListWorkloadHistoryMockSender{}, nil)
			command := brsmigrationv1.GetListWorkloadHistoryCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListWorkloadHistory when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadHistoryCommandRunner(positiveFakeUtils, nil, ListWorkloadHistoryMockSender{})
			command := brsmigrationv1.GetListWorkloadHistoryCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListWorkloadHistory", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadHistoryCommandRunner(negativeFakeUtils, ListWorkloadHistoryErrorSender{}, nil)
			command := brsmigrationv1.GetListWorkloadHistoryCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetWorkloadSchedule", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
		}

		It("Puts together GetWorkloadSchedule options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetWorkloadScheduleCommandRunner(positiveFakeUtils, GetWorkloadScheduleMockSender{})
			command := brsmigrationv1.GetGetWorkloadScheduleCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetWorkloadSchedule", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetWorkloadScheduleCommandRunner(negativeFakeUtils, GetWorkloadScheduleErrorSender{})
			command := brsmigrationv1.GetGetWorkloadScheduleCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("SetWorkloadSchedule", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		BackupPolicy := `--backup-policy={"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}`
		BlackoutWindow := `--blackout-window=[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`
		ExtendedRetention := `--extended-retention=[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`
		Name := `--name=daily-incremental-weekly-full`
		Description := `--description=Daily incremental with weekly full backup and 30-day retention`
		RetryOptions := `--retry-options={"retries": 0, "retry_interval_mins": 1}`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			BackupPolicy,
			BlackoutWindow,
			ExtendedRetention,
			Name,
			Description,
			RetryOptions,
		}

		It("Puts together SetWorkloadSchedule options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewSetWorkloadScheduleCommandRunner(positiveFakeUtils, SetWorkloadScheduleMockSender{})
			command := brsmigrationv1.GetSetWorkloadScheduleCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Reads JSON strings from a file when argument starts with @ symbol", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewSetWorkloadScheduleCommandRunner(positiveFakeUtils, SetWorkloadScheduleMockSender{})
			command := brsmigrationv1.GetSetWorkloadScheduleCommand(runner)

			// Set up files for all arguments that support reading a JSON string from a file.
			defer GinkgoRecover()
			BackupPolicyContents := []byte(`{"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}`)
			BackupPolicyFileErr := os.WriteFile("tempdir/backup-policy.json", BackupPolicyContents, 0644)
			if BackupPolicyFileErr != nil {
				Fail(BackupPolicyFileErr.Error())
			}
			BlackoutWindowContents := []byte(`[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]`)
			BlackoutWindowFileErr := os.WriteFile("tempdir/blackout-window.json", BlackoutWindowContents, 0644)
			if BlackoutWindowFileErr != nil {
				Fail(BlackoutWindowFileErr.Error())
			}
			ExtendedRetentionContents := []byte(`[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]`)
			ExtendedRetentionFileErr := os.WriteFile("tempdir/extended-retention.json", ExtendedRetentionContents, 0644)
			if ExtendedRetentionFileErr != nil {
				Fail(ExtendedRetentionFileErr.Error())
			}
			RetryOptionsContents := []byte(`{"retries": 0, "retry_interval_mins": 1}`)
			RetryOptionsFileErr := os.WriteFile("tempdir/retry-options.json", RetryOptionsContents, 0644)
			if RetryOptionsFileErr != nil {
				Fail(RetryOptionsFileErr.Error())
			}

			BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
			MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
			WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
			BackupPolicy := `--backup-policy=@tempdir/backup-policy.json`
			BlackoutWindow := `--blackout-window=@tempdir/blackout-window.json`
			ExtendedRetention := `--extended-retention=@tempdir/extended-retention.json`
			Name := `--name=daily-incremental-weekly-full`
			Description := `--description=Daily incremental with weekly full backup and 30-day retention`
			RetryOptions := `--retry-options=@tempdir/retry-options.json`

			argsWithFiles := []string{
				BrsInstance,
				MigrationID,
				WorkloadID,
				BackupPolicy,
				BlackoutWindow,
				ExtendedRetention,
				Name,
				Description,
				RetryOptions,
			}
			command.SetArgs(argsWithFiles)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for SetWorkloadSchedule", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewSetWorkloadScheduleCommandRunner(negativeFakeUtils, SetWorkloadScheduleErrorSender{})
			command := brsmigrationv1.GetSetWorkloadScheduleCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("DeleteWorkloadSchedule", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
		}

		It("Puts together DeleteWorkloadSchedule options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteWorkloadScheduleCommandRunner(positiveFakeUtils, DeleteWorkloadScheduleMockSender{})
			command := brsmigrationv1.GetDeleteWorkloadScheduleCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for DeleteWorkloadSchedule", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteWorkloadScheduleCommandRunner(negativeFakeUtils, DeleteWorkloadScheduleErrorSender{})
			command := brsmigrationv1.GetDeleteWorkloadScheduleCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CreateWorkloadPayload", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		SourceHostID := `--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		DestinationHostID := `--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`
		DataSpecs := `--data-specs=[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			SourceHostID,
			DestinationHostID,
			DataSpecs,
		}

		It("Puts together CreateWorkloadPayload options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadPayloadCommandRunner(positiveFakeUtils, CreateWorkloadPayloadMockSender{})
			command := brsmigrationv1.GetCreateWorkloadPayloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Reads JSON strings from a file when argument starts with @ symbol", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadPayloadCommandRunner(positiveFakeUtils, CreateWorkloadPayloadMockSender{})
			command := brsmigrationv1.GetCreateWorkloadPayloadCommand(runner)

			// Set up files for all arguments that support reading a JSON string from a file.
			defer GinkgoRecover()
			DataSpecsContents := []byte(`[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]`)
			DataSpecsFileErr := os.WriteFile("tempdir/data-specs.json", DataSpecsContents, 0644)
			if DataSpecsFileErr != nil {
				Fail(DataSpecsFileErr.Error())
			}

			BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
			MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
			WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
			SourceHostID := `--source-host-id=host-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
			DestinationHostID := `--destination-host-id=host-b2c3d4e5-f6a7-8901-bcde-f01234567890`
			DataSpecs := `--data-specs=@tempdir/data-specs.json`

			argsWithFiles := []string{
				BrsInstance,
				MigrationID,
				WorkloadID,
				SourceHostID,
				DestinationHostID,
				DataSpecs,
			}
			command.SetArgs(argsWithFiles)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CreateWorkloadPayload", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadPayloadCommandRunner(negativeFakeUtils, CreateWorkloadPayloadErrorSender{})
			command := brsmigrationv1.GetCreateWorkloadPayloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListWorkloadPayloads", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		Limit := `--limit=10`
		Start := `--start=testString`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			Limit,
			Start,
		}

		It("Puts together ListWorkloadPayloads options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadPayloadsCommandRunner(positiveFakeUtils, ListWorkloadPayloadsMockSender{}, nil)
			command := brsmigrationv1.GetListWorkloadPayloadsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListWorkloadPayloads when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadPayloadsCommandRunner(positiveFakeUtils, nil, ListWorkloadPayloadsMockSender{})
			command := brsmigrationv1.GetListWorkloadPayloadsCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListWorkloadPayloads", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadPayloadsCommandRunner(negativeFakeUtils, ListWorkloadPayloadsErrorSender{}, nil)
			command := brsmigrationv1.GetListWorkloadPayloadsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("DeleteWorkloadPayload", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		PayloadID := `--payload-id=pl-c3d4e5f6-a7b8-9012-cdef-012345678901`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			PayloadID,
		}

		It("Puts together DeleteWorkloadPayload options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteWorkloadPayloadCommandRunner(positiveFakeUtils, DeleteWorkloadPayloadMockSender{})
			command := brsmigrationv1.GetDeleteWorkloadPayloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for DeleteWorkloadPayload", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewDeleteWorkloadPayloadCommandRunner(negativeFakeUtils, DeleteWorkloadPayloadErrorSender{})
			command := brsmigrationv1.GetDeleteWorkloadPayloadCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CreateWorkloadRun", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		BackupType := `--backup-type=full`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			BackupType,
		}

		It("Puts together CreateWorkloadRun options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadRunCommandRunner(positiveFakeUtils, CreateWorkloadRunMockSender{})
			command := brsmigrationv1.GetCreateWorkloadRunCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CreateWorkloadRun", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateWorkloadRunCommandRunner(negativeFakeUtils, CreateWorkloadRunErrorSender{})
			command := brsmigrationv1.GetCreateWorkloadRunCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListWorkloadRuns", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		Limit := `--limit=10`
		Start := `--start=testString`
		Status := `--status=accepted,running,canceling,canceled,succeeded,failed`
		RunType := `--run-type=scheduled`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			Limit,
			Start,
			Status,
			RunType,
		}

		It("Puts together ListWorkloadRuns options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadRunsCommandRunner(positiveFakeUtils, ListWorkloadRunsMockSender{}, nil)
			command := brsmigrationv1.GetListWorkloadRunsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListWorkloadRuns when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadRunsCommandRunner(positiveFakeUtils, nil, ListWorkloadRunsMockSender{})
			command := brsmigrationv1.GetListWorkloadRunsCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListWorkloadRuns", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListWorkloadRunsCommandRunner(negativeFakeUtils, ListWorkloadRunsErrorSender{}, nil)
			command := brsmigrationv1.GetListWorkloadRunsCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetWorkloadRun", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		RunID := `--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			RunID,
		}

		It("Puts together GetWorkloadRun options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetWorkloadRunCommandRunner(positiveFakeUtils, GetWorkloadRunMockSender{})
			command := brsmigrationv1.GetGetWorkloadRunCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetWorkloadRun", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetWorkloadRunCommandRunner(negativeFakeUtils, GetWorkloadRunErrorSender{})
			command := brsmigrationv1.GetGetWorkloadRunCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CancelWorkloadRun", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		WorkloadID := `--workload-id=wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890`
		RunID := `--run-id=run-e5f6a7b8-c9d0-1234-ef01-234567890123`

		args := []string{
			BrsInstance,
			MigrationID,
			WorkloadID,
			RunID,
		}

		It("Puts together CancelWorkloadRun options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCancelWorkloadRunCommandRunner(positiveFakeUtils, CancelWorkloadRunMockSender{})
			command := brsmigrationv1.GetCancelWorkloadRunCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CancelWorkloadRun", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCancelWorkloadRunCommandRunner(negativeFakeUtils, CancelWorkloadRunErrorSender{})
			command := brsmigrationv1.GetCancelWorkloadRunCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CreateDiscover", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Env := `--env=classic`
		Location := `--location=us-south-1`
		VpcID := `--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`
		CredentialsCrn := `--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`
		Compute := `--compute={"types": ["virtual_server","bare_metal"]}`
		Storage := `--storage={"types": ["block","file","san","local"]}`

		args := []string{
			BrsInstance,
			MigrationID,
			Env,
			Location,
			VpcID,
			CredentialsCrn,
			Compute,
			Storage,
		}

		It("Puts together CreateDiscover options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateDiscoverCommandRunner(positiveFakeUtils, CreateDiscoverMockSender{})
			command := brsmigrationv1.GetCreateDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Reads JSON strings from a file when argument starts with @ symbol", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateDiscoverCommandRunner(positiveFakeUtils, CreateDiscoverMockSender{})
			command := brsmigrationv1.GetCreateDiscoverCommand(runner)

			// Set up files for all arguments that support reading a JSON string from a file.
			defer GinkgoRecover()
			ComputeContents := []byte(`{"types": ["virtual_server","bare_metal"]}`)
			ComputeFileErr := os.WriteFile("tempdir/compute.json", ComputeContents, 0644)
			if ComputeFileErr != nil {
				Fail(ComputeFileErr.Error())
			}
			StorageContents := []byte(`{"types": ["block","file","san","local"]}`)
			StorageFileErr := os.WriteFile("tempdir/storage.json", StorageContents, 0644)
			if StorageFileErr != nil {
				Fail(StorageFileErr.Error())
			}

			BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
			MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
			Env := `--env=classic`
			Location := `--location=us-south-1`
			VpcID := `--vpc-id=r134-abcdef01-2345-6789-abcd-ef0123456789`
			CredentialsCrn := `--credentials-crn=crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567`
			Compute := `--compute=@tempdir/compute.json`
			Storage := `--storage=@tempdir/storage.json`

			argsWithFiles := []string{
				BrsInstance,
				MigrationID,
				Env,
				Location,
				VpcID,
				CredentialsCrn,
				Compute,
				Storage,
			}
			command.SetArgs(argsWithFiles)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CreateDiscover", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCreateDiscoverCommandRunner(negativeFakeUtils, CreateDiscoverErrorSender{})
			command := brsmigrationv1.GetCreateDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("ListDiscover", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		Limit := `--limit=10`
		Start := `--start=testString`
		Env := `--env=classic`
		State := `--state=pending`

		args := []string{
			BrsInstance,
			MigrationID,
			Limit,
			Start,
			Env,
			State,
		}

		It("Puts together ListDiscover options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListDiscoverCommandRunner(positiveFakeUtils, ListDiscoverMockSender{}, nil)
			command := brsmigrationv1.GetListDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Uses dedicated sender for ListDiscover when --all-pages is set", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListDiscoverCommandRunner(positiveFakeUtils, nil, ListDiscoverMockSender{})
			command := brsmigrationv1.GetListDiscoverCommand(runner)

			newArgs := append(args, "--all-pages")
			command.SetArgs(newArgs)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for ListDiscover", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewListDiscoverCommandRunner(negativeFakeUtils, ListDiscoverErrorSender{}, nil)
			command := brsmigrationv1.GetListDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("GetDiscover", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		JobID := `--job-id=job-12345678-abcd-ef01-2345-678901234567`

		args := []string{
			BrsInstance,
			MigrationID,
			JobID,
		}

		It("Puts together GetDiscover options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetDiscoverCommandRunner(positiveFakeUtils, GetDiscoverMockSender{})
			command := brsmigrationv1.GetGetDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for GetDiscover", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewGetDiscoverCommandRunner(negativeFakeUtils, GetDiscoverErrorSender{})
			command := brsmigrationv1.GetGetDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	Describe("CancelDiscover", func() {
		// put together mock arguments
		BrsInstance := `--brs-instance=00000000-0000-4000-8000-000000000001`
		MigrationID := `--migration-id=a1b2c3d4-e5f6-7890-abcd-ef12345678ab`
		JobID := `--job-id=job-12345678-abcd-ef01-2345-678901234567`

		args := []string{
			BrsInstance,
			MigrationID,
			JobID,
		}

		It("Puts together CancelDiscover options model", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCancelDiscoverCommandRunner(positiveFakeUtils, CancelDiscoverMockSender{})
			command := brsmigrationv1.GetCancelDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})

		It("Tests error handling for CancelDiscover", func() {
			brsmigrationv1.Service = &testing_utilities.TestServiceCommandHelper{}
			runner := brsmigrationv1.NewCancelDiscoverCommandRunner(negativeFakeUtils, CancelDiscoverErrorSender{})
			command := brsmigrationv1.GetCancelDiscoverCommand(runner)

			command.SetArgs(args)

			_, err := command.ExecuteC()
			Expect(err).To(BeNil())
		})
	})

	// Test the Service Command Getter
	It("Gets the parent command for BrsMigrationV1", func() {
		brsmigrationv1.InitializeService(positiveFakeUtils)
		command := brsmigrationv1.GetBrsMigrationV1Command(positiveFakeUtils)
		Expect(command.Use).To(Equal("backup-recovery-migration COMMAND [OPTIONS]"))
	})

	// Test the analytics header
	It("Sets a custom analytics header on the service instance", func() {
		brsmigrationv1.InitializeService(positiveFakeUtils)
		command := brsmigrationv1.GetBrsMigrationV1Command(positiveFakeUtils)
		// need to explicitly set empty args or the ginkgo default args get picked up and cause errors
		command.SetArgs([]string{})
		command.SetHelpFunc(func(c *cobra.Command, a []string) {
			// calling the parent command without a subcommand will print the help menu
			// stub out the method for the test
		})

		err := command.Execute()
		Expect(err).To(BeNil())

		flagSet := command.Flags()
		brsmigrationv1.Service.InitializeServiceInstance(flagSet)

		CheckAnalyticsHeader(brsmigrationv1.ServiceInstance)
	})
	// Test the Service URL global flag
	It("Sets the service URL with a flag", func() {
		brsmigrationv1.InitializeService(positiveFakeUtils)
		// set the url in the environment to verify that the flag overrides this value
		os.Setenv("BRS_MIGRATION_URL", "override-this.com/api")

		// put together mock arguments
		ServiceURL := "--service-url=https://ibm.cloud.com/my-api"

		args := []string{
			ServiceURL,
		}

		command := brsmigrationv1.GetBrsMigrationV1Command(positiveFakeUtils)
		command.SetArgs(args)
		command.SetHelpFunc(func(c *cobra.Command, a []string) {
			// calling the parent command without a subcommand will print the help menu
			// stub out the method for the test
		})

		err := command.Execute()
		Expect(err).To(BeNil())

		flagSet := command.Flags()
		brsmigrationv1.Service.InitializeServiceInstance(flagSet)

		CheckServiceURL(brsmigrationv1.ServiceInstance)
	})

	Describe("Config command tests", func() {
		// For setting values.
		configSetRunner := brsmigrationv1.NewConfigSetCommandRunner(positiveFakeUtils)
		configSetCommand := brsmigrationv1.GetConfigSetCommand(configSetRunner)

		// For cleaning up values.
		configUnsetRunner := brsmigrationv1.NewConfigUnsetCommandRunner(positiveFakeUtils)
		configUnsetCommand := brsmigrationv1.GetConfigUnsetCommand(configUnsetRunner)

		When("service URL is set in an environment variable", func() {
			It("doesn't overwrite the URL", func() {
				os.Setenv("BRS_MIGRATION_URL", "dont-override-this.com/api")

				brsmigrationv1.InitializeService(positiveFakeUtils)
				var err error

				configSetCommand.SetArgs([]string{"service-url", "https://ibm.cloud.com/my-api"})
				err = configSetCommand.Execute()
				Expect(err).To(BeNil())

				serviceCommand := brsmigrationv1.GetBrsMigrationV1Command(positiveFakeUtils)
				serviceCommand.SetHelpFunc(func(c *cobra.Command, a []string) {})
				flagSet := serviceCommand.Flags()
				brsmigrationv1.Service.InitializeServiceInstance(flagSet)

				Expect(brsmigrationv1.ServiceInstance.GetServiceURL()).To(Equal("dont-override-this.com/api"))

				// Clean up.
				configUnsetCommand.SetArgs([]string{"service-url"})
				err = configUnsetCommand.Execute()
				Expect(err).To(BeNil())
			})
		})

		When("service URL isn't set in any environment variable", func() {
			It("sets the correct URL", func() {
				brsmigrationv1.InitializeService(positiveFakeUtils)
				var err error

				configSetCommand.SetArgs([]string{"service-url", "https://ibm.cloud.com/my-api"})
				err = configSetCommand.Execute()
				Expect(err).To(BeNil())

				serviceCommand := brsmigrationv1.GetBrsMigrationV1Command(positiveFakeUtils)
				serviceCommand.SetHelpFunc(func(c *cobra.Command, a []string) {})
				flagSet := serviceCommand.Flags()
				brsmigrationv1.Service.InitializeServiceInstance(flagSet)

				CheckServiceURL(brsmigrationv1.ServiceInstance)

				// Clean up.
				configUnsetCommand.SetArgs([]string{"service-url"})
				err = configUnsetCommand.Execute()
				Expect(err).To(BeNil())
			})
		})
	})

	Describe("Sets, Gets, and Unsets config options", func() {
		It("Tests  option", func() {
			checkConfigCommandsForOption("service-url", `https://ibm.cloud.com/my-api`)
		})
	})

	Describe(`Utility function tests`, func() {
		It(`Invoke CreateMockMap() successfully`, func() {
			mockMap := CreateMockMap()
			Expect(mockMap).ToNot(BeNil())
		})

		It(`Invoke CreateMockByteArray() successfully`, func() {
			bytes := CreateMockByteArray("VGhpcyBpcyBhIG1vY2sgYnl0ZSBhcnJheSB2YWx1ZS4=")
			Expect(bytes).ToNot(BeNil())
		})

		It(`Invoke CreateMockUUID() successfully`, func() {
			mockUUID := CreateMockUUID("9fab83da-98cb-4f18-a7ba-b6f0435c9673")
			Expect(mockUUID).ToNot(BeNil())
		})

		It(`Invoke CreateMockDate() successfully`, func() {
			mockDate := CreateMockDate("2019-01-01")
			Expect(mockDate).ToNot(BeNil())
		})

		It(`Invoke CreateMockDateTime() successfully`, func() {
			mockDateTime := CreateMockDateTime("2019-01-01T12:00:00.000Z")
			Expect(mockDateTime).ToNot(BeNil())
		})

		It(`Invoke ResolveModel() successfully`, func() {
			model := ResolveModel(map[string]string{
				"foo": "bar",
			})
			Expect(model).ToNot(BeNil())
		})
	})
})

func checkConfigCommandsForOption(name string, exampleValue string) {
	brsmigrationv1.InitializeService(positiveFakeUtils)
	var err error

	noValueMsg := "No value has been set. Use the 'set' command to set a value."
	okMsg := "OK"

	configSetRunner := brsmigrationv1.NewConfigSetCommandRunner(positiveFakeUtils)
	configSetCommand := brsmigrationv1.GetConfigSetCommand(configSetRunner)

	configGetRunner := brsmigrationv1.NewConfigGetCommandRunner(positiveFakeUtils)
	configGetCommand := brsmigrationv1.GetConfigGetCommand(configGetRunner)

	configUnsetRunner := brsmigrationv1.NewConfigUnsetCommandRunner(positiveFakeUtils)
	configUnsetCommand := brsmigrationv1.GetConfigUnsetCommand(configUnsetRunner)

	// check unset and get without any values set
	configUnsetCommand.SetArgs([]string{name})
	err = configUnsetCommand.Execute()
	Expect(err).To(BeNil())
	Expect(positiveFakeUtils.LastThingSaid).To(Equal(noValueMsg))

	configGetCommand.SetArgs([]string{name})
	err = configGetCommand.Execute()
	Expect(err).To(BeNil())
	Expect(positiveFakeUtils.LastThingSaid).To(Equal(noValueMsg))

	// check set
	configSetCommand.SetArgs([]string{name, exampleValue})
	err = configSetCommand.Execute()
	Expect(err).To(BeNil())
	Expect(positiveFakeUtils.LastThingSaid).To(Equal(okMsg))

	// check that get prints the correct value when set
	configGetCommand.SetArgs([]string{name})
	err = configGetCommand.Execute()
	Expect(err).To(BeNil())
	Expect(positiveFakeUtils.LastThingSaid).To(Equal(exampleValue))

	// check that unset removes the value
	configUnsetCommand.SetArgs([]string{name})
	err = configUnsetCommand.Execute()
	Expect(err).To(BeNil())
	Expect(positiveFakeUtils.LastThingSaid).To(Equal(okMsg))

	configGetCommand.SetArgs([]string{name})
	err = configGetCommand.Execute()
	Expect(err).To(BeNil())
	Expect(positiveFakeUtils.LastThingSaid).To(Equal(noValueMsg))
}
