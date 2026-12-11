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

// JobManualService contains methods and other services that help with interacting
// with the Finch API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewJobManualService] method instead.
type JobManualService struct {
	Options []option.RequestOption
}

// NewJobManualService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewJobManualService(opts ...option.RequestOption) (r *JobManualService) {
	r = &JobManualService{}
	r.Options = opts
	return
}

// Check the status and outcome of a job by `job_id`. This includes all deductions
// jobs including those for both automated and assisted integrations. `finch_code`
// is not only for errors. A successful individual result (`201` or `200`) may
// include `finch_code: pending_employer_approval` when the payroll system may
// still require an admin to approve the deduction change. The job `status` stays
// `complete`. Finch does not send a later confirmation. To confirm the change took
// effect, read the enrollment back until it matches the requested change.
func (r *JobManualService) Get(ctx context.Context, jobID string, query JobManualGetParams, opts ...option.RequestOption) (res *ManualAsyncJob, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("jobs/manual/%s", jobID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type ManualAsyncJob struct {
	// Specific information about the job, such as individual statuses for batch jobs.
	Body  []interface{} `json:"body" api:"required,nullable"`
	JobID string        `json:"job_id" api:"required" format:"uuid"`
	// The datetime by which the job is expected to be completed. Only returned for
	// jobs that include requests Finch processes manually (assisted).
	SlaDeadline time.Time            `json:"sla_deadline" api:"required" format:"date-time"`
	Status      ManualAsyncJobStatus `json:"status" api:"required"`
	JSON        manualAsyncJobJSON   `json:"-"`
}

// manualAsyncJobJSON contains the JSON metadata for the struct [ManualAsyncJob]
type manualAsyncJobJSON struct {
	Body        apijson.Field
	JobID       apijson.Field
	SlaDeadline apijson.Field
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ManualAsyncJob) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r manualAsyncJobJSON) RawJSON() string {
	return r.raw
}

type ManualAsyncJobStatus string

const (
	ManualAsyncJobStatusPending    ManualAsyncJobStatus = "pending"
	ManualAsyncJobStatusInProgress ManualAsyncJobStatus = "in_progress"
	ManualAsyncJobStatusError      ManualAsyncJobStatus = "error"
	ManualAsyncJobStatusComplete   ManualAsyncJobStatus = "complete"
)

func (r ManualAsyncJobStatus) IsKnown() bool {
	switch r {
	case ManualAsyncJobStatusPending, ManualAsyncJobStatusInProgress, ManualAsyncJobStatusError, ManualAsyncJobStatusComplete:
		return true
	}
	return false
}

type JobManualGetParams struct {
	// The entity IDs to specify which entities' data to access. Provide exactly one
	// entity ID per request; a maximum of one is accepted. Required when the
	// connection has more than one entity — omitting it returns a `400`
	// `invalid_request_error`. Optional for single-entity connections.
	EntityIDs param.Field[[]string] `query:"entity_ids" format:"uuid"`
}

// URLQuery serializes [JobManualGetParams]'s query parameters as `url.Values`.
func (r JobManualGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
