package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// findingUpdateInstanceFieldsPath is the web-app endpoint the portal uses to save only the
// changed fields of one finding instance (evidence row). Non-supported; may change without notice.
const findingUpdateInstanceFieldsPath = "/api/services/app/Finding/UpdateFindingInstanceFields"

// FindingInstanceFieldEvidenceFiles is the changedFields value for the evidence file list.
const FindingInstanceFieldEvidenceFiles = "EvidenceFiles"

// FindingInstanceFileTypeFindingEvidence is the portal's "Finding Evidence" file Type observed on
// evidence attachments (not in the published API FileTypeEnum).
const FindingInstanceFileTypeFindingEvidence = 1

// FindingInstanceExistingFile is one already-attached file in UpdateFindingInstanceFields.evidenceFiles.
// The portal sends these keys in PascalCase.
type FindingInstanceExistingFile struct {
	FileName               string      `json:"FileName"`
	FileType               string      `json:"FileType"`
	Description            *string     `json:"Description"`
	FileToken              string      `json:"FileToken"`
	FileSize               int64       `json:"FileSize"`
	Type                   int         `json:"Type"`
	VisibleToClient        bool        `json:"VisibleToClient"`
	ClientRequestFormField interface{} `json:"ClientRequestFormField"`
}

// UpdateFindingInstanceFieldsRequest is the PUT body for UpdateFindingInstanceFields.
//
// EvidenceFiles is the full list of files that stay attached (omit one to detach it).
// NewEvidenceFiles uses camelCase keys (fileName, fileType, fileToken) with tokens from
// /App/Projects/UploadFindingEvidenceFiles.
type UpdateFindingInstanceFieldsRequest struct {
	FindingInstanceGUID string                        `json:"findingInstanceGuid"`
	ChangedFields       []string                      `json:"changedFields"`
	EvidenceFiles       []FindingInstanceExistingFile `json:"evidenceFiles"`
	NewEvidenceFiles    []FindingTemplatesExportFile  `json:"newEvidenceFiles"`
}

// UpdateFindingInstanceFieldsResponse is the ABP envelope returned by UpdateFindingInstanceFields.
type UpdateFindingInstanceFieldsResponse struct {
	Result              json.RawMessage       `json:"result"`
	TargetURL           interface{}           `json:"targetUrl"`
	Success             bool                  `json:"success"`
	Error               *ServiceErrorResponse `json:"error"`
	UnAuthorizedRequest bool                  `json:"unAuthorizedRequest"`
	ABP                 bool                  `json:"__abp"`
}

// UpdateFindingInstanceFieldsRaw sends PUT /api/services/app/Finding/UpdateFindingInstanceFields.
func (c *NonSupportedServiceClient) UpdateFindingInstanceFieldsRaw(ctx context.Context, req *UpdateFindingInstanceFieldsRequest) ([]byte, int, error) {
	if req == nil {
		return nil, 0, fmt.Errorf("request is required")
	}
	if strings.TrimSpace(req.FindingInstanceGUID) == "" {
		return nil, 0, fmt.Errorf("findingInstanceGuid is required")
	}
	if len(req.ChangedFields) == 0 {
		return nil, 0, fmt.Errorf("changedFields must name at least one field")
	}
	// The portal always sends both lists; send [] rather than null.
	if req.EvidenceFiles == nil {
		req.EvidenceFiles = []FindingInstanceExistingFile{}
	}
	if req.NewEvidenceFiles == nil {
		req.NewEvidenceFiles = []FindingTemplatesExportFile{}
	}
	return c.DoJSON(ctx, http.MethodPut, findingUpdateInstanceFieldsPath, nil, req)
}

// UpdateFindingInstanceFields calls the endpoint and checks the ABP response envelope.
func (c *NonSupportedServiceClient) UpdateFindingInstanceFields(ctx context.Context, req *UpdateFindingInstanceFieldsRequest) (*UpdateFindingInstanceFieldsResponse, []byte, int, error) {
	body, statusCode, err := c.UpdateFindingInstanceFieldsRaw(ctx, req)
	if err != nil {
		return nil, body, statusCode, err
	}
	// Some ABP endpoints return an empty 200 body on success.
	if len(strings.TrimSpace(string(body))) == 0 {
		return &UpdateFindingInstanceFieldsResponse{Success: true}, body, statusCode, nil
	}
	var out UpdateFindingInstanceFieldsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, body, statusCode, fmt.Errorf("decode UpdateFindingInstanceFields response: %w", err)
	}
	if !out.Success {
		if out.Error != nil && strings.TrimSpace(out.Error.Message) != "" {
			return &out, body, statusCode, fmt.Errorf("service response unsuccessful: %s", out.Error.Message)
		}
		return &out, body, statusCode, fmt.Errorf("service response unsuccessful")
	}
	return &out, body, statusCode, nil
}
