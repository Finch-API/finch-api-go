// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package finchgo

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/Finch-API/finch-api-go/v2/internal/apijson"
	"github.com/Finch-API/finch-api-go/v2/internal/apiquery"
	"github.com/Finch-API/finch-api-go/v2/internal/param"
	"github.com/Finch-API/finch-api-go/v2/internal/requestconfig"
	"github.com/Finch-API/finch-api-go/v2/option"
)

// SandboxJobService contains methods and other services that help with interacting
// with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSandboxJobService] method instead.
type SandboxJobService struct {
	Options       []option.RequestOption
	Configuration *SandboxJobConfigurationService
}

// NewSandboxJobService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSandboxJobService(opts ...option.RequestOption) (r *SandboxJobService) {
	r = &SandboxJobService{}
	r.Options = opts
	r.Configuration = NewSandboxJobConfigurationService(opts...)
	return
}

// Enqueue a new sandbox job
func (r *SandboxJobService) New(ctx context.Context, params SandboxJobNewParams, opts ...option.RequestOption) (res *SandboxJobNewResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "sandbox/jobs"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type SandboxJobNewResponse struct {
	// The number of allowed refreshes per hour (per hour, fixed window)
	AllowedRefreshes int64 `json:"allowed_refreshes" api:"required"`
	// The id of the job that has been created.
	JobID string `json:"job_id" api:"required" format:"uuid"`
	// The url that can be used to retrieve the job status
	JobURL string `json:"job_url" api:"required"`
	// The number of remaining refreshes available (per hour, fixed window)
	RemainingRefreshes int64                     `json:"remaining_refreshes" api:"required"`
	JSON               sandboxJobNewResponseJSON `json:"-"`
}

// sandboxJobNewResponseJSON contains the JSON metadata for the struct
// [SandboxJobNewResponse]
type sandboxJobNewResponseJSON struct {
	AllowedRefreshes   apijson.Field
	JobID              apijson.Field
	JobURL             apijson.Field
	RemainingRefreshes apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *SandboxJobNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r sandboxJobNewResponseJSON) RawJSON() string {
	return r.raw
}

type SandboxJobNewParams struct {
	// The type of job to start. Currently the only supported type is `data_sync_all`
	Type param.Field[SandboxJobNewParamsType] `json:"type" api:"required"`
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

func (r SandboxJobNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [SandboxJobNewParams]'s query parameters as `url.Values`.
func (r SandboxJobNewParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The type of job to start. Currently the only supported type is `data_sync_all`
type SandboxJobNewParamsType string

const (
	SandboxJobNewParamsTypeDataSyncAll SandboxJobNewParamsType = "data_sync_all"
)

func (r SandboxJobNewParamsType) IsKnown() bool {
	switch r {
	case SandboxJobNewParamsTypeDataSyncAll:
		return true
	}
	return false
}
