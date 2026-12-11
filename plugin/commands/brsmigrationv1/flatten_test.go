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
	"ibmcloud-brs-migration-cli/plugin/commands/brsmigrationv1"

	"github.com/IBM/go-sdk-core/v5/core"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("FlattenWorkloadPayloadsForTable", func() {
	It("returns nil and empty responses unchanged", func() {
		Expect(brsmigrationv1.FlattenWorkloadPayloadsForTable(nil)).To(BeNil())

		empty := &core.DetailedResponse{}
		Expect(brsmigrationv1.FlattenWorkloadPayloadsForTable(empty)).To(BeIdenticalTo(empty))
	})

	It("summarizes data_specs into one line per spec and keeps other fields", func() {
		resp := &core.DetailedResponse{
			Result: map[string]interface{}{
				"limit": float64(10),
				"payloads": []interface{}{
					map[string]interface{}{
						"id":                  "pl-1",
						"source_host_id":      "host-src",
						"destination_host_id": "host-dst",
						"data_specs": []interface{}{
							map[string]interface{}{
								"data_format": "file_system",
								"source":      map[string]interface{}{"path": "/D/test-folder", "type": "ext4"},
								"destination": map[string]interface{}{"path": "/E/recovery-folder", "type": "ext4"},
							},
							map[string]interface{}{
								"data_format": "database",
								"source":      map[string]interface{}{"volume_id": "vol-1"},
								"destination": map[string]interface{}{},
							},
						},
					},
				},
			},
		}

		out := brsmigrationv1.FlattenWorkloadPayloadsForTable(resp)
		result := out.Result.(map[string]interface{})
		Expect(result["limit"]).To(Equal(float64(10)))

		payload := result["payloads"].([]interface{})[0].(map[string]interface{})
		Expect(payload["id"]).To(Equal("pl-1"))
		Expect(payload["source_host_id"]).To(Equal("host-src"))
		Expect(payload["destination_host_id"]).To(Equal("host-dst"))
		Expect(payload["data_specs"]).To(Equal(
			"file_system: /D/test-folder (ext4) -> /E/recovery-folder (ext4)\n" +
				"database: vol-1 -> -"))
	})

	It("renders an empty data_specs array as '-'", func() {
		resp := &core.DetailedResponse{
			Result: map[string]interface{}{
				"payloads": []interface{}{
					map[string]interface{}{"id": "pl-1", "data_specs": []interface{}{}},
				},
			},
		}

		out := brsmigrationv1.FlattenWorkloadPayloadsForTable(resp)
		payload := out.Result.(map[string]interface{})["payloads"].([]interface{})[0].(map[string]interface{})
		Expect(payload["data_specs"]).To(Equal("-"))
	})
})
