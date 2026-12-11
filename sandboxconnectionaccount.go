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
	"github.com/Finch-API/finch-api-go/v2/shared"
)

// SandboxConnectionAccountService contains methods and other services that help
// with interacting with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSandboxConnectionAccountService] method instead.
type SandboxConnectionAccountService struct {
	Options []option.RequestOption
}

// NewSandboxConnectionAccountService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewSandboxConnectionAccountService(opts ...option.RequestOption) (r *SandboxConnectionAccountService) {
	r = &SandboxConnectionAccountService{}
	r.Options = opts
	return
}

// Create a new account for an existing connection (company/provider pair)
func (r *SandboxConnectionAccountService) New(ctx context.Context, body SandboxConnectionAccountNewParams, opts ...option.RequestOption) (res *SandboxConnectionAccountNewResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBasicAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "sandbox/connections/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Update an existing sandbox account. Change the connection status to understand
// how the Finch API responds.
func (r *SandboxConnectionAccountService) Update(ctx context.Context, params SandboxConnectionAccountUpdateParams, opts ...option.RequestOption) (res *SandboxConnectionAccountUpdateResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "sandbox/connections/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

type SandboxConnectionAccountNewResponse struct {
	AccessToken string `json:"access_token" api:"required" format:"uuid"`
	// [DEPRECATED] Use `connection_id` to associate a connection with an access token
	//
	// Deprecated: deprecated
	AccountID          string                                                `json:"account_id" api:"required" format:"uuid"`
	AuthenticationType SandboxConnectionAccountNewResponseAuthenticationType `json:"authentication_type" api:"required"`
	// The Finch UUID of the company associated with the `access_token`.
	CompanyID string `json:"company_id" api:"required" format:"uuid"`
	// The ID of the new connection
	ConnectionID string `json:"connection_id" api:"required" format:"uuid"`
	// The ID of the entity for this connection
	EntityID string   `json:"entity_id" api:"required" format:"uuid"`
	Products []string `json:"products" api:"required"`
	// The ID of the provider associated with the `access_token`
	ProviderID string                                  `json:"provider_id" api:"required"`
	JSON       sandboxConnectionAccountNewResponseJSON `json:"-"`
}

// sandboxConnectionAccountNewResponseJSON contains the JSON metadata for the
// struct [SandboxConnectionAccountNewResponse]
type sandboxConnectionAccountNewResponseJSON struct {
	AccessToken        apijson.Field
	AccountID          apijson.Field
	AuthenticationType apijson.Field
	CompanyID          apijson.Field
	ConnectionID       apijson.Field
	EntityID           apijson.Field
	Products           apijson.Field
	ProviderID         apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *SandboxConnectionAccountNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r sandboxConnectionAccountNewResponseJSON) RawJSON() string {
	return r.raw
}

type SandboxConnectionAccountNewResponseAuthenticationType string

const (
	SandboxConnectionAccountNewResponseAuthenticationTypeAPIToken   SandboxConnectionAccountNewResponseAuthenticationType = "api_token"
	SandboxConnectionAccountNewResponseAuthenticationTypeAssisted   SandboxConnectionAccountNewResponseAuthenticationType = "assisted"
	SandboxConnectionAccountNewResponseAuthenticationTypeCredential SandboxConnectionAccountNewResponseAuthenticationType = "credential"
	SandboxConnectionAccountNewResponseAuthenticationTypeOAuth      SandboxConnectionAccountNewResponseAuthenticationType = "oauth"
)

func (r SandboxConnectionAccountNewResponseAuthenticationType) IsKnown() bool {
	switch r {
	case SandboxConnectionAccountNewResponseAuthenticationTypeAPIToken, SandboxConnectionAccountNewResponseAuthenticationTypeAssisted, SandboxConnectionAccountNewResponseAuthenticationTypeCredential, SandboxConnectionAccountNewResponseAuthenticationTypeOAuth:
		return true
	}
	return false
}

type SandboxConnectionAccountUpdateResponse struct {
	// [DEPRECATED] Use `connection_id` to associate a connection with an access token
	//
	// Deprecated: deprecated
	AccountID          string                                                   `json:"account_id" api:"required" format:"uuid"`
	AuthenticationType SandboxConnectionAccountUpdateResponseAuthenticationType `json:"authentication_type" api:"required"`
	// The Finch UUID of the company associated with the `access_token`.
	CompanyID string `json:"company_id" api:"required" format:"uuid"`
	// The ID of the new connection
	ConnectionID string `json:"connection_id" api:"required" format:"uuid"`
	// The ID of the entity whose status was updated
	EntityID string   `json:"entity_id" api:"required" format:"uuid"`
	Products []string `json:"products" api:"required"`
	// The ID of the provider associated with the `access_token`
	ProviderID string                                     `json:"provider_id" api:"required"`
	JSON       sandboxConnectionAccountUpdateResponseJSON `json:"-"`
}

// sandboxConnectionAccountUpdateResponseJSON contains the JSON metadata for the
// struct [SandboxConnectionAccountUpdateResponse]
type sandboxConnectionAccountUpdateResponseJSON struct {
	AccountID          apijson.Field
	AuthenticationType apijson.Field
	CompanyID          apijson.Field
	ConnectionID       apijson.Field
	EntityID           apijson.Field
	Products           apijson.Field
	ProviderID         apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *SandboxConnectionAccountUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r sandboxConnectionAccountUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type SandboxConnectionAccountUpdateResponseAuthenticationType string

const (
	SandboxConnectionAccountUpdateResponseAuthenticationTypeAPIToken   SandboxConnectionAccountUpdateResponseAuthenticationType = "api_token"
	SandboxConnectionAccountUpdateResponseAuthenticationTypeAssisted   SandboxConnectionAccountUpdateResponseAuthenticationType = "assisted"
	SandboxConnectionAccountUpdateResponseAuthenticationTypeCredential SandboxConnectionAccountUpdateResponseAuthenticationType = "credential"
	SandboxConnectionAccountUpdateResponseAuthenticationTypeOAuth      SandboxConnectionAccountUpdateResponseAuthenticationType = "oauth"
)

func (r SandboxConnectionAccountUpdateResponseAuthenticationType) IsKnown() bool {
	switch r {
	case SandboxConnectionAccountUpdateResponseAuthenticationTypeAPIToken, SandboxConnectionAccountUpdateResponseAuthenticationTypeAssisted, SandboxConnectionAccountUpdateResponseAuthenticationTypeCredential, SandboxConnectionAccountUpdateResponseAuthenticationTypeOAuth:
		return true
	}
	return false
}

type SandboxConnectionAccountNewParams struct {
	CompanyID param.Field[string] `json:"company_id" api:"required" format:"uuid"`
	// The provider associated with the `access_token`
	ProviderID         param.Field[string]                                              `json:"provider_id" api:"required"`
	AuthenticationType param.Field[SandboxConnectionAccountNewParamsAuthenticationType] `json:"authentication_type"`
	// Optional, defaults to Organization products (`company`, `directory`,
	// `employment`, `individual`)
	Products param.Field[[]string] `json:"products"`
}

func (r SandboxConnectionAccountNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SandboxConnectionAccountNewParamsAuthenticationType string

const (
	SandboxConnectionAccountNewParamsAuthenticationTypeAPIToken   SandboxConnectionAccountNewParamsAuthenticationType = "api_token"
	SandboxConnectionAccountNewParamsAuthenticationTypeAssisted   SandboxConnectionAccountNewParamsAuthenticationType = "assisted"
	SandboxConnectionAccountNewParamsAuthenticationTypeCredential SandboxConnectionAccountNewParamsAuthenticationType = "credential"
	SandboxConnectionAccountNewParamsAuthenticationTypeOAuth      SandboxConnectionAccountNewParamsAuthenticationType = "oauth"
)

func (r SandboxConnectionAccountNewParamsAuthenticationType) IsKnown() bool {
	switch r {
	case SandboxConnectionAccountNewParamsAuthenticationTypeAPIToken, SandboxConnectionAccountNewParamsAuthenticationTypeAssisted, SandboxConnectionAccountNewParamsAuthenticationTypeCredential, SandboxConnectionAccountNewParamsAuthenticationTypeOAuth:
		return true
	}
	return false
}

type SandboxConnectionAccountUpdateParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs        param.Field[[]string]                    `query:"entity_ids" format:"uuid"`
	ConnectionStatus param.Field[shared.ConnectionStatusType] `json:"connection_status"`
}

func (r SandboxConnectionAccountUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [SandboxConnectionAccountUpdateParams]'s query parameters as
// `url.Values`.
func (r SandboxConnectionAccountUpdateParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
