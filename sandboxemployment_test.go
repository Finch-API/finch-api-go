// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package finchgo_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Finch-API/finch-api-go/v2"
	"github.com/Finch-API/finch-api-go/v2/internal/testutil"
	"github.com/Finch-API/finch-api-go/v2/option"
	"github.com/Finch-API/finch-api-go/v2/shared"
)

func TestSandboxEmploymentUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := finchgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAccessToken("My Access Token"),
		option.WithClientID("4ab15e51-11ad-49f4-acae-f343b7794375"),
		option.WithClientSecret("My Client Secret"),
	)
	_, err := client.Sandbox.Employment.Update(
		context.TODO(),
		"individual_id",
		finchgo.SandboxEmploymentUpdateParams{
			EntityIDs:               finchgo.F([]string{"550e8400-e29b-41d4-a716-446655440000"}),
			BenefitEligibilityClass: finchgo.F("benefit_eligibility_class"),
			ClassCode:               finchgo.F("class_code"),
			CustomFields: finchgo.F([]finchgo.SandboxEmploymentUpdateParamsCustomField{{
				Name:  finchgo.F("name"),
				Value: finchgo.F[finchgo.SandboxEmploymentUpdateParamsCustomFieldsValueUnion](shared.UnionString("string")),
			}}),
			Department: finchgo.F(finchgo.SandboxEmploymentUpdateParamsDepartment{
				Name: finchgo.F("name"),
			}),
			Employment: finchgo.F(finchgo.SandboxEmploymentUpdateParamsEmployment{
				Subtype: finchgo.F(finchgo.SandboxEmploymentUpdateParamsEmploymentSubtypeFullTime),
				Type:    finchgo.F(finchgo.SandboxEmploymentUpdateParamsEmploymentTypeEmployee),
			}),
			EmploymentStatus:          finchgo.F(finchgo.SandboxEmploymentUpdateParamsEmploymentStatusActive),
			EndDate:                   finchgo.F("end_date"),
			FirstName:                 finchgo.F("first_name"),
			FlsaStatus:                finchgo.F(finchgo.SandboxEmploymentUpdateParamsFlsaStatusExempt),
			HighlyCompensatedEmployee: finchgo.F(true),
			Income: finchgo.F(finchgo.IncomeParam{
				Amount:        finchgo.F(int64(0)),
				Currency:      finchgo.F("currency"),
				EffectiveDate: finchgo.F(time.Now()),
				Unit:          finchgo.F(finchgo.IncomeUnitYearly),
			}),
			IncomeHistory: finchgo.F([]finchgo.IncomeParam{{
				Amount:        finchgo.F(int64(0)),
				Currency:      finchgo.F("currency"),
				EffectiveDate: finchgo.F(time.Now()),
				Unit:          finchgo.F(finchgo.IncomeUnitYearly),
			}}),
			IsActive:         finchgo.F(true),
			KeyEmployee:      finchgo.F(true),
			LastName:         finchgo.F("last_name"),
			LatestRehireDate: finchgo.F("latest_rehire_date"),
			Location: finchgo.F(finchgo.LocationParam{
				City:       finchgo.F("city"),
				Country:    finchgo.F("country"),
				Line1:      finchgo.F("line1"),
				Line2:      finchgo.F("line2"),
				PostalCode: finchgo.F("postal_code"),
				State:      finchgo.F("state"),
				Name:       finchgo.F("name"),
				SourceID:   finchgo.F("source_id"),
			}),
			Manager: finchgo.F(finchgo.SandboxEmploymentUpdateParamsManager{
				ID: finchgo.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			}),
			MiddleName: finchgo.F("middle_name"),
			SourceID:   finchgo.F("source_id"),
			StartDate:  finchgo.F("3/4/2020"),
			Title:      finchgo.F("title"),
			UnionCode:  finchgo.F("union_code"),
			UnionLocal: finchgo.F("union_local"),
		},
	)
	if err != nil {
		var apierr *finchgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
