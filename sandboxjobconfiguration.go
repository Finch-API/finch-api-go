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

// SandboxJobConfigurationService contains methods and other services that help
// with interacting with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSandboxJobConfigurationService] method instead.
type SandboxJobConfigurationService struct {
	Options []option.RequestOption
}

// NewSandboxJobConfigurationService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewSandboxJobConfigurationService(opts ...option.RequestOption) (r *SandboxJobConfigurationService) {
	r = &SandboxJobConfigurationService{}
	r.Options = opts
	return
}

// Get configurations for sandbox jobs
func (r *SandboxJobConfigurationService) Get(ctx context.Context, query SandboxJobConfigurationGetParams, opts ...option.RequestOption) (res *[]SandboxJobConfiguration, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "sandbox/jobs/configuration"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Update configurations for sandbox jobs
func (r *SandboxJobConfigurationService) Update(ctx context.Context, params SandboxJobConfigurationUpdateParams, opts ...option.RequestOption) (res *SandboxJobConfiguration, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "sandbox/jobs/configuration"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

type SandboxJobConfiguration struct {
	CompletionStatus SandboxJobConfigurationCompletionStatus `json:"completion_status" api:"required"`
	Type             SandboxJobConfigurationType             `json:"type" api:"required"`
	JSON             sandboxJobConfigurationJSON             `json:"-"`
}

// sandboxJobConfigurationJSON contains the JSON metadata for the struct
// [SandboxJobConfiguration]
type sandboxJobConfigurationJSON struct {
	CompletionStatus apijson.Field
	Type             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SandboxJobConfiguration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r sandboxJobConfigurationJSON) RawJSON() string {
	return r.raw
}

type SandboxJobConfigurationCompletionStatus string

const (
	SandboxJobConfigurationCompletionStatusComplete         SandboxJobConfigurationCompletionStatus = "complete"
	SandboxJobConfigurationCompletionStatusReauthError      SandboxJobConfigurationCompletionStatus = "reauth_error"
	SandboxJobConfigurationCompletionStatusPermissionsError SandboxJobConfigurationCompletionStatus = "permissions_error"
	SandboxJobConfigurationCompletionStatusError            SandboxJobConfigurationCompletionStatus = "error"
)

func (r SandboxJobConfigurationCompletionStatus) IsKnown() bool {
	switch r {
	case SandboxJobConfigurationCompletionStatusComplete, SandboxJobConfigurationCompletionStatusReauthError, SandboxJobConfigurationCompletionStatusPermissionsError, SandboxJobConfigurationCompletionStatusError:
		return true
	}
	return false
}

type SandboxJobConfigurationType string

const (
	SandboxJobConfigurationTypeDataSyncAll SandboxJobConfigurationType = "data_sync_all"
)

func (r SandboxJobConfigurationType) IsKnown() bool {
	switch r {
	case SandboxJobConfigurationTypeDataSyncAll:
		return true
	}
	return false
}

type SandboxJobConfigurationGetParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

// URLQuery serializes [SandboxJobConfigurationGetParams]'s query parameters as
// `url.Values`.
func (r SandboxJobConfigurationGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SandboxJobConfigurationUpdateParams struct {
	CompletionStatus param.Field[SandboxJobConfigurationUpdateParamsCompletionStatus] `json:"completion_status" api:"required"`
	Type             param.Field[SandboxJobConfigurationUpdateParamsType]             `json:"type" api:"required"`
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

func (r SandboxJobConfigurationUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [SandboxJobConfigurationUpdateParams]'s query parameters as
// `url.Values`.
func (r SandboxJobConfigurationUpdateParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SandboxJobConfigurationUpdateParamsCompletionStatus string

const (
	SandboxJobConfigurationUpdateParamsCompletionStatusComplete         SandboxJobConfigurationUpdateParamsCompletionStatus = "complete"
	SandboxJobConfigurationUpdateParamsCompletionStatusReauthError      SandboxJobConfigurationUpdateParamsCompletionStatus = "reauth_error"
	SandboxJobConfigurationUpdateParamsCompletionStatusPermissionsError SandboxJobConfigurationUpdateParamsCompletionStatus = "permissions_error"
	SandboxJobConfigurationUpdateParamsCompletionStatusError            SandboxJobConfigurationUpdateParamsCompletionStatus = "error"
)

func (r SandboxJobConfigurationUpdateParamsCompletionStatus) IsKnown() bool {
	switch r {
	case SandboxJobConfigurationUpdateParamsCompletionStatusComplete, SandboxJobConfigurationUpdateParamsCompletionStatusReauthError, SandboxJobConfigurationUpdateParamsCompletionStatusPermissionsError, SandboxJobConfigurationUpdateParamsCompletionStatusError:
		return true
	}
	return false
}

type SandboxJobConfigurationUpdateParamsType string

const (
	SandboxJobConfigurationUpdateParamsTypeDataSyncAll SandboxJobConfigurationUpdateParamsType = "data_sync_all"
)

func (r SandboxJobConfigurationUpdateParamsType) IsKnown() bool {
	switch r {
	case SandboxJobConfigurationUpdateParamsTypeDataSyncAll:
		return true
	}
	return false
}
