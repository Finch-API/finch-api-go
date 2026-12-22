// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package finchgo

import (
	"context"
	"net/http"
	"reflect"
	"slices"

	"github.com/Finch-API/finch-api-go/v2/internal/apijson"
	"github.com/Finch-API/finch-api-go/v2/internal/param"
	"github.com/Finch-API/finch-api-go/v2/internal/requestconfig"
	"github.com/Finch-API/finch-api-go/v2/option"
	"github.com/Finch-API/finch-api-go/v2/shared"
	"github.com/tidwall/gjson"
)

// AccountService contains methods and other services that help with interacting
// with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountService] method instead.
type AccountService struct {
	Options []option.RequestOption
}

// NewAccountService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAccountService(opts ...option.RequestOption) (r *AccountService) {
	r = &AccountService{}
	r.Options = opts
	return
}

// Disconnect one or more `access_token`s from your application.
func (r *AccountService) Disconnect(ctx context.Context, opts ...option.RequestOption) (res *DisconnectResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "disconnect"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Disconnect entity(s) from a connection without affecting other entities
// associated with the same connection.
func (r *AccountService) DisconnectEntity(ctx context.Context, body AccountDisconnectEntityParams, opts ...option.RequestOption) (res *DisconnectEntityResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "disconnect-entity"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Read account information associated with an `access_token`
func (r *AccountService) Introspect(ctx context.Context, opts ...option.RequestOption) (res *Introspection, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "introspect"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type DisconnectEntityResponse struct {
	// If the request is successful, Finch will return "success" (HTTP 200 status).
	Status string                       `json:"status" api:"required"`
	JSON   disconnectEntityResponseJSON `json:"-"`
}

// disconnectEntityResponseJSON contains the JSON metadata for the struct
// [DisconnectEntityResponse]
type disconnectEntityResponseJSON struct {
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisconnectEntityResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disconnectEntityResponseJSON) RawJSON() string {
	return r.raw
}

type DisconnectResponse struct {
	// If the request is successful, Finch will return "success" (HTTP 200 status).
	Status string                 `json:"status" api:"required"`
	JSON   disconnectResponseJSON `json:"-"`
}

// disconnectResponseJSON contains the JSON metadata for the struct
// [DisconnectResponse]
type disconnectResponseJSON struct {
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisconnectResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disconnectResponseJSON) RawJSON() string {
	return r.raw
}

type Introspection struct {
	// The Finch UUID of the token being introspected
	ID string `json:"id" api:"required"`
	// The client ID of the application associated with the `access_token`
	ClientID string `json:"client_id" api:"required"`
	// The type of application associated with a token.
	ClientType IntrospectionClientType `json:"client_type" api:"required"`
	// The Finch UUID of the connection associated with the `access_token`
	ConnectionID     string                        `json:"connection_id" api:"required"`
	ConnectionStatus IntrospectionConnectionStatus `json:"connection_status" api:"required"`
	// The type of the connection associated with the token.
	//
	// - `provider` - connection to an external provider
	// - `finch` - finch-generated data.
	ConnectionType IntrospectionConnectionType `json:"connection_type" api:"required"`
	// An array of the authorized products associated with the `access_token`.
	Products []string `json:"products" api:"required"`
	// The ID of the provider associated with the `access_token`.
	ProviderID string `json:"provider_id" api:"required"`
	// The version of the provider associated with the `access_token`, when the
	// provider has more than one. For `adp_workforce_now`: `next_gen` (ADP Workforce
	// Now Cloud) or `current_gen` (classic ADP Workforce Now). `null` for every other
	// provider.
	ProviderVersion IntrospectionProviderVersion `json:"provider_version" api:"required,nullable"`
	// [DEPRECATED] Use `connection_id` to associate tokens with a Finch connection
	// instead of this account ID
	//
	// Deprecated: deprecated
	AccountID             string                              `json:"account_id" api:"nullable"`
	AuthenticationMethods []IntrospectionAuthenticationMethod `json:"authentication_methods"`
	// The Finch UUID of the company associated with the `access_token`.
	CompanyID string `json:"company_id" api:"nullable"`
	// The email of your customer you provided to Finch when a connect session was
	// created for this connection
	CustomerEmail string `json:"customer_email" api:"nullable"`
	// The ID of your customer you provided to Finch when a connect session was created
	// for this connection
	CustomerID string `json:"customer_id" api:"nullable"`
	// The name of your customer you provided to Finch when a connect session was
	// created for this connection
	CustomerName string `json:"customer_name" api:"nullable"`
	// Array of detailed entity information for each connected account in multi-account
	// mode
	Entities []IntrospectionEntity `json:"entities"`
	// Whether the connection associated with the `access_token` uses the Assisted
	// Connect Flow. (`true` if using Assisted Connect, `false` if connection is
	// automated)
	Manual bool `json:"manual"`
	// [DEPRECATED] Use `provider_id` to identify the provider instead of this payroll
	// provider ID.
	//
	// Deprecated: deprecated
	PayrollProviderID string `json:"payroll_provider_id"`
	// The account username used for login associated with the `access_token`.
	Username string            `json:"username" api:"nullable"`
	JSON     introspectionJSON `json:"-"`
}

// introspectionJSON contains the JSON metadata for the struct [Introspection]
type introspectionJSON struct {
	ID                    apijson.Field
	ClientID              apijson.Field
	ClientType            apijson.Field
	ConnectionID          apijson.Field
	ConnectionStatus      apijson.Field
	ConnectionType        apijson.Field
	Products              apijson.Field
	ProviderID            apijson.Field
	ProviderVersion       apijson.Field
	AccountID             apijson.Field
	AuthenticationMethods apijson.Field
	CompanyID             apijson.Field
	CustomerEmail         apijson.Field
	CustomerID            apijson.Field
	CustomerName          apijson.Field
	Entities              apijson.Field
	Manual                apijson.Field
	PayrollProviderID     apijson.Field
	Username              apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *Introspection) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r introspectionJSON) RawJSON() string {
	return r.raw
}

// The type of application associated with a token.
type IntrospectionClientType string

const (
	IntrospectionClientTypeDevelopment IntrospectionClientType = "development"
	IntrospectionClientTypeProduction  IntrospectionClientType = "production"
	IntrospectionClientTypeSandbox     IntrospectionClientType = "sandbox"
)

func (r IntrospectionClientType) IsKnown() bool {
	switch r {
	case IntrospectionClientTypeDevelopment, IntrospectionClientTypeProduction, IntrospectionClientTypeSandbox:
		return true
	}
	return false
}

type IntrospectionConnectionStatus struct {
	Status shared.ConnectionStatusType `json:"status" api:"required"`
	// The datetime when the connection was last successfully synced
	LastSuccessfulSync IntrospectionConnectionStatusLastSuccessfulSyncUnion `json:"last_successful_sync" api:"nullable" format:"date-time"`
	Message            string                                               `json:"message"`
	JSON               introspectionConnectionStatusJSON                    `json:"-"`
}

// introspectionConnectionStatusJSON contains the JSON metadata for the struct
// [IntrospectionConnectionStatus]
type introspectionConnectionStatusJSON struct {
	Status             apijson.Field
	LastSuccessfulSync apijson.Field
	Message            apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *IntrospectionConnectionStatus) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r introspectionConnectionStatusJSON) RawJSON() string {
	return r.raw
}

// The datetime when the connection was last successfully synced
//
// Union satisfied by [shared.UnionTime] or [shared.UnionString].
type IntrospectionConnectionStatusLastSuccessfulSyncUnion interface {
	ImplementsIntrospectionConnectionStatusLastSuccessfulSyncUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*IntrospectionConnectionStatusLastSuccessfulSyncUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
	)
}

// The type of the connection associated with the token.
//
// - `provider` - connection to an external provider
// - `finch` - finch-generated data.
type IntrospectionConnectionType string

const (
	IntrospectionConnectionTypeFinch    IntrospectionConnectionType = "finch"
	IntrospectionConnectionTypeProvider IntrospectionConnectionType = "provider"
)

func (r IntrospectionConnectionType) IsKnown() bool {
	switch r {
	case IntrospectionConnectionTypeFinch, IntrospectionConnectionTypeProvider:
		return true
	}
	return false
}

// The version of the provider associated with the `access_token`, when the
// provider has more than one. For `adp_workforce_now`: `next_gen` (ADP Workforce
// Now Cloud) or `current_gen` (classic ADP Workforce Now). `null` for every other
// provider.
type IntrospectionProviderVersion string

const (
	IntrospectionProviderVersionNextGen    IntrospectionProviderVersion = "next_gen"
	IntrospectionProviderVersionCurrentGen IntrospectionProviderVersion = "current_gen"
)

func (r IntrospectionProviderVersion) IsKnown() bool {
	switch r {
	case IntrospectionProviderVersionNextGen, IntrospectionProviderVersionCurrentGen:
		return true
	}
	return false
}

type IntrospectionAuthenticationMethod struct {
	// The type of authentication method
	Type             IntrospectionAuthenticationMethodsType             `json:"type" api:"required"`
	ConnectionStatus IntrospectionAuthenticationMethodsConnectionStatus `json:"connection_status"`
	// An array of the authorized products associated with the `access_token`
	Products []string                              `json:"products"`
	JSON     introspectionAuthenticationMethodJSON `json:"-"`
}

// introspectionAuthenticationMethodJSON contains the JSON metadata for the struct
// [IntrospectionAuthenticationMethod]
type introspectionAuthenticationMethodJSON struct {
	Type             apijson.Field
	ConnectionStatus apijson.Field
	Products         apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IntrospectionAuthenticationMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r introspectionAuthenticationMethodJSON) RawJSON() string {
	return r.raw
}

// The type of authentication method
type IntrospectionAuthenticationMethodsType string

const (
	IntrospectionAuthenticationMethodsTypeAssisted      IntrospectionAuthenticationMethodsType = "assisted"
	IntrospectionAuthenticationMethodsTypeCredential    IntrospectionAuthenticationMethodsType = "credential"
	IntrospectionAuthenticationMethodsTypeAPIToken      IntrospectionAuthenticationMethodsType = "api_token"
	IntrospectionAuthenticationMethodsTypeAPICredential IntrospectionAuthenticationMethodsType = "api_credential"
	IntrospectionAuthenticationMethodsTypeOAuth         IntrospectionAuthenticationMethodsType = "oauth"
)

func (r IntrospectionAuthenticationMethodsType) IsKnown() bool {
	switch r {
	case IntrospectionAuthenticationMethodsTypeAssisted, IntrospectionAuthenticationMethodsTypeCredential, IntrospectionAuthenticationMethodsTypeAPIToken, IntrospectionAuthenticationMethodsTypeAPICredential, IntrospectionAuthenticationMethodsTypeOAuth:
		return true
	}
	return false
}

type IntrospectionAuthenticationMethodsConnectionStatus struct {
	Status shared.ConnectionStatusType `json:"status" api:"required"`
	// The datetime when the connection was last successfully synced
	LastSuccessfulSync IntrospectionAuthenticationMethodsConnectionStatusLastSuccessfulSyncUnion `json:"last_successful_sync" api:"nullable" format:"date-time"`
	Message            string                                                                    `json:"message"`
	JSON               introspectionAuthenticationMethodsConnectionStatusJSON                    `json:"-"`
}

// introspectionAuthenticationMethodsConnectionStatusJSON contains the JSON
// metadata for the struct [IntrospectionAuthenticationMethodsConnectionStatus]
type introspectionAuthenticationMethodsConnectionStatusJSON struct {
	Status             apijson.Field
	LastSuccessfulSync apijson.Field
	Message            apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *IntrospectionAuthenticationMethodsConnectionStatus) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r introspectionAuthenticationMethodsConnectionStatusJSON) RawJSON() string {
	return r.raw
}

// The datetime when the connection was last successfully synced
//
// Union satisfied by [shared.UnionTime] or [shared.UnionString].
type IntrospectionAuthenticationMethodsConnectionStatusLastSuccessfulSyncUnion interface {
	ImplementsIntrospectionAuthenticationMethodsConnectionStatusLastSuccessfulSyncUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*IntrospectionAuthenticationMethodsConnectionStatusLastSuccessfulSyncUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
	)
}

type IntrospectionEntity struct {
	// The connection account ID for this entity
	ID string `json:"id" api:"required" format:"uuid"`
	// The name of the entity (payroll provider company name)
	Name string `json:"name" api:"required,nullable"`
	// The source ID of the entity
	SourceID string `json:"source_id" api:"required,nullable"`
	// The status of the entity connection
	Status IntrospectionEntitiesStatus `json:"status" api:"required"`
	JSON   introspectionEntityJSON     `json:"-"`
}

// introspectionEntityJSON contains the JSON metadata for the struct
// [IntrospectionEntity]
type introspectionEntityJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	SourceID    apijson.Field
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IntrospectionEntity) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r introspectionEntityJSON) RawJSON() string {
	return r.raw
}

// The status of the entity connection
type IntrospectionEntitiesStatus string

const (
	IntrospectionEntitiesStatusPending             IntrospectionEntitiesStatus = "pending"
	IntrospectionEntitiesStatusProcessing          IntrospectionEntitiesStatus = "processing"
	IntrospectionEntitiesStatusConnected           IntrospectionEntitiesStatus = "connected"
	IntrospectionEntitiesStatusErrorNoAccountSetup IntrospectionEntitiesStatus = "error_no_account_setup"
	IntrospectionEntitiesStatusErrorPermissions    IntrospectionEntitiesStatus = "error_permissions"
	IntrospectionEntitiesStatusReauth              IntrospectionEntitiesStatus = "reauth"
	IntrospectionEntitiesStatusDisconnected        IntrospectionEntitiesStatus = "disconnected"
)

func (r IntrospectionEntitiesStatus) IsKnown() bool {
	switch r {
	case IntrospectionEntitiesStatusPending, IntrospectionEntitiesStatusProcessing, IntrospectionEntitiesStatusConnected, IntrospectionEntitiesStatusErrorNoAccountSetup, IntrospectionEntitiesStatusErrorPermissions, IntrospectionEntitiesStatusReauth, IntrospectionEntitiesStatusDisconnected:
		return true
	}
	return false
}

type AccountDisconnectEntityParams struct {
	// Array of entity UUIDs to disconnect. At least one entity ID must be provided.
	EntityIDs param.Field[[]string] `json:"entity_ids" api:"required" format:"uuid"`
}

func (r AccountDisconnectEntityParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
