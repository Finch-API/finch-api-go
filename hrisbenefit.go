// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package finchgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/Finch-API/finch-api-go/v2/internal/apijson"
	"github.com/Finch-API/finch-api-go/v2/internal/apiquery"
	"github.com/Finch-API/finch-api-go/v2/internal/param"
	"github.com/Finch-API/finch-api-go/v2/internal/requestconfig"
	"github.com/Finch-API/finch-api-go/v2/option"
	"github.com/Finch-API/finch-api-go/v2/packages/pagination"
	"github.com/Finch-API/finch-api-go/v2/shared"
)

// HRISBenefitService contains methods and other services that help with
// interacting with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewHRISBenefitService] method instead.
type HRISBenefitService struct {
	Options     []option.RequestOption
	Individuals *HRISBenefitIndividualService
}

// NewHRISBenefitService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewHRISBenefitService(opts ...option.RequestOption) (r *HRISBenefitService) {
	r = &HRISBenefitService{}
	r.Options = opts
	r.Individuals = NewHRISBenefitIndividualService(opts...)
	return
}

// Creates a new company-wide deduction or contribution. Please use the
// `/providers` endpoint to view available types for each provider.
func (r *HRISBenefitService) New(ctx context.Context, params HRISBenefitNewParams, opts ...option.RequestOption) (res *CreateCompanyBenefitsResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "employer/benefits"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Lists deductions and contributions information for a given item
func (r *HRISBenefitService) Get(ctx context.Context, benefitID string, query HRISBenefitGetParams, opts ...option.RequestOption) (res *CompanyBenefit, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if benefitID == "" {
		err = errors.New("missing required benefit_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("employer/benefits/%s", benefitID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Updates an existing company-wide deduction or contribution
func (r *HRISBenefitService) Update(ctx context.Context, benefitID string, params HRISBenefitUpdateParams, opts ...option.RequestOption) (res *UpdateCompanyBenefitResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if benefitID == "" {
		err = errors.New("missing required benefit_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("employer/benefits/%s", benefitID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List all company-wide deductions and contributions.
func (r *HRISBenefitService) List(ctx context.Context, query HRISBenefitListParams, opts ...option.RequestOption) (res *pagination.SinglePage[CompanyBenefit], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "employer/benefits"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List all company-wide deductions and contributions.
func (r *HRISBenefitService) ListAutoPaging(ctx context.Context, query HRISBenefitListParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[CompanyBenefit] {
	return pagination.NewSinglePageAutoPager(r.List(ctx, query, opts...))
}

// Get deductions metadata
func (r *HRISBenefitService) ListSupportedBenefits(ctx context.Context, query HRISBenefitListSupportedBenefitsParams, opts ...option.RequestOption) (res *pagination.SinglePage[SupportedBenefit], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "employer/benefits/meta"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Get deductions metadata
func (r *HRISBenefitService) ListSupportedBenefitsAutoPaging(ctx context.Context, query HRISBenefitListSupportedBenefitsParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[SupportedBenefit] {
	return pagination.NewSinglePageAutoPager(r.ListSupportedBenefits(ctx, query, opts...))
}

// Register existing benefits from the customer on the provider, on Finch's end.
// Please use the `/provider` endpoint to view available types for each provider.
func (r *HRISBenefitService) Register(ctx context.Context, params HRISBenefitRegisterParams, opts ...option.RequestOption) (res *RegisterCompanyBenefitResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "employer/benefits/register"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type BenefitFeaturesAndOperations struct {
	SupportedFeatures   SupportedBenefit                 `json:"supported_features"`
	SupportedOperations SupportPerBenefitType            `json:"supported_operations"`
	JSON                benefitFeaturesAndOperationsJSON `json:"-"`
}

// benefitFeaturesAndOperationsJSON contains the JSON metadata for the struct
// [BenefitFeaturesAndOperations]
type benefitFeaturesAndOperationsJSON struct {
	SupportedFeatures   apijson.Field
	SupportedOperations apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *BenefitFeaturesAndOperations) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r benefitFeaturesAndOperationsJSON) RawJSON() string {
	return r.raw
}

// The frequency of the benefit deduction/contribution.
type BenefitFrequency string

const (
	BenefitFrequencyEveryPaycheck BenefitFrequency = "every_paycheck"
	BenefitFrequencyMonthly       BenefitFrequency = "monthly"
	BenefitFrequencyOneTime       BenefitFrequency = "one_time"
)

func (r BenefitFrequency) IsKnown() bool {
	switch r {
	case BenefitFrequencyEveryPaycheck, BenefitFrequencyMonthly, BenefitFrequencyOneTime:
		return true
	}
	return false
}

// Type of benefit.
type BenefitType string

const (
	BenefitType_457             BenefitType = "457"
	BenefitType_401k            BenefitType = "401k"
	BenefitType_401kRoth        BenefitType = "401k_roth"
	BenefitType_401kLoan        BenefitType = "401k_loan"
	BenefitType_403b            BenefitType = "403b"
	BenefitType_403bRoth        BenefitType = "403b_roth"
	BenefitType_457Roth         BenefitType = "457_roth"
	BenefitTypeCommuter         BenefitType = "commuter"
	BenefitTypeCustomPostTax    BenefitType = "custom_post_tax"
	BenefitTypeCustomPreTax     BenefitType = "custom_pre_tax"
	BenefitTypeFsaDependentCare BenefitType = "fsa_dependent_care"
	BenefitTypeFsaMedical       BenefitType = "fsa_medical"
	BenefitTypeHsaPost          BenefitType = "hsa_post"
	BenefitTypeHsaPre           BenefitType = "hsa_pre"
	BenefitTypeS125Dental       BenefitType = "s125_dental"
	BenefitTypeS125Medical      BenefitType = "s125_medical"
	BenefitTypeS125Vision       BenefitType = "s125_vision"
	BenefitTypeSimple           BenefitType = "simple"
	BenefitTypeSimpleIRA        BenefitType = "simple_ira"
)

func (r BenefitType) IsKnown() bool {
	switch r {
	case BenefitType_457, BenefitType_401k, BenefitType_401kRoth, BenefitType_401kLoan, BenefitType_403b, BenefitType_403bRoth, BenefitType_457Roth, BenefitTypeCommuter, BenefitTypeCustomPostTax, BenefitTypeCustomPreTax, BenefitTypeFsaDependentCare, BenefitTypeFsaMedical, BenefitTypeHsaPost, BenefitTypeHsaPre, BenefitTypeS125Dental, BenefitTypeS125Medical, BenefitTypeS125Vision, BenefitTypeSimple, BenefitTypeSimpleIRA:
		return true
	}
	return false
}

// Each benefit type and their supported features. If the benefit type is not
// supported, the property will be null
type BenefitsSupport struct {
	Commuter         BenefitFeaturesAndOperations            `json:"commuter" api:"nullable"`
	CustomPostTax    BenefitFeaturesAndOperations            `json:"custom_post_tax" api:"nullable"`
	CustomPreTax     BenefitFeaturesAndOperations            `json:"custom_pre_tax" api:"nullable"`
	FsaDependentCare BenefitFeaturesAndOperations            `json:"fsa_dependent_care" api:"nullable"`
	FsaMedical       BenefitFeaturesAndOperations            `json:"fsa_medical" api:"nullable"`
	HsaPost          BenefitFeaturesAndOperations            `json:"hsa_post" api:"nullable"`
	HsaPre           BenefitFeaturesAndOperations            `json:"hsa_pre" api:"nullable"`
	S125Dental       BenefitFeaturesAndOperations            `json:"s125_dental" api:"nullable"`
	S125Medical      BenefitFeaturesAndOperations            `json:"s125_medical" api:"nullable"`
	S125Vision       BenefitFeaturesAndOperations            `json:"s125_vision" api:"nullable"`
	Simple           BenefitFeaturesAndOperations            `json:"simple" api:"nullable"`
	SimpleIRA        BenefitFeaturesAndOperations            `json:"simple_ira" api:"nullable"`
	ExtraFields      map[string]BenefitFeaturesAndOperations `json:"-" api:"extrafields"`
	JSON             benefitsSupportJSON                     `json:"-"`
}

// benefitsSupportJSON contains the JSON metadata for the struct [BenefitsSupport]
type benefitsSupportJSON struct {
	Commuter         apijson.Field
	CustomPostTax    apijson.Field
	CustomPreTax     apijson.Field
	FsaDependentCare apijson.Field
	FsaMedical       apijson.Field
	HsaPost          apijson.Field
	HsaPre           apijson.Field
	S125Dental       apijson.Field
	S125Medical      apijson.Field
	S125Vision       apijson.Field
	Simple           apijson.Field
	SimpleIRA        apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *BenefitsSupport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r benefitsSupportJSON) RawJSON() string {
	return r.raw
}

type CompanyBenefit struct {
	// The id of the benefit.
	BenefitID   string `json:"benefit_id" api:"required" format:"uuid"`
	Description string `json:"description" api:"required,nullable"`
	// The frequency of the benefit deduction/contribution.
	Frequency BenefitFrequency `json:"frequency" api:"required,nullable"`
	// Type of benefit.
	Type BenefitType `json:"type" api:"required,nullable"`
	// The company match for this benefit.
	CompanyContribution CompanyBenefitCompanyContribution `json:"company_contribution" api:"nullable"`
	JSON                companyBenefitJSON                `json:"-"`
}

// companyBenefitJSON contains the JSON metadata for the struct [CompanyBenefit]
type companyBenefitJSON struct {
	BenefitID           apijson.Field
	Description         apijson.Field
	Frequency           apijson.Field
	Type                apijson.Field
	CompanyContribution apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CompanyBenefit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r companyBenefitJSON) RawJSON() string {
	return r.raw
}

// The company match for this benefit.
type CompanyBenefitCompanyContribution struct {
	// Company match type. Supported values: "match" (a formula with tiers) or
	// "percent" (a flat percent of pay).
	Type CompanyBenefitCompanyContributionType `json:"type" api:"required"`
	// Percent of pay in basis points, where 100 = 1%. Required when type=percent. Not
	// used for type=match.
	Amount int64 `json:"amount"`
	// Required when type=match. Not used for type=percent.
	Tiers []CompanyBenefitCompanyContributionTier `json:"tiers"`
	JSON  companyBenefitCompanyContributionJSON   `json:"-"`
}

// companyBenefitCompanyContributionJSON contains the JSON metadata for the struct
// [CompanyBenefitCompanyContribution]
type companyBenefitCompanyContributionJSON struct {
	Type        apijson.Field
	Amount      apijson.Field
	Tiers       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CompanyBenefitCompanyContribution) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r companyBenefitCompanyContributionJSON) RawJSON() string {
	return r.raw
}

// Company match type. Supported values: "match" (a formula with tiers) or
// "percent" (a flat percent of pay).
type CompanyBenefitCompanyContributionType string

const (
	CompanyBenefitCompanyContributionTypeMatch   CompanyBenefitCompanyContributionType = "match"
	CompanyBenefitCompanyContributionTypePercent CompanyBenefitCompanyContributionType = "percent"
)

func (r CompanyBenefitCompanyContributionType) IsKnown() bool {
	switch r {
	case CompanyBenefitCompanyContributionTypeMatch, CompanyBenefitCompanyContributionTypePercent:
		return true
	}
	return false
}

type CompanyBenefitCompanyContributionTier struct {
	Match     int64                                     `json:"match" api:"required"`
	Threshold int64                                     `json:"threshold" api:"required"`
	JSON      companyBenefitCompanyContributionTierJSON `json:"-"`
}

// companyBenefitCompanyContributionTierJSON contains the JSON metadata for the
// struct [CompanyBenefitCompanyContributionTier]
type companyBenefitCompanyContributionTierJSON struct {
	Match       apijson.Field
	Threshold   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CompanyBenefitCompanyContributionTier) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r companyBenefitCompanyContributionTierJSON) RawJSON() string {
	return r.raw
}

type CreateCompanyBenefitsResponse struct {
	// The id of the benefit.
	BenefitID string                            `json:"benefit_id" api:"required" format:"uuid"`
	JobID     string                            `json:"job_id" api:"required" format:"uuid"`
	JSON      createCompanyBenefitsResponseJSON `json:"-"`
}

// createCompanyBenefitsResponseJSON contains the JSON metadata for the struct
// [CreateCompanyBenefitsResponse]
type createCompanyBenefitsResponseJSON struct {
	BenefitID   apijson.Field
	JobID       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreateCompanyBenefitsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r createCompanyBenefitsResponseJSON) RawJSON() string {
	return r.raw
}

type RegisterCompanyBenefitResponse struct {
	// The id of the benefit.
	BenefitID string                             `json:"benefit_id" api:"required" format:"uuid"`
	JobID     string                             `json:"job_id" api:"required" format:"uuid"`
	JSON      registerCompanyBenefitResponseJSON `json:"-"`
}

// registerCompanyBenefitResponseJSON contains the JSON metadata for the struct
// [RegisterCompanyBenefitResponse]
type registerCompanyBenefitResponseJSON struct {
	BenefitID   apijson.Field
	JobID       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegisterCompanyBenefitResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r registerCompanyBenefitResponseJSON) RawJSON() string {
	return r.raw
}

type SupportPerBenefitType struct {
	CompanyBenefits    shared.OperationSupportMatrix `json:"company_benefits"`
	IndividualBenefits shared.OperationSupportMatrix `json:"individual_benefits"`
	JSON               supportPerBenefitTypeJSON     `json:"-"`
}

// supportPerBenefitTypeJSON contains the JSON metadata for the struct
// [SupportPerBenefitType]
type supportPerBenefitTypeJSON struct {
	CompanyBenefits    apijson.Field
	IndividualBenefits apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *SupportPerBenefitType) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r supportPerBenefitTypeJSON) RawJSON() string {
	return r.raw
}

type SupportedBenefit struct {
	// Whether the provider supports an annual maximum for this benefit.
	AnnualMaximum bool `json:"annual_maximum" api:"required,nullable"`
	// Supported contribution types. An empty array indicates contributions are not
	// supported.
	CompanyContribution []SupportedBenefitCompanyContribution `json:"company_contribution" api:"required,nullable"`
	Description         string                                `json:"description" api:"required,nullable"`
	// Supported deduction types. An empty array indicates deductions are not
	// supported.
	EmployeeDeduction []SupportedBenefitEmployeeDeduction `json:"employee_deduction" api:"required,nullable"`
	// The list of frequencies supported by the provider for this benefit
	Frequencies []BenefitFrequency `json:"frequencies" api:"required"`
	// Whether the provider supports catch up for this benefit. This field will only be
	// true for retirement benefits.
	CatchUp bool `json:"catch_up" api:"nullable"`
	// Whether the provider supports HSA contribution limits. Empty if this feature is
	// not supported for the benefit. This array only has values for HSA benefits.
	HsaContributionLimit []SupportedBenefitHsaContributionLimit `json:"hsa_contribution_limit" api:"nullable"`
	JSON                 supportedBenefitJSON                   `json:"-"`
}

// supportedBenefitJSON contains the JSON metadata for the struct
// [SupportedBenefit]
type supportedBenefitJSON struct {
	AnnualMaximum        apijson.Field
	CompanyContribution  apijson.Field
	Description          apijson.Field
	EmployeeDeduction    apijson.Field
	Frequencies          apijson.Field
	CatchUp              apijson.Field
	HsaContributionLimit apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *SupportedBenefit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r supportedBenefitJSON) RawJSON() string {
	return r.raw
}

type SupportedBenefitCompanyContribution string

const (
	SupportedBenefitCompanyContributionFixed   SupportedBenefitCompanyContribution = "fixed"
	SupportedBenefitCompanyContributionPercent SupportedBenefitCompanyContribution = "percent"
	SupportedBenefitCompanyContributionTiered  SupportedBenefitCompanyContribution = "tiered"
)

func (r SupportedBenefitCompanyContribution) IsKnown() bool {
	switch r {
	case SupportedBenefitCompanyContributionFixed, SupportedBenefitCompanyContributionPercent, SupportedBenefitCompanyContributionTiered:
		return true
	}
	return false
}

type SupportedBenefitEmployeeDeduction string

const (
	SupportedBenefitEmployeeDeductionFixed   SupportedBenefitEmployeeDeduction = "fixed"
	SupportedBenefitEmployeeDeductionPercent SupportedBenefitEmployeeDeduction = "percent"
)

func (r SupportedBenefitEmployeeDeduction) IsKnown() bool {
	switch r {
	case SupportedBenefitEmployeeDeductionFixed, SupportedBenefitEmployeeDeductionPercent:
		return true
	}
	return false
}

type SupportedBenefitHsaContributionLimit string

const (
	SupportedBenefitHsaContributionLimitFamily     SupportedBenefitHsaContributionLimit = "family"
	SupportedBenefitHsaContributionLimitIndividual SupportedBenefitHsaContributionLimit = "individual"
)

func (r SupportedBenefitHsaContributionLimit) IsKnown() bool {
	switch r {
	case SupportedBenefitHsaContributionLimitFamily, SupportedBenefitHsaContributionLimitIndividual:
		return true
	}
	return false
}

type UpdateCompanyBenefitResponse struct {
	// The id of the benefit.
	BenefitID string                           `json:"benefit_id" api:"required" format:"uuid"`
	JobID     string                           `json:"job_id" api:"required" format:"uuid"`
	JSON      updateCompanyBenefitResponseJSON `json:"-"`
}

// updateCompanyBenefitResponseJSON contains the JSON metadata for the struct
// [UpdateCompanyBenefitResponse]
type updateCompanyBenefitResponseJSON struct {
	BenefitID   apijson.Field
	JobID       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *UpdateCompanyBenefitResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r updateCompanyBenefitResponseJSON) RawJSON() string {
	return r.raw
}

type HRISBenefitNewParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
	// The company match for this benefit.
	CompanyContribution param.Field[HRISBenefitNewParamsCompanyContribution] `json:"company_contribution"`
	// Name of the benefit as it appears in the provider and pay statements. Recommend
	// limiting this to <30 characters due to limitations in specific providers (e.g.
	// Justworks).
	Description param.Field[string] `json:"description"`
	// The frequency of the benefit deduction/contribution.
	Frequency param.Field[BenefitFrequency] `json:"frequency"`
	// Type of benefit.
	Type param.Field[BenefitType] `json:"type"`
}

func (r HRISBenefitNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [HRISBenefitNewParams]'s query parameters as `url.Values`.
func (r HRISBenefitNewParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The company match for this benefit.
type HRISBenefitNewParamsCompanyContribution struct {
	// Company match type. Supported values: "match" (a formula with tiers) or
	// "percent" (a flat percent of pay).
	Type param.Field[HRISBenefitNewParamsCompanyContributionType] `json:"type" api:"required"`
	// Percent of pay in basis points, where 100 = 1%. Required when type=percent. Not
	// used for type=match.
	Amount param.Field[int64] `json:"amount"`
	// Required when type=match. Not used for type=percent.
	Tiers param.Field[[]HRISBenefitNewParamsCompanyContributionTier] `json:"tiers"`
}

func (r HRISBenefitNewParamsCompanyContribution) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Company match type. Supported values: "match" (a formula with tiers) or
// "percent" (a flat percent of pay).
type HRISBenefitNewParamsCompanyContributionType string

const (
	HRISBenefitNewParamsCompanyContributionTypeMatch   HRISBenefitNewParamsCompanyContributionType = "match"
	HRISBenefitNewParamsCompanyContributionTypePercent HRISBenefitNewParamsCompanyContributionType = "percent"
)

func (r HRISBenefitNewParamsCompanyContributionType) IsKnown() bool {
	switch r {
	case HRISBenefitNewParamsCompanyContributionTypeMatch, HRISBenefitNewParamsCompanyContributionTypePercent:
		return true
	}
	return false
}

type HRISBenefitNewParamsCompanyContributionTier struct {
	Match     param.Field[int64] `json:"match" api:"required"`
	Threshold param.Field[int64] `json:"threshold" api:"required"`
}

func (r HRISBenefitNewParamsCompanyContributionTier) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type HRISBenefitGetParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

// URLQuery serializes [HRISBenefitGetParams]'s query parameters as `url.Values`.
func (r HRISBenefitGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type HRISBenefitUpdateParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
	// Updated name or description.
	Description param.Field[string] `json:"description"`
}

func (r HRISBenefitUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [HRISBenefitUpdateParams]'s query parameters as
// `url.Values`.
func (r HRISBenefitUpdateParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type HRISBenefitListParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

// URLQuery serializes [HRISBenefitListParams]'s query parameters as `url.Values`.
func (r HRISBenefitListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type HRISBenefitListSupportedBenefitsParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

// URLQuery serializes [HRISBenefitListSupportedBenefitsParams]'s query parameters
// as `url.Values`.
func (r HRISBenefitListSupportedBenefitsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type HRISBenefitRegisterParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs   param.Field[[]string] `query:"entity_ids" format:"uuid"`
	Description param.Field[string]   `json:"description"`
	// The frequency of the benefit deduction/contribution.
	Frequency param.Field[BenefitFrequency] `json:"frequency"`
	// Type of benefit.
	Type param.Field[BenefitType] `json:"type"`
}

func (r HRISBenefitRegisterParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [HRISBenefitRegisterParams]'s query parameters as
// `url.Values`.
func (r HRISBenefitRegisterParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
