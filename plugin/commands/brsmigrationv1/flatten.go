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
	"encoding/json"
	"fmt"
	"strings"

	"github.com/IBM/go-sdk-core/v5/core"
)

// toGenericMap converts any value to map[string]interface{} via JSON round-trip.
// The SDK stores typed structs (e.g. *HostCollection) in DetailedResponse.Result,
// so a direct type assertion to map[string]interface{} always fails.
// Marshalling to JSON and back gives us a plain map we can manipulate.
func toGenericMap(v interface{}) (map[string]interface{}, bool) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, false
	}
	return m, true
}

// FlattenFields describes which nested sub-object keys should be promoted into
// the parent map for table display purposes.
//
// The key is the parent JSON field name (e.g. "compute").
// The value is the ordered list of child keys to promote (e.g. ["name", "datacenter", ...]).
// Promoted keys are written as "<parent>.<child>" so column headers stay unambiguous.
type FlattenFields map[string][]string

// FlattenObject promotes selected sub-object fields into the top-level map of a
// single JSON object (map[string]interface{}) and removes the original nested key.
//
//	obj        – a single decoded JSON object
//	fields     – which nested fields to flatten
//	arrayLabel – for array-valued fields (e.g. "volume_attachments"), join IDs into a
//	             compact string instead of leaving a raw slice
func FlattenObject(obj map[string]interface{}, fields FlattenFields) map[string]interface{} {
	result := make(map[string]interface{}, len(obj))
	for k, v := range obj {
		result[k] = v
	}

	for parent, children := range fields {
		raw, ok := result[parent]
		if !ok {
			continue
		}

		switch typed := raw.(type) {
		case map[string]interface{}:
			// Promote requested child keys as "<parent>.<child>".
			for _, child := range children {
				if val, exists := typed[child]; exists {
					result[parent+"."+child] = val
				}
			}
			delete(result, parent)

		case []interface{}:
			// For array-valued nested fields (e.g. volume_attachments) build a
			// compact display string: "vol-aaa, vol-bbb, ..."
			parts := make([]string, 0, len(typed))
			for _, elem := range typed {
				if m, ok := elem.(map[string]interface{}); ok {
					// Try common ID-like keys first, fall back to a full dump.
					for _, idKey := range children {
						if val, exists := m[idKey]; exists {
							parts = append(parts, fmt.Sprintf("%v", val))
							break
						}
					}
				} else {
					parts = append(parts, fmt.Sprintf("%v", elem))
				}
			}
			if len(parts) == 0 {
				result[parent] = "-"
			} else {
				result[parent] = strings.Join(parts, ", ")
			}
		}
	}

	return result
}

// FlattenListResponse takes a DetailedResponse whose Result is expected to be a
// map containing a list under listKey (e.g. "hosts"), applies FlattenObject to
// every element in that list, and returns a new DetailedResponse whose Result
// carries the flattened items.
//
// If the response is nil or the list key is absent the original is returned
// unchanged so callers can always chain this safely:
//
//	r.utils.ProcessResponse(FlattenListResponse(DetailedResponse, "hosts", hostFlatten), ResponseErr)
func FlattenListResponse(resp *core.DetailedResponse, listKey string, fields FlattenFields) *core.DetailedResponse {
	if resp == nil || resp.Result == nil {
		return resp
	}

	// DetailedResponse.Result may be a typed SDK struct (e.g. *HostCollection).
	// Convert to map[string]interface{} via JSON so we can manipulate it uniformly.
	topMap, ok := toGenericMap(resp.Result)
	if !ok {
		return resp
	}

	rawList, ok := topMap[listKey]
	if !ok {
		return resp
	}

	items, ok := rawList.([]interface{})
	if !ok {
		return resp
	}

	flatItems := make([]interface{}, len(items))
	for i, item := range items {
		if obj, ok := item.(map[string]interface{}); ok {
			flatItems[i] = FlattenObject(obj, fields)
		} else {
			flatItems[i] = item
		}
	}

	// Build a shallow copy of the top-level map with the flattened list.
	newTop := make(map[string]interface{}, len(topMap))
	for k, v := range topMap {
		newTop[k] = v
	}
	newTop[listKey] = flatItems

	newResp := &core.DetailedResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Headers,
		Result:     newTop,
		RawResult:  resp.RawResult,
	}
	return newResp
}

// FlattenSingleResponse takes a DetailedResponse whose Result is a single object
// map, applies FlattenObject to it, and returns a new DetailedResponse.
//
//	r.utils.ProcessResponse(FlattenSingleResponse(DetailedResponse, hostFlatten), ResponseErr)
func FlattenSingleResponse(resp *core.DetailedResponse, fields FlattenFields) *core.DetailedResponse {
	if resp == nil || resp.Result == nil {
		return resp
	}

	// Same JSON round-trip as FlattenListResponse — handles typed SDK structs.
	obj, ok := toGenericMap(resp.Result)
	if !ok {
		return resp
	}

	newResp := &core.DetailedResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Headers,
		Result:     FlattenObject(obj, fields),
		RawResult:  resp.RawResult,
	}
	return newResp
}

// dataPayloadSummary renders a DataSpec source/destination as "<path|volume_id> (<type>)".
func dataPayloadSummary(v interface{}) string {
	m, ok := v.(map[string]interface{})
	if !ok {
		return "-"
	}
	location := ""
	for _, key := range []string{"path", "volume_id"} {
		if s, ok := m[key].(string); ok && s != "" {
			location = s
			break
		}
	}
	if location == "" {
		return "-"
	}
	if t, ok := m["type"].(string); ok && t != "" {
		return fmt.Sprintf("%s (%s)", location, t)
	}
	return location
}

// FlattenWorkloadPayloadsForTable replaces each payload's nested data_specs array
// with a compact string, one line per spec:
//
//	file_system: /D/test-folder (ext4) -> /E/recovery-folder (ext4)
//
// The table printer only explodes nested objects to a fixed depth, so without this
// data_specs (array -> source/destination objects) is rendered as "<Nested Object>".
// Use it for table output only; JSON/YAML output should keep the original structure.
func FlattenWorkloadPayloadsForTable(resp *core.DetailedResponse) *core.DetailedResponse {
	if resp == nil || resp.Result == nil {
		return resp
	}

	topMap, ok := toGenericMap(resp.Result)
	if !ok {
		return resp
	}

	items, ok := topMap["payloads"].([]interface{})
	if !ok {
		return resp
	}

	flatItems := make([]interface{}, len(items))
	for i, item := range items {
		obj, ok := item.(map[string]interface{})
		if !ok {
			flatItems[i] = item
			continue
		}

		flat := make(map[string]interface{}, len(obj))
		for k, v := range obj {
			flat[k] = v
		}

		if specs, ok := obj["data_specs"].([]interface{}); ok {
			lines := make([]string, 0, len(specs))
			for _, s := range specs {
				spec, ok := s.(map[string]interface{})
				if !ok {
					continue
				}
				format, _ := spec["data_format"].(string)
				lines = append(lines, fmt.Sprintf("%s: %s -> %s",
					format, dataPayloadSummary(spec["source"]), dataPayloadSummary(spec["destination"])))
			}
			if len(lines) == 0 {
				flat["data_specs"] = "-"
			} else {
				flat["data_specs"] = strings.Join(lines, "\n")
			}
		}
		flatItems[i] = flat
	}

	newTop := make(map[string]interface{}, len(topMap))
	for k, v := range topMap {
		newTop[k] = v
	}
	newTop["payloads"] = flatItems

	return &core.DetailedResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Headers,
		Result:     newTop,
		RawResult:  resp.RawResult,
	}
}

// ─── Domain-specific flatten field definitions ───────────────────────────────

// HostFlattenFields promotes the compute sub-object into the host row and
// renders volume_attachments as a comma-separated list of volume IDs.
var HostFlattenFields = FlattenFields{
	"compute": {
		"name", "datacenter", "ip_address", "profile",
		"os_type", "status", "vcpu_count", "memory_gib",
	},
	"volume_attachments": {"volume_id"},
}

// VolumeFlattenFields promotes the storage sub-object into the volume row and
// renders host_attachments as a comma-separated list of host IDs.
var VolumeFlattenFields = FlattenFields{
	"storage": {
		"name", "datacenter", "region", "zone", "capacity_gib",
		"iops", "storage_type", "status",
	},
	"host_attachments": {"host_id"},
}

// WorkloadFlattenFields renders the payloads and schedule as compact strings.
var WorkloadFlattenFields = FlattenFields{
	"payloads":  {"id"},
	"schedule":  {"name"},
}

// WorkloadPayloadFlattenFields renders the data_specs array compactly.
var WorkloadPayloadFlattenFields = FlattenFields{
	"data_specs": {"data_format"},
}

// WorkloadRunFlattenFields renders the stats and payload_results compactly.
var WorkloadRunFlattenFields = FlattenFields{
	"stats":           {"bytes_transferred"},
	"payload_results": {"payload_id"},
}

// DiscoverFlattenFields renders the summary sub-object inline.
var DiscoverFlattenFields = FlattenFields{
	"summary": {
		"total_hosts", "total_volumes",
		"registered_hosts", "registered_volumes",
	},
}

// WorkloadScheduleFlattenFields flattens the backup policy for display.
var WorkloadScheduleFlattenFields = FlattenFields{
	"retry_options": {"retries", "retry_interval_mins"},
}
