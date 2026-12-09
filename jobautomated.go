// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package finchgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Finch-API/finch-api-go/v2/internal/apijson"
	"github.com/Finch-API/finch-api-go/v2/internal/apiquery"
	"github.com/Finch-API/finch-api-go/v2/internal/param"
	"github.com/Finch-API/finch-api-go/v2/internal/requestconfig"
	"github.com/Finch-API/finch-api-go/v2/option"
)

// JobAutomatedService contains methods and other services that help with
// interacting with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewJobAutomatedService] method instead.
type JobAutomatedService struct {
	Options []option.RequestOption
}

// NewJobAutomatedService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewJobAutomatedService(opts ...option.RequestOption) (r *JobAutomatedService) {
	r = &JobAutomatedService{}
	r.Options = opts
	return
}

// Enqueue an automated job.
//
// `data_sync_all`: Enqueue a job to re-sync all data for a connection.
// `data_sync_all` has a concurrency limit of 1 job at a time per connection. This
// means that if this endpoint is called while a job is already in progress for
// this connection, Finch will return the `job_id` of the job that is currently in
// progress. Finch allows a fixed window rate limit of 1 forced refresh per hour
// per connection.
//
// `w4_form_employee_sync`: Enqueues a job for sync W-4 data for a particular
// individual, identified by `individual_id`. This feature is currently in beta.
//
// This endpoint is available for _Scale_ tier customers as an add-on. To request
// access to this endpoint, please contact your Finch account manager.
func (r *JobAutomatedService) New(ctx context.Context, params JobAutomatedNewParams, opts ...option.RequestOption) (res *JobAutomatedNewResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "jobs/automated"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get an automated job by `job_id`.
func (r *JobAutomatedService) Get(ctx context.Context, jobID string, query JobAutomatedGetParams, opts ...option.RequestOption) (res *AutomatedAsyncJob, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("jobs/automated/%s", jobID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Get all automated jobs. Automated jobs are completed by a machine. By default,
// jobs are sorted in descending order by submission time. For scheduled jobs such
// as data syncs, only the next scheduled job is shown.
func (r *JobAutomatedService) List(ctx context.Context, query JobAutomatedListParams, opts ...option.RequestOption) (res *JobAutomatedListResponse, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "jobs/automated"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type AutomatedAsyncJob struct {
	// The datetime the job completed.
	CompletedAt time.Time `json:"completed_at" api:"required,nullable" format:"date-time"`
	// The datetime when the job was created. for scheduled jobs, this will be the
	// initial connection time. For ad-hoc jobs, this will be the time the creation
	// request was received.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The id of the job that has been created.
	JobID string `json:"job_id" api:"required" format:"uuid"`
	// The url that can be used to retrieve the job status
	JobURL string `json:"job_url" api:"required"`
	// The input parameters for the job.
	Params AutomatedAsyncJobParams `json:"params" api:"required,nullable"`
	// The datetime a job is scheduled to be run. For scheduled jobs, this datetime can
	// be in the future if the job has not yet been enqueued. For ad-hoc jobs, this
	// field will be null.
	ScheduledAt time.Time `json:"scheduled_at" api:"required,nullable" format:"date-time"`
	// The datetime a job entered into the job queue.
	StartedAt time.Time               `json:"started_at" api:"required,nullable" format:"date-time"`
	Status    AutomatedAsyncJobStatus `json:"status" api:"required"`
	// The type of automated job
	Type AutomatedAsyncJobType `json:"type" api:"required"`
	JSON automatedAsyncJobJSON `json:"-"`
}

// automatedAsyncJobJSON contains the JSON metadata for the struct
// [AutomatedAsyncJob]
type automatedAsyncJobJSON struct {
	CompletedAt apijson.Field
	CreatedAt   apijson.Field
	JobID       apijson.Field
	JobURL      apijson.Field
	Params      apijson.Field
	ScheduledAt apijson.Field
	StartedAt   apijson.Field
	Status      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AutomatedAsyncJob) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r automatedAsyncJobJSON) RawJSON() string {
	return r.raw
}

// The input parameters for the job.
type AutomatedAsyncJobParams struct {
	// The ID of the individual that the job was completed for.
	IndividualID string                      `json:"individual_id"`
	JSON         automatedAsyncJobParamsJSON `json:"-"`
}

// automatedAsyncJobParamsJSON contains the JSON metadata for the struct
// [AutomatedAsyncJobParams]
type automatedAsyncJobParamsJSON struct {
	IndividualID apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *AutomatedAsyncJobParams) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r automatedAsyncJobParamsJSON) RawJSON() string {
	return r.raw
}

type AutomatedAsyncJobStatus string

const (
	AutomatedAsyncJobStatusPending          AutomatedAsyncJobStatus = "pending"
	AutomatedAsyncJobStatusInProgress       AutomatedAsyncJobStatus = "in_progress"
	AutomatedAsyncJobStatusComplete         AutomatedAsyncJobStatus = "complete"
	AutomatedAsyncJobStatusError            AutomatedAsyncJobStatus = "error"
	AutomatedAsyncJobStatusReauthError      AutomatedAsyncJobStatus = "reauth_error"
	AutomatedAsyncJobStatusPermissionsError AutomatedAsyncJobStatus = "permissions_error"
)

func (r AutomatedAsyncJobStatus) IsKnown() bool {
	switch r {
	case AutomatedAsyncJobStatusPending, AutomatedAsyncJobStatusInProgress, AutomatedAsyncJobStatusComplete, AutomatedAsyncJobStatusError, AutomatedAsyncJobStatusReauthError, AutomatedAsyncJobStatusPermissionsError:
		return true
	}
	return false
}

// The type of automated job
type AutomatedAsyncJobType string

const (
	AutomatedAsyncJobTypeDataSyncAll        AutomatedAsyncJobType = "data_sync_all"
	AutomatedAsyncJobTypeW4FormEmployeeSync AutomatedAsyncJobType = "w4_form_employee_sync"
)

func (r AutomatedAsyncJobType) IsKnown() bool {
	switch r {
	case AutomatedAsyncJobTypeDataSyncAll, AutomatedAsyncJobTypeW4FormEmployeeSync:
		return true
	}
	return false
}

type JobAutomatedNewResponse struct {
	// The number of allowed refreshes per hour (per hour, fixed window)
	AllowedRefreshes int64 `json:"allowed_refreshes" api:"required"`
	// The number of remaining refreshes available (per hour, fixed window)
	RemainingRefreshes int64 `json:"remaining_refreshes" api:"required"`
	// The id of the job that has been created.
	JobID string `json:"job_id" format:"uuid"`
	// The url that can be used to retrieve the job status
	JobURL string `json:"job_url"`
	// ISO 8601 timestamp indicating when to retry the request
	RetryAt string                      `json:"retry_at"`
	JSON    jobAutomatedNewResponseJSON `json:"-"`
}

// jobAutomatedNewResponseJSON contains the JSON metadata for the struct
// [JobAutomatedNewResponse]
type jobAutomatedNewResponseJSON struct {
	AllowedRefreshes   apijson.Field
	RemainingRefreshes apijson.Field
	JobID              apijson.Field
	JobURL             apijson.Field
	RetryAt            apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *JobAutomatedNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r jobAutomatedNewResponseJSON) RawJSON() string {
	return r.raw
}

type JobAutomatedListResponse struct {
	Data []AutomatedAsyncJob          `json:"data" api:"required"`
	Meta JobAutomatedListResponseMeta `json:"meta" api:"required"`
	JSON jobAutomatedListResponseJSON `json:"-"`
}

// jobAutomatedListResponseJSON contains the JSON metadata for the struct
// [JobAutomatedListResponse]
type jobAutomatedListResponseJSON struct {
	Data        apijson.Field
	Meta        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *JobAutomatedListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r jobAutomatedListResponseJSON) RawJSON() string {
	return r.raw
}

type JobAutomatedListResponseMeta struct {
	// Information about remaining quotas for this connection. Only applicable for
	// customers opted in to use Finch's Data Sync Refresh endpoint
	// (`POST /jobs/automated`). Please contact a Finch representative for more
	// details.
	Quotas JobAutomatedListResponseMetaQuotas `json:"quotas"`
	JSON   jobAutomatedListResponseMetaJSON   `json:"-"`
}

// jobAutomatedListResponseMetaJSON contains the JSON metadata for the struct
// [JobAutomatedListResponseMeta]
type jobAutomatedListResponseMetaJSON struct {
	Quotas      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *JobAutomatedListResponseMeta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r jobAutomatedListResponseMetaJSON) RawJSON() string {
	return r.raw
}

// Information about remaining quotas for this connection. Only applicable for
// customers opted in to use Finch's Data Sync Refresh endpoint
// (`POST /jobs/automated`). Please contact a Finch representative for more
// details.
type JobAutomatedListResponseMetaQuotas struct {
	DataSyncAll JobAutomatedListResponseMetaQuotasDataSyncAll `json:"data_sync_all"`
	JSON        jobAutomatedListResponseMetaQuotasJSON        `json:"-"`
}

// jobAutomatedListResponseMetaQuotasJSON contains the JSON metadata for the struct
// [JobAutomatedListResponseMetaQuotas]
type jobAutomatedListResponseMetaQuotasJSON struct {
	DataSyncAll apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *JobAutomatedListResponseMetaQuotas) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r jobAutomatedListResponseMetaQuotasJSON) RawJSON() string {
	return r.raw
}

type JobAutomatedListResponseMetaQuotasDataSyncAll struct {
	AllowedRefreshes   int64                                             `json:"allowed_refreshes"`
	RemainingRefreshes int64                                             `json:"remaining_refreshes"`
	JSON               jobAutomatedListResponseMetaQuotasDataSyncAllJSON `json:"-"`
}

// jobAutomatedListResponseMetaQuotasDataSyncAllJSON contains the JSON metadata for
// the struct [JobAutomatedListResponseMetaQuotasDataSyncAll]
type jobAutomatedListResponseMetaQuotasDataSyncAllJSON struct {
	AllowedRefreshes   apijson.Field
	RemainingRefreshes apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *JobAutomatedListResponseMetaQuotasDataSyncAll) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r jobAutomatedListResponseMetaQuotasDataSyncAllJSON) RawJSON() string {
	return r.raw
}

// This interface is a union satisfied by one of the following:
// [JobAutomatedNewParamsDataSyncAll], [JobAutomatedNewParamsW4FormEmployeeSync].
type JobAutomatedNewParams interface {
	ImplementsJobAutomatedNewParams()
}

type JobAutomatedNewParamsDataSyncAll struct {
	// The type of job to start.
	Type param.Field[JobAutomatedNewParamsDataSyncAllType] `json:"type" api:"required"`
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

func (r JobAutomatedNewParamsDataSyncAll) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [JobAutomatedNewParamsDataSyncAll]'s query parameters as
// `url.Values`.
func (r JobAutomatedNewParamsDataSyncAll) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

func (JobAutomatedNewParamsDataSyncAll) ImplementsJobAutomatedNewParams() {

}

// The type of job to start.
type JobAutomatedNewParamsDataSyncAllType string

const (
	JobAutomatedNewParamsDataSyncAllTypeDataSyncAll JobAutomatedNewParamsDataSyncAllType = "data_sync_all"
)

func (r JobAutomatedNewParamsDataSyncAllType) IsKnown() bool {
	switch r {
	case JobAutomatedNewParamsDataSyncAllTypeDataSyncAll:
		return true
	}
	return false
}

type JobAutomatedNewParamsW4FormEmployeeSync struct {
	Params param.Field[JobAutomatedNewParamsW4FormEmployeeSyncParams] `json:"params" api:"required"`
	// The type of job to start.
	Type param.Field[JobAutomatedNewParamsW4FormEmployeeSyncType] `json:"type" api:"required"`
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

func (r JobAutomatedNewParamsW4FormEmployeeSync) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [JobAutomatedNewParamsW4FormEmployeeSync]'s query parameters
// as `url.Values`.
func (r JobAutomatedNewParamsW4FormEmployeeSync) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

func (JobAutomatedNewParamsW4FormEmployeeSync) ImplementsJobAutomatedNewParams() {

}

type JobAutomatedNewParamsW4FormEmployeeSyncParams struct {
	// The unique ID of the individual for W-4 data sync.
	IndividualID param.Field[string] `json:"individual_id" api:"required"`
}

func (r JobAutomatedNewParamsW4FormEmployeeSyncParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of job to start.
type JobAutomatedNewParamsW4FormEmployeeSyncType string

const (
	JobAutomatedNewParamsW4FormEmployeeSyncTypeW4FormEmployeeSync JobAutomatedNewParamsW4FormEmployeeSyncType = "w4_form_employee_sync"
)

func (r JobAutomatedNewParamsW4FormEmployeeSyncType) IsKnown() bool {
	switch r {
	case JobAutomatedNewParamsW4FormEmployeeSyncTypeW4FormEmployeeSync:
		return true
	}
	return false
}

type JobAutomatedGetParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

// URLQuery serializes [JobAutomatedGetParams]'s query parameters as `url.Values`.
func (r JobAutomatedGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type JobAutomatedListParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
	// Number of items to return
	Limit param.Field[int64] `query:"limit"`
	// Index to start from (defaults to 0)
	Offset param.Field[int64] `query:"offset"`
}

// URLQuery serializes [JobAutomatedListParams]'s query parameters as `url.Values`.
func (r JobAutomatedListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
