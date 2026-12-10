package audit_events

import (
	"fmt"
	"time"

	"github.com/cloudfoundry/cf-performance-tests/helpers"
	"github.com/cloudfoundry/cf-test-helpers/v2/workflowhelpers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gmeasure"
)

var _ = Describe("audit_events", func() {
	Describe("GET /v3/audit_events", func() {

		It(fmt.Sprintf("as admin with types filter, created_ats window and page size %d", testConfig.LargePageSize), func() {
			url := fmt.Sprintf("/v3/audit_events?types=%s&created_ats[gt]=%s&created_ats[lt]=%s&per_page=%d",
				targetEventType, seedEnd.Add(-24*time.Hour).Format(time.RFC3339), seedEnd.Format(time.RFC3339), testConfig.LargePageSize)

			// make sure the fixture yields a full page, otherwise the measurement is meaningless
			workflowhelpers.AsUser(testSetup.AdminUserContext(), testConfig.LongTimeout, func() {
				exitCode, body := helpers.TimeCFCurlReturning(testConfig.LongTimeout, url)
				Expect(exitCode).To(Equal(0))
				response := helpers.ParseResponseBody(helpers.RemoveDebugOutput(body))
				Expect(response.Resources).To(HaveLen(testConfig.LargePageSize))
				Expect(response.Pagination.TotalResults).To(BeNumerically(">", testConfig.LargePageSize))
			})

			experiment := gmeasure.NewExperiment(fmt.Sprintf("GET /v3/audit_events::as admin with types filter & created_ats window & page size %d", testConfig.LargePageSize))
			AddReportEntry(experiment.Name, experiment)

			workflowhelpers.AsUser(testSetup.AdminUserContext(), testConfig.LongTimeout, func() {
				experiment.Sample(func(idx int) {
					experiment.MeasureDuration("GET /v3/audit_events", func() {
						helpers.TimeCFCurl(testConfig.LongTimeout, url)
					})
				}, gmeasure.SamplingConfig{N: testConfig.Samples})
			})
		})
	})
})
